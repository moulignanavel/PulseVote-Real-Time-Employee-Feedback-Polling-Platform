package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
	"pulsevote/backend/config"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
	"pulsevote/backend/utils"
)

// memoryUserRepo is a thread-safe in-memory UserRepository implementing the exact
// normalization and unique-email constraints enforced by MongoUserRepository.
type memoryUserRepo struct {
	mu         sync.RWMutex
	byID       map[string]*models.User
	byEmail    map[string]*models.User
	byGoogleID map[string]*models.User
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		byID:       make(map[string]*models.User),
		byEmail:    make(map[string]*models.User),
		byGoogleID: make(map[string]*models.User),
	}
}

func (r *memoryUserRepo) EnsureIndexes(_ context.Context) error { return nil }

func (r *memoryUserRepo) Create(_ context.Context, user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	normalized := utils.NormalizeEmail(user.Email)
	if _, exists := r.byEmail[normalized]; exists {
		return repository.ErrEmailAlreadyExists
	}
	if user.GoogleID != "" {
		if _, exists := r.byGoogleID[user.GoogleID]; exists {
			return repository.ErrEmailAlreadyExists
		}
	}

	if user.ID.IsZero() {
		user.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	user.Email = normalized
	user.CreatedAt = now
	user.UpdatedAt = now

	copyUser := *user
	r.byID[user.ID.Hex()] = &copyUser
	r.byEmail[normalized] = &copyUser
	if copyUser.GoogleID != "" {
		r.byGoogleID[copyUser.GoogleID] = &copyUser
	}
	return nil
}

func (r *memoryUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.byEmail[utils.NormalizeEmail(email)]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	copyUser := *user
	return &copyUser, nil
}

func (r *memoryUserRepo) FindByID(_ context.Context, id string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.byID[id]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	copyUser := *user
	return &copyUser, nil
}

func (r *memoryUserRepo) FindByGoogleID(_ context.Context, googleID string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.byGoogleID[googleID]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	copyUser := *user
	return &copyUser, nil
}

func (r *memoryUserRepo) LinkGoogleAccount(_ context.Context, userID, googleID, avatarURL string) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.byID[userID]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	if prev, taken := r.byGoogleID[googleID]; taken && prev.ID.Hex() != userID {
		return nil, repository.ErrEmailAlreadyExists
	}

	existing.GoogleID = googleID
	existing.EmailVerified = true
	existing.AuthProvider = "local+google"
	if avatarURL != "" {
		existing.AvatarURL = avatarURL
	}
	existing.UpdatedAt = time.Now().UTC()

	r.byGoogleID[googleID] = existing
	copyUser := *existing
	return &copyUser, nil
}

func newTestConfig() *config.Config {
	return &config.Config{
		AppName:              "PulseVote",
		AppEnv:               "test",
		Port:                 "8080",
		CORSAllowedOrigins:   []string{"http://localhost:5173"},
		JWTSecret:            "test-only-super-secret-key-at-least-32-chars",
		JWTExpiresIn:         time.Hour,
		CookieName:           "pulsevote_session",
		CookieSecure:         false,
		BcryptCost:           bcrypt.MinCost,
		LoginRateLimitMax:    20,
		LoginRateLimitWindow: time.Minute,
	}
}

func newTestServer(cfg *config.Config) (*gin.Engine, *memoryUserRepo) {
	gin.SetMode(gin.TestMode)
	repo := newMemoryUserRepo()
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       repo,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})
	return router, repo
}

