package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
)

type memoryPollRepo struct {
	mu        sync.RWMutex
	byID      map[string]*models.Poll
	byShareID map[string]*models.Poll
}

func newMemoryPollRepo() *memoryPollRepo {
	return &memoryPollRepo{
		byID:      make(map[string]*models.Poll),
		byShareID: make(map[string]*models.Poll),
	}
}

func (r *memoryPollRepo) EnsureIndexes(_ context.Context) error { return nil }

func (r *memoryPollRepo) Create(_ context.Context, poll *models.Poll) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byShareID[poll.ShareID]; exists {
		return repository.ErrDuplicateShareID
	}
	if poll.ID.IsZero() {
		poll.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	poll.CreatedAt = now
	poll.UpdatedAt = now

	copyPoll := *poll
	copyPoll.Options = append([]models.PollOption(nil), poll.Options...)
	r.byID[poll.ID.Hex()] = &copyPoll
	r.byShareID[poll.ShareID] = &copyPoll
	return nil
}

func (r *memoryPollRepo) FindByID(_ context.Context, id string) (*models.Poll, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.byID[id]
	if !ok {
		return nil, repository.ErrPollNotFound
	}
	copyPoll := *p
	copyPoll.Options = append([]models.PollOption(nil), p.Options...)
	return &copyPoll, nil
}

func (r *memoryPollRepo) FindByShareID(_ context.Context, shareID string) (*models.Poll, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.byShareID[shareID]
	if !ok {
		return nil, repository.ErrPollNotFound
	}
	copyPoll := *p
	copyPoll.Options = append([]models.PollOption(nil), p.Options...)
	return &copyPoll, nil
}

func (r *memoryPollRepo) ListByCreator(_ context.Context, filter repository.PollFilter) ([]*models.Poll, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(filter.Search))
	matched := make([]*models.Poll, 0)
	for _, p := range r.byID {
		if p.CreatorID.Hex() != filter.CreatorID {
			continue
		}
		if filter.Status != "" && filter.Status != "all" && p.Status != filter.Status {
			continue
		}
		if q != "" {
			haystack := strings.ToLower(p.Title + " " + p.Question + " " + p.Department)
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		copyPoll := *p
		copyPoll.Options = append([]models.PollOption(nil), p.Options...)
		matched = append(matched, &copyPoll)
	}

	sort.Slice(matched, func(i, j int) bool {
		if strings.EqualFold(strings.TrimSpace(filter.Sort), "oldest") {
			return matched[i].CreatedAt.Before(matched[j].CreatedAt)
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	total := int64(len(matched))
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 10
	}
	start := (page - 1) * limit
	if start >= len(matched) {
		return []*models.Poll{}, total, nil
	}
	end := start + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

func (r *memoryPollRepo) ListRefsByCreator(_ context.Context, creatorID string) ([]repository.PollRef, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	refs := make([]repository.PollRef, 0)
	for _, p := range r.byID {
		if p.CreatorID.Hex() != creatorID {
			continue
		}
		refs = append(refs, repository.PollRef{
			ID:         p.ID.Hex(),
			Title:      p.Title,
			ShareID:    p.ShareID,
			Status:     p.Status,
			Department: p.Department,
			TotalVotes: p.TotalVotes,
		})
	}
	return refs, nil
}

func (r *memoryPollRepo) Update(_ context.Context, poll *models.Poll) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.byID[poll.ID.Hex()]; !ok {
		return repository.ErrPollNotFound
	}
	poll.UpdatedAt = time.Now().UTC()
	copyPoll := *poll
	copyPoll.Options = append([]models.PollOption(nil), poll.Options...)
	r.byID[poll.ID.Hex()] = &copyPoll
	r.byShareID[poll.ShareID] = &copyPoll
	return nil
}

func (r *memoryPollRepo) IncrementVoteTotals(_ context.Context, pollID string, selectedOptionIDs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.byID[pollID]
	if !ok {
		return repository.ErrPollNotFound
	}
	selectedSet := make(map[string]struct{}, len(selectedOptionIDs))
	for _, id := range selectedOptionIDs {
		selectedSet[id] = struct{}{}
	}
	p.TotalVotes++
	for i := range p.Options {
		if _, match := selectedSet[p.Options[i].ID]; match {
			p.Options[i].Votes++
		}
	}
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *memoryPollRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.byID[id]
	if !ok {
		return repository.ErrPollNotFound
	}
	delete(r.byShareID, p.ShareID)
	delete(r.byID, id)
	return nil
}

func registerTestUserCookie(t *testing.T, router *gin.Engine, cookieName, email string) *http.Cookie {
	t.Helper()
	rec := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "User " + email,
		"workspaceName": "Acme Engineering",
		"email":         email,
		"password":      "StrongPass123!",
	}, nil, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to register test user %s: %d %s", email, rec.Code, rec.Body.String())
	}
	ck := findSessionCookie(rec, cookieName)
	if ck == nil {
		t.Fatalf("missing session cookie for %s", email)
	}
	return ck
}

