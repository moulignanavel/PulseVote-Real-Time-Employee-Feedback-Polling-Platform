package config

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const defaultDevJWTSecret = "dev-only-change-before-production"

// Config holds the runtime configuration for the PulseVote backend server.
type Config struct {
	AppName              string
	AppEnv               string
	Port                 string
	CORSAllowedOrigins   []string
	MongoURI             string
	MongoDBName          string
	RedisURL             string
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	RedisPubSubChannel   string
	JWTSecret            string
	JWTExpiresIn         time.Duration
	CookieName           string
	CookieSecure         bool
	CookieSameSite       http.SameSite
	BcryptCost           int
	LoginRateLimitMax    int
	LoginRateLimitWindow time.Duration
	GoogleClientID       string
	GoogleClientSecret   string
	GoogleRedirectURL    string
	FrontendURL          string
}

// Load reads environment variables from .env files (when present) and system
// environment variables, applying safe local-development defaults.
func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	appEnv := getEnv("APP_ENV", "development")
	jwtSecret := getEnv("JWT_SECRET", defaultDevJWTSecret)

	if appEnv == "production" && (jwtSecret == "" || jwtSecret == defaultDevJWTSecret || len(jwtSecret) < 32) {
		log.Fatal("JWT_SECRET must be set to a strong secret (>= 32 chars) in production")
	}

	cookieSecure := getEnvBool("COOKIE_SECURE", appEnv == "production")
	cookieSameSite := ParseCookieSameSite(getEnv("COOKIE_SAME_SITE", "lax"), cookieSecure)

	return &Config{
		AppName:              getEnv("APP_NAME", "PulseVote"),
		AppEnv:               appEnv,
		Port:                 getEnv("PORT", "8080"),
		CORSAllowedOrigins:   parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		MongoURI:             getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName:          getEnv("MONGO_DB_NAME", "pulsevote"),
		RedisURL:             getEnv("REDIS_URL", ""),
		RedisAddr:            getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:        getEnv("REDIS_PASSWORD", ""),
		RedisDB:              getEnvInt("REDIS_DB", 0),
		RedisPubSubChannel:   getEnv("REDIS_PUBSUB_CHANNEL", "pulsevote:events"),
		JWTSecret:            jwtSecret,
		JWTExpiresIn:         getEnvDuration("JWT_EXPIRES_IN", 24*time.Hour),
		CookieName:           getEnv("AUTH_COOKIE_NAME", "pulsevote_session"),
		CookieSecure:         cookieSecure,
		CookieSameSite:       cookieSameSite,
		BcryptCost:           getEnvInt("BCRYPT_COST", 12),
		LoginRateLimitMax:    getEnvInt("LOGIN_RATE_LIMIT_MAX", 10),
		LoginRateLimitWindow: getEnvDuration("LOGIN_RATE_LIMIT_WINDOW", time.Minute),
		GoogleClientID:       getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:    getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback"),
		FrontendURL:          strings.TrimRight(getEnv("FRONTEND_URL", "http://localhost:5173"), "/"),
	}
}

// EffectiveSameSite returns the configured SameSite cookie mode, defaulting safely to Lax.
func (c *Config) EffectiveSameSite() http.SameSite {
	if c == nil || c.CookieSameSite == 0 {
		return http.SameSiteLaxMode
	}
	if c.CookieSameSite == http.SameSiteNoneMode && !c.CookieSecure {
		return http.SameSiteLaxMode
	}
	return c.CookieSameSite
}

// ParseCookieSameSite converts COOKIE_SAME_SITE string configuration into http.SameSite.
func ParseCookieSameSite(raw string, secure bool) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "none":
		if secure {
			return http.SameSiteNoneMode
		}
		log.Println("[PulseVote] WARNING: COOKIE_SAME_SITE=none requires COOKIE_SECURE=true; falling back to SameSite=Lax")
		return http.SameSiteLaxMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	if len(origins) == 0 {
		return []string{"http://localhost:5173"}
	}
	return origins
}
