package utils

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultGoogleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultGoogleTokenURL = "https://oauth2.googleapis.com/token"
	defaultGoogleJWKSURL  = "https://www.googleapis.com/oauth2/v3/certs"
)

var (
	ErrGoogleNotConfigured    = errors.New("google oauth is not configured")
	ErrInvalidGoogleToken     = errors.New("invalid google id token")
	ErrExpiredGoogleToken     = errors.New("google id token has expired")
	ErrUnverifiedGoogleEmail  = errors.New("google account email is not verified")
	ErrInvalidOAuthState      = errors.New("invalid or expired oauth state")
	ErrGoogleCodeExchangeFail = errors.New("failed to exchange google authorization code")
)

// GoogleUserInfo represents the verified identity extracted from Google's OIDC ID token.
type GoogleUserInfo struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string
}

// GoogleOAuthProvider abstracts Google OAuth URL building, code exchange, and ID token verification.
type GoogleOAuthProvider interface {
	IsConfigured() bool
	BuildAuthURL(state, nonce string) string
	ExchangeAndVerify(ctx context.Context, code, expectedNonce string) (*GoogleUserInfo, error)
}

type googleIDTokenClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Nonce         string `json:"nonce"`
	jwt.RegisteredClaims
}

type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// GoogleOIDCClient implements official Google OAuth 2.0 code exchange and RS256 JWKS verification.
type GoogleOIDCClient struct {
	clientID     string
	clientSecret string
	redirectURL  string
	authURL      string
	tokenURL     string
	jwksURL      string
	httpClient   *http.Client

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	keysUntil time.Time
}

// NewGoogleOIDCClient constructs a GoogleOIDCClient using application config.
func NewGoogleOIDCClient(clientID, clientSecret, redirectURL string) *GoogleOIDCClient {
	return &GoogleOIDCClient{
		clientID:     strings.TrimSpace(clientID),
		clientSecret: strings.TrimSpace(clientSecret),
		redirectURL:  strings.TrimSpace(redirectURL),
		authURL:      defaultGoogleAuthURL,
		tokenURL:     defaultGoogleTokenURL,
		jwksURL:      defaultGoogleJWKSURL,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		keys:         make(map[string]*rsa.PublicKey),
	}
}

// WithEndpoints overrides Google OAuth endpoints (used by automated tests).
func (g *GoogleOIDCClient) WithEndpoints(authURL, tokenURL, jwksURL string) *GoogleOIDCClient {
	if authURL != "" {
		g.authURL = authURL
	}
	if tokenURL != "" {
		g.tokenURL = tokenURL
	}
	if jwksURL != "" {
		g.jwksURL = jwksURL
	}
	return g
}

// WithHTTPClient overrides the HTTP client used for Google token exchange and JWKS retrieval.
func (g *GoogleOIDCClient) WithHTTPClient(client *http.Client) *GoogleOIDCClient {
	if client != nil {
		g.httpClient = client
	}
	return g
}

// IsConfigured reports whether Google OAuth credentials are present.
func (g *GoogleOIDCClient) IsConfigured() bool {
	return g.clientID != "" && g.clientSecret != "" && g.redirectURL != ""
}

// BuildAuthURL constructs Google's OAuth 2.0 authorization URL with strictly openid, email, and profile scopes.
func (g *GoogleOIDCClient) BuildAuthURL(state, nonce string) string {
	params := url.Values{}
	params.Set("client_id", g.clientID)
	params.Set("redirect_uri", g.redirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("state", state)
	params.Set("nonce", nonce)
	params.Set("access_type", "online")
	params.Set("prompt", "select_account")
	return g.authURL + "?" + params.Encode()
}

// ExchangeAndVerify exchanges an authorization code with Google and cryptographically verifies the returned ID token.
func (g *GoogleOIDCClient) ExchangeAndVerify(ctx context.Context, code, expectedNonce string) (*GoogleUserInfo, error) {
	if !g.IsConfigured() {
		return nil, ErrGoogleNotConfigured
	}
	if strings.TrimSpace(code) == "" {
		return nil, ErrGoogleCodeExchangeFail
	}

	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", g.clientID)
	form.Set("client_secret", g.clientSecret)
	form.Set("redirect_uri", g.redirectURL)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, ErrGoogleCodeExchangeFail
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, ErrGoogleCodeExchangeFail
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrGoogleCodeExchangeFail
	}

	var tokenPayload struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenPayload); err != nil || tokenPayload.IDToken == "" {
		return nil, ErrInvalidGoogleToken
	}

	return g.VerifyIDToken(ctx, tokenPayload.IDToken, expectedNonce)
}

