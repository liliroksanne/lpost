// Package services implements OAuth2, JWT Bearer (static, HS256 signing, and login-refresh), Bearer, Basic, and API Key auth with smart TTL token caching and single-flight renewal.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lpost/internal/models"
)

const defaultAuthTokenTTL = time.Hour

type cachedToken struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	Margin       time.Duration
}

type authFlight struct {
	wg    sync.WaitGroup
	token string
	err   error
}

// AuthService resolves authentication headers/query params and caches OAuth2/JWT tokens per environment with automatic expiry validation and single-flight renewal.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AuthService struct {
	mu       sync.RWMutex
	cache    map[string]cachedToken
	flightMu sync.Mutex
	inFlight map[string]*authFlight
	client   *http.Client
	nowFn    func() time.Time
}

// NewAuthService creates a thread-safe AuthService with a bounded HTTP client for token exchanges.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewAuthService() *AuthService {
	return &AuthService{
		cache:    make(map[string]cachedToken),
		inFlight: make(map[string]*authFlight),
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
		nowFn: time.Now,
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

// SetNowFunc overrides the wall clock used for token expiration checks (useful for deterministic unit tests).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) SetNowFunc(fn func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn == nil {
		s.nowFn = time.Now
		return
	}
	s.nowFn = fn
}

func (s *AuthService) now() time.Time {
	s.mu.RLock()
	fn := s.nowFn
	s.mu.RUnlock()
	if fn != nil {
		return fn()
	}
	return time.Now()
}

// ClearTokenCache invalidates all cached OAuth2 and JWT tokens so the next call fetches fresh credentials.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) ClearTokenCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]cachedToken)
}

// InvalidateKey removes a single cached token entry (used on HTTP 401 auto-refresh).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) InvalidateKey(key string) {
	if strings.TrimSpace(key) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cache, key)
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
	_, _, _, err := s.ApplyAuthDetailed(auth, scopeKey, vars, headers, query)
	return err
}

// ApplyAuthDetailed resolves credentials, injects headers/query, and returns cache metadata for 401 auto-refresh and diagnostics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) ApplyAuthDetailed(
	auth models.AuthConfig,
	scopeKey string,
	vars map[string]string,
	headers map[string]string,
	query url.Values,
) (cacheKey string, fromCache bool, warnings []string, err error) {
	authType := strings.ToLower(strings.TrimSpace(auth.Type))
	switch authType {
	case "", "none":
		return "", false, nil, nil

	case "bearer":
		tok := strings.TrimSpace(InterpolateTemplate(auth.Token, vars))
		if tok == "" {
			return "", false, nil, errors.New("bearer token is empty")
		}
		if exp := decodeJWTExpiry(tok); !exp.IsZero() && s.now().After(exp) {
			warnings = append(warnings, fmt.Sprintf("El token Bearer JWT está expirado desde %s.", exp.Local().Format(time.RFC3339)))
		}
		headers["Authorization"] = "Bearer " + tok
		return "", false, warnings, nil

	case "basic":
		user := InterpolateTemplate(auth.Username, vars)
		pass := InterpolateTemplate(auth.Password, vars)
		encoded := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		headers["Authorization"] = "Basic " + encoded
		return "", false, nil, nil

	case "apikey":
		name := strings.TrimSpace(InterpolateTemplate(auth.APIKeyName, vars))
		val := InterpolateTemplate(auth.APIKeyValue, vars)
		if name == "" {
			return "", false, nil, errors.New("api key name is required")
		}
		if strings.EqualFold(auth.APIKeyLocation, "query") {
			query.Set(name, val)
		} else {
			headers[name] = val
		}
		return "", false, nil, nil

	case "jwt":
		tok, key, cached, jwtWarn, jwtErr := s.resolveJWT(auth, scopeKey, vars)
		if jwtErr != nil {
			return key, cached, jwtWarn, jwtErr
		}
		headers["Authorization"] = "Bearer " + tok
		return key, cached, jwtWarn, nil

	case "oauth2":
		tok, key, cached, oauthErr := s.resolveOAuth2(auth, scopeKey, vars)
		if oauthErr != nil {
			return key, cached, nil, oauthErr
		}
		headers["Authorization"] = "Bearer " + tok
		return key, cached, nil, nil

	default:
		return "", false, nil, fmt.Errorf("unsupported auth type %q", auth.Type)
	}
}

