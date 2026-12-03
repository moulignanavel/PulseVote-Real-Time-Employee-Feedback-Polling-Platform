package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/repository"
	"pulsevote/backend/utils"
)

const (
	ContextUserIDKey    = "userID"
	ContextUserEmailKey = "userEmail"
	ContextUserRoleKey  = "userRole"
	ContextTokenJTIKey  = "tokenJTI"
	ContextTokenExpKey  = "tokenExpiresAt"
)

// ExtractToken retrieves the JWT from the HttpOnly session cookie first, or falls back
// to the Authorization Bearer header for API clients and automated tests.
func ExtractToken(c *gin.Context, cookieName string) string {
	if cookieName != "" {
		if cookieVal, err := c.Cookie(cookieName); err == nil && strings.TrimSpace(cookieVal) != "" {
			return strings.TrimSpace(cookieVal)
		}
	}

	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

// RequireAuth validates the JWT signature, algorithm, expiration, and revocation status.
func RequireAuth(
	jwtManager *utils.JWTManager,
	revoked repository.TokenRevocationStore,
	cookieName string,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := ExtractToken(c, cookieName)
		if tokenString == "" {
			utils.RespondError(c, http.StatusUnauthorized, "Authentication required", "unauthorized")
			c.Abort()
			return
		}

		claims, err := jwtManager.VerifyToken(tokenString)
		if err != nil {
			msg := "Invalid authentication session"
			if errors.Is(err, utils.ErrExpiredToken) {
				msg = "Your session has expired. Please sign in again."
			}
			utils.RespondError(c, http.StatusUnauthorized, msg, "unauthorized")
			c.Abort()
			return
		}

		if revoked != nil && revoked.IsRevoked(c.Request.Context(), claims.ID) {
			utils.RespondError(c, http.StatusUnauthorized, "Session has been signed out", "session_revoked")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.Subject)
		c.Set(ContextUserEmailKey, claims.Email)
		c.Set(ContextUserRoleKey, claims.Role)
		c.Set(ContextTokenJTIKey, claims.ID)
		if claims.ExpiresAt != nil {
			c.Set(ContextTokenExpKey, claims.ExpiresAt.Time)
		}

		c.Next()
	}
}
