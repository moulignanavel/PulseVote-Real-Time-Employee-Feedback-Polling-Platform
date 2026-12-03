package services

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/utils"
)

var (
	ErrPollNotVotingOpen        = errors.New("voting is not currently open for this poll")
	ErrMultipleSelectionDenied  = errors.New("this poll only allows selecting a single option")
	ErrEmptyOptionSelection     = errors.New("select at least one option to submit your vote")
	ErrDuplicateOptionSelection = errors.New("duplicate option selections are not allowed")
	ErrInvalidOptionSelection   = errors.New("one or more selected options do not belong to this poll")
)

// VoteService coordinates validation, durable MongoDB vote storage, atomic Redis counters,
// Mongo-to-Redis reconciliation, and Redis Pub/Sub event publishing.
type VoteService struct {
	polls          repository.PollRepository
	votes          repository.VoteRepository
	realtime       repository.RealtimeStore
	localBroadcast func(models.PollResultsSnapshot)
	participantKey string

	syncMu    sync.Mutex
	syncLocks map[string]*sync.Mutex
}

// NewVoteService constructs a VoteService.
func NewVoteService(
	polls repository.PollRepository,
	votes repository.VoteRepository,
	realtime repository.RealtimeStore,
	localBroadcast func(models.PollResultsSnapshot),
	participantSecret string,
) *VoteService {
	return &VoteService{
		polls:          polls,
		votes:          votes,
		realtime:       realtime,
		localBroadcast: localBroadcast,
		participantKey: participantSecret,
		syncLocks:      make(map[string]*sync.Mutex),
	}
}

func (s *VoteService) getPollSyncLock(pollID string) *sync.Mutex {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	lock, ok := s.syncLocks[pollID]
	if !ok {
		lock = &sync.Mutex{}
		s.syncLocks[pollID] = lock
	}
	return lock
}

// DropPollSyncLock frees the per-poll mutex after a poll is deleted.
func (s *VoteService) DropPollSyncLock(pollID string) {
	if s == nil || pollID == "" {
		return
	}
	s.syncMu.Lock()
	delete(s.syncLocks, pollID)
	s.syncMu.Unlock()
}

// HasParticipantVoted checks whether a participant token has already voted on the given poll.
func (s *VoteService) HasParticipantVoted(ctx context.Context, pollID, voterToken string) (bool, error) {
	if s.votes == nil || voterToken == "" {
		return false, nil
	}
	hash := repository.HashParticipant(s.participantKey, pollID, voterToken)
	return s.votes.HasVoted(ctx, pollID, hash)
}

// GetLiveResults returns real-time poll results from Redis, rebuilding safely from MongoDB
// if Redis was restarted, evicted, or not yet initialized.
func (s *VoteService) GetLiveResults(ctx context.Context, poll *models.Poll) (*models.PollResultsSnapshot, error) {
	if poll == nil {
		return nil, repository.ErrPollNotFound
	}

	pollID := poll.ID.Hex()
	if s.realtime != nil {
		synced, total, counts, err := s.realtime.GetCounts(ctx, pollID)
		if err == nil && synced {
			snapshot := buildResultsSnapshot(poll, total, counts)
			return &snapshot, nil
		}
	}

	return s.reconcileFromMongo(ctx, poll)
}