// singleFlightToken ensures concurrent requests sharing a cache key trigger only one token fetch on expiry or cache miss.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) singleFlightToken(cacheKey string, fetch func() (string, error)) (string, bool, error) {
	if cached, ok := s.getCached(cacheKey); ok {
		return cached, true, nil
	}

	s.flightMu.Lock()
	if flight, running := s.inFlight[cacheKey]; running {
		s.flightMu.Unlock()
		flight.wg.Wait()
		return flight.token, false, flight.err
	}
	// Double-check cache after acquiring flight lock in case another goroutine just populated it.
	if cached, ok := s.getCached(cacheKey); ok {
		s.flightMu.Unlock()
		return cached, true, nil
	}
	flight := &authFlight{}
	flight.wg.Add(1)
	s.inFlight[cacheKey] = flight
	s.flightMu.Unlock()

	tok, err := fetch()
	flight.token = tok
	flight.err = err
	flight.wg.Done()

	s.flightMu.Lock()
	delete(s.inFlight, cacheKey)
	s.flightMu.Unlock()

	return tok, false, err
}

// resolveJWT handles static JWTs, cached HS256 signing, or cached login-endpoint token acquisition/refresh.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) resolveJWT(auth models.AuthConfig, scopeKey string, vars map[string]string) (token string, cacheKey string, fromCache bool, warnings []string, err error) {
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
			return "", "", false, nil, errors.New("jwt static token is empty")
		}
		if exp := decodeJWTExpiry(tok); !exp.IsZero() && s.now().After(exp) {
			warnings = append(warnings, fmt.Sprintf("El token JWT estático está expirado desde %s.", exp.Local().Format(time.RFC3339)))
		}
		return tok, "", false, warnings, nil

	case "hs256":
		secret := InterpolateTemplate(auth.JWTSecret, vars)
		if secret == "" {
			return "", "", false, nil, errors.New("jwt hs256 signing secret is required")
		}
		claimsRaw := strings.TrimSpace(InterpolateTemplate(auth.JWTClaimsJSON, vars))
		ttlSec := auth.TokenTTLSeconds
		if ttlSec <= 0 {
			ttlSec = int64(defaultAuthTokenTTL.Seconds())
		}
		cacheKey = "jwt-hs256:" + scopeKey + ":" + shortHash(secret+"|"+claimsRaw+"|"+strconv.FormatInt(ttlSec, 10))
		tok, cached, sfErr := s.singleFlightToken(cacheKey, func() (string, error) {
			claims := map[string]any{}
			if claimsRaw != "" {
				if err := json.Unmarshal([]byte(claimsRaw), &claims); err != nil {
					return "", fmt.Errorf("parse jwt claims json: %w", err)
				}
			}
			now := s.now()
			nowUnix := now.Unix()
			if _, hasIat := claims["iat"]; !hasIat {
				claims["iat"] = nowUnix
			}
			var expAt time.Time
			if rawExp, hasExp := claims["exp"]; hasExp {
				if parsedExp, ok := parseNumericTimestamp(rawExp); ok {
					expAt = parsedExp
				}
			}
			if expAt.IsZero() {
				expAt = now.Add(time.Duration(ttlSec) * time.Second)
				claims["exp"] = expAt.Unix()
			}
			signed, err := SignHS256JWT(claims, secret)
			if err != nil {
				return "", err
			}
			s.putCached(cacheKey, signed, "", expAt, adaptiveRenewalMargin(expAt.Sub(now)))
			return signed, nil
		})
		return tok, cacheKey, cached, nil, sfErr

	case "login":
		loginURL := strings.TrimSpace(InterpolateTemplate(auth.JWTLoginURL, vars))
		if loginURL == "" {
			return "", "", false, nil, errors.New("jwt login url is required")
		}
		method := strings.ToUpper(strings.TrimSpace(auth.JWTLoginMethod))
		if method == "" {
			method = http.MethodPost
		}
		bodyStr := InterpolateTemplate(auth.JWTLoginBody, vars)
		tokenPath := strings.TrimSpace(auth.JWTTokenPath)
		if tokenPath == "" {
			tokenPath = "$.access_token"
		}

		cacheKey = "jwt-login:" + scopeKey + ":" + method + ":" + loginURL + ":" + tokenPath + ":" + shortHash(bodyStr)
		tok, cached, sfErr := s.singleFlightToken(cacheKey, func() (string, error) {
			req, err := http.NewRequest(method, loginURL, bytes.NewBufferString(bodyStr))
			if err != nil {
				return "", fmt.Errorf("build jwt login request: %w", err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")
			resp, err := s.client.Do(req)
			if err != nil {
				return "", fmt.Errorf("execute jwt login request: %w", err)
			}
			defer resp.Body.Close()
			rawResp, _ := io.ReadAll(resp.Body)
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return "", fmt.Errorf("jwt login endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawResp)))
			}

			tok, ok := ExtractJSONPathString(string(rawResp), tokenPath)
			if !ok || tok == "" {
				// Fallback to common $.token or $.data.token keys when default path misses.
				for _, fallbackPath := range []string{"$.token", "$.data.access_token", "$.data.token"} {
					if alt, altOk := ExtractJSONPathString(string(rawResp), fallbackPath); altOk && alt != "" {
						tok = alt
						ok = true
						break
					}
				}
				if !ok || tok == "" {
					return "", fmt.Errorf("jwt token not found at path %q", tokenPath)
				}
			}

			now := s.now()
			exp, margin := resolveTokenExpiry(tok, rawResp, auth.TokenTTLSeconds, now)
			s.putCached(cacheKey, tok, "", exp, margin)
			return tok, nil
		})
		return tok, cacheKey, cached, nil, sfErr

	default:
		return "", "", false, nil, fmt.Errorf("unsupported jwt mode %q", mode)
	}
}

