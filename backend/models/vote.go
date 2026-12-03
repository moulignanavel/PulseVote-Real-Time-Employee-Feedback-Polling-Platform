package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Vote represents a single durable vote submission stored in MongoDB.
// ParticipantHash is an HMAC-SHA256 digest of (pollID + voterToken) so
// duplicate votes are prevented without storing raw voter tokens or relying on IP alone.
type Vote struct {
	ID                bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PollID            bson.ObjectID `bson:"pollId" json:"pollId"`
	SelectedOptionIDs []string      `bson:"selectedOptionIds" json:"selectedOptionIds"`
	ParticipantHash   string        `bson:"participantHash" json:"-"`
	SubmittedAt       time.Time     `bson:"submittedAt" json:"submittedAt"`
}

// CastVoteRequest holds the participant's option selection(s) for POST /api/v1/public/polls/:shareId/vote.
type CastVoteRequest struct {
	OptionIDs []string `json:"optionIds"`
}

// OptionResult represents the real-time tally and percentage for a single poll option.
type OptionResult struct {
	ID         string  `json:"id"`
	Text       string  `json:"text"`
	Votes      int64   `json:"votes"`
	Percentage float64 `json:"percentage"`
}

// PollResultsSnapshot represents the live aggregated results payload sent over REST and WebSocket.
type PollResultsSnapshot struct {
	ShareID       string         `json:"shareId"`
	PollID        string         `json:"pollId,omitempty"`
	TotalVotes    int64          `json:"totalVotes"`
	Options       []OptionResult `json:"options"`
	ResultsHidden bool           `json:"resultsHidden,omitempty"`
	Status        string         `json:"status"`
	IsExpired     bool           `json:"isExpired"`
	IsNotStarted  bool           `json:"isNotStarted"`
	IsVotingOpen  bool           `json:"isVotingOpen"`
	StatusReason  string         `json:"statusReason"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}
