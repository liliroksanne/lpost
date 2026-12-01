// Package services implements OAuth2, JWT Bearer (static, HS256 signing, and login-refresh), Bearer, Basic, and API Key auth.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"lpost/internal/models"
)

type cachedToken struct {
	AccessToken string
	ExpiresAt   time.Time
}

// AuthService resolves authentication headers/query params and caches OAuth2/JWT tokens per environment base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AuthService struct {
	mu     sync.RWMutex
	cache  map[string]cachedToken
	client *http.Client
}

// NewAuthService creates a thread-safe AuthService with a bounded HTTP client for token exchanges.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewAuthService() *AuthService {
	return &AuthService{
		cache: make(map[string]cachedToken),
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// SetHTTPClient overrides the HTTP client used for OAuth2 and JWT login token exchanges.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) SetHTTPClient(client *http.Client) {
	if client != nil {
		s.client = client
	}
}

// ClearTokenCache invalidates all cached OAuth2 and JWT login tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) ClearTokenCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]cachedToken)
}

// ApplyAuth resolves credentials and injects Authorization headers or API key query parameters into headers/query.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) ApplyAuth(
	auth models.AuthConfig,
	scopeKey string,
	vars map[string]string,
	headers map[string]string,
	query url.Values,
) error {
	authType := strings.ToLower(strings.TrimSpace(auth.Type))
	switch authType {
	case "", "none":
		return nil

	case "bearer":
		tok := InterpolateTemplate(auth.Token, vars)
		if tok == "" {
			return errors.New("bearer token is empty")
		}
		headers["Authorization"] = "Bearer " + tok
		return nil

	case "basic":
		user := InterpolateTemplate(auth.Username, vars)
		pass := InterpolateTemplate(auth.Password, vars)
		encoded := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		headers["Authorization"] = "Basic " + encoded
		return nil

	case "apikey":
		name := strings.TrimSpace(InterpolateTemplate(auth.APIKeyName, vars))
		val := InterpolateTemplate(auth.APIKeyValue, vars)
		if name == "" {
			return errors.New("api key name is required")
		}
		if strings.EqualFold(auth.APIKeyLocation, "query") {
			query.Set(name, val)
		} else {
			headers[name] = val
		}
		return nil

	case "jwt":
		tok, err := s.resolveJWT(auth, scopeKey, vars)
		if err != nil {
			return err
		}
		headers["Authorization"] = "Bearer " + tok
		return nil

	case "oauth2":
		tok, err := s.resolveOAuth2(auth, scopeKey, vars)
		if err != nil {
			return err
		}
		headers["Authorization"] = "Bearer " + tok
		return nil

	default:
		return fmt.Errorf("unsupported auth type %q", auth.Type)
	}
}

// resolveJWT handles static JWTs, HS256 signing, or automatic login-endpoint token acquisition/refresh.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) resolveJWT(auth models.AuthConfig, scopeKey string, vars map[string]string) (string, error) {
	mode := strings.ToLower(strings.TrimSpace(auth.JWTMode))
	if mode == "" {
		if strings.TrimSpace(auth.JWTLoginURL) != "" {
			mode = "login"
		} else if strings.TrimSpace(auth.JWTSecret) != "" {
			mode = "hs256"
		} else {
			mode = "static"
		}
	}

	switch mode {
	case "static":
		tok := strings.TrimSpace(InterpolateTemplate(auth.Token, vars))
		if tok == "" {
			return "", errors.New("jwt static token is empty")
		}
		return tok, nil

	case "hs256":
		secret := InterpolateTemplate(auth.JWTSecret, vars)
		if secret == "" {
			return "", errors.New("jwt hs256 signing secret is required")
		}
		claimsRaw := strings.TrimSpace(InterpolateTemplate(auth.JWTClaimsJSON, vars))
		claims := map[string]any{}
		if claimsRaw != "" {
			if err := json.Unmarshal([]byte(claimsRaw), &claims); err != nil {
				return "", fmt.Errorf("parse jwt claims json: %w", err)
			}
		}
		now := time.Now().Unix()
		if _, hasIat := claims["iat"]; !hasIat {
			claims["iat"] = now
		}
		if _, hasExp := claims["exp"]; !hasExp {
			claims["exp"] = now + 3600
		}
		return SignHS256JWT(claims, secret)

	case "login":
		cacheKey := "jwt:" + scopeKey + ":" + auth.JWTLoginURL
		if cached, ok := s.getCached(cacheKey); ok {
			return cached, nil
		}
		loginURL := strings.TrimSpace(InterpolateTemplate(auth.JWTLoginURL, vars))
		if loginURL == "" {
			return "", errors.New("jwt login url is required")
		}
		method := strings.ToUpper(strings.TrimSpace(auth.JWTLoginMethod))
		if method == "" {
			method = http.MethodPost
		}
		bodyStr := InterpolateTemplate(auth.JWTLoginBody, vars)
		req, err := http.NewRequest(method, loginURL, bytes.NewBufferString(bodyStr))
		if err != nil {
			return "", fmt.Errorf("build jwt login request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.client.Do(req)
		if err != nil {
			return "", fmt.Errorf("execute jwt login request: %w", err)
		}
		defer resp.Body.Close()
		rawResp, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", fmt.Errorf("jwt login endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawResp)))
		}

		tokenPath := strings.TrimSpace(auth.JWTTokenPath)
		if tokenPath == "" {
			tokenPath = "$.access_token"
		}
		tok, ok := ExtractJSONPathString(string(rawResp), tokenPath)
		if !ok || tok == "" {
			// Fallback to common $.token key when default path misses.
			if alt, altOk := ExtractJSONPathString(string(rawResp), "$.token"); altOk && alt != "" {
				tok = alt
			} else {
				return "", fmt.Errorf("jwt token not found at path %q", tokenPath)
			}
		}

		exp := decodeJWTExpiry(tok)
		if exp.IsZero() {
			exp = time.Now().Add(15 * time.Minute)
		}
		s.putCached(cacheKey, tok, exp)
		return tok, nil

	default:
		return "", fmt.Errorf("unsupported jwt mode %q", mode)
	}
}

