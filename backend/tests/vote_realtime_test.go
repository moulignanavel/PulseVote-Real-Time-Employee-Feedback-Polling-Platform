package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/v2/bson"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
	ws "pulsevote/backend/websocket"
)

// memoryVoteRepo simulates MongoDB's unique (pollId, participantHash) index and aggregation pipeline.
type memoryVoteRepo struct {
	mu      sync.RWMutex
	votes   []*models.Vote
	seenKey map[string]struct{}
}

func newMemoryVoteRepo() *memoryVoteRepo {
	return &memoryVoteRepo{
		seenKey: make(map[string]struct{}),
	}
}

func (r *memoryVoteRepo) EnsureIndexes(_ context.Context) error { return nil }

func (r *memoryVoteRepo) Create(_ context.Context, vote *models.Vote) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	uniqKey := vote.PollID.Hex() + ":" + vote.ParticipantHash
	if _, exists := r.seenKey[uniqKey]; exists {
		return repository.ErrAlreadyVoted
	}
	if vote.ID.IsZero() {
		vote.ID = bson.NewObjectID()
	}
	if vote.SubmittedAt.IsZero() {
		vote.SubmittedAt = time.Now().UTC()
	}
	r.seenKey[uniqKey] = struct{}{}
	copyVote := *vote
	copyVote.SelectedOptionIDs = append([]string(nil), vote.SelectedOptionIDs...)
	r.votes = append(r.votes, &copyVote)
	return nil
}

func (r *memoryVoteRepo) HasVoted(_ context.Context, pollID, participantHash string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.seenKey[pollID+":"+participantHash]
	return ok, nil
}

func (r *memoryVoteRepo) AggregateResults(_ context.Context, pollID string) (int64, map[string]int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var total int64
	counts := make(map[string]int64)
	for _, v := range r.votes {
		if v.PollID.Hex() != pollID {
			continue
		}
		total++
		for _, optID := range v.SelectedOptionIDs {
			counts[optID]++
		}
	}
	return total, counts, nil
}

func (r *memoryVoteRepo) RecentByPollIDs(_ context.Context, pollIDs []string, limit int) ([]*models.Vote, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	idSet := make(map[string]struct{}, len(pollIDs))
	for _, id := range pollIDs {
		idSet[id] = struct{}{}
	}
	out := make([]*models.Vote, 0)
	for _, v := range r.votes {
		if _, ok := idSet[v.PollID.Hex()]; ok {
			copyVote := *v
			copyVote.SelectedOptionIDs = append([]string(nil), v.SelectedOptionIDs...)
			out = append(out, &copyVote)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].SubmittedAt.After(out[j].SubmittedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *memoryVoteRepo) DeleteByPollID(_ context.Context, pollID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	filtered := r.votes[:0]
	for _, v := range r.votes {
		if v.PollID.Hex() == pollID {
			delete(r.seenKey, pollID+":"+v.ParticipantHash)
			continue
		}
		filtered = append(filtered, v)
	}
	r.votes = filtered
	return nil
}

// memoryRealtimeStore simulates Redis counters, cache loss, and Pub/Sub for sandboxed unit tests.
type memoryRealtimeStore struct {
	mu     sync.Mutex
	synced map[string]bool
	counts map[string]map[string]int64
	totals map[string]int64
	subs   []chan models.PollResultsSnapshot
}

func newMemoryRealtimeStore() *memoryRealtimeStore {
	return &memoryRealtimeStore{
		synced: make(map[string]bool),
		counts: make(map[string]map[string]int64),
		totals: make(map[string]int64),
	}
}

func (s *memoryRealtimeStore) IsConnected(_ context.Context) bool { return true }

func (s *memoryRealtimeStore) GetCounts(_ context.Context, pollID string) (bool, int64, map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.synced[pollID] {
		return false, 0, nil, nil
	}
	out := make(map[string]int64)
	for k, v := range s.counts[pollID] {
		out[k] = v
	}
	return true, s.totals[pollID], out, nil
}

func (s *memoryRealtimeStore) SyncPollCounts(_ context.Context, pollID string, total int64, optionCounts map[string]int64, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.synced[pollID] = true
	s.totals[pollID] = total
	s.counts[pollID] = make(map[string]int64, len(optionCounts))
	for k, v := range optionCounts {
		s.counts[pollID][k] = v
	}
	return nil
}

func (s *memoryRealtimeStore) AtomicIncrementIfSynced(_ context.Context, pollID string, optionIDs []string, _ time.Duration) (bool, int64, map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.synced[pollID] {
		return false, 0, nil, nil
	}
	s.totals[pollID]++
	if s.counts[pollID] == nil {
		s.counts[pollID] = make(map[string]int64)
	}
	for _, optID := range optionIDs {
		s.counts[pollID][optID]++
	}
	out := make(map[string]int64, len(s.counts[pollID]))
	for k, v := range s.counts[pollID] {
		out[k] = v
	}
	return true, s.totals[pollID], out, nil
}

func (s *memoryRealtimeStore) InvalidatePoll(_ context.Context, pollID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.synced, pollID)
	delete(s.counts, pollID)
	delete(s.totals, pollID)
	return nil
}

func (s *memoryRealtimeStore) PublishResults(_ context.Context, snapshot models.PollResultsSnapshot) error {
	s.mu.Lock()
	subs := append([]chan models.PollResultsSnapshot(nil), s.subs...)
	s.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- snapshot:
		default:
		}
	}
	return nil
}

