package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/utils"
)

// RateLimiter enforces a sliding-window request limit per client IP.
type RateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
	message     string
	hits        map[string][]time.Time
}

// NewRateLimiter creates an in-memory IP-based sliding-window rate limiter for auth endpoints.
func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	return NewRateLimiterWithMessage(
		maxRequests,
		window,
		"Too many authentication attempts. Please wait a moment and try again.",
	)
}

// NewRateLimiterWithMessage creates an IP-based sliding-window rate limiter with a custom error message.
func NewRateLimiterWithMessage(maxRequests int, window time.Duration, message string) *RateLimiter {
	if maxRequests <= 0 {
		maxRequests = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	if message == "" {
		message = "Too many requests. Please wait a moment and try again."
	}
	return &RateLimiter{
		maxRequests: maxRequests,
		window:      window,
		message:     message,
		hits:        make(map[string][]time.Time),
	}
}

// Middleware rejects requests exceeding the configured rate limit with HTTP 429.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}

		now := time.Now()
		cutoff := now.Add(-rl.window)

		rl.mu.Lock()
		if len(rl.hits) > 1024 {
			for k, entries := range rl.hits {
				if len(entries) == 0 || !entries[len(entries)-1].After(cutoff) {
					delete(rl.hits, k)
				}
			}
		}

		timestamps := rl.hits[ip]
		valid := timestamps[:0]
		for _, ts := range timestamps {
			if ts.After(cutoff) {
				valid = append(valid, ts)
			}
		}

		if len(valid) >= rl.maxRequests {
			retryAfter := int(math.Ceil(valid[0].Add(rl.window).Sub(now).Seconds()))
			if retryAfter < 1 {
				retryAfter = 1
			}
			rl.hits[ip] = valid
			rl.mu.Unlock()

			c.Header("Retry-After", strconv.Itoa(retryAfter))
			utils.RespondError(
				c,
				http.StatusTooManyRequests,
				rl.message,
				"rate_limit_exceeded",
			)
			c.Abort()
			return
		}

		valid = append(valid, now)
		rl.hits[ip] = valid
		rl.mu.Unlock()

		c.Next()
	}
}
