package repository

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"pulsevote/backend/models"
)

const pollsCollectionName = "polls"

// MongoPollRepository implements PollRepository backed by MongoDB.
type MongoPollRepository struct {
	collection *mongo.Collection
}

// NewMongoPollRepository constructs a repository targeting the `polls` collection.
func NewMongoPollRepository(db *mongo.Database) *MongoPollRepository {
	return &MongoPollRepository{
		collection: db.Collection(pollsCollectionName),
	}
}

// EnsureIndexes creates unique and query-optimizing indexes for the polls collection.
func (r *MongoPollRepository) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "shareId", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_polls_share_id"),
		},
		{
			Keys:    bson.D{{Key: "creatorId", Value: 1}, {Key: "createdAt", Value: -1}},
			Options: options.Index().SetName("idx_polls_creator_created"),
		},
		{
			Keys:    bson.D{{Key: "creatorId", Value: 1}, {Key: "status", Value: 1}},
			Options: options.Index().SetName("idx_polls_creator_status"),
		},
	}
	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

// Create inserts a new poll document into MongoDB.
func (r *MongoPollRepository) Create(ctx context.Context, poll *models.Poll) error {
	now := time.Now().UTC()
	if poll.ID.IsZero() {
		poll.ID = bson.NewObjectID()
	}
	poll.CreatedAt = now
	poll.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, poll)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrDuplicateShareID
		}
		return err
	}
	return nil
}

// FindByID retrieves a poll by its MongoDB ObjectID hex string.
func (r *MongoPollRepository) FindByID(ctx context.Context, id string) (*models.Poll, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrPollNotFound
	}

	var poll models.Poll
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&poll)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPollNotFound
		}
		return nil, err
	}
	return &poll, nil
}

// FindByShareID retrieves a poll by its public share identifier.
func (r *MongoPollRepository) FindByShareID(ctx context.Context, shareID string) (*models.Poll, error) {
	if strings.TrimSpace(shareID) == "" {
		return nil, ErrPollNotFound
	}

	var poll models.Poll
	err := r.collection.FindOne(ctx, bson.M{"shareId": shareID}).Decode(&poll)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPollNotFound
		}
		return nil, err
	}
	return &poll, nil
}

// ListByCreator returns paginated polls owned by a specific creator with optional status and search filters.
func (r *MongoPollRepository) ListByCreator(ctx context.Context, filter PollFilter) ([]*models.Poll, int64, error) {
	creatorOID, err := bson.ObjectIDFromHex(filter.CreatorID)
	if err != nil {
		return []*models.Poll{}, 0, nil
	}

	query := bson.M{"creatorId": creatorOID}
	if filter.Status != "" && filter.Status != "all" {
		query["status"] = filter.Status
	}

	if q := strings.TrimSpace(filter.Search); q != "" {
		pattern := regexp.QuoteMeta(q)
		regex := bson.Regex{Pattern: pattern, Options: "i"}
		query["$or"] = []bson.M{
			{"title": regex},
			{"question": regex},
			{"department": regex},
		}
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 50 {
		limit = 10
	}
	skip := int64((page - 1) * limit)

	sortOrder := -1
	if strings.EqualFold(strings.TrimSpace(filter.Sort), "oldest") {
		sortOrder = 1
	}

	findOpts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: sortOrder}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, query, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	polls := make([]*models.Poll, 0)
	if err := cursor.All(ctx, &polls); err != nil {
		return nil, 0, err
	}

	return polls, total, nil
}

// ListRefsByCreator returns lightweight metadata across all polls owned by creatorID for stats aggregation.
func (r *MongoPollRepository) ListRefsByCreator(ctx context.Context, creatorID string) ([]PollRef, error) {
	creatorOID, err := bson.ObjectIDFromHex(creatorID)
	if err != nil {
		return []PollRef{}, nil
	}

	findOpts := options.Find().
		SetProjection(bson.M{
			"title":      1,
			"shareId":    1,
			"status":     1,
			"department": 1,
			"totalVotes": 1,
		}).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := r.collection.Find(ctx, bson.M{"creatorId": creatorOID}, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var docs []struct {
		ID         bson.ObjectID `bson:"_id"`
		Title      string        `bson:"title"`
		ShareID    string        `bson:"shareId"`
		Status     string        `bson:"status"`
		Department string        `bson:"department"`
		TotalVotes int64         `bson:"totalVotes"`
	}
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}

	refs := make([]PollRef, 0, len(docs))
	for _, d := range docs {
		refs = append(refs, PollRef{
			ID:         d.ID.Hex(),
			Title:      d.Title,
			ShareID:    d.ShareID,
			Status:     d.Status,
			Department: d.Department,
			TotalVotes: d.TotalVotes,
		})
	}
	return refs, nil
}

// Update saves modified fields on an existing poll document.
func (r *MongoPollRepository) Update(ctx context.Context, poll *models.Poll) error {
	poll.UpdatedAt = time.Now().UTC()

	res, err := r.collection.ReplaceOne(ctx, bson.M{"_id": poll.ID}, poll)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrPollNotFound
	}
	return nil
}

// IncrementVoteTotals atomically increments totalVotes and each selected option's vote counter in MongoDB.
func (r *MongoPollRepository) IncrementVoteTotals(ctx context.Context, pollID string, selectedOptionIDs []string) error {
	oid, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return ErrPollNotFound
	}

	update := bson.M{
		"$inc": bson.M{
			"totalVotes":            1,
			"options.$[elem].votes": 1,
		},
		"$set": bson.M{
			"updatedAt": time.Now().UTC(),
		},
	}

	opts := options.UpdateOne().SetArrayFilters([]any{
		bson.M{"elem.id": bson.M{"$in": selectedOptionIDs}},
	})

	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": oid}, update, opts)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrPollNotFound
	}
	return nil
}

// Delete removes a poll document by ID.
func (r *MongoPollRepository) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ErrPollNotFound
	}

	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrPollNotFound
	}
	return nil
}