// CastVote validates a vote submission, persists it durably in MongoDB with database-level
// duplicate prevention, atomically updates Redis, and broadcasts live results via Pub/Sub.
func (s *VoteService) CastVote(ctx context.Context, shareID, voterToken string, rawOptionIDs []string) (*models.PollResultsSnapshot, error) {
	if s.polls == nil || s.votes == nil {
		return nil, repository.ErrDatabaseUnavailable
	}
	if !utils.IsValidShareID(shareID) {
		return nil, ErrInvalidShareIdentifier
	}
	if voterToken == "" {
		return nil, &utils.ValidationError{Message: "Missing participant session token"}
	}

	poll, err := s.polls.FindByShareID(ctx, shareID)
	if err != nil {
		return nil, err
	}
	if poll.Status == models.PollStatusDraft {
		return nil, repository.ErrPollNotFound
	}

	now := time.Now().UTC()
	isExpired, isNotStarted, isVotingOpen, reason := poll.EvaluateWindow(now)
	if !isVotingOpen {
		switch {
		case isExpired || reason == "expired":
			return nil, errors.Join(ErrPollNotVotingOpen, &utils.ValidationError{Message: "This poll has expired and is no longer accepting votes"})
		case isNotStarted || reason == "scheduled":
			return nil, errors.Join(ErrPollNotVotingOpen, &utils.ValidationError{Message: "This poll has not opened for voting yet"})
		default:
			return nil, errors.Join(ErrPollNotVotingOpen, &utils.ValidationError{Message: "This poll is closed and no longer accepting votes"})
		}
	}

	selectedIDs, err := validateVoteSelection(poll, rawOptionIDs)
	if err != nil {
		return nil, err
	}

	// 1. Persist durable vote in MongoDB first (unique {pollId, participantHash} prevents duplicates).
	participantHash := repository.HashParticipant(s.participantKey, poll.ID.Hex(), voterToken)
	vote := &models.Vote{
		PollID:            poll.ID,
		SelectedOptionIDs: selectedIDs,
		ParticipantHash:   participantHash,
		SubmittedAt:       now,
	}
	if err := s.votes.Create(ctx, vote); err != nil {
		return nil, err
	}

	// 2. Atomically increment summary counters in MongoDB poll document (best effort; votes collection is source of truth).
	_ = s.polls.IncrementVoteTotals(ctx, poll.ID.Hex(), selectedIDs)

	// 3. Safely update Redis counters (atomic Lua increment when warm, or authoritative MongoDB rebuild if cold/restarted).
	snapshot, err := s.updateRedisAndBuildSnapshot(ctx, poll, selectedIDs)
	if err != nil {
		return nil, err
	}

	publicSnapshot := s.RedactSnapshotForPublic(poll, snapshot)

	// 4. Broadcast updated results via Redis Pub/Sub (falling back to local Hub only if Redis is offline).
	s.PublishSnapshot(ctx, *publicSnapshot)

	return publicSnapshot, nil
}

// RedactSnapshotForPublic hides public counts & percentages when a poll sets resultsVisibility to after_close while voting is open.
func (s *VoteService) RedactSnapshotForPublic(poll *models.Poll, snapshot *models.PollResultsSnapshot) *models.PollResultsSnapshot {
	if snapshot == nil || poll == nil || poll.AreResultsPublic(time.Now().UTC()) {
		return snapshot
	}
	redacted := *snapshot
	redacted.TotalVotes = 0
	redacted.Options = nil
	redacted.ResultsHidden = true
	return &redacted
}

// PublishSnapshot distributes a PollResultsSnapshot over Redis Pub/Sub or local WebSocket Hub.
func (s *VoteService) PublishSnapshot(ctx context.Context, snapshot models.PollResultsSnapshot) {
	if s.realtime != nil {
		if err := s.realtime.PublishResults(ctx, snapshot); err == nil {
			return
		}
	}
	if s.localBroadcast != nil {
		s.localBroadcast(snapshot)
	}
}

func (s *VoteService) updateRedisAndBuildSnapshot(ctx context.Context, poll *models.Poll, selectedIDs []string) (*models.PollResultsSnapshot, error) {
	pollID := poll.ID.Hex()
	ttl := cacheTTLForPoll(poll)

	if s.realtime != nil {
		for attempt := 0; attempt < 2; attempt++ {
			synced, total, counts, err := s.realtime.AtomicIncrementIfSynced(ctx, pollID, selectedIDs, ttl)
			if err == nil {
				if synced {
					snapshot := buildResultsSnapshot(poll, total, counts)
					return &snapshot, nil
				}
				// Cache was cold/evicted/restarted: reconcile authoritatively from MongoDB (which already has this vote).
				return s.reconcileFromMongo(ctx, poll)
			}
			time.Sleep(100 * time.Millisecond)
		}
		// Redis failed after retry: invalidate marker so next recovery rebuilds cleanly from MongoDB.
		_ = s.realtime.InvalidatePoll(ctx, pollID)
	}

	// Fallback: compute directly from MongoDB votes collection so UI still receives true counts.
	total, counts, err := s.votes.AggregateResults(ctx, pollID)
	if err != nil {
		return nil, err
	}
	snapshot := buildResultsSnapshot(poll, total, counts)
	return &snapshot, nil
}

