package repository

import (
	"context"
	"errors"

	"pulsevote/backend/models"
)

var ErrAlreadyVoted = errors.New("you have already voted in this poll")

// VoteRepository defines durable vote persistence and authoritative aggregation in MongoDB.
type VoteRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, vote *models.Vote) error
	HasVoted(ctx context.Context, pollID, participantHash string) (bool, error)
	AggregateResults(ctx context.Context, pollID string) (int64, map[string]int64, error)
	RecentByPollIDs(ctx context.Context, pollIDs []string, limit int) ([]*models.Vote, error)
	DeleteByPollID(ctx context.Context, pollID string) error
}
