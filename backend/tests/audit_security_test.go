package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/config"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
	"pulsevote/backend/services"
	"pulsevote/backend/utils"
)

// failingRealtimeStore simulates a temporarily unreachable Redis instance.
type failingRealtimeStore struct{}

func (s *failingRealtimeStore) IsConnected(_ context.Context) bool { return false }
func (s *failingRealtimeStore) GetCounts(_ context.Context, _ string) (bool, int64, map[string]int64, error) {
	return false, 0, nil, errors.New("redis connection refused")
}
func (s *failingRealtimeStore) SyncPollCounts(_ context.Context, _ string, _ int64, _ map[string]int64, _ time.Duration) error {
	return errors.New("redis connection refused")
}
func (s *failingRealtimeStore) AtomicIncrementIfSynced(_ context.Context, _ string, _ []string, _ time.Duration) (bool, int64, map[string]int64, error) {
	return false, 0, nil, errors.New("redis connection refused")
}
func (s *failingRealtimeStore) InvalidatePoll(_ context.Context, _ string) error {
	return errors.New("redis connection refused")
}
func (s *failingRealtimeStore) PublishResults(_ context.Context, _ models.PollResultsSnapshot) error {
	return errors.New("redis connection refused")
}
func (s *failingRealtimeStore) SubscribeResults(_ context.Context) (<-chan models.PollResultsSnapshot, func() error, error) {
	return nil, nil, errors.New("redis connection refused")
}

// timeoutUserRepo simulates MongoDB timing out at runtime after server startup.
type timeoutUserRepo struct{ *memoryUserRepo }

func (r *timeoutUserRepo) FindByEmail(_ context.Context, _ string) (*models.User, error) {
	return nil, context.DeadlineExceeded
}
func (r *timeoutUserRepo) FindByGoogleID(_ context.Context, _ string) (*models.User, error) {
	return nil, errors.New("server selection error: context deadline exceeded")
}

// timeoutPollRepo simulates MongoDB timing out at runtime for polls.
type timeoutPollRepo struct{ *memoryPollRepo }

func (r *timeoutPollRepo) ListByCreator(_ context.Context, _ repository.PollFilter) ([]*models.Poll, int64, error) {
	return nil, 0, context.DeadlineExceeded
}

func TestSecurityHeadersAndBodySizeLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       newMemoryUserRepo(),
		MongoConnected: true,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	expectedHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}
	for header, want := range expectedHeaders {
		if got := rec.Header().Get(header); got != want {
			t.Fatalf("expected security header %s=%q, got %q", header, want, got)
		}
	}

	// Send a >1 MiB body to POST /api/v1/auth/login -> must reject safely.
	oversized := `{"email":"a@b.com","password":"` + strings.Repeat("x", (1<<20)+128) + `"}`
	bigReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(oversized))
	bigReq.Header.Set("Content-Type", "application/json")
	bigRec := httptest.NewRecorder()
	router.ServeHTTP(bigRec, bigReq)

	if bigRec.Code != http.StatusBadRequest && bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 400 or 413 for oversized request body, got %d", bigRec.Code)
	}
}