func TestPollManagementAndPublicSharing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "owner@acme.dev")
	otherCookie := registerTestUserCookie(t, router, cfg.CookieName, "other@acme.dev")

	// 1. Unauthorized poll creation
	unauthCreate := performJSONRequest(router, http.MethodPost, "/api/v1/polls", map[string]any{
		"title":    "Unauthorized Poll",
		"question": "Should this be rejected?",
		"pollType": "single_choice",
		"options":  []string{"Yes", "No"},
	}, nil, nil)
	if unauthCreate.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated poll creation, got %d", unauthCreate.Code)
	}

	// 2. Invalid poll validations (empty options, duplicate options, < 2 options, bad dates)
	invalidPayloads := []map[string]any{
		{
			"title":    "Bad",
			"question": "No",
			"pollType": "single_choice",
			"options":  []string{"Yes", "No"},
		},
		{
			"title":    "Duplicate Options Poll",
			"question": "Pick one option cleanly?",
			"pollType": "single_choice",
			"options":  []string{"Remote", "  remote  "},
		},
		{
			"title":    "Empty Option Poll",
			"question": "Pick one option cleanly?",
			"pollType": "single_choice",
			"options":  []string{"Remote", "   "},
		},
		{
			"title":    "Single Option Poll",
			"question": "Pick one option cleanly?",
			"pollType": "single_choice",
			"options":  []string{"Only one"},
		},
		{
			"title":     "Invalid Dates Poll",
			"question":  "Pick one option cleanly?",
			"pollType":  "single_choice",
			"options":   []string{"Option A", "Option B"},
			"startAt":   time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
			"expiresAt": time.Now().UTC().Add(1 * time.Hour).Format(time.RFC3339),
		},
	}

	for idx, payload := range invalidPayloads {
		rec := performJSONRequest(router, http.MethodPost, "/api/v1/polls", payload, []*http.Cookie{ownerCookie}, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid payload %d expected 400 Bad Request, got %d: %s", idx, rec.Code, rec.Body.String())
		}
	}

	// 3. Create valid draft poll
	futureExp := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	draftRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls", map[string]any{
		"title":           "Sprint Retrospective Cadence",
		"description":     "Vote on our Q1 meeting rhythm",
		"question":        "How often should we hold engineering retros?",
		"pollType":        "single_choice",
		"options":         []string{"Weekly", "Bi-weekly", "Monthly"},
		"department":      "Engineering",
		"anonymousVoting": true,
		"expiresAt":       futureExp,
		"publish":         false,
	}, []*http.Cookie{ownerCookie}, nil)

	if draftRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating draft poll, got %d: %s", draftRec.Code, draftRec.Body.String())
	}

	var draftResp struct {
		Data struct {
			Poll models.PollResponse `json:"poll"`
		} `json:"data"`
	}
	if err := json.Unmarshal(draftRec.Body.Bytes(), &draftResp); err != nil {
		t.Fatalf("invalid create poll JSON: %v", err)
	}
	createdPoll := draftResp.Data.Poll
	if createdPoll.Status != "draft" || len(createdPoll.ShareID) < 16 {
		t.Fatalf("expected draft status and secure shareId, got status=%s shareId=%s", createdPoll.Status, createdPoll.ShareID)
	}

	// Draft poll must NOT be accessible via public endpoint
	draftPubRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+createdPoll.ShareID, nil, nil, nil)
	if draftPubRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unpublished draft on public endpoint, got %d", draftPubRec.Code)
	}

	// 4. Ownership checks: other user cannot view, edit, activate, close, or delete
	forbiddenChecks := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/polls/" + createdPoll.ID, nil},
		{http.MethodPut, "/api/v1/polls/" + createdPoll.ID, map[string]any{
			"title":    "Hijacked",
			"question": "Hijacked question?",
			"pollType": "single_choice",
			"options":  []string{"A", "B"},
		}},
		{http.MethodPost, "/api/v1/polls/" + createdPoll.ID + "/activate", nil},
		{http.MethodPost, "/api/v1/polls/" + createdPoll.ID + "/close", nil},
		{http.MethodDelete, "/api/v1/polls/" + createdPoll.ID, nil},
	}

	for _, fc := range forbiddenChecks {
		rec := performJSONRequest(router, fc.method, fc.path, fc.body, []*http.Cookie{otherCookie}, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s by non-owner expected 403 Forbidden, got %d: %s", fc.method, fc.path, rec.Code, rec.Body.String())
		}
	}

	// 5. Edit draft poll as owner
	editRec := performJSONRequest(router, http.MethodPut, "/api/v1/polls/"+createdPoll.ID, map[string]any{
		"title":           "Sprint Retrospective Cadence v2",
		"description":     "Updated Q1 retro options",
		"question":        "Which retro cadence works best for Engineering?",
		"pollType":        "multiple_choice",
		"options":         []string{"Every Friday", "Every 2 Weeks", "End of Milestone"},
		"department":      "Engineering",
		"anonymousVoting": true,
		"allowMultiple":   true,
	}, []*http.Cookie{ownerCookie}, nil)
	if editRec.Code != http.StatusOK {
		t.Fatalf("expected 200 editing poll, got %d: %s", editRec.Code, editRec.Body.String())
	}

	// 6. Activate draft poll -> active
	actRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+createdPoll.ID+"/activate", nil, []*http.Cookie{ownerCookie}, nil)
	if actRec.Code != http.StatusOK {
		t.Fatalf("expected 200 activating draft poll, got %d: %s", actRec.Code, actRec.Body.String())
	}

	// 7. Public poll access without authentication (no creatorId or internal ID leaked)
	pubRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+createdPoll.ShareID, nil, nil, nil)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on active public poll, got %d: %s", pubRec.Code, pubRec.Body.String())
	}
	pubBody := pubRec.Body.String()
	if strings.Contains(pubBody, "creatorId") || strings.Contains(pubBody, createdPoll.ID) {
		t.Fatalf("public poll response leaked private IDs: %s", pubBody)
	}
	if !strings.Contains(pubBody, `"isVotingOpen":true`) {
		t.Fatalf("expected active poll to have isVotingOpen:true, got: %s", pubBody)
	}

	// 8. Invalid & unknown share identifiers
	badShareRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/short!", nil, nil, nil)
	if badShareRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid shareId format, got %d", badShareRec.Code)
	}
	unknownShareRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/UnknownValidLengthShareId123", nil, nil, nil)
	if unknownShareRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown shareId, got %d", unknownShareRec.Code)
	}

	// 9. List polls with status filter & search
	listRec := performJSONRequest(router, http.MethodGet, "/api/v1/polls?status=active&q=Cadence", nil, []*http.Cookie{ownerCookie}, nil)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "Sprint Retrospective Cadence v2") {
		t.Fatalf("expected listed active poll, got %d: %s", listRec.Code, listRec.Body.String())
	}

	// 10. Close poll and verify editing closed poll + reactivating closed poll are rejected
	closeRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+createdPoll.ID+"/close", nil, []*http.Cookie{ownerCookie}, nil)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 closing poll, got %d", closeRec.Code)
	}

	closedEditRec := performJSONRequest(router, http.MethodPut, "/api/v1/polls/"+createdPoll.ID, map[string]any{
		"title":    "Should Fail",
		"question": "Can we edit closed poll?",
		"pollType": "single_choice",
		"options":  []string{"Yes", "No"},
	}, []*http.Cookie{ownerCookie}, nil)
	if closedEditRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict editing closed poll, got %d", closedEditRec.Code)
	}

	reactivateRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+createdPoll.ID+"/activate", nil, []*http.Cookie{ownerCookie}, nil)
	if reactivateRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict reactivating closed poll, got %d", reactivateRec.Code)
	}

	// Public view of closed poll marks isVotingOpen=false and statusReason=closed
	closedPubRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+createdPoll.ShareID, nil, nil, nil)
	if closedPubRec.Code != http.StatusOK || !strings.Contains(closedPubRec.Body.String(), `"statusReason":"closed"`) {
		t.Fatalf("expected closed public poll notice, got %d: %s", closedPubRec.Code, closedPubRec.Body.String())
	}

	// 11. Expired active poll handling on public endpoint
	pastExp := time.Now().UTC().Add(-1 * time.Hour)
	expiredPoll := &models.Poll{
		ShareID:         "ExpiredPublicShareId_123456",
		Title:           "Expired Pulse",
		Question:        "Was this expired?",
		PollType:        models.PollTypeFeedback,
		Options:         []models.PollOption{{ID: "opt_1", Text: "Good"}, {ID: "opt_2", Text: "Needs work"}},
		CreatorID:       bson.NewObjectID(),
		Department:      "All Teams",
		AnonymousVoting: true,
		ExpiresAt:       &pastExp,
		Status:          models.PollStatusActive,
	}
	_ = pollRepo.Create(context.Background(), expiredPoll)

	expPubRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+expiredPoll.ShareID, nil, nil, nil)
	if expPubRec.Code != http.StatusOK || !strings.Contains(expPubRec.Body.String(), `"isExpired":true`) || !strings.Contains(expPubRec.Body.String(), `"isVotingOpen":false`) {
		t.Fatalf("expected expired public poll state, got %d: %s", expPubRec.Code, expPubRec.Body.String())
	}

	// 12. Delete poll as owner
	delRec := performJSONRequest(router, http.MethodDelete, "/api/v1/polls/"+createdPoll.ID, nil, []*http.Cookie{ownerCookie}, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting poll, got %d", delRec.Code)
	}
}