func (s *memoryRealtimeStore) SubscribeResults(ctx context.Context) (<-chan models.PollResultsSnapshot, func() error, error) {
	ch := make(chan models.PollResultsSnapshot, 64)
	s.mu.Lock()
	s.subs = append(s.subs, ch)
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
	}()

	return ch, func() error { return nil }, nil
}

func createTestActivePoll(t *testing.T, router *gin.Engine, ownerCookie *http.Cookie, pollType string, allowMultiple bool, expiresAt *time.Time) models.PollResponse {
	t.Helper()
	payload := map[string]any{
		"title":           "Live Architecture Poll",
		"question":        "Which option should we prioritize?",
		"pollType":        pollType,
		"options":         []string{"Option Alpha", "Option Beta", "Option Gamma"},
		"department":      "Engineering",
		"anonymousVoting": true,
		"allowMultiple":   allowMultiple,
		"publish":         true,
	}
	if expiresAt != nil {
		payload["expiresAt"] = expiresAt.Format(time.RFC3339)
	}

	rec := performJSONRequest(router, http.MethodPost, "/api/v1/polls", payload, []*http.Cookie{ownerCookie}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to create active poll: %d %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data struct {
			Poll models.PollResponse `json:"poll"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode create poll response: %v", err)
	}
	return resp.Data.Poll
}

func TestVotingValidationDuplicatesAndRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := newMemoryRealtimeStore()
	hub := ws.NewHub()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.StartRedisSubscriber(ctx, realtime)

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		Hub:            hub,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "vote-owner@acme.dev")
	activePoll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)

	// 1. First participant votes successfully (without auth account)
	p1Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+activePoll.ShareID, nil, nil, nil)
	if p1Get.Code != http.StatusOK {
		t.Fatalf("expected 200 on public poll GET, got %d", p1Get.Code)
	}
	p1VoterCookie := findSessionCookie(p1Get, "pulsevote_voter_id")
	if p1VoterCookie == nil || !p1VoterCookie.HttpOnly {
		t.Fatalf("expected HttpOnly pulsevote_voter_id cookie")
	}

	p1Vote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+activePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{p1VoterCookie}, nil)
	if p1Vote.Code != http.StatusCreated {
		t.Fatalf("expected 201 for first participant vote, got %d: %s", p1Vote.Code, p1Vote.Body.String())
	}

	// 2. Second participant (different voter cookie, same IP) votes successfully
	p2Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+activePoll.ShareID, nil, nil, nil)
	p2VoterCookie := findSessionCookie(p2Get, "pulsevote_voter_id")
	p2Vote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+activePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_2"},
	}, []*http.Cookie{p2VoterCookie}, nil)
	if p2Vote.Code != http.StatusCreated {
		t.Fatalf("expected 201 for second participant vote from same IP, got %d: %s", p2Vote.Code, p2Vote.Body.String())
	}

	// 3. Duplicate participant vote is rejected with 409 Conflict
	dupVote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+activePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_2"},
	}, []*http.Cookie{p1VoterCookie}, nil)
	if dupVote.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate participant vote, got %d: %s", dupVote.Code, dupVote.Body.String())
	}

	// 4. Invalid option / empty / multi-select on single-choice rejected with 400
	p3Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+activePoll.ShareID, nil, nil, nil)
	p3VoterCookie := findSessionCookie(p3Get, "pulsevote_voter_id")

	invalidVotes := []map[string]any{
		{"optionIds": []string{}},
		{"optionIds": []string{"opt_does_not_exist"}},
		{"optionIds": []string{"opt_1", "opt_2"}},
	}
	for idx, payload := range invalidVotes {
		rec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+activePoll.ShareID+"/vote", payload, []*http.Cookie{p3VoterCookie}, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid vote %d expected 400, got %d: %s", idx, rec.Code, rec.Body.String())
		}
	}

	// Verify MongoDB and Redis counts both equal exactly 2 (rejected votes did not increment)
	mongoTotal, mongoCounts, _ := voteRepo.AggregateResults(context.Background(), activePoll.ID)
	_, redisTotal, redisCounts, _ := realtime.GetCounts(context.Background(), activePoll.ID)
	if mongoTotal != 2 || redisTotal != 2 || mongoCounts["opt_1"] != 1 || redisCounts["opt_1"] != 1 || mongoCounts["opt_2"] != 1 || redisCounts["opt_2"] != 1 {
		t.Fatalf("mismatch between MongoDB (%d, %v) and Redis (%d, %v)", mongoTotal, mongoCounts, redisTotal, redisCounts)
	}

	// 5. Simulate Redis cache loss / restart and verify automatic recovery from MongoDB
	_ = realtime.InvalidatePoll(context.Background(), activePoll.ID)
	syncedBefore, _, _, _ := realtime.GetCounts(context.Background(), activePoll.ID)
	if syncedBefore {
		t.Fatalf("expected Redis cache to be cold after invalidation")
	}

	// Next read rebuilds Redis counters cleanly from MongoDB
	afterLossGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+activePoll.ShareID, nil, []*http.Cookie{p1VoterCookie}, nil)
	if afterLossGet.Code != http.StatusOK || !strings.Contains(afterLossGet.Body.String(), `"totalVotes":2`) || !strings.Contains(afterLossGet.Body.String(), `"hasVoted":true`) {
		t.Fatalf("expected recovered results totalVotes:2 and hasVoted:true, got: %s", afterLossGet.Body.String())
	}

	syncedAfter, recoveredTotal, recoveredCounts, _ := realtime.GetCounts(context.Background(), activePoll.ID)
	if !syncedAfter || recoveredTotal != 2 || recoveredCounts["opt_1"] != 1 || recoveredCounts["opt_2"] != 1 {
		t.Fatalf("expected Redis to recover cleanly from MongoDB, got synced=%v total=%d counts=%v", syncedAfter, recoveredTotal, recoveredCounts)
	}

	// 6. Closed poll rejects voting
	closeRec := performJSONRequest(router, http.MethodPost, "/api/v1/polls/"+activePoll.ID+"/close", nil, []*http.Cookie{ownerCookie}, nil)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("failed to close poll: %d", closeRec.Code)
	}
	closedVote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+activePoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_3"},
	}, []*http.Cookie{p3VoterCookie}, nil)
	if closedVote.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict voting on closed poll, got %d", closedVote.Code)
	}

	// 7. Expired poll rejects voting
	pastExp := time.Now().UTC().Add(-15 * time.Minute)
	expiredPoll := &models.Poll{
		ShareID:    "ExpiredVoteTestPoll_123456",
		Title:      "Expired Poll",
		Question:   "Should expired polls reject votes?",
		PollType:   models.PollTypeSingleChoice,
		Options:    []models.PollOption{{ID: "opt_1", Text: "Yes"}, {ID: "opt_2", Text: "No"}},
		CreatorID:  bson.NewObjectID(),
		Department: "All Teams",
		Status:     models.PollStatusActive,
		ExpiresAt:  &pastExp,
	}
	_ = pollRepo.Create(context.Background(), expiredPoll)

	expVote := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+expiredPoll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1"},
	}, []*http.Cookie{p3VoterCookie}, nil)
	if expVote.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict voting on expired poll, got %d: %s", expVote.Code, expVote.Body.String())
	}
}

func TestConcurrentVotingIntegrity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := newMemoryRealtimeStore()
	hub := ws.NewHub()

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		Hub:            hub,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "concurrent@acme.dev")
	poll := createTestActivePoll(t, router, ownerCookie, models.PollTypeSingleChoice, false, nil)

	// 20 distinct concurrent voters
	const totalWorkers = 20
	var wg sync.WaitGroup
	var accepted int64

	for i := 0; i < totalWorkers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			getRec := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
			ck := findSessionCookie(getRec, "pulsevote_voter_id")
			optID := "opt_1"
			if idx%2 == 1 {
				optID = "opt_2"
			}
			rec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
				"optionIds": []string{optID},
			}, []*http.Cookie{ck}, nil)
			if rec.Code == http.StatusCreated {
				atomic.AddInt64(&accepted, 1)
			}
		}(i)
	}
	wg.Wait()

	if accepted != totalWorkers {
		t.Fatalf("expected all %d distinct concurrent votes accepted, got %d", totalWorkers, accepted)
	}

	// 10 concurrent duplicate attempts by the SAME participant -> strictly 1 accepted
	sameGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	sameCookie := findSessionCookie(sameGet, "pulsevote_voter_id")
	var dupAccepted int64
	var dupRejected int64
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
				"optionIds": []string{"opt_3"},
			}, []*http.Cookie{sameCookie}, nil)
			if rec.Code == http.StatusCreated {
				atomic.AddInt64(&dupAccepted, 1)
			} else if rec.Code == http.StatusConflict {
				atomic.AddInt64(&dupRejected, 1)
			}
		}()
	}
	wg.Wait()

	if dupAccepted != 1 || dupRejected != 9 {
		t.Fatalf("expected strictly 1 accepted and 9 rejected for concurrent duplicate votes, got accepted=%d rejected=%d", dupAccepted, dupRejected)
	}

	mongoTotal, mongoCounts, _ := voteRepo.AggregateResults(context.Background(), poll.ID)
	_, redisTotal, redisCounts, _ := realtime.GetCounts(context.Background(), poll.ID)
	if mongoTotal != 21 || redisTotal != 21 || mongoCounts["opt_1"] != 10 || mongoCounts["opt_2"] != 10 || mongoCounts["opt_3"] != 1 || redisCounts["opt_1"] != 10 || redisCounts["opt_2"] != 10 || redisCounts["opt_3"] != 1 {
		t.Fatalf("concurrent counts mismatch: mongo=(%d, %v) redis=(%d, %v)", mongoTotal, mongoCounts, redisTotal, redisCounts)
	}
}

func TestLiveRedisAndMultiBrowserWebSocket(t *testing.T) {
	redisCtx, redisCancel := context.WithTimeout(context.Background(), 2*time.Second)
	redisClient, err := repository.ConnectRedis(redisCtx, "127.0.0.1:6379", "", 0)
	redisCancel()
	if err != nil {
		t.Skipf("skipping live Redis + WebSocket integration test: Redis not reachable (%v)", err)
	}
	defer redisClient.Close()

	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	cfg.RedisAddr = "127.0.0.1:6379"
	cfg.RedisPubSubChannel = "pulsevote:test:events:" + time.Now().Format("150405.000")

	userRepo := newMemoryUserRepo()
	pollRepo := newMemoryPollRepo()
	voteRepo := newMemoryVoteRepo()
	realtime := repository.NewRedisRealtimeStore(redisClient, cfg.RedisPubSubChannel)
	hub := ws.NewHub()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.StartRedisSubscriber(ctx, realtime)

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtime,
		Hub:            hub,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})

	server := httptest.NewServer(router)
	defer server.Close()

	ownerCookie := registerTestUserCookie(t, router, cfg.CookieName, "ws-owner@acme.dev")
	poll := createTestActivePoll(t, router, ownerCookie, models.PollTypeMultipleChoice, true, nil)
	t.Cleanup(func() {
		_ = realtime.InvalidatePoll(context.Background(), poll.ID)
	})

	// Give Redis Pub/Sub subscriber a brief moment to register.
	time.Sleep(100 * time.Millisecond)

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/polls/" + poll.ShareID
	dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}

	conn1, _, err := dialer.Dial(wsURL, http.Header{"Origin": {"http://localhost:5173"}})
	if err != nil {
		t.Fatalf("client 1 failed to connect WebSocket: %v", err)
	}
	defer conn1.Close()

	conn2, _, err := dialer.Dial(wsURL, http.Header{"Origin": {"http://localhost:5173"}})
	if err != nil {
		t.Fatalf("client 2 failed to connect WebSocket: %v", err)
	}
	defer conn2.Close()

	readMsg := func(conn *websocket.Conn) ws.OutboundMessage {
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var msg ws.OutboundMessage
		if err := conn.ReadJSON(&msg); err != nil {
			t.Fatalf("failed reading ws message: %v", err)
		}
		return msg
	}

	// Both clients immediately receive results_snapshot on connect.
	snap1 := readMsg(conn1)
	snap2 := readMsg(conn2)
	if snap1.Type != "results_snapshot" || snap2.Type != "results_snapshot" {
		t.Fatalf("expected initial results_snapshot for both clients, got %s and %s", snap1.Type, snap2.Type)
	}

	// Verify cross-poll subscription attempt is rejected with error frame.
	_ = conn1.WriteJSON(map[string]string{"type": "subscribe", "shareId": "AnotherPollShareId12345"})
	errFrame := readMsg(conn1)
	if errFrame.Type != "error" {
		t.Fatalf("expected error frame for cross-poll subscribe attempt, got %s", errFrame.Type)
	}

	// Cast a real multi-choice vote over HTTP -> persisted -> Redis Lua -> Redis Pub/Sub -> both WS clients!
	p1Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	p1Cookie := findSessionCookie(p1Get, "pulsevote_voter_id")
	voteRec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_1", "opt_3"},
	}, []*http.Cookie{p1Cookie}, nil)
	if voteRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 voting on active multi-choice poll, got %d: %s", voteRec.Code, voteRec.Body.String())
	}

	upd1 := readMsg(conn1)
	upd2 := readMsg(conn2)
	if upd1.Type != "poll_update" || upd2.Type != "poll_update" {
		t.Fatalf("expected poll_update broadcast to both clients, got %s and %s", upd1.Type, upd2.Type)
	}

	// Verify disconnect & reconnect receives updated snapshot after a vote occurred while disconnected.
	_ = conn1.Close()
	time.Sleep(50 * time.Millisecond)

	p2Get := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	p2Cookie := findSessionCookie(p2Get, "pulsevote_voter_id")
	vote2Rec := performJSONRequest(router, http.MethodPost, "/api/v1/public/polls/"+poll.ShareID+"/vote", map[string]any{
		"optionIds": []string{"opt_2"},
	}, []*http.Cookie{p2Cookie}, nil)
	if vote2Rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for second vote while client 1 disconnected, got %d", vote2Rec.Code)
	}

	// Client 2 still receives live update #2
	upd2b := readMsg(conn2)
	if upd2b.Type != "poll_update" {
		t.Fatalf("expected second poll_update on client 2, got %s", upd2b.Type)
	}

	// Reconnect Client 1 -> immediately receives snapshot with totalVotes: 2
	conn1Reconnected, _, err := dialer.Dial(wsURL, http.Header{"Origin": {"http://localhost:5173"}})
	if err != nil {
		t.Fatalf("client 1 failed to reconnect: %v", err)
	}
	defer conn1Reconnected.Close()

	reconnSnap := readMsg(conn1Reconnected)
	rawData, _ := json.Marshal(reconnSnap.Data)
	if reconnSnap.Type != "results_snapshot" || !strings.Contains(string(rawData), `"totalVotes":2`) {
		t.Fatalf("expected reconnected snapshot with totalVotes:2, got %s (%s)", reconnSnap.Type, string(rawData))
	}

	// Simulate Redis cache flush / restart on this poll and verify real Redis recovers from VoteRepository
	_ = realtime.InvalidatePoll(context.Background(), poll.ID)
	syncedAfterFlush, _, _, _ := realtime.GetCounts(context.Background(), poll.ID)
	if syncedAfterFlush {
		t.Fatalf("expected real Redis key to be flushed")
	}

	recoveryGet := performJSONRequest(router, http.MethodGet, "/api/v1/public/polls/"+poll.ShareID, nil, nil, nil)
	if recoveryGet.Code != http.StatusOK || !strings.Contains(recoveryGet.Body.String(), `"totalVotes":2`) {
		t.Fatalf("expected recovery GET to rebuild totalVotes:2 from MongoDB/VoteRepo, got %s", recoveryGet.Body.String())
	}

	syncedRecovered, redisTotal, redisCounts, _ := realtime.GetCounts(context.Background(), poll.ID)
	if !syncedRecovered || redisTotal != 2 || redisCounts["opt_1"] != 1 || redisCounts["opt_2"] != 1 || redisCounts["opt_3"] != 1 {
		t.Fatalf("expected real Redis counters to match recovered totals, got synced=%v total=%d counts=%v", syncedRecovered, redisTotal, redisCounts)
	}
}