func TestLiveHealthProbeAndRuntimeDBUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	cfg.GoogleClientID = "test-cid"
	cfg.GoogleClientSecret = "test-csecret"
	cfg.GoogleRedirectURL = "http://localhost:8080/api/v1/auth/google/callback"
	cfg.FrontendURL = "http://localhost:5173"

	oidcEnv := newTestGoogleOIDCEnv(t, cfg.GoogleClientID)
	googleClient := utils.NewGoogleOIDCClient(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL).
		WithEndpoints(oidcEnv.baseURL+"/auth", oidcEnv.baseURL+"/token", oidcEnv.baseURL+"/certs").
		WithHTTPClient(oidcEnv.httpClient)

	baseUsers := newMemoryUserRepo()
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       &timeoutUserRepo{baseUsers},
		PollRepo:       &timeoutPollRepo{newMemoryPollRepo()},
		GoogleProvider: googleClient,
		MongoConnected: true,
		MongoPing: func(_ context.Context) error {
			return context.DeadlineExceeded
		},
	})

	// Live /health must report mongodb="disconnected" when MongoPing fails.
	hRec := performJSONRequest(router, http.MethodGet, "/api/v1/health", nil, nil, nil)
	if hRec.Code != http.StatusOK || !strings.Contains(hRec.Body.String(), `"mongodb":"disconnected"`) {
		t.Fatalf("expected live health probe to report mongodb:disconnected, got %d %s", hRec.Code, hRec.Body.String())
	}

	// Auth login must return 503 database_unavailable on runtime MongoDB timeout.
	loginRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@acme.dev",
		"password": "Password!123",
	}, nil, nil)
	if loginRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on runtime MongoDB timeout during login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	// Google OAuth callback must redirect with oauth_error=database_unavailable on runtime MongoDB timeout.
	stateCookie, stateAndNonce := initiateGoogleFlow(t, router, "/dashboard")
	parts := strings.Split(stateAndNonce, "|")
	oidcEnv.nonceStore["code-db-down"] = parts[1]
	oidcEnv.tokenMode["code-db-down"] = "valid"

	cbReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-db-down&state="+url.QueryEscape(parts[0]), nil)
	cbReq.AddCookie(stateCookie)
	cbRec := httptest.NewRecorder()
	router.ServeHTTP(cbRec, cbReq)
	if loc := cbRec.Header().Get("Location"); loc != "http://localhost:5173/login?oauth_error=database_unavailable" {
		t.Fatalf("expected oauth_error=database_unavailable redirect, got %q", loc)
	}
}

