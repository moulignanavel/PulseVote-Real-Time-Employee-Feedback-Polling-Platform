package repository

import (
	"context"
	"errors"

	"pulsevote/backend/models"
)

var (
	ErrPollNotFound     = errors.New("poll not found")
	ErrDuplicateShareID = errors.New("duplicate public share identifier")
)

// PollFilter controls owner poll listing, status filtering, search, sorting, and pagination.
type PollFilter struct {
	CreatorID string
	Status    string
	Search    string
	Sort      string
	Page      int
	Limit     int
}

// PollRef holds lightweight poll metadata for aggregating stats and activity feeds.
type PollRef struct {
	ID         string
	Title      string
	ShareID    string
	Status     string
	Department string
	TotalVotes int64
}

// PollRepository defines persistence operations for PulseVote polls.
type PollRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, poll *models.Poll) error
	FindByID(ctx context.Context, id string) (*models.Poll, error)
	FindByShareID(ctx context.Context, shareID string) (*models.Poll, error)
	ListByCreator(ctx context.Context, filter PollFilter) ([]*models.Poll, int64, error)
	ListRefsByCreator(ctx context.Context, creatorID string) ([]PollRef, error)
	Update(ctx context.Context, poll *models.Poll) error
	IncrementVoteTotals(ctx context.Context, pollID string, selectedOptionIDs []string) error
	Delete(ctx context.Context, id string) error
}
