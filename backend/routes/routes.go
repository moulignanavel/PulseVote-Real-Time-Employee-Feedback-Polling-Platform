package routes

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/config"
	"pulsevote/backend/handlers"
	"pulsevote/backend/middleware"
	"pulsevote/backend/repository"
	"pulsevote/backend/services"
	"pulsevote/backend/utils"
	ws "pulsevote/backend/websocket"
)

// RouterDeps bundles injectable dependencies for the HTTP router.
type RouterDeps struct {
	Config         *config.Config
	UserRepo       repository.UserRepository
	PollRepo       repository.PollRepository
	VoteRepo       repository.VoteRepository
	RealtimeStore  repository.RealtimeStore
	Hub            *ws.Hub
	RevokedStore   repository.TokenRevocationStore
	GoogleProvider utils.GoogleOAuthProvider
	MongoConnected bool
	MongoPing      func(context.Context) error
}

// SetupRouter creates a Gin router with default dependencies (useful for basic health tests).
func SetupRouter(cfg *config.Config) *gin.Engine {
	return SetupRouterWithDeps(RouterDeps{
		Config:       cfg,
		RevokedStore: repository.NewMemoryRevocationStore(),
	})
}

// SetupRouterWithDeps creates and configures the Gin engine with middleware, REST routes, and WebSocket hub.
func SetupRouterWithDeps(deps RouterDeps) *gin.Engine {
	cfg := deps.Config
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	revokedStore := deps.RevokedStore
	if revokedStore == nil {
		revokedStore = repository.NewMemoryRevocationStore()
	}

	hub := deps.Hub
	if hub == nil {
		hub = ws.NewHub()
	}

	googleProvider := deps.GoogleProvider
	if googleProvider == nil {
		googleProvider = utils.NewGoogleOIDCClient(
			cfg.GoogleClientID,
			cfg.GoogleClientSecret,
			cfg.GoogleRedirectURL,
		)
	}

	router := gin.New()
	router.Use(
		gin.Logger(),
		gin.Recovery(),
		middleware.SecurityHeaders(),
		middleware.MaxBodySize(1<<20),
		middleware.NewCORS(cfg.CORSAllowedOrigins),
	)

	// Avoid trusting all proxies by default in production.
	_ = router.SetTrustedProxies(nil)

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn)
	authService := services.NewAuthService(deps.UserRepo, jwtManager, revokedStore, cfg.BcryptCost)
	pollService := services.NewPollServiceWithDeps(deps.PollRepo, deps.VoteRepo, deps.RealtimeStore)
	voteService := services.NewVoteService(
		deps.PollRepo,
		deps.VoteRepo,
		deps.RealtimeStore,
		hub.BroadcastUpdate,
		cfg.JWTSecret,
	)

	healthHandler := handlers.NewLiveHealthHandler(cfg, deps.MongoConnected, deps.MongoPing, deps.RealtimeStore)
	authHandler := handlers.NewAuthHandler(cfg, authService, jwtManager, revokedStore, googleProvider)
	pollHandler := handlers.NewPollHandler(pollService, voteService)
	voteHandler := handlers.NewVoteHandler(cfg, pollService, voteService, hub)

	authMiddleware := middleware.RequireAuth(jwtManager, revokedStore, cfg.CookieName)
	loginRateLimiter := middleware.NewRateLimiter(cfg.LoginRateLimitMax, cfg.LoginRateLimitWindow)
	voteRateLimiter := middleware.NewRateLimiterWithMessage(
		60,
		time.Minute,
		"Too many voting requests from this network. Please wait a moment and try again.",
	)

	// Root health and WebSocket endpoints.
	router.GET("/health", healthHandler.Check)
	router.GET("/ws/polls/:shareId", voteHandler.ServePollWS)

	// Versioned API routes used by the React frontend.
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)
		v1.GET("/ws/polls/:shareId", voteHandler.ServePollWS)

		auth := v1.Group("/auth")
		{
			auth.GET("/providers", authHandler.Providers)
			auth.POST("/register", loginRateLimiter.Middleware(), authHandler.Register)
			auth.POST("/login", loginRateLimiter.Middleware(), authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
			auth.GET("/me", authMiddleware, authHandler.Me)
			auth.GET("/google", authHandler.GoogleLogin)
			auth.GET("/google/callback", authHandler.GoogleCallback)
		}

		// Authenticated poll management endpoints.
		polls := v1.Group("/polls")
		polls.Use(authMiddleware)
		{
			polls.POST("", pollHandler.Create)
			polls.GET("", pollHandler.List)
			polls.GET("/stats", pollHandler.Stats)
			polls.GET("/:id", pollHandler.GetByID)
			polls.PUT("/:id", pollHandler.Update)
			polls.DELETE("/:id", pollHandler.Delete)
			polls.POST("/:id/close", pollHandler.Close)
			polls.POST("/:id/activate", pollHandler.Activate)
		}

		// Public poll sharing and voting endpoints (accessible without login).
		public := v1.Group("/public")
		{
			public.GET("/polls/:shareId", voteHandler.GetPublicPollWithResults)
			public.GET("/polls/:shareId/results", voteHandler.GetPublicPollResults)
			public.POST("/polls/:shareId/vote", voteRateLimiter.Middleware(), voteHandler.CastVote)
		}
	}

	return router
}