func TestVoteRateLimitingAndPollDeleteCleanup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := newMemoryRealtimeStore()

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "cleanup@acme.dev")
	poll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)

	// Cast 1 valid vote -> verify stored in voteRepo and Redis cache.
	vRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	vCookie := findSessionCookie(vRec, "pulsevote_voter_id")
	castRec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{vCookie}, nil)
	if castRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 voting, got %d", castRec.Code)
	}

	// Deleting the poll must remove vote records and invalidate Redis counters.
	delRec := performJSONRequest(router, http.MethodDelete, "/api/v1/polls/"+poll.ID, nil, []*http.Cookie{ownerCookie}, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting poll, got %d", delRec.Code)
	}
	remainingVotes, _, _ := voteRepo.AggregateResults(context.Background(), poll.ID)
	synced, _, _, _ := realtime.GetCounts(context.Background(), poll.ID)
	if remainingVotes != 0 || synced {
		t.Fatalf("expected vote records and Redis cache cleaned up after poll deletion, got votes=%d synced=%v", remainingVotes, synced)
	}

	// Burst >60 POST /vote requests from same IP -> must return 429 Too Many Requests.
	poll2 := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)
	var got429 bool
	for i := 0; i < 65; i++ {
		reqBody := `{"optionIds":["opt_1"]}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/polls/"+poll2.ShareID+"/vote", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.77:5555"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			if rec.Header().Get("Retry-After") == "" {
				t.Fatalf("expected Retry-After header on 429 vote rate-limit")
			}
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatalf("expected rate limiter to trigger 429 on tight vote burst")
	}
}

func TestRedisDownFallbackAndRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()

	// Boot router while Redis is temporarily unreachable.
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  &failingRealtimeStore{},
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "redis-down@acme.dev")
	poll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)

	pGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	pCookie := findSessionCookie(pGet, "pulsevote_voter_id")
	voteRec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_2"},
	}, []*http.Cookie{pCookie}, nil)
	if voteRec.Code != http.StatusCreated {
		t.Fatalf("expected vote to succeed via MongoDB even while Redis is offline, got %d: %s", voteRec.Code, voteRec.Body.String())
	}
	if !strings.Contains(voteRec.Body.String(), `"totalVotes":1`) {
		t.Fatalf("expected authoritative MongoDB totalVotes=1 while Redis offline, got %s", voteRec.Body.String())
	}

	// Bring a healthy cache online using the same persistent voteRepo -> verify recovery reconciles 1 vote.
	healthyRealtime := newMemoryRealtimeStore()
	recoveredRouter := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  healthyRealtime,
		MongoConnected: true,
	})

	recGet := performJSONRequest(recoveredRouter, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	if recGet.Code != http.StatusOK || !strings.Contains(recGet.Body.String(), `"totalVotes":1`) {
		t.Fatalf("expected recovered store to reconcile 1 vote from VoteRepository, got %s", recGet.Body.String())
	}
	synced, total, counts, _ := healthyRealtime.GetCounts(context.Background(), poll.ID)
	if !synced || total != 1 || counts["opt_2"] != 1 {
		t.Fatalf("expected recovered cache synced=true total=1 opt_2=1, got synced=%v total=%d counts=%v", synced, total, counts)
	}
}

func TestGoogleLinkConflictGuardAndLoginLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	cfg.GoogleClientID = "test-cid"
	cfg.GoogleClientSecret = "test-csecret"
	cfg.GoogleRedirectURL = "http://localhost:8080/api/v1/auth/google/callback"
	cfg.FrontendURL = "http://localhost:5173"

	userRepo := newMemoryUserRepo()
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		MongoConnected: true,
	})

	// Overlong login password (>72 bytes) must be rejected cleanly with 400 validation_error.
	longPwRec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@acme.dev",
		"password": strings.Repeat("a", 80),
	}, nil, nil)
	if longPwRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for >72 byte password at login, got %d", longPwRec.Code)
	}

	// Pre-seed a user already linked to GoogleID "sub-original".
	_ = userRepo.Create(context.Background(), &models.User{
		FullName:      "Bob",
		WorkspaceName: "Acme",
		Email:         "bob@acme.dev",
		GoogleID:      "sub-original",
		AuthProvider:  "google",
		EmailVerified: true,
		Role:          "admin",
	})

	authSvc := services.NewAuthService(userRepo, utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn), repository.NewMemoryRevocationStore(), cfg.BcryptCost)
	_, _, linkConflictErr := authSvc.AuthenticateWithGoogle(context.Background(), &utils.GoogleUserInfo{
		Subject:       "sub-different-attacker",
		Email:         "bob@acme.dev",
		EmailVerified: true,
		Name:          "Attacker",
	})
	if !errors.Is(linkConflictErr, repository.ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists when linking conflicting Google subject, got %v", linkConflictErr)
	}
	found, _ := userRepo.FindByEmail(context.Background(), "bob@acme.dev")
	if found == nil || found.GoogleID != "sub-original" {
		t.Fatalf("expected existing GoogleID sub-original preserved")
	}
}

func TestWorkspaceStatsAndSortOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := newMemoryRealtimeStore()

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "stats-owner@acme.dev")
	firstPoll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)
	time.Sleep(15 * time.Millisecond)
	secondPoll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)

	// Cast one vote on secondPoll so stats & recentActivity include it.
	pGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+secondPoll.ShareID, nil, nil, nil)
	pCookie := findSessionCookie(pGet, "pulsevote_voter_id")
	vRec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+secondPoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{pCookie}, nil)
	if vRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 vote for stats test, got %d", vRec.Code)
	}

	// Verify sort=oldest returns firstPoll before secondPoll.
	oldestRec := performJSONRequest(router, http.MethodGet, "/api/v1/polls?sort=oldest", nil, []*http.Cookie{ownerCookie}, nil)
	if oldestRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on sort=oldest, got %d", oldestRec.Code)
	}
	var listResp struct {
		Data struct {
			Polls []models.PollResponse `json:"polls"`
		} `json:"data"`
	}
	_ = json.Unmarshal(oldestRec.Body.Bytes(), &listResp)
	if len(listResp.Data.Polls) != 2 || listResp.Data.Polls[0].ID != firstPoll.ID {
		t.Fatalf("expected sort=oldest to return %s first, got %+v", firstPoll.ID, listResp.Data.Polls)
	}

	// Verify invalid sort returns 400.
	badSort := performJSONRequest(router, http.MethodGet, "/api/v1/polls?sort=invalid", nil, []*http.Cookie{ownerCookie}, nil)
	if badSort.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid sort, got %d", badSort.Code)
	}

	// Verify /api/v1/polls/stats returns accurate aggregated totals and recentActivity.
	statsRec := performJSONRequest(router, http.MethodGet, "/api/v1/polls/stats", nil, []*http.Cookie{ownerCookie}, nil)
	if statsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/polls/stats, got %d: %s", statsRec.Code, statsRec.Body.String())
	}
	var statsResp struct {
		Data struct {
			Stats struct {
				TotalPolls     int64 `json:"totalPolls"`
				ActivePolls    int64 `json:"activePolls"`
				TotalVotes     int64 `json:"totalVotes"`
				RecentActivity []struct {
					PollID string `json:"pollId"`
				} `json:"recentActivity"`
			} `json:"stats"`
		} `json:"data"`
	}
	_ = json.Unmarshal(statsRec.Body.Bytes(), &statsResp)
	if statsResp.Data.Stats.TotalPolls != 2 || statsResp.Data.Stats.ActivePolls != 2 || statsResp.Data.Stats.TotalVotes != 1 || len(statsResp.Data.Stats.RecentActivity) != 1 {
		t.Fatalf("unexpected workspace stats payload: %s", statsRec.Body.String())
	}
}

func TestPublicResultsEndpointAndAfterCloseVisibility(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := newMemoryRealtimeStore()

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "results-vis-owner@acme.dev")

	// 1. Live poll: /results starts at 0 votes and computes accurate 50/50 tie percentages.
	livePoll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)
	zeroRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+livePoll.ShareID+"/results", nil, nil, nil)
	if zeroRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET public /results, got %d: %s", zeroRec.Code, zeroRec.Body.String())
	}

	var resultsResp struct {
		Data struct {
			Poll          models.PublicPollResponse  `json:"poll"`
			Results       models.PollResultsSnapshot `json:"results"`
			ResultsHidden bool                       `json:"resultsHidden"`
		} `json:"data"`
	}
	_ = json.Unmarshal(zeroRec.Body.Bytes(), &resultsResp)
	if resultsResp.Data.ResultsHidden || resultsResp.Data.Results.TotalVotes != 0 || len(resultsResp.Data.Results.Options) != 3 {
		t.Fatalf("unexpected initial 0-vote results payload: %s", zeroRec.Body.String())
	}

	// Cast 2 tied votes across separate voter sessions.
	v1Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+livePoll.ShareID, nil, nil, nil)
	v1Cookie := findSessionCookie(v1Get, "pulsevote_voter_id")
	v1Vote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+livePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{v1Cookie}, nil)
	if v1Vote.Code != http.StatusCreated {
		t.Fatalf("expected 201 for first tie vote, got %d", v1Vote.Code)
	}

	v2Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+livePoll.ShareID, nil, nil, nil)
	v2Cookie := findSessionCookie(v2Get, "pulsevote_voter_id")
	v2Vote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+livePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_2"},
	}, []*http.Cookie{v2Cookie}, nil)
	if v2Vote.Code != http.StatusCreated {
		t.Fatalf("expected 201 for second tie vote, got %d", v2Vote.Code)
	}

	tieRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+livePoll.ShareID+"/results", nil, nil, nil)
	var tieResp struct {
		Data struct {
			Results models.PollResultsSnapshot `json:"results"`
		} `json:"data"`
	}
	_ = json.Unmarshal(tieRec.Body.Bytes(), &tieResp)
	if tieResp.Data.Results.TotalVotes != 2 || tieResp.Data.Results.Options[0].Percentage != 50 || tieResp.Data.Results.Options[1].Percentage != 50 {
		t.Fatalf("expected 50/50 tie percentages, got %s", tieRec.Body.String())
	}

	// 2. after_close poll: hides public counts while active, reveals once closed.
	createRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls", map[string]any{
		"title":             "Hidden Results Poll",
		"description":       "Reveal only after closing",
		"question":          "Which Q4 initiative wins?",
		"pollType":          models.PollTypeSingleChoice,
		"department":        "Product",
		"anonymousVoting":   true,
		"resultsVisibility": models.ResultsVisibilityAfterClose,
		"options":           []string{"Option Alpha", "Option Beta"},
	}, []*http.Cookie{ownerCookie}, nil)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating after_close poll, got %d: %s", createRec.Code, createRec.Body.String())
	}
	var createResp struct {
		Data struct {
			Poll models.PollResponse `json:"poll"`
		} `json:"data"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &createResp)
	hiddenPoll := createResp.Data.Poll

	// Draft poll must not be accessible publicly on /results.
	draftRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+hiddenPoll.ShareID+"/results", nil, nil, nil)
	if draftRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on draft poll /results, got %d", draftRec.Code)
	}

	actRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+hiddenPoll.ID+"/activate", nil, []*http.Cookie{ownerCookie}, nil)
	if actRec.Code != http.StatusOK {
		t.Fatalf("expected 200 activating after_close poll, got %d", actRec.Code)
	}

	// Cast 1 vote; public /results must remain redacted while poll is active.
	hvGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+hiddenPoll.ShareID, nil, nil, nil)
	hvCookie := findSessionCookie(hvGet, "pulsevote_voter_id")
	hvVote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+hiddenPoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{hvCookie}, nil)
	if hvVote.Code != http.StatusCreated {
		t.Fatalf("expected 201 casting vote on after_close poll, got %d", hvVote.Code)
	}

	redactedRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+hiddenPoll.ShareID+"/results", nil, nil, nil)
	if redactedRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on hidden /results, got %d", redactedRec.Code)
	}
	var redactedResp struct {
		Data struct {
			Results       models.PollResultsSnapshot `json:"results"`
			ResultsHidden bool                       `json:"resultsHidden"`
		} `json:"data"`
	}
	_ = json.Unmarshal(redactedRec.Body.Bytes(), &redactedResp)
	if !redactedResp.Data.ResultsHidden || redactedResp.Data.Results.TotalVotes != 0 || len(redactedResp.Data.Results.Options) != 0 {
		t.Fatalf("expected redacted hidden results while active, got %s", redactedRec.Body.String())
	}

	// Close the poll -> public /results reveals counts immediately.
	closeRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+hiddenPoll.ID+"/close", nil, []*http.Cookie{ownerCookie}, nil)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 closing poll, got %d", closeRec.Code)
	}

	revealedRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+hiddenPoll.ShareID+"/results", nil, nil, nil)
	var revealedResp struct {
		Data struct {
			Results       models.PollResultsSnapshot `json:"results"`
			ResultsHidden bool                       `json:"resultsHidden"`
		} `json:"data"`
	}
	_ = json.Unmarshal(revealedRec.Body.Bytes(), &revealedResp)
	if revealedResp.Data.ResultsHidden || revealedResp.Data.Results.TotalVotes != 1 || len(revealedResp.Data.Results.Options) != 2 || revealedResp.Data.Results.Options[0].Votes != 1 {
		t.Fatalf("expected revealed results after close, got %s", revealedRec.Body.String())
	}

	// Unknown shareId returns 404.
	unknownRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/nonexistent_share_id/results", nil, nil, nil)
	if unknownRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown shareId, got %d", unknownRec.Code)
	}
}

func TestCookieSameSiteAndConfigFallback(t *testing.T) {
	if got := config.ParseCookieSameSite("none", true); got != http.SameSiteNoneMode {
		t.Fatalf("expected SameSiteNoneMode when secure=true, got %v", got)
	}
	if got := config.ParseCookieSameSite("none", false); got != http.SameSiteLaxMode {
		t.Fatalf("expected unsafe SameSiteNone without secure to fall back to Lax, got %v", got)
	}
	if got := config.ParseCookieSameSite("strict", true); got != http.SameSiteStrictMode {
		t.Fatalf("expected SameSiteStrictMode, got %v", got)
	}
	var emptyCfg config.Config
	if got := emptyCfg.EffectiveSameSite(); got != http.SameSiteLaxMode {
		t.Fatalf("expected zero-value Config to default SameSite to Lax, got %v", got)
	}
}