func performJSONRequest(router *gin.Engine, method, path string, payload any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	var bodyReader *bytes.Reader
	if payload != nil {
		raw, _ := json.Marshal(payload)
		bodyReader = bytes.NewReader(raw)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:50000"
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func findSessionCookie(rec *httptest.ResponseRecorder, cookieName string) *http.Cookie {
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == cookieName {
			return ck
		}
	}
	return nil
}

func TestAuthWorkflowAllScenarios(t *testing.T) {
	cfg := newTestConfig()
	router, repo := newTestServer(cfg)

	// 1. Successful registration (with mixed-case email to verify normalization)
	regRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "Alex Morgan",
		"workspaceName": "Acme Engineering",
		"email":         "  Alex.Morgan@Acme.DEV ",
		"password":      "StrongPass123!",
	}, nil, nil)

	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on registration, got %d: %s", regRec.Code, regRec.Body.String())
	}

	// Ensure passwordHash is never exposed in response JSON
	if strings.Contains(regRec.Body.String(), "passwordHash") || strings.Contains(regRec.Body.String(), "StrongPass123!") {
		t.Fatalf("registration response leaked sensitive password fields: %s", regRec.Body.String())
	}

	sessionCookie := findSessionCookie(regRec, cfg.CookieName)
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatalf("expected HttpOnly session cookie %q on registration", cfg.CookieName)
	}
	if !sessionCookie.HttpOnly {
		t.Fatalf("expected session cookie to be HttpOnly")
	}

	// Ensure stored password is bcrypt hashed and email is normalized
	storedUser, err := repo.FindByEmail(context.Background(), "alex.morgan@acme.dev")
	if err != nil {
		t.Fatalf("expected normalized user in repository, got err: %v", err)
	}
	if storedUser.PasswordHash == "StrongPass123!" || !strings.HasPrefix(storedUser.PasswordHash, "$2") {
		t.Fatalf("expected bcrypt password hash in storage, got %q", storedUser.PasswordHash)
	}

	// 2. Duplicate email registration (different casing)
	dupRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "Duplicate User",
		"workspaceName": "Acme Engineering",
		"email":         "alex.morgan@acme.dev",
		"password":      "StrongPass123!",
	}, nil, nil)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate email, got %d: %s", dupRec.Code, dupRec.Body.String())
	}

	// 3. Invalid email and password validation
	invalidEmailRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "Test User",
		"workspaceName": "Acme",
		"email":         "not-an-email",
		"password":      "StrongPass123!",
	}, nil, nil)
	if invalidEmailRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid email, got %d", invalidEmailRec.Code)
	}

	weakPassRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "Test User",
		"workspaceName": "Acme",
		"email":         "valid.user@acme.dev",
		"password":      "short",
	}, nil, nil)
	if weakPassRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d", weakPassRec.Code)
	}

	// 4. Successful login
	loginRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "ALEX.MORGAN@ACME.DEV",
		"password": "StrongPass123!",
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
	loginCookie := findSessionCookie(loginRec, cfg.CookieName)
	if loginCookie == nil || loginCookie.Value == "" {
		t.Fatalf("expected session cookie on login")
	}

	// 5. Incorrect password (generic error without leaking existence)
	badPassRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alex.morgan@acme.dev",
		"password": "WrongPassword999!",
	}, nil, nil)
	if badPassRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", badPassRec.Code)
	}

	// 6. Accessing protected route without authentication
	unauthMeRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, nil, nil)
	if unauthMeRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated /auth/me, got %d", unauthMeRec.Code)
	}

	// 7. Accessing protected route with a valid HttpOnly cookie token
	authMeRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{loginCookie}, nil)
	if authMeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated /auth/me, got %d: %s", authMeRec.Code, authMeRec.Body.String())
	}
	if !strings.Contains(authMeRec.Body.String(), "alex.morgan@acme.dev") {
		t.Fatalf("expected authenticated user email in /auth/me response, got: %s", authMeRec.Body.String())
	}

	// 8a. Invalid JWT signature / malformed / alg=none / wrong-secret tokens
	invalidTokens := []string{
		"invalid.jwt.token",
		"eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxMjMifQ.",
	}
	wrongSecretToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &utils.AuthClaims{
		Email: "alex.morgan@acme.dev",
		Role:  "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "pulsevote-api",
			Subject:   storedUser.ID.Hex(),
			ID:        "wrong-secret-jti",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte("completely-different-secret"))
	invalidTokens = append(invalidTokens, wrongSecretToken)

	for _, badTok := range invalidTokens {
		invalidJWTRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{
			{Name: cfg.CookieName, Value: badTok},
		}, nil)
		if invalidJWTRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for invalid JWT (%s), got %d", badTok, invalidJWTRec.Code)
		}
	}

	// 8b. Expired JWT
	expiredClaims := &utils.AuthClaims{
		Email: "alex.morgan@acme.dev",
		Role:  "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "pulsevote-api",
			Subject:   storedUser.ID.Hex(),
			ID:        "expired-jti-123",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatalf("failed to sign expired test token: %v", err)
	}
	expiredRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{
		{Name: cfg.CookieName, Value: expiredToken},
	}, nil)
	if expiredRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired JWT, got %d", expiredRec.Code)
	}
	if !strings.Contains(strings.ToLower(expiredRec.Body.String()), "expired") {
		t.Fatalf("expected expired session message, got: %s", expiredRec.Body.String())
	}

	// 9. Logout and subsequent access with the previously valid cookie
	logoutRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/logout", nil, []*http.Cookie{loginCookie}, nil)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", logoutRec.Code)
	}
	clearedCookie := findSessionCookie(logoutRec, cfg.CookieName)
	if clearedCookie == nil || clearedCookie.MaxAge != -1 {
		t.Fatalf("expected logout to clear session cookie with MaxAge=-1")
	}

	// Replaying the old cookie after logout must fail due to JTI revocation
	replayedMeRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{loginCookie}, nil)
	if replayedMeRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when replaying cookie after logout, got %d", replayedMeRec.Code)
	}
}

func TestLoginRateLimiting(t *testing.T) {
	cfg := newTestConfig()
	cfg.LoginRateLimitMax = 3
	cfg.LoginRateLimitWindow = time.Minute
	router, _ := newTestServer(cfg)

	for i := 0; i < 3; i++ {
		rec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    "nobody@acme.dev",
			"password": "SomePassword123!",
		}, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+1, rec.Code)
		}
	}

	limitedRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "nobody@acme.dev",
		"password": "SomePassword123!",
	}, nil, nil)
	if limitedRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests on 4th login attempt, got %d", limitedRec.Code)
	}
	if limitedRec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on rate-limited response")
	}
}
