package tests

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"pulsevote/backend/repository"
	"pulsevote/backend/routes"
	"pulsevote/backend/utils"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type testGoogleOIDCEnv struct {
	privateKey *rsa.PrivateKey
	kid        string
	clientID   string
	httpClient *http.Client
	baseURL    string
	nonceStore map[string]string
	tokenMode  map[string]string
}

func newTestGoogleOIDCEnv(t *testing.T, clientID string) *testGoogleOIDCEnv {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA test key: %v", err)
	}

	env := &testGoogleOIDCEnv{
		privateKey: privKey,
		kid:        "test-google-key-1",
		clientID:   clientID,
		baseURL:    "https://google-oidc.test",
		nonceStore: make(map[string]string),
		tokenMode:  make(map[string]string),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/certs", func(w http.ResponseWriter, r *http.Request) {
		pub := env.privateKey.PublicKey
		nB64 := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
		eB64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{
				{
					"kid": env.kid,
					"kty": "RSA",
					"alg": "RS256",
					"use": "sig",
					"n":   nB64,
					"e":   eB64,
				},
			},
		})
	})

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		code := r.FormValue("code")
		nonce := env.nonceStore[code]
		mode := env.tokenMode[code]

		idToken := env.signTestGoogleToken(t, mode, nonce)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id_token":   idToken,
			"token_type": "Bearer",
		})
	})

	env.httpClient = &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			return rec.Result(), nil
		}),
	}
	return env
}

func (e *testGoogleOIDCEnv) signTestGoogleToken(t *testing.T, mode, nonce string) string {
	t.Helper()

	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"iss":            "https://accounts.google.com",
		"aud":            e.clientID,
		"sub":            "google-sub-user-1",
		"email":          "maya.lin@gmail.com",
		"email_verified": true,
		"name":           "Maya Lin",
		"picture":        "https://lh3.googleusercontent.com/a/avatar",
		"nonce":          nonce,
		"iat":            now.Unix(),
		"exp":            now.Add(15 * time.Minute).Unix(),
	}

	switch mode {
	case "expired":
		claims["exp"] = now.Add(-10 * time.Minute).Unix()
	case "wrong_aud":
		claims["aud"] = "some-other-client-id"
	case "wrong_iss":
		claims["iss"] = "https://evil-issuer.example"
	case "unverified_email":
		claims["email_verified"] = false
	case "existing_local":
		claims["sub"] = "google-sub-linked-1"
		claims["email"] = "priya.nair@gmail.com"
		claims["name"] = "Priya Nair"
	case "tampered":
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = e.kid
		signed, _ := tok.SignedString(e.privateKey)
		return signed + "tampered"
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = e.kid
	signed, err := tok.SignedString(e.privateKey)
	if err != nil {
		t.Fatalf("failed to sign test Google ID token: %v", err)
	}
	return signed
}

func initiateGoogleFlow(t *testing.T, router *gin.Engine, nextQuery string) (*http.Cookie, string) {
	t.Helper()

	path := "/api/v1/auth/google"
	if nextQuery != "" {
		path += "?next=" + url.QueryEscape(nextQuery)
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect on /auth/google, got %d: %s", rec.Code, rec.Body.String())
	}

	location := rec.Header().Get("Location")
	parsedLoc, err := url.Parse(location)
	if err != nil {
		t.Fatalf("invalid redirect location %q: %v", location, err)
	}

	if parsedLoc.Query().Get("scope") != "openid email profile" {
		t.Fatalf("expected scopes 'openid email profile', got %q", parsedLoc.Query().Get("scope"))
	}

	state := parsedLoc.Query().Get("state")
	nonce := parsedLoc.Query().Get("nonce")
	if state == "" || nonce == "" {
		t.Fatalf("expected non-empty state and nonce in Google redirect URL")
	}

	stateCookie := findSessionCookie(rec, "pulsevote_oauth_state")
	if stateCookie == nil || !stateCookie.HttpOnly {
		t.Fatalf("expected HttpOnly pulsevote_oauth_state cookie")
	}

	return stateCookie, state + "|" + nonce
}

func TestGoogleOAuthUnconfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	cfg.FrontendURL = "http://localhost:5173"
	// No Google credentials configured
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       newMemoryUserRepo(),
		RevokedStore:   repository.NewMemoryRevocationStore(),
		MongoConnected: true,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect when Google OAuth is unconfigured, got %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "oauth_error=google_not_configured") {
		t.Fatalf("expected google_not_configured error redirect, got %q", loc)
	}
}

