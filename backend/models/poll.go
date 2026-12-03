package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	PollTypeSingleChoice   = "single_choice"
	PollTypeMultipleChoice = "multiple_choice"
	PollTypeFeedback       = "feedback"

	PollStatusDraft  = "draft"
	PollStatusActive = "active"
	PollStatusClosed = "closed"

	ResultsVisibilityLive       = "live"
	ResultsVisibilityAfterClose = "after_close"
)

// PollOption represents an individual selectable choice within a poll.
type PollOption struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int64  `bson:"votes" json:"votes"`
}

// Poll represents an employee poll or feedback survey stored in MongoDB.
type Poll struct {
	ID                bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ShareID           string        `bson:"shareId" json:"shareId"`
	Title             string        `bson:"title" json:"title"`
	Description       string        `bson:"description" json:"description"`
	Question          string        `bson:"question" json:"question"`
	PollType          string        `bson:"pollType" json:"pollType"`
	Options           []PollOption  `bson:"options" json:"options"`
	CreatorID         bson.ObjectID `bson:"creatorId" json:"creatorId"`
	Department        string        `bson:"department" json:"department"`
	AnonymousVoting   bool          `bson:"anonymousVoting" json:"anonymousVoting"`
	AllowMultiple     bool          `bson:"allowMultiple" json:"allowMultiple"`
	StartAt           *time.Time    `bson:"startAt,omitempty" json:"startAt,omitempty"`
	ExpiresAt         *time.Time    `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
	ResultsVisibility string        `bson:"resultsVisibility,omitempty" json:"resultsVisibility"`
	Status            string        `bson:"status" json:"status"`
	TotalVotes        int64         `bson:"totalVotes" json:"totalVotes"`
	CreatedAt         time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time     `bson:"updatedAt" json:"updatedAt"`
}

// PollResponse is the authenticated creator/owner DTO returned by /api/v1/polls endpoints.
type PollResponse struct {
	ID                string       `json:"id"`
	ShareID           string       `json:"shareId"`
	SharePath         string       `json:"sharePath"`
	Title             string       `json:"title"`
	Description       string       `json:"description"`
	Question          string       `json:"question"`
	PollType          string       `json:"pollType"`
	Options           []PollOption `json:"options"`
	Department        string       `json:"department"`
	AnonymousVoting   bool         `json:"anonymousVoting"`
	AllowMultiple     bool         `json:"allowMultiple"`
	StartAt           *time.Time   `json:"startAt,omitempty"`
	ExpiresAt         *time.Time   `json:"expiresAt,omitempty"`
	ResultsVisibility string       `json:"resultsVisibility"`
	Status            string       `json:"status"`
	TotalVotes        int64        `json:"totalVotes"`
	IsExpired         bool         `json:"isExpired"`
	IsNotStarted      bool         `json:"isNotStarted"`
	IsVotingOpen      bool         `json:"isVotingOpen"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
}

// PublicPollOption exposes only safe public option fields to poll participants.
type PublicPollOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// PublicPollResponse exposes only non-sensitive poll details for public sharing links.
// Internal MongoDB IDs and creator metadata are intentionally omitted.
type PublicPollResponse struct {
	ShareID           string             `json:"shareId"`
	Title             string             `json:"title"`
	Description       string             `json:"description"`
	Question          string             `json:"question"`
	PollType          string             `json:"pollType"`
	Options           []PublicPollOption `json:"options"`
	Department        string             `json:"department"`
	AnonymousVoting   bool               `json:"anonymousVoting"`
	AllowMultiple     bool               `json:"allowMultiple"`
	StartAt           *time.Time         `json:"startAt,omitempty"`
	ExpiresAt         *time.Time         `json:"expiresAt,omitempty"`
	ResultsVisibility string             `json:"resultsVisibility"`
	Status            string             `json:"status"`
	IsExpired         bool               `json:"isExpired"`
	IsNotStarted      bool               `json:"isNotStarted"`
	IsVotingOpen      bool               `json:"isVotingOpen"`
	StatusReason      string             `json:"statusReason"`
}

// CreatePollRequest holds payload fields for POST /api/v1/polls.
type CreatePollRequest struct {
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Question          string     `json:"question"`
	PollType          string     `json:"pollType"`
	Options           []string   `json:"options"`
	Department        string     `json:"department"`
	AnonymousVoting   bool       `json:"anonymousVoting"`
	AllowMultiple     bool       `json:"allowMultiple"`
	StartAt           *time.Time `json:"startAt"`
	ExpiresAt         *time.Time `json:"expiresAt"`
	ResultsVisibility string     `json:"resultsVisibility"`
	Publish           bool       `json:"publish"`
}

