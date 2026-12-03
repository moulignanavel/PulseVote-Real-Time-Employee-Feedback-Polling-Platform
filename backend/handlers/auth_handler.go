package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/config"
	"pulsevote/backend/middleware"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/services"
	"pulsevote/backend/utils"
)

const oauthStateCookieName = "pulsevote_oauth_state"

// AuthHandler serves local email/password and Google OAuth authentication endpoints.
type AuthHandler struct {
	cfg     *config.Config
	auth    *services.AuthService
	jwt     *utils.JWTManager
	revoked repository.TokenRevocationStore
	google  utils.GoogleOAuthProvider
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(
	cfg *config.Config,
	auth *services.AuthService,
	jwtManager *utils.JWTManager,
	revoked repository.TokenRevocationStore,
	googleProvider utils.GoogleOAuthProvider,
) *AuthHandler {
	return &AuthHandler{
		cfg:     cfg,
		auth:    auth,
		jwt:     jwtManager,
		revoked: revoked,
		google:  googleProvider,
	}
}

// Providers reports which authentication providers are enabled in this environment.
func (h *AuthHandler) Providers(c *gin.Context) {
	googleEnabled := h.google != nil && h.google.IsConfigured()
	utils.RespondSuccess(c, http.StatusOK, "Authentication providers", gin.H{
		"email":  true,
		"google": googleEnabled,
	})
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "Invalid request payload", "bad_request")
		return
	}

	user, token, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		h.handleAuthError(c, err)
		return
	}

	h.setSessionCookie(c, token, int(h.jwt.TTL().Seconds()))
	utils.RespondSuccess(c, http.StatusCreated, "Account created successfully", gin.H{
		"user": user.ToResponse(),
	})
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "Invalid request payload", "bad_request")
		return
	}

	user, token, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		h.handleAuthError(c, err)
		return
	}

	h.setSessionCookie(c, token, int(h.jwt.TTL().Seconds()))
	utils.RespondSuccess(c, http.StatusOK, "Signed in successfully", gin.H{
		"user": user.ToResponse(),
	})
}

// GoogleLogin initiates the official Google OAuth 2.0 Authorization Code flow with CSRF state.
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.google == nil || !h.google.IsConfigured() {
		if wantsJSON(c) {
			utils.RespondError(
				c,
				http.StatusServiceUnavailable,
				"Google Sign-In is not configured. Set GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET in your environment.",
				"google_not_configured",
			)
			return
		}
		h.redirectWithOAuthError(c, "google_not_configured")
		return
	}

	stateToken, signedCookie, nonce, err := utils.CreateSignedOAuthState(
		h.cfg.JWTSecret,
		c.Query("next"),
		10*time.Minute,
	)
	if err != nil {
		h.redirectWithOAuthError(c, "oauth_failed")
		return
	}

	h.setOAuthStateCookie(c, signedCookie, 600)
	c.Redirect(http.StatusFound, h.google.BuildAuthURL(stateToken, nonce))
}

// GoogleCallback verifies OAuth state, exchanges the code, validates Google's RS256 ID token,
// links or registers the user, and issues PulseVote's HttpOnly session cookie.
func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	stateCookie, _ := c.Cookie(oauthStateCookieName)
	h.clearOAuthStateCookie(c)

	if h.google == nil || !h.google.IsConfigured() {
		h.redirectWithOAuthError(c, "google_not_configured")
		return
	}

	if oauthErr := strings.TrimSpace(c.Query("error")); oauthErr != "" {
		if oauthErr == "access_denied" {
			h.redirectWithOAuthError(c, "cancelled")
			return
		}
		h.redirectWithOAuthError(c, "oauth_failed")
		return
	}

	stateData, err := utils.VerifySignedOAuthState(h.cfg.JWTSecret, stateCookie, c.Query("state"))
	if err != nil {
		h.redirectWithOAuthError(c, "invalid_state")
		return
	}

	code := strings.TrimSpace(c.Query("code"))
	if code == "" {
		h.redirectWithOAuthError(c, "oauth_failed")
		return
	}

	googleUser, err := h.google.ExchangeAndVerify(c.Request.Context(), code, stateData.Nonce)
	if err != nil {
		switch {
		case errors.Is(err, utils.ErrExpiredGoogleToken):
			h.redirectWithOAuthError(c, "expired_token")
		case errors.Is(err, utils.ErrUnverifiedGoogleEmail):
			h.redirectWithOAuthError(c, "unverified_email")
		default:
			h.redirectWithOAuthError(c, "invalid_token")
		}
		return
	}

	_, token, err := h.auth.AuthenticateWithGoogle(c.Request.Context(), googleUser)
	if err != nil {
		if repository.IsDatabaseUnavailableError(err) {
			h.redirectWithOAuthError(c, "database_unavailable")
			return
		}
		h.redirectWithOAuthError(c, "oauth_failed")
		return
	}

	h.setSessionCookie(c, token, int(h.jwt.TTL().Seconds()))
	c.Redirect(http.StatusFound, h.cfg.FrontendURL+utils.SanitizeRedirectPath(stateData.Next))
}

