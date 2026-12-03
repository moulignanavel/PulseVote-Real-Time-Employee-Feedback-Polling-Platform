package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"pulsevote/backend/models"
)

const votesCollectionName = "votes"

// MongoVoteRepository implements VoteRepository backed by MongoDB.
type MongoVoteRepository struct {
	collection *mongo.Collection
}

// NewMongoVoteRepository constructs a repository targeting the `votes` collection.
func NewMongoVoteRepository(db *mongo.Database) *MongoVoteRepository {
	return &MongoVoteRepository{
		collection: db.Collection(votesCollectionName),
	}
}

// EnsureIndexes creates the unique compound (pollId, participantHash) index to enforce
// database-level duplicate-vote prevention even under concurrent requests.
func (r *MongoVoteRepository) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "pollId", Value: 1}, {Key: "participantHash", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_votes_poll_participant"),
		},
		{
			Keys:    bson.D{{Key: "pollId", Value: 1}, {Key: "submittedAt", Value: -1}},
			Options: options.Index().SetName("idx_votes_poll_submitted"),
		},
	}
	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

// Create inserts a vote document, translating duplicate-key errors into ErrAlreadyVoted.
func (r *MongoVoteRepository) Create(ctx context.Context, vote *models.Vote) error {
	if vote.ID.IsZero() {
		vote.ID = bson.NewObjectID()
	}
	if vote.SubmittedAt.IsZero() {
		vote.SubmittedAt = time.Now().UTC()
	}

	_, err := r.collection.InsertOne(ctx, vote)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrAlreadyVoted
		}
		return err
	}
	return nil
}

// HasVoted checks whether a participant hash has already recorded a vote for a given poll.
func (r *MongoVoteRepository) HasVoted(ctx context.Context, pollID, participantHash string) (bool, error) {
	if participantHash == "" {
		return false, nil
	}
	pollOID, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return false, nil
	}

	err = r.collection.FindOne(ctx, bson.M{
		"pollId":          pollOID,
		"participantHash": participantHash,
	}).Err()
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// AggregateResults computes authoritative total votes and per-option counts from the votes collection.
func (r *MongoVoteRepository) AggregateResults(ctx context.Context, pollID string) (int64, map[string]int64, error) {
	counts := make(map[string]int64)
	pollOID, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return 0, counts, nil
	}

	totalVotes, err := r.collection.CountDocuments(ctx, bson.M{"pollId": pollOID})
	if err != nil {
		return 0, nil, err
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"pollId": pollOID}}},
		{{Key: "$unwind", Value: "$selectedOptionIds"}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$selectedOptionIds",
			"count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, nil, err
	}
	defer cursor.Close(ctx)

	var rows []struct {
		OptionID string `bson:"_id"`
		Count    int64  `bson:"count"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return 0, nil, err
	}

	for _, row := range rows {
		counts[row.OptionID] = row.Count
	}

	return totalVotes, counts, nil
}

// RecentByPollIDs returns the most recent persisted votes across the provided poll IDs.
func (r *MongoVoteRepository) RecentByPollIDs(ctx context.Context, pollIDs []string, limit int) ([]*models.Vote, error) {
	if len(pollIDs) == 0 {
		return []*models.Vote{}, nil
	}
	if limit <= 0 || limit > 25 {
		limit = 10
	}

	oids := make([]bson.ObjectID, 0, len(pollIDs))
	for _, id := range pollIDs {
		if oid, err := bson.ObjectIDFromHex(id); err == nil {
			oids = append(oids, oid)
		}
	}
	if len(oids) == 0 {
		return []*models.Vote{}, nil
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "submittedAt", Value: -1}}).
		SetLimit(int64(limit)).
		SetProjection(bson.M{
			"_id":               1,
			"pollId":            1,
			"selectedOptionIds": 1,
			"submittedAt":       1,
		})

	cursor, err := r.collection.Find(ctx, bson.M{"pollId": bson.M{"$in": oids}}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var votes []*models.Vote
	if err := cursor.All(ctx, &votes); err != nil {
		return nil, err
	}
	return votes, nil
}

// DeleteByPollID removes all persistent vote records associated with a deleted poll.
func (r *MongoVoteRepository) DeleteByPollID(ctx context.Context, pollID string) error {
	pollOID, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return nil
	}
	_, err = r.collection.DeleteMany(ctx, bson.M{"pollId": pollOID})
	return err
}
