package utils

import (
	"net/mail"
	"strings"

	"pulsevote/backend/models"
)

// ValidationError represents a client input validation failure with a user-safe message.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NormalizeEmail trims whitespace and lowercases an email address for consistent lookups.
func NormalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// ValidateEmail verifies an email address has valid RFC syntax and a domain dot.
func ValidateEmail(raw string) (string, error) {
	normalized := NormalizeEmail(raw)
	if normalized == "" || len(normalized) > 254 {
		return "", &ValidationError{Message: "Please provide a valid email address"}
	}

	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized {
		return "", &ValidationError{Message: "Please provide a valid email address"}
	}

	atIdx := strings.LastIndex(normalized, "@")
	if atIdx <= 0 || atIdx >= len(normalized)-1 {
		return "", &ValidationError{Message: "Please provide a valid email address"}
	}

	domain := normalized[atIdx+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", &ValidationError{Message: "Please provide a valid email domain"}
	}

	return normalized, nil
}

// ValidateRegisterInput validates and normalizes user registration input.
func ValidateRegisterInput(req models.RegisterRequest) (models.RegisterRequest, error) {
	req.FullName = strings.TrimSpace(req.FullName)
	req.WorkspaceName = strings.TrimSpace(req.WorkspaceName)

	if len(req.FullName) < 2 || len(req.FullName) > 80 {
		return req, &ValidationError{Message: "Full name must be between 2 and 80 characters"}
	}
	if len(req.WorkspaceName) < 2 || len(req.WorkspaceName) > 80 {
		return req, &ValidationError{Message: "Workspace name must be between 2 and 80 characters"}
	}

	email, err := ValidateEmail(req.Email)
	if err != nil {
		return req, err
	}
	req.Email = email

	if len(req.Password) < 8 {
		return req, &ValidationError{Message: "Password must be at least 8 characters long"}
	}
	if len([]byte(req.Password)) > maxBcryptBytes {
		return req, &ValidationError{Message: "Password must not exceed 72 characters"}
	}

	return req, nil
}

// ValidateLoginInput validates and normalizes user login input.
func ValidateLoginInput(req models.LoginRequest) (models.LoginRequest, error) {
	email, err := ValidateEmail(req.Email)
	if err != nil {
		return req, &ValidationError{Message: "Please provide a valid email and password"}
	}
	req.Email = email

	if strings.TrimSpace(req.Password) == "" {
		return req, &ValidationError{Message: "Password is required"}
	}
	if len([]byte(req.Password)) > maxBcryptBytes {
		return req, &ValidationError{Message: "Invalid email or password"}
	}

	return req, nil
}