func TestGoogleOAuthAllScenarios(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig()
	cfg.GoogleClientID = "test-google-client-id.apps.googleusercontent.com"
	cfg.GoogleClientSecret = "test-google-client-secret"
	cfg.GoogleRedirectURL = "http://localhost:8080/api/v1/auth/google/callback"
	cfg.FrontendURL = "http://localhost:5173"

	oidcEnv := newTestGoogleOIDCEnv(t, cfg.GoogleClientID)
	googleClient := utils.NewGoogleOIDCClient(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL).
		WithEndpoints(oidcEnv.baseURL+"/auth", oidcEnv.baseURL+"/token", oidcEnv.baseURL+"/certs").
		WithHTTPClient(oidcEnv.httpClient)

	repo := newMemoryUserRepo()
	router := routes.SetupRouterWithDeps(routes.RouterDeps{
		Config:         cfg,
		UserRepo:       repo,
		RevokedStore:   repository.NewMemoryRevocationStore(),
		GoogleProvider: googleClient,
		MongoConnected: true,
	})

	// 1. New Google account registration & successful auth + open redirect prevention
	stateCookie, stateAndNonce := initiateGoogleFlow(t, router, "https://evil.com/phish")
	parts := strings.Split(stateAndNonce, "|")
	state, nonce := parts[0], parts[1]

	oidcEnv.nonceStore["code-new-user"] = nonce
	oidcEnv.tokenMode["code-new-user"] = "valid"

	cbReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-new-user&state="+url.QueryEscape(state), nil)
	cbReq.AddCookie(stateCookie)
	cbRec := httptest.NewRecorder()
	router.ServeHTTP(cbRec, cbReq)

	if cbRec.Code != http.StatusFound {
		t.Fatalf("expected 302 after successful Google callback, got %d", cbRec.Code)
	}
	// Must sanitize external open-redirect to /dashboard
	if loc := cbRec.Header().Get("Location"); loc != "http://localhost:5173/dashboard" {
		t.Fatalf("expected sanitized redirect to http://localhost:5173/dashboard, got %q", loc)
	}

	sessionCookie := findSessionCookie(cbRec, cfg.CookieName)
	if sessionCookie == nil || sessionCookie.Value == "" || !sessionCookie.HttpOnly {
		t.Fatalf("expected HttpOnly PulseVote session cookie after Google login")
	}

	// Verify /api/v1/auth/me works with the Google-issued PulseVote session cookie
	meRec := performJSONRequest(router, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessionCookie}, nil)
	if meRec.Code != http.StatusOK || !strings.Contains(meRec.Body.String(), "maya.lin@gmail.com") {
		t.Fatalf("expected 200 and Google user email from /auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}

	// Verify Google-only user has empty PasswordHash (never stores a fake Google password)
	storedGoogleUser, err := repo.FindByEmail(context.Background(), "maya.lin@gmail.com")
	if err != nil {
		t.Fatalf("expected Google user in repo, got %v", err)
	}
	if storedGoogleUser.PasswordHash != "" {
		t.Fatalf("expected empty PasswordHash for Google user, got non-empty hash")
	}

	// Attempting password login on Google-only account returns friendly 401
	pwAttempt := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "maya.lin@gmail.com",
		"password": "AnyPassword123!",
	}, nil, nil)
	if pwAttempt.Code != http.StatusUnauthorized || !strings.Contains(pwAttempt.Body.String(), "Continue with Google") {
		t.Fatalf("expected friendly Google Sign-In prompt on password attempt, got %d: %s", pwAttempt.Code, pwAttempt.Body.String())
	}

	// 2. Duplicate account prevention (signing in again with same Google account reuses 1 user)
	stateCookie2, sn2 := initiateGoogleFlow(t, router, "/polls")
	p2 := strings.Split(sn2, "|")
	oidcEnv.nonceStore["code-repeat"] = p2[1]
	oidcEnv.tokenMode["code-repeat"] = "valid"

	cbReq2 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-repeat&state="+url.QueryEscape(p2[0]), nil)
	cbReq2.AddCookie(stateCookie2)
	cbRec2 := httptest.NewRecorder()
	router.ServeHTTP(cbRec2, cbReq2)
	if cbRec2.Header().Get("Location") != "http://localhost:5173/polls" {
		t.Fatalf("expected redirect to /polls, got %q", cbRec2.Header().Get("Location"))
	}
	if len(repo.byID) != 1 {
		t.Fatalf("expected duplicate prevention (1 user in repo), got %d users", len(repo.byID))
	}

	// 3. Existing email account linking (register local user, then login with verified Google email)
	localReg := performJSONRequest(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullName":      "Priya Nair",
		"workspaceName": "Acme Engineering",
		"email":         "priya.nair@gmail.com",
		"password":      "PriyaPass123!",
	}, nil, nil)
	if localReg.Code != http.StatusCreated {
		t.Fatalf("failed to register local user for linking test: %d", localReg.Code)
	}
	localBefore, _ := repo.FindByEmail(context.Background(), "priya.nair@gmail.com")

	stateCookie3, sn3 := initiateGoogleFlow(t, router, "/dashboard")
	p3 := strings.Split(sn3, "|")
	oidcEnv.nonceStore["code-link"] = p3[1]
	oidcEnv.tokenMode["code-link"] = "existing_local"

	linkReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-link&state="+url.QueryEscape(p3[0]), nil)
	linkReq.AddCookie(stateCookie3)
	linkRec := httptest.NewRecorder()
	router.ServeHTTP(linkRec, linkReq)
	if linkRec.Header().Get("Location") != "http://localhost:5173/dashboard" {
		t.Fatalf("expected dashboard redirect after account linking, got %q", linkRec.Header().Get("Location"))
	}
	linkedAfter, _ := repo.FindByEmail(context.Background(), "priya.nair@gmail.com")
	if linkedAfter.ID.Hex() != localBefore.ID.Hex() || linkedAfter.GoogleID != "google-sub-linked-1" || linkedAfter.AuthProvider != "local+google" {
		t.Fatalf("expected existing local account to be linked cleanly without creating duplicate")
	}
	if len(repo.byID) != 2 {
		t.Fatalf("expected 2 total users after linking existing account, got %d", len(repo.byID))
	}

	// 4. Invalid OAuth state
	badStateReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-new-user&state=forged-state", nil)
	badStateReq.AddCookie(stateCookie)
	badStateRec := httptest.NewRecorder()
	router.ServeHTTP(badStateRec, badStateReq)
	if loc := badStateRec.Header().Get("Location"); !strings.Contains(loc, "oauth_error=invalid_state") {
		t.Fatalf("expected invalid_state redirect, got %q", loc)
	}

	// 5. Failed or cancelled OAuth flow
	cancelReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?error=access_denied", nil)
	cancelRec := httptest.NewRecorder()
	router.ServeHTTP(cancelRec, cancelReq)
	if loc := cancelRec.Header().Get("Location"); !strings.Contains(loc, "oauth_error=cancelled") {
		t.Fatalf("expected cancelled redirect, got %q", loc)
	}

	// 6. Expired Google ID token
	scExp, snExp := initiateGoogleFlow(t, router, "/dashboard")
	pExp := strings.Split(snExp, "|")
	oidcEnv.nonceStore["code-expired"] = pExp[1]
	oidcEnv.tokenMode["code-expired"] = "expired"
	expReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=code-expired&state="+url.QueryEscape(pExp[0]), nil)
	expReq.AddCookie(scExp)
	expRec := httptest.NewRecorder()
	router.ServeHTTP(expRec, expReq)
	if loc := expRec.Header().Get("Location"); !strings.Contains(loc, "oauth_error=expired_token") {
		t.Fatalf("expected expired_token redirect, got %q", loc)
	}

	// 7. Invalid Google ID token cases (tampered signature, wrong aud, wrong iss, unverified email)
	invalidCases := []struct {
		mode          string
		expectedError string
	}{
		{"tampered", "invalid_token"},
		{"wrong_aud", "invalid_token"},
		{"wrong_iss", "invalid_token"},
		{"unverified_email", "unverified_email"},
	}

	for _, tc := range invalidCases {
		scBad, snBad := initiateGoogleFlow(t, router, "/dashboard")
		pBad := strings.Split(snBad, "|")
		code := "code-" + tc.mode
		oidcEnv.nonceStore[code] = pBad[1]
		oidcEnv.tokenMode[code] = tc.mode

		badReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code="+code+"&state="+url.QueryEscape(pBad[0]), nil)
		badReq.AddCookie(scBad)
		badRec := httptest.NewRecorder()
		router.ServeHTTP(badRec, badReq)
		if loc := badRec.Header().Get("Location"); !strings.Contains(loc, "oauth_error="+tc.expectedError) {
			t.Fatalf("mode %s expected oauth_error=%s, got %q", tc.mode, tc.expectedError, loc)
		}
	}
}