// resolveOAuth2 fetches and caches OAuth2 bearer tokens scoped per environment Base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) resolveOAuth2(auth models.AuthConfig, scopeKey string, vars map[string]string) (string, error) {
	tokenURL := strings.TrimSpace(InterpolateTemplate(auth.OAuth2TokenURL, vars))
	if tokenURL == "" {
		return "", errors.New("oauth2 token url is required")
	}
	grantType := strings.TrimSpace(auth.OAuth2GrantType)
	if grantType == "" {
		grantType = "client_credentials"
	}

	clientID := InterpolateTemplate(auth.OAuth2ClientID, vars)
	clientSecret := InterpolateTemplate(auth.OAuth2ClientSecret, vars)
	scope := InterpolateTemplate(auth.OAuth2Scope, vars)

	cacheKey := fmt.Sprintf("oauth2:%s:%s:%s:%s:%s", scopeKey, tokenURL, grantType, clientID, scope)
	if cached, ok := s.getCached(cacheKey); ok {
		return cached, nil
	}

	form := url.Values{}
	form.Set("grant_type", grantType)
	if clientID != "" {
		form.Set("client_id", clientID)
	}
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	if scope != "" {
		form.Set("scope", scope)
	}
	switch grantType {
	case "password":
		form.Set("username", InterpolateTemplate(auth.OAuth2Username, vars))
		form.Set("password", InterpolateTemplate(auth.OAuth2Password, vars))
	case "refresh_token":
		form.Set("refresh_token", InterpolateTemplate(auth.OAuth2RefreshToken, vars))
	}

	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("build oauth2 token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute oauth2 token request: %w", err)
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("oauth2 token endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawBody)))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(rawBody, &tokenResp); err != nil {
		return "", fmt.Errorf("decode oauth2 token response: %w", err)
	}
	if strings.TrimSpace(tokenResp.AccessToken) == "" {
		return "", errors.New("oauth2 response missing access_token")
	}

	ttl := time.Duration(tokenResp.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	s.putCached(cacheKey, tokenResp.AccessToken, time.Now().Add(ttl))
	return tokenResp.AccessToken, nil
}

// getCached returns a non-expired cached token with a 30-second renewal safety margin.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) getCached(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.cache[key]
	if !ok || time.Now().Add(30*time.Second).After(entry.ExpiresAt) {
		return "", false
	}
	return entry.AccessToken, true
}

// putCached stores a token with its expiry timestamp.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) putCached(key, token string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[key] = cachedToken{
		AccessToken: token,
		ExpiresAt:   expiresAt,
	}
}

// SignHS256JWT signs a standard RFC 7519 HS256 JWT token using Go stdlib cryptography.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func SignHS256JWT(claims map[string]any, secret string) (string, error) {
	headerBytes, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(headerBytes) + "." + enc.EncodeToString(payloadBytes)

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	sig := enc.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

// VerifyHS256JWT validates signature and expiration of an HS256 JWT token and returns its claims.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func VerifyHS256JWT(token, secret string) (map[string]any, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed jwt token")
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expectedSig), []byte(parts[2])) {
		return nil, errors.New("invalid jwt signature")
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode jwt payload: %w", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return nil, fmt.Errorf("parse jwt claims: %w", err)
	}
	if expVal, ok := claims["exp"].(float64); ok && expVal > 0 {
		if time.Now().Unix() > int64(expVal) {
			return nil, errors.New("jwt token expired")
		}
	}
	return claims, nil
}

// scrubAuthSecrets clears secret credentials from an AuthConfig copy before cloud backup or export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func scrubAuthSecrets(auth models.AuthConfig) models.AuthConfig {
	auth.Token = ""
	auth.Password = ""
	auth.JWTSecret = ""
	auth.OAuth2ClientSecret = ""
	auth.OAuth2Password = ""
	auth.OAuth2RefreshToken = ""
	auth.APIKeyValue = ""
	return auth
}

// decodeJWTExpiry inspects an unverified JWT payload's exp claim to align local cache renewal.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func decodeJWTExpiry(token string) time.Time {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var payload struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.Exp <= 0 {
		return time.Time{}
	}
	return time.Unix(payload.Exp, 0)
}

// InterpolateTemplate replaces {{key}} placeholders using the provided variable dictionary.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func InterpolateTemplate(input string, vars map[string]string) string {
	out := input
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v)
	}
	return out
}