// resolveOAuth2 fetches, validates expiry, and caches OAuth2 bearer tokens scoped per environment Base URL.
// Uses stored refresh_token automatically when available before falling back to the primary OAuth2 grant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) resolveOAuth2(auth models.AuthConfig, scopeKey string, vars map[string]string) (string, string, bool, error) {
	tokenURL := strings.TrimSpace(InterpolateTemplate(auth.OAuth2TokenURL, vars))
	if tokenURL == "" {
		return "", "", false, errors.New("oauth2 token url is required")
	}
	grantType := strings.TrimSpace(auth.OAuth2GrantType)
	if grantType == "" {
		grantType = "client_credentials"
	}

	clientID := InterpolateTemplate(auth.OAuth2ClientID, vars)
	clientSecret := InterpolateTemplate(auth.OAuth2ClientSecret, vars)
	scope := InterpolateTemplate(auth.OAuth2Scope, vars)
	username := InterpolateTemplate(auth.OAuth2Username, vars)
	password := InterpolateTemplate(auth.OAuth2Password, vars)
	explicitRefresh := InterpolateTemplate(auth.OAuth2RefreshToken, vars)

	credHash := shortHash(clientID + "|" + clientSecret + "|" + username + "|" + scope)
	cacheKey := fmt.Sprintf("oauth2:%s:%s:%s:%s", scopeKey, tokenURL, grantType, credHash)

	tok, cached, err := s.singleFlightToken(cacheKey, func() (string, error) {
		// If an expired cache entry saved a refresh_token, try silent refresh first before redoing the full grant.
		if savedRefresh := s.getStoredRefreshToken(cacheKey); savedRefresh != "" && grantType != "refresh_token" {
			if accessTok, nextRefresh, rawBody, rErr := s.exchangeOAuth2Token(
				tokenURL, "refresh_token", clientID, clientSecret, scope, "", "", savedRefresh,
			); rErr == nil && accessTok != "" {
				now := s.now()
				exp, margin := resolveTokenExpiry(accessTok, rawBody, auth.TokenTTLSeconds, now)
				if nextRefresh == "" {
					nextRefresh = savedRefresh
				}
				s.putCached(cacheKey, accessTok, nextRefresh, exp, margin)
				return accessTok, nil
			}
		}

		accessTok, nextRefresh, rawBody, exErr := s.exchangeOAuth2Token(
			tokenURL, grantType, clientID, clientSecret, scope, username, password, explicitRefresh,
		)
		if exErr != nil {
			return "", exErr
		}
		now := s.now()
		exp, margin := resolveTokenExpiry(accessTok, rawBody, auth.TokenTTLSeconds, now)
		s.putCached(cacheKey, accessTok, nextRefresh, exp, margin)
		return accessTok, nil
	})
	return tok, cacheKey, cached, err
}

// exchangeOAuth2Token executes one OAuth2 token endpoint POST and returns access_token, optional refresh_token, and raw JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) exchangeOAuth2Token(
	tokenURL, grantType, clientID, clientSecret, scope, username, password, refreshToken string,
) (string, string, []byte, error) {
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
		form.Set("username", username)
		form.Set("password", password)
	case "refresh_token":
		form.Set("refresh_token", refreshToken)
	}

	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", nil, fmt.Errorf("build oauth2 token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", "", nil, fmt.Errorf("execute oauth2 token request: %w", err)
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", rawBody, fmt.Errorf("oauth2 token endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawBody)))
	}

	var rawMap map[string]any
	if err := json.Unmarshal(rawBody, &rawMap); err != nil {
		return "", "", rawBody, fmt.Errorf("decode oauth2 token response: %w", err)
	}
	accessTok, _ := rawMap["access_token"].(string)
	accessTok = strings.TrimSpace(accessTok)
	if accessTok == "" {
		return "", "", rawBody, errors.New("oauth2 response missing access_token")
	}
	nextRefresh, _ := rawMap["refresh_token"].(string)
	return accessTok, strings.TrimSpace(nextRefresh), rawBody, nil
}

