package services

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/utils"
)

var (
	ErrPollForbidden          = errors.New("you do not have permission to manage this poll")
	ErrPollClosedEdit         = errors.New("closed polls cannot be edited")
	ErrInvalidPollTransition  = errors.New("invalid poll status transition")
	ErrInvalidShareIdentifier = errors.New("invalid public poll identifier")
)

// PollListResult wraps paginated polls and pagination metadata.
type PollListResult struct {
	Polls      []models.PollResponse `json:"polls"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	Total      int64                 `json:"total"`
	TotalPages int                   `json:"totalPages"`
}

// PollService encapsulates poll lifecycle rules, ownership authorization, and public sharing.
type PollService struct {
	polls    repository.PollRepository
	votes    repository.VoteRepository
	realtime repository.RealtimeStore
}

// NewPollService constructs a PollService backed by a PollRepository.
func NewPollService(polls repository.PollRepository) *PollService {
	return &PollService{polls: polls}
}

// NewPollServiceWithDeps constructs a PollService with optional vote and Redis cleanup dependencies.
func NewPollServiceWithDeps(
	polls repository.PollRepository,
	votes repository.VoteRepository,
	realtime repository.RealtimeStore,
) *PollService {
	return &PollService{
		polls:    polls,
		votes:    votes,
		realtime: realtime,
	}
}

// CreatePoll validates input, creates a high-entropy share identifier, and saves a draft or active poll.
func (s *PollService) CreatePoll(ctx context.Context, creatorID string, req models.CreatePollRequest) (*models.Poll, error) {
	if s.polls == nil {
		return nil, repository.ErrDatabaseUnavailable
	}

	creatorOID, err := bson.ObjectIDFromHex(creatorID)
	if err != nil {
		return nil, &utils.ValidationError{Message: "Invalid creator account"}
	}

	validated, err := utils.ValidatePollPayload(
		req.Title,
		req.Description,
		req.Question,
		req.PollType,
		req.Options,
		req.Department,
		req.AnonymousVoting,
		req.AllowMultiple,
		req.StartAt,
		req.ExpiresAt,
		req.Publish,
	)
	if err != nil {
		return nil, err
	}

	visibility, err := utils.ValidateResultsVisibility(req.ResultsVisibility)
	if err != nil {
		return nil, err
	}

	shareID, err := utils.GenerateShareID()
	if err != nil {
		return nil, err
	}

	status := models.PollStatusDraft
	if req.Publish {
		status = models.PollStatusActive
	}

	poll := &models.Poll{
		ShareID:           shareID,
		Title:             validated.Title,
		Description:       validated.Description,
		Question:          validated.Question,
		PollType:          validated.PollType,
		Options:           validated.Options,
		CreatorID:         creatorOID,
		Department:        validated.Department,
		AnonymousVoting:   validated.AnonymousVoting,
		AllowMultiple:     validated.AllowMultiple,
		StartAt:           validated.StartAt,
		ExpiresAt:         validated.ExpiresAt,
		ResultsVisibility: visibility,
		Status:            status,
		TotalVotes:        0,
	}

	if err := s.polls.Create(ctx, poll); err != nil {
		return nil, err
	}
	return poll, nil
}

// ListUserPolls returns paginated polls created by the authenticated user.
func (s *PollService) ListUserPolls(ctx context.Context, creatorID string, filter repository.PollFilter) (*PollListResult, error) {
	if s.polls == nil {
		return nil, repository.ErrDatabaseUnavailable
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 50 {
		filter.Limit = 10
	}
	filter.CreatorID = creatorID

	items, total, err := s.polls.ListByCreator(ctx, filter)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	responses := make([]models.PollResponse, 0, len(items))
	for _, p := range items {
		responses = append(responses, p.ToResponse(now))
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &PollListResult{
		Polls:      responses,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// GetUserPoll retrieves a poll after verifying ownership.
func (s *PollService) GetUserPoll(ctx context.Context, creatorID, pollID string) (*models.Poll, error) {
	if s.polls == nil {
		return nil, repository.ErrDatabaseUnavailable
	}

	poll, err := s.polls.FindByID(ctx, pollID)
	if err != nil {
		return nil, err
	}
	if poll.CreatorID.Hex() != creatorID {
		return nil, ErrPollForbidden
	}
	return poll, nil
}

// UpdatePoll updates an unclosed poll after verifying ownership and validating inputs.
func (s *PollService) UpdatePoll(ctx context.Context, creatorID, pollID string, req models.UpdatePollRequest) (*models.Poll, error) {
	poll, err := s.GetUserPoll(ctx, creatorID, pollID)
	if err != nil {
		return nil, err
	}

	if poll.Status == models.PollStatusClosed {
		return nil, ErrPollClosedEdit
	}

	validated, err := utils.ValidatePollPayload(
		req.Title,
		req.Description,
		req.Question,
		req.PollType,
		req.Options,
		req.Department,
		req.AnonymousVoting,
		req.AllowMultiple,
		req.StartAt,
		req.ExpiresAt,
		poll.Status == models.PollStatusActive,
	)
	if err != nil {
		return nil, err
	}

	existingVotes := make(map[string]int64, len(poll.Options))
	for _, opt := range poll.Options {
		existingVotes[opt.ID] = opt.Votes
	}
	for i := range validated.Options {
		if prevVotes, ok := existingVotes[validated.Options[i].ID]; ok {
			validated.Options[i].Votes = prevVotes
		}
	}

	visibility, err := utils.ValidateResultsVisibility(req.ResultsVisibility)
	if err != nil {
		return nil, err
	}

	poll.Title = validated.Title
	poll.Description = validated.Description
	poll.Question = validated.Question
	poll.PollType = validated.PollType
	poll.Options = validated.Options
	poll.Department = validated.Department
	poll.AnonymousVoting = validated.AnonymousVoting
	poll.AllowMultiple = validated.AllowMultiple
	poll.StartAt = validated.StartAt
	poll.ExpiresAt = validated.ExpiresAt
	if strings.TrimSpace(req.ResultsVisibility) != "" || poll.ResultsVisibility == "" {
		poll.ResultsVisibility = visibility
	}

	if err := s.polls.Update(ctx, poll); err != nil {
		return nil, err
	}
	if s.realtime != nil {
		_ = s.realtime.InvalidatePoll(ctx, poll.ID.Hex())
	}
	return poll, nil
}

// DeletePoll permanently removes a poll owned by the authenticated user along with its votes and cache.
func (s *PollService) DeletePoll(ctx context.Context, creatorID, pollID string) error {
	if _, err := s.GetUserPoll(ctx, creatorID, pollID); err != nil {
		return err
	}
	if err := s.polls.Delete(ctx, pollID); err != nil {
		return err
	}
	if s.votes != nil {
		_ = s.votes.DeleteByPollID(ctx, pollID)
	}
	if s.realtime != nil {
		_ = s.realtime.InvalidatePoll(ctx, pollID)
	}
	return nil
}

// ClosePoll transitions an active or draft poll to closed.
func (s *PollService) ClosePoll(ctx context.Context, creatorID, pollID string) (*models.Poll, error) {
	poll, err := s.GetUserPoll(ctx, creatorID, pollID)
	if err != nil {
		return nil, err
	}
	if poll.Status == models.PollStatusClosed {
		return nil, fmtInvalidTransition("Poll is already closed")
	}

	poll.Status = models.PollStatusClosed
	if err := s.polls.Update(ctx, poll); err != nil {
		return nil, err
	}
	return poll, nil
}

// ActivatePoll publishes a draft poll after verifying its expiration date is still valid.
func (s *PollService) ActivatePoll(ctx context.Context, creatorID, pollID string) (*models.Poll, error) {
	poll, err := s.GetUserPoll(ctx, creatorID, pollID)
	if err != nil {
		return nil, err
	}

	if poll.Status == models.PollStatusClosed {
		return nil, fmtInvalidTransition("Closed polls cannot be reactivated")
	}
	if poll.Status == models.PollStatusActive {
		return nil, fmtInvalidTransition("Poll is already active")
	}

	if poll.ExpiresAt != nil && !poll.ExpiresAt.After(time.Now().UTC()) {
		return nil, &utils.ValidationError{Message: "Update the expiration date to a future time before activating"}
	}

	poll.Status = models.PollStatusActive
	if err := s.polls.Update(ctx, poll); err != nil {
		return nil, err
	}
	return poll, nil
}

// GetPublicPollEntity returns the underlying Poll model for validated public access (non-draft).
func (s *PollService) GetPublicPollEntity(ctx context.Context, shareID string) (*models.Poll, error) {
	if s.polls == nil {
		return nil, repository.ErrDatabaseUnavailable
	}
	if !utils.IsValidShareID(shareID) {
		return nil, ErrInvalidShareIdentifier
	}

	poll, err := s.polls.FindByShareID(ctx, shareID)
	if err != nil {
		return nil, err
	}

	// Never expose unpublished draft polls publicly.
	if poll.Status == models.PollStatusDraft {
		return nil, repository.ErrPollNotFound
	}
	return poll, nil
}

// GetPublicPoll returns non-sensitive poll details for participants using the public share identifier.
func (s *PollService) GetPublicPoll(ctx context.Context, shareID string) (*models.PublicPollResponse, error) {
	poll, err := s.GetPublicPollEntity(ctx, shareID)
	if err != nil {
		return nil, err
	}
	dto := poll.ToPublicResponse(time.Now().UTC())
	return &dto, nil
}

// DepartmentStat holds real aggregated poll and vote counts for a single department.
type DepartmentStat struct {
	Department string `json:"department"`
	Polls      int64  `json:"polls"`
	Votes      int64  `json:"votes"`
}

// RecentVoteActivity represents a real persisted vote event for workspace dashboards and notifications.
type RecentVoteActivity struct {
	VoteID      string    `json:"voteId"`
	PollID      string    `json:"pollId"`
	PollTitle   string    `json:"pollTitle"`
	ShareID     string    `json:"shareId"`
	OptionCount int       `json:"optionCount"`
	SubmittedAt time.Time `json:"submittedAt"`
}

// WorkspaceStats summarizes creator-wide poll and vote metrics computed from MongoDB.
type WorkspaceStats struct {
	TotalPolls     int64                `json:"totalPolls"`
	ActivePolls    int64                `json:"activePolls"`
	DraftPolls     int64                `json:"draftPolls"`
	ClosedPolls    int64                `json:"closedPolls"`
	TotalVotes     int64                `json:"totalVotes"`
	Departments    []DepartmentStat     `json:"departments"`
	RecentActivity []RecentVoteActivity `json:"recentActivity"`
}

// GetUserWorkspaceStats computes real aggregate metrics and recent voting activity across all creator polls.
func (s *PollService) GetUserWorkspaceStats(ctx context.Context, creatorID string) (*WorkspaceStats, error) {
	if s.polls == nil {
		return nil, repository.ErrDatabaseUnavailable
	}

	refs, err := s.polls.ListRefsByCreator(ctx, creatorID)
	if err != nil {
		return nil, err
	}

	stats := &WorkspaceStats{
		Departments:    make([]DepartmentStat, 0),
		RecentActivity: make([]RecentVoteActivity, 0),
	}

	deptMap := make(map[string]*DepartmentStat)
	refByID := make(map[string]repository.PollRef, len(refs))
	pollIDs := make([]string, 0, len(refs))

	for _, ref := range refs {
		stats.TotalPolls++
		stats.TotalVotes += ref.TotalVotes
		switch ref.Status {
		case models.PollStatusActive:
			stats.ActivePolls++
		case models.PollStatusDraft:
			stats.DraftPolls++
		case models.PollStatusClosed:
			stats.ClosedPolls++
		}

		deptName := ref.Department
		if deptName == "" {
			deptName = "All Teams"
		}
		deptEntry, ok := deptMap[deptName]
		if !ok {
			deptEntry = &DepartmentStat{Department: deptName}
			deptMap[deptName] = deptEntry
		}
		deptEntry.Polls++
		deptEntry.Votes += ref.TotalVotes

		refByID[ref.ID] = ref
		pollIDs = append(pollIDs, ref.ID)
	}

	for _, d := range deptMap {
		stats.Departments = append(stats.Departments, *d)
	}
	sort.Slice(stats.Departments, func(i, j int) bool {
		if stats.Departments[i].Votes != stats.Departments[j].Votes {
			return stats.Departments[i].Votes > stats.Departments[j].Votes
		}
		return stats.Departments[i].Polls > stats.Departments[j].Polls
	})

	if s.votes != nil && len(pollIDs) > 0 {
		recentVotes, err := s.votes.RecentByPollIDs(ctx, pollIDs, 10)
		if err == nil {
			for _, v := range recentVotes {
				pid := v.PollID.Hex()
				ref, ok := refByID[pid]
				if !ok {
					continue
				}
				stats.RecentActivity = append(stats.RecentActivity, RecentVoteActivity{
					VoteID:      v.ID.Hex(),
					PollID:      pid,
					PollTitle:   ref.Title,
					ShareID:     ref.ShareID,
					OptionCount: len(v.SelectedOptionIDs),
					SubmittedAt: v.SubmittedAt,
				})
			}
		}
	}

	return stats, nil
}

func fmtInvalidTransition(msg string) error {
	return errors.Join(ErrInvalidPollTransition, &utils.ValidationError{Message: msg})
}
