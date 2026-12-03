package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"pulsevote/backend/models"
)

const (
	redisPollCountsKeyFmt = "pulsevote:poll:%s:counts"
	redisPollSyncedKeyFmt = "pulsevote:poll:%s:synced"
	redisRevokedKeyFmt    = "pulsevote:revoked:%s"
)

var atomicIncrementScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[2]) == 0 then
  return {0}
end
redis.call("HINCRBY", KEYS[1], "total", 1)
for i = 2, #ARGV do
  redis.call("HINCRBY", KEYS[1], ARGV[i], 1)
end
local ttl = tonumber(ARGV[1])
redis.call("EXPIRE", KEYS[1], ttl)
redis.call("EXPIRE", KEYS[2], ttl)
return {1, redis.call("HGETALL", KEYS[1])}
`)

// RealtimeStore abstracts Redis atomic poll counters, cache sync, and Pub/Sub broadcasting.
type RealtimeStore interface {
	IsConnected(ctx context.Context) bool
	GetCounts(ctx context.Context, pollID string) (synced bool, total int64, optionCounts map[string]int64, err error)
	SyncPollCounts(ctx context.Context, pollID string, total int64, optionCounts map[string]int64, ttl time.Duration) error
	AtomicIncrementIfSynced(ctx context.Context, pollID string, optionIDs []string, ttl time.Duration) (synced bool, total int64, optionCounts map[string]int64, err error)
	InvalidatePoll(ctx context.Context, pollID string) error
	PublishResults(ctx context.Context, snapshot models.PollResultsSnapshot) error
	SubscribeResults(ctx context.Context) (<-chan models.PollResultsSnapshot, func() error, error)
}

// ConnectRedis initializes a go-redis v9 client and verifies connectivity via Ping.
func ConnectRedis(ctx context.Context, addr, password string, db int) (*redis.Client, error) {
	return ConnectRedisWithURL(ctx, "", addr, password, db)
}

// ConnectRedisWithURL connects using a redis:// or rediss:// (TLS) URL when provided,
// otherwise falling back to host/port/password/db options.
func ConnectRedisWithURL(ctx context.Context, redisURL, addr, password string, db int) (*redis.Client, error) {
	var opts *redis.Options
	if redisURL != "" {
		parsed, err := redis.ParseURL(redisURL)
		if err != nil {
			return nil, fmt.Errorf("invalid REDIS_URL: %w", err)
		}
		parsed.DialTimeout = 5 * time.Second
		parsed.ReadTimeout = 3 * time.Second
		parsed.WriteTimeout = 3 * time.Second
		opts = parsed
	} else {
		opts = &redis.Options{
			Addr:         addr,
			Password:     password,
			DB:           db,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		}
	}

	client := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

// RedisRealtimeStore implements RealtimeStore backed by Redis / Memurai.
type RedisRealtimeStore struct {
	client        *redis.Client
	pubSubChannel string
}

// NewRedisRealtimeStore constructs a RedisRealtimeStore.
func NewRedisRealtimeStore(client *redis.Client, pubSubChannel string) *RedisRealtimeStore {
	if pubSubChannel == "" {
		pubSubChannel = "pulsevote:events"
	}
	return &RedisRealtimeStore{
		client:        client,
		pubSubChannel: pubSubChannel,
	}
}

func pollCountsKey(pollID string) string { return fmt.Sprintf(redisPollCountsKeyFmt, pollID) }
func pollSyncedKey(pollID string) string { return fmt.Sprintf(redisPollSyncedKeyFmt, pollID) }

// IsConnected pings Redis to report live connectivity.
func (s *RedisRealtimeStore) IsConnected(ctx context.Context) bool {
	if s == nil || s.client == nil {
		return false
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.client.Ping(pingCtx).Err() == nil
}

// GetCounts reads cached poll counters if the synced marker is present.
func (s *RedisRealtimeStore) GetCounts(ctx context.Context, pollID string) (bool, int64, map[string]int64, error) {
	if s == nil || s.client == nil {
		return false, 0, nil, fmt.Errorf("redis not configured")
	}

	exists, err := s.client.Exists(ctx, pollSyncedKey(pollID)).Result()
	if err != nil {
		return false, 0, nil, err
	}
	if exists == 0 {
		return false, 0, nil, nil
	}

	rawMap, err := s.client.HGetAll(ctx, pollCountsKey(pollID)).Result()
	if err != nil {
		return false, 0, nil, err
	}

	total, counts := parseRedisCountMap(rawMap)
	return true, total, counts, nil
}

// SyncPollCounts atomically replaces Redis counters for a poll from authoritative MongoDB totals.
func (s *RedisRealtimeStore) SyncPollCounts(ctx context.Context, pollID string, total int64, optionCounts map[string]int64, ttl time.Duration) error {
	if s == nil || s.client == nil {
		return fmt.Errorf("redis not configured")
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}

	countsKey := pollCountsKey(pollID)
	syncedKey := pollSyncedKey(pollID)

	fields := make(map[string]any, len(optionCounts)+1)
	fields["total"] = total
	for optID, count := range optionCounts {
		fields[optID] = count
	}

	pipe := s.client.TxPipeline()
	pipe.Del(ctx, countsKey)
	pipe.HSet(ctx, countsKey, fields)
	pipe.Expire(ctx, countsKey, ttl)
	pipe.Set(ctx, syncedKey, "1", ttl)
	_, err := pipe.Exec(ctx)
	return err
}

// AtomicIncrementIfSynced executes a Lua script that increments total and option counts only
// when the poll's synced marker exists, preventing increments on cold/evicted hashes.
func (s *RedisRealtimeStore) AtomicIncrementIfSynced(ctx context.Context, pollID string, optionIDs []string, ttl time.Duration) (bool, int64, map[string]int64, error) {
	if s == nil || s.client == nil {
		return false, 0, nil, fmt.Errorf("redis not configured")
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}

	args := make([]any, 0, len(optionIDs)+1)
	args = append(args, int64(ttl.Seconds()))
	for _, optID := range optionIDs {
		args = append(args, optID)
	}

	res, err := atomicIncrementScript.Run(ctx, s.client, []string{pollCountsKey(pollID), pollSyncedKey(pollID)}, args...).Slice()
	if err != nil {
		return false, 0, nil, err
	}
	if len(res) == 0 {
		return false, 0, nil, nil
	}

	syncedFlag, _ := res[0].(int64)
	if syncedFlag == 0 {
		return false, 0, nil, nil
	}

	var total int64
	var counts map[string]int64
	if len(res) > 1 {
		if pairs, ok := res[1].([]any); ok {
			total, counts = parseLuaCountPairs(pairs)
			return true, total, counts, nil
		}
	}

	rawMap, err := s.client.HGetAll(ctx, pollCountsKey(pollID)).Result()
	if err != nil {
		return false, 0, nil, err
	}

	total, counts = parseRedisCountMap(rawMap)
	return true, total, counts, nil
}

// InvalidatePoll removes cached Redis counters so the next read reconciles cleanly from MongoDB.
func (s *RedisRealtimeStore) InvalidatePoll(ctx context.Context, pollID string) error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Del(ctx, pollCountsKey(pollID), pollSyncedKey(pollID)).Err()
}

// PublishResults broadcasts a PollResultsSnapshot over the configured Redis Pub/Sub channel.
func (s *RedisRealtimeStore) PublishResults(ctx context.Context, snapshot models.PollResultsSnapshot) error {
	if s == nil || s.client == nil {
		return fmt.Errorf("redis not configured")
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return s.client.Publish(ctx, s.pubSubChannel, payload).Err()
}

// SubscribeResults subscribes to Redis Pub/Sub result broadcasts and streams parsed snapshots.
func (s *RedisRealtimeStore) SubscribeResults(ctx context.Context) (<-chan models.PollResultsSnapshot, func() error, error) {
	if s == nil || s.client == nil {
		return nil, nil, fmt.Errorf("redis not configured")
	}

	pubsub := s.client.Subscribe(ctx, s.pubSubChannel)
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, nil, err
	}

	out := make(chan models.PollResultsSnapshot, 128)
	go func() {
		defer close(out)
		msgCh := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				var snapshot models.PollResultsSnapshot
				if err := json.Unmarshal([]byte(msg.Payload), &snapshot); err == nil && snapshot.ShareID != "" {
					select {
					case out <- snapshot:
					default:
					}
				}
			}
		}
	}()

	return out, pubsub.Close, nil
}

func parseLuaCountPairs(pairs []any) (int64, map[string]int64) {
	rawMap := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		key, okK := pairs[i].(string)
		val, okV := pairs[i+1].(string)
		if okK && okV {
			rawMap[key] = val
		}
	}
	return parseRedisCountMap(rawMap)
}

func parseRedisCountMap(rawMap map[string]string) (int64, map[string]int64) {
	var total int64
	counts := make(map[string]int64, len(rawMap))
	for k, v := range rawMap {
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			continue
		}
		if k == "total" {
			total = parsed
		} else {
			counts[k] = parsed
		}
	}
	return total, counts
}

// RedisRevocationStore persists revoked JWT JTIs in Redis with an in-memory fallback.
type RedisRevocationStore struct {
	client   *redis.Client
	fallback *MemoryRevocationStore
}

// NewRedisRevocationStore creates a Redis-backed TokenRevocationStore with memory fallback.
func NewRedisRevocationStore(client *redis.Client) *RedisRevocationStore {
	return &RedisRevocationStore{
		client:   client,
		fallback: NewMemoryRevocationStore(),
	}
}

// Revoke stores the token JTI in Redis until its natural expiration (plus in-memory fallback).
func (s *RedisRevocationStore) Revoke(ctx context.Context, jti string, expiresAt time.Time) error {
	if jti == "" {
		return nil
	}
	_ = s.fallback.Revoke(ctx, jti, expiresAt)
	if s.client == nil {
		return nil
	}
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		ttl = time.Minute
	}
	return s.client.Set(ctx, fmt.Sprintf(redisRevokedKeyFmt, jti), "1", ttl).Err()
}

// IsRevoked reports whether a token JTI is revoked in either the local fallback or Redis.
func (s *RedisRevocationStore) IsRevoked(ctx context.Context, jti string) bool {
	if jti == "" {
		return false
	}
	if s.fallback.IsRevoked(ctx, jti) {
		return true
	}
	if s.client == nil {
		return false
	}
	exists, err := s.client.Exists(ctx, fmt.Sprintf(redisRevokedKeyFmt, jti)).Result()
	return err == nil && exists > 0
}

// HashParticipant produces a poll-scoped cryptographic participant digest.
// Scoped per pollId so two polls never correlate the same anonymous participant hash.
func HashParticipant(secret, pollID, voterToken string) string {
	sum := sha256.Sum256([]byte(pollID + ":" + voterToken + ":" + secret))
	return hex.EncodeToString(sum[:])
}
