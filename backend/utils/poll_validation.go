package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"pulsevote/backend/models"
)

// ValidatedPollInput holds sanitized, validated fields ready for persistence.
type ValidatedPollInput struct {
	Title           string
	Description     string
	Question        string
	PollType        string
	Options         []models.PollOption
	Department      string
	AnonymousVoting bool
	AllowMultiple   bool
	StartAt         *time.Time
	ExpiresAt       *time.Time
}

// ValidatePollPayload validates poll creation and update inputs, preventing empty or duplicate options and invalid dates.
func ValidatePollPayload(
	title, description, question, pollType string,
	rawOptions []string,
	department string,
	anonymousVoting, allowMultiple bool,
	startAt, expiresAt *time.Time,
	checkFutureExpiry bool,
) (*ValidatedPollInput, error) {
	trimmedTitle := strings.TrimSpace(title)
	if len(trimmedTitle) < 3 || len(trimmedTitle) > 120 {
		return nil, &ValidationError{Message: "Poll title must be between 3 and 120 characters"}
	}

	trimmedDesc := strings.TrimSpace(description)
	if len(trimmedDesc) > 500 {
		return nil, &ValidationError{Message: "Poll description must not exceed 500 characters"}
	}

	trimmedQuestion := strings.TrimSpace(question)
	if len(trimmedQuestion) < 5 || len(trimmedQuestion) > 240 {
		return nil, &ValidationError{Message: "Poll question must be between 5 and 240 characters"}
	}

	normalizedType := strings.TrimSpace(pollType)
	switch normalizedType {
	case models.PollTypeSingleChoice, models.PollTypeMultipleChoice, models.PollTypeFeedback:
	default:
		return nil, &ValidationError{Message: "Poll type must be single_choice, multiple_choice, or feedback"}
	}

	if len(rawOptions) < 2 {
		return nil, &ValidationError{Message: "At least two poll options are required"}
	}
	if len(rawOptions) > 12 {
		return nil, &ValidationError{Message: "A poll cannot exceed 12 options"}
	}

	seen := make(map[string]struct{}, len(rawOptions))
	options := make([]models.PollOption, 0, len(rawOptions))
	for idx, raw := range rawOptions {
		cleaned := strings.TrimSpace(raw)
		if cleaned == "" {
			return nil, &ValidationError{Message: fmt.Sprintf("Option %d cannot be empty", idx+1)}
		}
		if len(cleaned) > 160 {
			return nil, &ValidationError{Message: fmt.Sprintf("Option %d must not exceed 160 characters", idx+1)}
		}

		lowerKey := strings.ToLower(cleaned)
		if _, exists := seen[lowerKey]; exists {
			return nil, &ValidationError{Message: "Duplicate poll options are not allowed"}
		}
		seen[lowerKey] = struct{}{}

		options = append(options, models.PollOption{
			ID:    fmt.Sprintf("opt_%d", idx+1),
			Text:  cleaned,
			Votes: 0,
		})
	}

	trimmedDept := strings.TrimSpace(department)
	if trimmedDept == "" {
		trimmedDept = "All Teams"
	}
	if len(trimmedDept) > 60 {
		return nil, &ValidationError{Message: "Department name must not exceed 60 characters"}
	}

	if startAt != nil && expiresAt != nil && !expiresAt.After(*startAt) {
		return nil, &ValidationError{Message: "Expiration date must be after the start date"}
	}

	now := time.Now().UTC()
	if checkFutureExpiry && expiresAt != nil && !expiresAt.After(now) {
		return nil, &ValidationError{Message: "Expiration date must be in the future"}
	}

	resolvedMultiple := allowMultiple
	if normalizedType == models.PollTypeSingleChoice {
		resolvedMultiple = false
	} else if normalizedType == models.PollTypeMultipleChoice {
		resolvedMultiple = true
	}

	return &ValidatedPollInput{
		Title:           trimmedTitle,
		Description:     trimmedDesc,
		Question:        trimmedQuestion,
		PollType:        normalizedType,
		Options:         options,
		Department:      trimmedDept,
		AnonymousVoting: anonymousVoting,
		AllowMultiple:   resolvedMultiple,
		StartAt:         startAt,
		ExpiresAt:       expiresAt,
	}, nil
}

// ValidateResultsVisibility validates the optional public results visibility rule.
func ValidateResultsVisibility(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	switch trimmed {
	case "", models.ResultsVisibilityLive:
		return models.ResultsVisibilityLive, nil
	case models.ResultsVisibilityAfterClose:
		return models.ResultsVisibilityAfterClose, nil
	default:
		return "", &ValidationError{Message: "Results visibility must be 'live' or 'after_close'"}
	}
}

// GenerateShareID produces a cryptographically random 22-character URL-safe public poll identifier (128 bits of entropy).
func GenerateShareID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// IsValidShareID validates that a public share identifier contains only safe URL characters and expected length.
func IsValidShareID(raw string) bool {
	if len(raw) < 16 || len(raw) > 64 {
		return false
	}
	for _, r := range raw {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		isPunct := r == '-' || r == '_'
		if !isLower && !isUpper && !isDigit && !isPunct {
			return false
		}
	}
	return true
}