// UpdatePollRequest holds payload fields for PUT /api/v1/polls/:id.
type UpdatePollRequest struct {
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Question          string     `json:"question"`
	PollType          string     `json:"pollType"`
	Options           []string   `json:"options"`
	Department        string     `json:"department"`
	AnonymousVoting   bool       `json:"anonymousVoting"`
	AllowMultiple     bool       `json:"allowMultiple"`
	StartAt           *time.Time `json:"startAt"`
	ExpiresAt         *time.Time `json:"expiresAt"`
	ResultsVisibility string     `json:"resultsVisibility"`
}

// EvaluateWindow computes scheduling and expiration flags relative to now.
func (p *Poll) EvaluateWindow(now time.Time) (isExpired, isNotStarted, isVotingOpen bool, statusReason string) {
	if p.Status == PollStatusClosed {
		return false, false, false, "closed"
	}
	if p.Status == PollStatusDraft {
		return false, false, false, "draft"
	}
	if p.ExpiresAt != nil && !now.Before(*p.ExpiresAt) {
		return true, false, false, "expired"
	}
	if p.StartAt != nil && now.Before(*p.StartAt) {
		return false, true, false, "scheduled"
	}
	return false, false, true, "open"
}

// AreResultsPublic reports whether public viewers can currently view poll counts and percentages.
func (p *Poll) AreResultsPublic(now time.Time) bool {
	if p.ResultsVisibility != ResultsVisibilityAfterClose {
		return true
	}
	isExpired, _, _, _ := p.EvaluateWindow(now)
	return p.Status == PollStatusClosed || isExpired
}

func (p *Poll) effectiveVisibility() string {
	if p.ResultsVisibility == ResultsVisibilityAfterClose {
		return ResultsVisibilityAfterClose
	}
	return ResultsVisibilityLive
}

// ToResponse converts a Poll entity into the owner-facing PollResponse DTO.
func (p *Poll) ToResponse(now time.Time) PollResponse {
	isExpired, isNotStarted, isVotingOpen, _ := p.EvaluateWindow(now)
	opts := make([]PollOption, len(p.Options))
	copy(opts, p.Options)

	return PollResponse{
		ID:                p.ID.Hex(),
		ShareID:           p.ShareID,
		SharePath:         "/p/" + p.ShareID,
		Title:             p.Title,
		Description:       p.Description,
		Question:          p.Question,
		PollType:          p.PollType,
		Options:           opts,
		Department:        p.Department,
		AnonymousVoting:   p.AnonymousVoting,
		AllowMultiple:     p.AllowMultiple,
		StartAt:           p.StartAt,
		ExpiresAt:         p.ExpiresAt,
		ResultsVisibility: p.effectiveVisibility(),
		Status:            p.Status,
		TotalVotes:        p.TotalVotes,
		IsExpired:         isExpired,
		IsNotStarted:      isNotStarted,
		IsVotingOpen:      isVotingOpen,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

// ToPublicResponse converts a Poll entity into a sanitized public DTO with no private metadata.
func (p *Poll) ToPublicResponse(now time.Time) PublicPollResponse {
	isExpired, isNotStarted, isVotingOpen, reason := p.EvaluateWindow(now)
	opts := make([]PublicPollOption, 0, len(p.Options))
	for _, opt := range p.Options {
		opts = append(opts, PublicPollOption{
			ID:   opt.ID,
			Text: opt.Text,
		})
	}

	return PublicPollResponse{
		ShareID:           p.ShareID,
		Title:             p.Title,
		Description:       p.Description,
		Question:          p.Question,
		PollType:          p.PollType,
		Options:           opts,
		Department:        p.Department,
		AnonymousVoting:   p.AnonymousVoting,
		AllowMultiple:     p.AllowMultiple,
		StartAt:           p.StartAt,
		ExpiresAt:         p.ExpiresAt,
		ResultsVisibility: p.effectiveVisibility(),
		Status:            p.Status,
		IsExpired:         isExpired,
		IsNotStarted:      isNotStarted,
		IsVotingOpen:      isVotingOpen,
		StatusReason:      reason,
	}
}