func (s *VoteService) reconcileFromMongo(ctx context.Context, poll *models.Poll) (*models.PollResultsSnapshot, error) {
	if s.votes == nil {
		snapshot := buildResultsSnapshot(poll, poll.TotalVotes, optionMapFromPoll(poll))
		return &snapshot, nil
	}

	pollID := poll.ID.Hex()
	lock := s.getPollSyncLock(pollID)
	lock.Lock()
	defer lock.Unlock()

	// Double-check Redis in case another goroutine already rebuilt it while waiting for lock.
	if s.realtime != nil {
		if synced, total, counts, err := s.realtime.GetCounts(ctx, pollID); err == nil && synced {
			snapshot := buildResultsSnapshot(poll, total, counts)
			return &snapshot, nil
		}
	}

	total, counts, err := s.votes.AggregateResults(ctx, pollID)
	if err != nil {
		return nil, err
	}

	if s.realtime != nil {
		_ = s.realtime.SyncPollCounts(ctx, pollID, total, counts, cacheTTLForPoll(poll))
	}

	snapshot := buildResultsSnapshot(poll, total, counts)
	return &snapshot, nil
}

func validateVoteSelection(poll *models.Poll, rawOptionIDs []string) ([]string, error) {
	if len(rawOptionIDs) == 0 {
		return nil, ErrEmptyOptionSelection
	}

	validSet := make(map[string]struct{}, len(poll.Options))
	for _, opt := range poll.Options {
		validSet[opt.ID] = struct{}{}
	}

	seen := make(map[string]struct{}, len(rawOptionIDs))
	cleaned := make([]string, 0, len(rawOptionIDs))
	for _, optID := range rawOptionIDs {
		if _, exists := seen[optID]; exists {
			return nil, ErrDuplicateOptionSelection
		}
		if _, ok := validSet[optID]; !ok {
			return nil, ErrInvalidOptionSelection
		}
		seen[optID] = struct{}{}
		cleaned = append(cleaned, optID)
	}

	if !poll.AllowMultiple && len(cleaned) > 1 {
		return nil, ErrMultipleSelectionDenied
	}

	return cleaned, nil
}

func buildResultsSnapshot(poll *models.Poll, totalVotes int64, counts map[string]int64) models.PollResultsSnapshot {
	now := time.Now().UTC()
	isExpired, isNotStarted, isVotingOpen, reason := poll.EvaluateWindow(now)

	results := make([]models.OptionResult, 0, len(poll.Options))
	for _, opt := range poll.Options {
		optVotes := counts[opt.ID]
		var pct float64
		if totalVotes > 0 {
			pct = math.Round((float64(optVotes)/float64(totalVotes))*1000) / 10
		}
		results = append(results, models.OptionResult{
			ID:         opt.ID,
			Text:       opt.Text,
			Votes:      optVotes,
			Percentage: pct,
		})
	}

	return models.PollResultsSnapshot{
		ShareID:      poll.ShareID,
		TotalVotes:   totalVotes,
		Options:      results,
		Status:       poll.Status,
		IsExpired:    isExpired,
		IsNotStarted: isNotStarted,
		IsVotingOpen: isVotingOpen,
		StatusReason: reason,
		UpdatedAt:    now,
	}
}

func optionMapFromPoll(poll *models.Poll) map[string]int64 {
	m := make(map[string]int64, len(poll.Options))
	for _, opt := range poll.Options {
		m[opt.ID] = opt.Votes
	}
	return m
}

func cacheTTLForPoll(poll *models.Poll) time.Duration {
	if poll.Status == models.PollStatusClosed {
		return time.Hour
	}
	return 24 * time.Hour
}
