// Package services_test verifies smart token TTL caching, expiry auto-refresh, single-flight deduplication, and 401 retry across OAuth2 and JWT modes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestAuthTokenCachingHonorsOneHourTTLAndRefreshesAfterExpiry verifies OAuth2, JWT login, and HS256 reuse tokens until expiration and auto-refresh once expired.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestAuthTokenCachingHonorsOneHourTTLAndRefreshesAfterExpiry(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var clockMu sync.RWMutex
	getNow := func() time.Time {
		clockMu.RLock()
		defer clockMu.RUnlock()
		return now
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	var oauthHits int64
	var jwtLoginHits int64
	authSvc := services.NewAuthService()
	authSvc.SetNowFunc(getNow)
	authSvc.SetHTTPClient(&http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/oauth/token":
					n := atomic.AddInt64(&oauthHits, 1)
					_, _ = fmt.Fprintf(w, `{"access_token":"oauth-tok-%d","expires_in":"3600"}`, n)
				case "/jwt/login":
					n := atomic.AddInt64(&jwtLoginHits, 1)
					_, _ = fmt.Fprintf(w, `{"token":"opaque-jwt-%d","expiresIn":3600}`, n)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}),
		},
	})

	oauthCfg := models.AuthConfig{
		Type:               "oauth2",
		OAuth2GrantType:    "client_credentials",
		OAuth2TokenURL:     "https://auth.invalid/oauth/token",
		OAuth2ClientID:     "client-1",
		OAuth2ClientSecret: "secret-1",
	}

	// 1. Concurrent first calls (10 goroutines) must trigger ONLY 1 OAuth2 token fetch (single-flight).
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hdrs := map[string]string{}
			if err := authSvc.ApplyAuth(oauthCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
				t.Errorf("ApplyAuth oauth2 failed: %v", err)
			}
			if hdrs["Authorization"] != "Bearer oauth-tok-1" {
				t.Errorf("expected oauth-tok-1, got %q", hdrs["Authorization"])
			}
		}()
	}
	wg.Wait()
	if atomic.LoadInt64(&oauthHits) != 1 {
		t.Fatalf("expected 1 single-flight OAuth2 hit, got %d", oauthHits)
	}

	// 2. 45 minutes later: token is still valid -> MUST reuse cached token with 0 new hits.
	advance(45 * time.Minute)
	hdrs := map[string]string{}
	if err := authSvc.ApplyAuth(oauthCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if hdrs["Authorization"] != "Bearer oauth-tok-1" || atomic.LoadInt64(&oauthHits) != 1 {
		t.Fatalf("expected cached oauth-tok-1 after 45m, got %q hits=%d", hdrs["Authorization"], oauthHits)
	}

	// 3. 16 minutes later (total 61m > 1h): MUST auto-refresh to oauth-tok-2.
	advance(16 * time.Minute)
	hdrs = map[string]string{}
	if err := authSvc.ApplyAuth(oauthCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if hdrs["Authorization"] != "Bearer oauth-tok-2" || atomic.LoadInt64(&oauthHits) != 2 {
		t.Fatalf("expected refreshed oauth-tok-2 after 61m, got %q hits=%d", hdrs["Authorization"], oauthHits)
	}

	// 4. JWT Login returning opaque token + expiresIn: 3600 must cache for 1 hour and refresh after 1 hour.
	jwtLoginCfg := models.AuthConfig{
		Type:         "jwt",
		JWTMode:      "login",
		JWTLoginURL:  "https://auth.invalid/jwt/login",
		JWTLoginBody: `{"user":"qa"}`,
	}
	hdrs = map[string]string{}
	if err := authSvc.ApplyAuth(jwtLoginCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if hdrs["Authorization"] != "Bearer opaque-jwt-1" {
		t.Fatalf("expected opaque-jwt-1, got %q", hdrs["Authorization"])
	}
	advance(50 * time.Minute)
	hdrs = map[string]string{}
	if err := authSvc.ApplyAuth(jwtLoginCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if hdrs["Authorization"] != "Bearer opaque-jwt-1" || atomic.LoadInt64(&jwtLoginHits) != 1 {
		t.Fatalf("expected cached opaque-jwt-1 after 50m, got %q hits=%d", hdrs["Authorization"], jwtLoginHits)
	}
	advance(15 * time.Minute)
	hdrs = map[string]string{}
	if err := authSvc.ApplyAuth(jwtLoginCfg, "proj:https://api.invalid", nil, hdrs, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if hdrs["Authorization"] != "Bearer opaque-jwt-2" || atomic.LoadInt64(&jwtLoginHits) != 2 {
		t.Fatalf("expected refreshed opaque-jwt-2 after 65m, got %q hits=%d", hdrs["Authorization"], jwtLoginHits)
	}

	// 5. HS256 JWT must reuse signed token during TTL and re-sign after expiry.
	hsCfg := models.AuthConfig{
		Type:            "jwt",
		JWTMode:         "hs256",
		JWTSecret:       "super-secret",
		JWTClaimsJSON:   `{"sub":"qa"}`,
		TokenTTLSeconds: 3600,
	}
	h1 := map[string]string{}
	if err := authSvc.ApplyAuth(hsCfg, "proj:https://api.invalid", nil, h1, url.Values{}); err != nil {
		t.Fatal(err)
	}
	advance(30 * time.Minute)
	h2 := map[string]string{}
	if err := authSvc.ApplyAuth(hsCfg, "proj:https://api.invalid", nil, h2, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if h1["Authorization"] != h2["Authorization"] {
		t.Fatalf("expected HS256 JWT to stay cached for 30m")
	}
	advance(35 * time.Minute)
	h3 := map[string]string{}
	if err := authSvc.ApplyAuth(hsCfg, "proj:https://api.invalid", nil, h3, url.Values{}); err != nil {
		t.Fatal(err)
	}
	if h3["Authorization"] == h1["Authorization"] {
		t.Fatalf("expected HS256 JWT to re-sign after 65m expiry")
	}
}

// TestAPIServiceAutoRefreshesCachedTokenOn401 verifies an early-revoked cached token is transparently refreshed and retried once.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestAPIServiceAutoRefreshesCachedTokenOn401(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := repositories.NewProjectRepository(db.DB)
	apis := repositories.NewAPIRepository(db.DB)
	projectService := services.NewProjectService(projects, nil)
	authService := services.NewAuthService()
	apiService := services.NewAPIService(apis, projects, projectService, authService, nil)

	var tokenIssued int64
	var revokedFirst atomic.Bool
	transport := handlerRoundTripper{
		handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				n := atomic.AddInt64(&tokenIssued, 1)
				_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","expires_in":3600}`, n)
				return
			}
			authHdr := r.Header.Get("Authorization")
			if authHdr == "Bearer tok-1" && revokedFirst.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"revoked"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, `{"used":"%s"}`, authHdr)
		}),
	}
	httpClient := &http.Client{Transport: transport}
	authService.SetHTTPClient(httpClient)
	apiService.SetHTTPClient(httpClient)

	proj, err := projectService.CreateProject("Auto Refresh", "", "https://api.invalid")
	if err != nil {
		t.Fatal(err)
	}
	api, err := apiService.CreateAPI(proj.ID, "Protected", "", "GET", "/protected")
	if err != nil {
		t.Fatal(err)
	}
	api.Auth = models.AuthConfig{
		Type:               "oauth2",
		OAuth2GrantType:    "client_credentials",
		OAuth2TokenURL:     "https://api.invalid/oauth/token",
		OAuth2ClientID:     "cid",
		OAuth2ClientSecret: "sec",
	}
	if _, err := apiService.SaveAPI(*api); err != nil {
		t.Fatal(err)
	}

	// Call 1 populates cache with tok-1.
	rec1, err := apiService.ExecuteAPI(proj.ID, api.ID, "", "")
	if err != nil || rec1.StatusCode != 200 || atomic.LoadInt64(&tokenIssued) != 1 {
		t.Fatalf("first call failed: rec=%+v err=%v tokens=%d", rec1, err, tokenIssued)
	}

	// Simulate server revoking tok-1 early; Call 2 hits 401, auto-refreshes to tok-2, and retries transparently to 200.
	revokedFirst.Store(true)
	rec2, err := apiService.ExecuteAPI(proj.ID, api.ID, "", "")
	if err != nil || rec2.StatusCode != 200 || atomic.LoadInt64(&tokenIssued) != 2 {
		t.Fatalf("auto-refresh on 401 failed: rec=%+v err=%v tokens=%d", rec2, err, tokenIssued)
	}
	if rec2.ResponseBody != `{"used":"Bearer tok-2"}` {
		t.Fatalf("expected retry response with tok-2, got %s", rec2.ResponseBody)
	}
}