// Me handles GET /api/v1/auth/me for authenticated requests.
func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	if userID == "" {
		utils.RespondError(c, http.StatusUnauthorized, "Authentication required", "unauthorized")
		return
	}

	user, err := h.auth.GetCurrentUser(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			utils.RespondError(c, http.StatusUnauthorized, "User account no longer exists", "unauthorized")
			return
		}
		h.handleAuthError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Authenticated user loaded", gin.H{
		"user": user.ToResponse(),
	})
}

// Logout handles POST /api/v1/auth/logout, clearing the HttpOnly cookie and revoking the token JTI.
func (h *AuthHandler) Logout(c *gin.Context) {
	tokenString := middleware.ExtractToken(c, h.cfg.CookieName)
	if tokenString != "" {
		if claims, err := h.jwt.VerifyToken(tokenString); err == nil {
			exp := time.Now().UTC().Add(h.jwt.TTL())
			if claims.ExpiresAt != nil {
				exp = claims.ExpiresAt.Time
			}
			_ = h.auth.Logout(c.Request.Context(), claims.ID, exp)
		}
	}

	h.clearSessionCookie(c)
	utils.RespondSuccess(c, http.StatusOK, "Signed out successfully", nil)
}

func (h *AuthHandler) handleAuthError(c *gin.Context, err error) {
	var valErr *utils.ValidationError
	switch {
	case errors.As(err, &valErr):
		utils.RespondError(c, http.StatusBadRequest, valErr.Message, "validation_error")
	case errors.Is(err, utils.ErrPasswordTooLong):
		utils.RespondError(c, http.StatusBadRequest, "Password must not exceed 72 characters", "validation_error")
	case errors.Is(err, repository.ErrEmailAlreadyExists):
		utils.RespondError(c, http.StatusConflict, "An account with this email already exists", "email_conflict")
	case errors.Is(err, services.ErrGoogleAccountRequiresUI):
		utils.RespondError(c, http.StatusUnauthorized, "This account uses Google Sign-In. Please click Continue with Google.", "google_auth_required")
	case errors.Is(err, services.ErrInvalidCredentials):
		utils.RespondError(c, http.StatusUnauthorized, "Invalid email or password", "invalid_credentials")
	case repository.IsDatabaseUnavailableError(err):
		utils.RespondError(c, http.StatusServiceUnavailable, "Database is currently unavailable. Please configure MongoDB and try again.", "database_unavailable")
	default:
		utils.RespondError(c, http.StatusInternalServerError, "Unable to process authentication request", "internal_error")
	}
}

func (h *AuthHandler) redirectWithOAuthError(c *gin.Context, code string) {
	target := h.cfg.FrontendURL + "/login?oauth_error=" + url.QueryEscape(code)
	c.Redirect(http.StatusFound, target)
}

func wantsJSON(c *gin.Context) bool {
	accept := c.GetHeader("Accept")
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  time.Now().UTC().Add(time.Duration(maxAge) * time.Second),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.EffectiveSameSite(),
	})
}

func (h *AuthHandler) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.EffectiveSameSite(),
	})
}

func (h *AuthHandler) setOAuthStateCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  time.Now().UTC().Add(time.Duration(maxAge) * time.Second),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearOAuthStateCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
