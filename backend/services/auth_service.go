package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/utils"
)

var (
	ErrInvalidCredentials      = errors.New("invalid email or password")
	ErrGoogleAccountRequiresUI = errors.New("this account uses Google Sign-In. Please click Continue with Google")
)

// AuthService encapsulates registration, credential verification, Google OAuth linking, and session lifecycle.
type AuthService struct {
	users      repository.UserRepository
	jwt        *utils.JWTManager
	revoked    repository.TokenRevocationStore
	bcryptCost int
}

// NewAuthService constructs an AuthService with its persistence, JWT, and revocation dependencies.
func NewAuthService(
	users repository.UserRepository,
	jwtManager *utils.JWTManager,
	revoked repository.TokenRevocationStore,
	bcryptCost int,
) *AuthService {
	return &AuthService{
		users:      users,
		jwt:        jwtManager,
		revoked:    revoked,
		bcryptCost: bcryptCost,
	}
}

// Register validates input, hashes the password with bcrypt, persists the user, and issues a JWT.
func (s *AuthService) Register(ctx context.Context, rawReq models.RegisterRequest) (*models.User, string, error) {
	if s.users == nil {
		return nil, "", repository.ErrDatabaseUnavailable
	}

	req, err := utils.ValidateRegisterInput(rawReq)
	if err != nil {
		return nil, "", err
	}

	if existing, findErr := s.users.FindByEmail(ctx, req.Email); findErr == nil && existing != nil {
		return nil, "", repository.ErrEmailAlreadyExists
	} else if findErr != nil && !errors.Is(findErr, repository.ErrUserNotFound) {
		return nil, "", findErr
	}

	hash, err := utils.HashPassword(req.Password, s.bcryptCost)
	if err != nil {
		return nil, "", err
	}

	user := &models.User{
		FullName:      req.FullName,
		WorkspaceName: req.WorkspaceName,
		Email:         req.Email,
		PasswordHash:  hash,
		AuthProvider:  "local",
		EmailVerified: false,
		Role:          "admin",
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, "", err
	}

	token, _, err := s.jwt.GenerateToken(user.ID.Hex(), user.Email, user.Role)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// Login verifies user credentials and issues a fresh signed JWT.
func (s *AuthService) Login(ctx context.Context, rawReq models.LoginRequest) (*models.User, string, error) {
	if s.users == nil {
		return nil, "", repository.ErrDatabaseUnavailable
	}

	req, err := utils.ValidateLoginInput(rawReq)
	if err != nil {
		return nil, "", err
	}

	user, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if user.PasswordHash == "" {
		return nil, "", ErrGoogleAccountRequiresUI
	}

	if err := utils.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, _, err := s.jwt.GenerateToken(user.ID.Hex(), user.Email, user.Role)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// AuthenticateWithGoogle finds an existing Google user by subject ID, safely links a matching
// verified-email local user, or creates a brand-new Google-authenticated user without storing a password.
func (s *AuthService) AuthenticateWithGoogle(ctx context.Context, info *utils.GoogleUserInfo) (*models.User, string, error) {
	if s.users == nil {
		return nil, "", repository.ErrDatabaseUnavailable
	}
	if info == nil || !info.EmailVerified || strings.TrimSpace(info.Subject) == "" {
		return nil, "", utils.ErrInvalidGoogleToken
	}

	normalizedEmail := utils.NormalizeEmail(info.Email)

	// 1. Prefer stable Google subject ID lookup.
	user, err := s.users.FindByGoogleID(ctx, info.Subject)
	if err == nil && user != nil {
		token, _, tokErr := s.jwt.GenerateToken(user.ID.Hex(), user.Email, user.Role)
		return user, token, tokErr
	}
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, "", err
	}

	// 2. Safely link existing account when verified email matches and no conflicting Google sub is bound.
	existingByEmail, err := s.users.FindByEmail(ctx, normalizedEmail)
	if err == nil && existingByEmail != nil {
		if existingByEmail.GoogleID != "" && existingByEmail.GoogleID != info.Subject {
			return nil, "", repository.ErrEmailAlreadyExists
		}
		linkedUser, linkErr := s.users.LinkGoogleAccount(ctx, existingByEmail.ID.Hex(), info.Subject, info.Picture)
		if linkErr != nil {
			return nil, "", linkErr
		}
		token, _, tokErr := s.jwt.GenerateToken(linkedUser.ID.Hex(), linkedUser.Email, linkedUser.Role)
		return linkedUser, token, tokErr
	}
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, "", err
	}

	// 3. Create new Google-authenticated user (never stores a password).
	displayName := strings.TrimSpace(info.Name)
	if displayName == "" {
		displayName = strings.Split(normalizedEmail, "@")[0]
	}

	newUser := &models.User{
		FullName:      displayName,
		WorkspaceName: deriveWorkspaceName(displayName),
		Email:         normalizedEmail,
		PasswordHash:  "",
		GoogleID:      info.Subject,
		AuthProvider:  "google",
		EmailVerified: true,
		AvatarURL:     info.Picture,
		Role:          "admin",
	}

	if err := s.users.Create(ctx, newUser); err != nil {
		return nil, "", err
	}

	token, _, err := s.jwt.GenerateToken(newUser.ID.Hex(), newUser.Email, newUser.Role)
	if err != nil {
		return nil, "", err
	}
	return newUser, token, nil
}

// GetCurrentUser loads the authenticated user's profile from the repository.
func (s *AuthService) GetCurrentUser(ctx context.Context, userID string) (*models.User, error) {
	if s.users == nil {
		return nil, repository.ErrDatabaseUnavailable
	}
	return s.users.FindByID(ctx, userID)
}

// Logout revokes the current token's JTI so subsequent replay attempts are rejected.
func (s *AuthService) Logout(ctx context.Context, jti string, expiresAt time.Time) error {
	if s.revoked == nil || jti == "" {
		return nil
	}
	return s.revoked.Revoke(ctx, jti, expiresAt)
}

func deriveWorkspaceName(fullName string) string {
	first := strings.Fields(fullName)
	if len(first) == 0 {
		return "Personal Workspace"
	}
	return fmt.Sprintf("%s's Workspace", first[0])
}