// VerifyIDToken validates Google's RS256 signature via JWKS, issuer, audience, expiration, nonce, and verified email.
func (g *GoogleOIDCClient) VerifyIDToken(ctx context.Context, rawIDToken, expectedNonce string) (*GoogleUserInfo, error) {
	claims := &googleIDTokenClaims{}

	parsed, err := jwt.ParseWithClaims(
		rawIDToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok || token.Method.Alg() != jwt.SigningMethodRS256.Alg() {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			kid, _ := token.Header["kid"].(string)
			if kid == "" {
				return nil, errors.New("missing kid header")
			}
			return g.getPublicKey(ctx, kid)
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithAudience(g.clientID),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredGoogleToken
		}
		return nil, ErrInvalidGoogleToken
	}
	if !parsed.Valid {
		return nil, ErrInvalidGoogleToken
	}

	if claims.Issuer != "https://accounts.google.com" && claims.Issuer != "accounts.google.com" {
		return nil, ErrInvalidGoogleToken
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return nil, ErrInvalidGoogleToken
	}
	if expectedNonce != "" && claims.Nonce != expectedNonce {
		return nil, ErrInvalidGoogleToken
	}
	if !claims.EmailVerified {
		return nil, ErrUnverifiedGoogleEmail
	}

	normalizedEmail, err := ValidateEmail(claims.Email)
	if err != nil {
		return nil, ErrInvalidGoogleToken
	}

	return &GoogleUserInfo{
		Subject:       claims.Subject,
		Email:         normalizedEmail,
		EmailVerified: claims.EmailVerified,
		Name:          strings.TrimSpace(claims.Name),
		Picture:       strings.TrimSpace(claims.Picture),
	}, nil
}

func (g *GoogleOIDCClient) getPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	g.mu.RLock()
	if time.Now().Before(g.keysUntil) {
		if key, ok := g.keys[kid]; ok {
			g.mu.RUnlock()
			return key, nil
		}
	}
	g.mu.RUnlock()

	if err := g.refreshJWKS(ctx); err != nil {
		return nil, err
	}

	g.mu.RLock()
	key, ok := g.keys[kid]
	g.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown google jwk kid: %s", kid)
	}
	return key, nil
}

func (g *GoogleOIDCClient) refreshJWKS(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks endpoint returned %d", resp.StatusCode)
	}

	var payload jwksResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return err
	}

	nextKeys := make(map[string]*rsa.PublicKey, len(payload.Keys))
	for _, k := range payload.Keys {
		if k.Kty != "RSA" || k.Kid == "" || k.N == "" || k.E == "" {
			continue
		}
		pubKey, err := parseRSAPublicKey(k.N, k.E)
		if err != nil {
			continue
		}
		nextKeys[k.Kid] = pubKey
	}

	if len(nextKeys) == 0 {
		return errors.New("no valid RSA keys returned from google jwks")
	}

	g.mu.Lock()
	g.keys = nextKeys
	g.keysUntil = time.Now().Add(time.Hour)
	g.mu.Unlock()
	return nil
}

func parseRSAPublicKey(nB64, eB64 string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nBytes)
	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}
	if e <= 0 {
		return nil, errors.New("invalid RSA exponent")
	}

	return &rsa.PublicKey{N: n, E: e}, nil
}

// OAuthStateData holds CSRF state, OIDC nonce, safe post-login redirect path, and expiry.
type OAuthStateData struct {
	State     string `json:"state"`
	Nonce     string `json:"nonce"`
	Next      string `json:"next"`
	ExpiresAt int64  `json:"exp"`
}

// CreateSignedOAuthState generates random state & nonce and signs the bundle with HMAC-SHA256.
func CreateSignedOAuthState(secret, nextPath string, ttl time.Duration) (stateToken string, signedCookie string, nonce string, err error) {
	stateToken, err = randomURLToken(24)
	if err != nil {
		return "", "", "", err
	}
	nonce, err = randomURLToken(24)
	if err != nil {
		return "", "", "", err
	}

	payload := OAuthStateData{
		State:     stateToken,
		Nonce:     nonce,
		Next:      SanitizeRedirectPath(nextPath),
		ExpiresAt: time.Now().UTC().Add(ttl).Unix(),
	}

	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return "", "", "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(rawJSON)
	sig := signHMAC(encodedPayload, secret)
	return stateToken, encodedPayload + "." + sig, nonce, nil
}

// VerifySignedOAuthState validates the HMAC signature, expiration, and double-submit state match.
func VerifySignedOAuthState(secret, signedCookie, queryState string) (*OAuthStateData, error) {
	if signedCookie == "" || queryState == "" {
		return nil, ErrInvalidOAuthState
	}

	parts := strings.Split(signedCookie, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidOAuthState
	}

	expectedSig := signHMAC(parts[0], secret)
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return nil, ErrInvalidOAuthState
	}

	rawJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidOAuthState
	}

	var data OAuthStateData
	if err := json.Unmarshal(rawJSON, &data); err != nil {
		return nil, ErrInvalidOAuthState
	}

	if time.Now().UTC().Unix() > data.ExpiresAt {
		return nil, ErrInvalidOAuthState
	}
	if !hmac.Equal([]byte(data.State), []byte(queryState)) {
		return nil, ErrInvalidOAuthState
	}

	data.Next = SanitizeRedirectPath(data.Next)
	return &data, nil
}

// SanitizeRedirectPath allows only internal relative paths (preventing open redirects).
func SanitizeRedirectPath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") {
		return "/dashboard"
	}
	if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/\\") {
		return "/dashboard"
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return "/dashboard"
	}
	return parsed.RequestURI()
}

func randomURLToken(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func signHMAC(data, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
