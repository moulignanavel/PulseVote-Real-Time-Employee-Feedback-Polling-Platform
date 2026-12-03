package repository

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"pulsevote/backend/models"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrEmailAlreadyExists  = errors.New("an account with this email already exists")
	ErrDatabaseUnavailable = errors.New("database is currently unavailable")
)

// IsDatabaseUnavailableError reports whether an error indicates MongoDB connectivity or timeout loss.
func IsDatabaseUnavailableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrDatabaseUnavailable) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if mongo.IsTimeout(err) || mongo.IsNetworkError(err) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "server selection error") ||
		strings.Contains(lower, "topology is closed") ||
		strings.Contains(lower, "client is disconnected")
}

// UserRepository defines persistence operations for PulseVote users.
type UserRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id string) (*models.User, error)
	FindByGoogleID(ctx context.Context, googleID string) (*models.User, error)
	LinkGoogleAccount(ctx context.Context, userID, googleID, avatarURL string) (*models.User, error)
}

// TokenRevocationStore tracks logged-out JWT IDs until their natural expiration.
type TokenRevocationStore interface {
	Revoke(ctx context.Context, jti string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, jti string) bool
}

// MemoryRevocationStore is a thread-safe in-memory revocation list for single-node auth.
type MemoryRevocationStore struct {
	mu      sync.RWMutex
	revoked map[string]time.Time
}

// NewMemoryRevocationStore creates an in-memory TokenRevocationStore.
func NewMemoryRevocationStore() *MemoryRevocationStore {
	return &MemoryRevocationStore{
		revoked: make(map[string]time.Time),
	}
}

// Revoke records a token JTI as revoked until its expiration timestamp.
func (s *MemoryRevocationStore) Revoke(_ context.Context, jti string, expiresAt time.Time) error {
	if jti == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	for id, exp := range s.revoked {
		if now.After(exp) {
			delete(s.revoked, id)
		}
	}
	s.revoked[jti] = expiresAt
	return nil
}

// IsRevoked reports whether a token JTI was explicitly revoked and has not yet expired.
func (s *MemoryRevocationStore) IsRevoked(_ context.Context, jti string) bool {
	if jti == "" {
		return false
	}
	s.mu.RLock()
	exp, exists := s.revoked[jti]
	s.mu.RUnlock()
	if !exists {
		return false
	}
	if time.Now().UTC().After(exp) {
		s.mu.Lock()
		delete(s.revoked, jti)
		s.mu.Unlock()
		return false
	}
	return true
}
