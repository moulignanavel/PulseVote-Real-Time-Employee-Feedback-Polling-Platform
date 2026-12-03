package cmd

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"pulsevote/backend/config"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
	ws "pulsevote/backend/websocket"
)

// Run bootstraps configuration, connects MongoDB & Redis, ensures indexes,
// starts the Redis Pub/Sub WebSocket subscriber, and runs the HTTP server with graceful shutdown.
func Run() {
	cfg := config.Load()

	var (
		mongoClient    *mongo.Client
		redisClient    *redis.Client
		userRepo       repository.UserRepository
		pollRepo       repository.PollRepository
		voteRepo       repository.VoteRepository
		realtimeStore  repository.RealtimeStore
		mongoConnected bool
	)

	dbCtx, dbCancel := context.WithTimeout(context.Background(), 30*time.Second)
	client, db, err := repository.ConnectMongo(dbCtx, cfg.MongoURI, cfg.MongoDBName)
	dbCancel()

	if err != nil {
		if cfg.AppEnv == "production" {
			log.Fatalf("[%s] failed to connect to MongoDB: %v", cfg.AppName, err)
		}
		log.Printf("[%s] WARNING: MongoDB unavailable (%v). Auth, Poll, and Vote endpoints will return 503 until MongoDB is running and MONGO_URI is configured.", cfg.AppName, err)
	} else {
		mongoClient = client
		mongoUserRepo := repository.NewMongoUserRepository(db)
		mongoPollRepo := repository.NewMongoPollRepository(db)
		mongoVoteRepo := repository.NewMongoVoteRepository(db)

		idxCtx, idxCancel := context.WithTimeout(context.Background(), 10*time.Second)
		if idxErr := mongoUserRepo.EnsureIndexes(idxCtx); idxErr != nil {
			idxCancel()
			log.Fatalf("[%s] failed to create MongoDB user indexes: %v", cfg.AppName, idxErr)
		}
		if idxErr := mongoPollRepo.EnsureIndexes(idxCtx); idxErr != nil {
			idxCancel()
			log.Fatalf("[%s] failed to create MongoDB poll indexes: %v", cfg.AppName, idxErr)
		}
		if idxErr := mongoVoteRepo.EnsureIndexes(idxCtx); idxErr != nil {
			idxCancel()
			log.Fatalf("[%s] failed to create MongoDB vote indexes: %v", cfg.AppName, idxErr)
		}
		idxCancel()

		userRepo = mongoUserRepo
		pollRepo = mongoPollRepo
		voteRepo = mongoVoteRepo
		mongoConnected = true
		log.Printf("[%s] MongoDB connected (db=%s) and user/poll/vote indexes verified", cfg.AppName, cfg.MongoDBName)
	}

	redisCtx, redisCancel := context.WithTimeout(context.Background(), 5*time.Second)
	rClient, rErr := repository.ConnectRedisWithURL(redisCtx, cfg.RedisURL, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	redisCancel()

	if rErr != nil {
		log.Printf("[%s] WARNING: Redis unavailable (%v). Falling back to MongoDB aggregation & local WebSocket broadcast until Redis is reachable.", cfg.AppName, rErr)
	} else {
		redisClient = rClient
		realtimeStore = repository.NewRedisRealtimeStore(redisClient, cfg.RedisPubSubChannel)
		log.Printf("[%s] Redis connected (%s) for atomic counters & Pub/Sub (%s)", cfg.AppName, cfg.RedisAddr, cfg.RedisPubSubChannel)
	}

	hub := ws.NewHub()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if realtimeStore != nil {
		go hub.StartRedisSubscriber(ctx, realtimeStore)
	}

	var revokedStore repository.TokenRevocationStore = repository.NewMemoryRevocationStore()
	if redisClient != nil {
		revokedStore = repository.NewRedisRevocationStore(redisClient)
	}

	var mongoPing func(context.Context) error
	if mongoClient != nil {
		mongoPing = func(pingCtx context.Context) error {
			return mongoClient.Ping(pingCtx, readpref.Primary())
		}
	}

	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       userRepo,
		PollRepo:       pollRepo,
		VoteRepo:       voteRepo,
		RealtimeStore:  realtimeStore,
		Hub:            hub,
		RevokedStore:   revokedStore,
		MongoConnected: mongoConnected,
		MongoPing:      mongoPing,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[%s] server listening on http://localhost:%s (env=%s)", cfg.AppName, cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed to start: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutdown signal received; draining active connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}

	if redisClient != nil {
		_ = redisClient.Close()
	}
	if mongoClient != nil {
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = mongoClient.Disconnect(disconnectCtx)
		disconnectCancel()
	}

	log.Println("server exited cleanly")
}
