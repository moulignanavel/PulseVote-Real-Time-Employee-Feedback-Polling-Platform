package handlers

import (
	"context"
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/config"
	"pulsevote/backend/repository"
	"pulsevote/backend/utils"
)

// HealthHandler serves service readiness and diagnostic status endpoints.
type HealthHandler struct {
	cfg            *config.Config
	startedAt      time.Time
	mongoConnected bool
	mongoPing      func(context.Context) error
	realtime       repository.RealtimeStore
}

// NewHealthHandler constructs a HealthHandler with runtime configuration.
func NewHealthHandler(cfg *config.Config, mongoConnected bool, realtime repository.RealtimeStore) *HealthHandler {
	return &HealthHandler{
		cfg:            cfg,
		startedAt:      time.Now().UTC(),
		mongoConnected: mongoConnected,
		realtime:       realtime,
	}
}

// NewLiveHealthHandler constructs a HealthHandler with an active MongoDB ping probe.
func NewLiveHealthHandler(
	cfg *config.Config,
	mongoConnected bool,
	mongoPing func(context.Context) error,
	realtime repository.RealtimeStore,
) *HealthHandler {
	h := NewHealthHandler(cfg, mongoConnected, realtime)
	h.mongoPing = mongoPing
	return h
}

// Check returns the service health payload for load balancers and the frontend status indicator.
func (h *HealthHandler) Check(c *gin.Context) {
	uptime := time.Since(h.startedAt).Round(time.Second).String()

	mongoStatus := "disconnected"
	if h.mongoPing != nil {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 1500*time.Millisecond)
		if err := h.mongoPing(pingCtx); err == nil {
			mongoStatus = "connected"
		}
		cancel()
	} else if h.mongoConnected {
		mongoStatus = "connected"
	}

	redisStatus := "disconnected"
	if h.realtime != nil && h.realtime.IsConnected(c.Request.Context()) {
		redisStatus = "connected"
	}

	payload := gin.H{
		"status":      "ok",
		"service":     h.cfg.AppName + " API",
		"environment": h.cfg.AppEnv,
		"version":     "0.3.0",
		"uptime":      uptime,
		"goVersion":   runtime.Version(),
		"integrations": gin.H{
			"mongodb":   mongoStatus,
			"redis":     redisStatus,
			"websocket": "active",
		},
	}

	utils.RespondSuccess(c, http.StatusOK, "PulseVote API is healthy", payload)
}