// resolveTokenExpiry determines token expiration from explicit TTL, JSON expires_in/expires_at, JWT exp claim, or 1h default.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func resolveTokenExpiry(token string, rawResp []byte, configuredTTLSeconds int64, now time.Time) (time.Time, time.Duration) {
	if configuredTTLSeconds > 0 {
		ttl := time.Duration(configuredTTLSeconds) * time.Second
		return now.Add(ttl), adaptiveRenewalMargin(ttl)
	}

	if exp, ok := extractResponseExpiry(rawResp, now); ok && exp.After(now) {
		return exp, adaptiveRenewalMargin(exp.Sub(now))
	}

	if jwtExp := decodeJWTExpiry(token); !jwtExp.IsZero() && jwtExp.After(now) {
		return jwtExp, adaptiveRenewalMargin(jwtExp.Sub(now))
	}

	return now.Add(defaultAuthTokenTTL), adaptiveRenewalMargin(defaultAuthTokenTTL)
}

// adaptiveRenewalMargin picks a 30s safety renewal buffer for normal tokens or 20% of TTL for short-lived tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func adaptiveRenewalMargin(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return 0
	}
	if ttl <= 60*time.Second {
		m := ttl / 5
		if m < time.Second {
			return 0
		}
		return m
	}
	return 30 * time.Second
}

// extractResponseExpiry reads expires_in / expiresIn / ttl / expires_at / expiresAt / exp from top-level or data.* JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func extractResponseExpiry(rawResp []byte, now time.Time) (time.Time, bool) {
	if len(rawResp) == 0 {
		return time.Time{}, false
	}
	var root map[string]any
	if err := json.Unmarshal(rawResp, &root); err != nil || root == nil {
		return time.Time{}, false
	}
	candidates := []map[string]any{root}
	if dataObj, ok := root["data"].(map[string]any); ok && dataObj != nil {
		candidates = append(candidates, dataObj)
	}

	for _, obj := range candidates {
		for _, key := range []string{"expires_in", "expiresIn", "expires_in_seconds", "ttl"} {
			if raw, exists := obj[key]; exists {
				if secs, ok := parsePositiveInt64(raw); ok && secs > 0 {
					return now.Add(time.Duration(secs) * time.Second), true
				}
			}
		}
		for _, key := range []string{"expires_at", "expiresAt", "exp", "expiration"} {
			if raw, exists := obj[key]; exists {
				if ts, ok := parseNumericTimestamp(raw); ok && ts.After(now) {
					return ts, true
				}
			}
		}
	}
	return time.Time{}, false
}

func parsePositiveInt64(v any) (int64, bool) {
	switch t := v.(type) {
	case float64:
		if t > 0 {
			return int64(t), true
		}
	case int64:
		if t > 0 {
			return t, true
		}
	case json.Number:
		if n, err := t.Int64(); err == nil && n > 0 {
			return n, true
		}
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64); err == nil && n > 0 {
			return n, true
		}
	}
	return 0, false
}

func parseNumericTimestamp(v any) (time.Time, bool) {
	if n, ok := parsePositiveInt64(v); ok {
		if n > 1_000_000_000_000 {
			return time.UnixMilli(n), true
		}
		if n > 1_000_000_000 {
			return time.Unix(n, 0), true
		}
	}
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t, true
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func shortHash(input string) string {
	sum := sha256.Sum256([]byte(input))
	return hex.EncodeToString(sum[:8])
}

// getCached returns a non-expired cached token respecting its adaptive renewal safety margin.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) getCached(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.cache[key]
	if !ok || entry.AccessToken == "" {
		return "", false
	}
	if !s.now().Add(entry.Margin).Before(entry.ExpiresAt) {
		return "", false
	}
	return entry.AccessToken, true
}

func (s *AuthService) getStoredRefreshToken(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache[key].RefreshToken
}

// putCached stores a token with its expiry timestamp, optional refresh token, and renewal margin.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *AuthService) putCached(key, token, refreshToken string, expiresAt time.Time, margin time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[key] = cachedToken{
		AccessToken:  token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		Margin:       margin,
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
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return time.Time{}
	}
	if rawExp, ok := payload["exp"]; ok {
		if ts, valid := parseNumericTimestamp(rawExp); valid {
			return ts
		}
	}
	return time.Time{}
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
