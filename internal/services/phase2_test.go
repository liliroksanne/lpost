// Package services verifies Phase 2 HTTP execution, OAuth2/JWT auth, assertions, history, lpost.api upsert, and Postman v2.1 import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

type handlerRoundTripper struct {
	handler http.Handler
}

// RoundTrip dispatches HTTP requests directly to an in-memory http.Handler without opening TCP sockets.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (rt handlerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rt.handler.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

// TestPhase2ExecuteWithOAuth2AssertionsAndHistory exercises live HTTP execution, OAuth2 caching, assertions, and SQLite history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase2ExecuteWithOAuth2AssertionsAndHistory(t *testing.T) {
	var tokenCalls int32
	mockClient := &http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/oauth/token":
					atomic.AddInt32(&tokenCalls, 1)
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"access_token":"oauth-tok-123","expires_in":3600}`))
				case "/v1/payments/authorize":
					if r.Header.Get("Authorization") != "Bearer oauth-tok-123" {
						w.WriteHeader(http.StatusUnauthorized)
						_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
						return
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusCreated)
					_, _ = w.Write([]byte(`{"status":"APPROVED","data":{"cianctel":"CN-9988","amount":150}}`))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}),
		},
	}

	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	projRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	logger := services.NewLoggerService(tmp)
	projSvc := services.NewProjectService(projRepo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	authSvc := services.NewAuthService()
	authSvc.SetHTTPClient(mockClient)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, authSvc, logger)
	apiSvc.SetHTTPClient(mockClient)

	if _, err := projSvc.CreateProject("Pagos", "Payments project", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if _, err := projSvc.UpsertEnvironment("pagos", "QA Interno", "https://qa.pagos.internal", true); err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}

	api, err := apiSvc.CreateAPI("pagos", "Authorize Payment", "Payments", "POST", "/v1/payments/authorize")
	if err != nil {
		t.Fatalf("CreateAPI: %v", err)
	}
	api.RawBody = `{"amount":150,"currency":"MXN"}`
	api.Auth = models.AuthConfig{
		Type:               "oauth2",
		OAuth2GrantType:    "client_credentials",
		OAuth2TokenURL:     "{{baseUrl}}/oauth/token",
		OAuth2ClientID:     "client-1",
		OAuth2ClientSecret: "secret-1",
	}
	api.Assertions = []models.AssertionRule{
		{ID: "r1", Type: "status", Expected: "201", Enabled: true},
		{ID: "r2", Type: "json_equals", Path: "$.status", Expected: "APPROVED", Enabled: true},
		{ID: "r3", Type: "json_not_empty", Path: "$.data.cianctel", Enabled: true},
	}
	if _, err := apiSvc.SaveAPI(*api); err != nil {
		t.Fatalf("SaveAPI: %v", err)
	}

	rec1, err := apiSvc.ExecuteAPI("pagos", "authorize-payment", "", "")
	if err != nil {
		t.Fatalf("ExecuteAPI #1: %v", err)
	}
	if rec1.StatusCode != 201 || !rec1.AssertionsPass || len(rec1.Assertions) != 3 {
		t.Fatalf("unexpected execution record #1: %+v", rec1)
	}
	if rec1.RequestHeaders["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected redacted Authorization header in history; got %q", rec1.RequestHeaders["Authorization"])
	}

	// Second execution should reuse cached OAuth2 token for the same Base URL.
	if _, err := apiSvc.ExecuteAPI("pagos", "authorize-payment", "", ""); err != nil {
		t.Fatalf("ExecuteAPI #2: %v", err)
	}
	if gotCalls := atomic.LoadInt32(&tokenCalls); gotCalls != 1 {
		t.Fatalf("expected OAuth2 token endpoint to be called once (cached); got %d", gotCalls)
	}

	history, err := apiSvc.ListHistory("pagos", "authorize-payment", 10)
	if err != nil || len(history) != 2 {
		t.Fatalf("expected 2 history rows; got %d err=%v", len(history), err)
	}

	// Verify API export/import upsert & copy semantics.
	exportedAPI, err := apiSvc.ExportAPIJSON("pagos", "authorize-payment", true)
	if err != nil {
		t.Fatalf("ExportAPIJSON: %v", err)
	}
	if strings.Contains(exportedAPI, "secret-1") {
		t.Fatal("scrubSecrets=true must clear OAuth2ClientSecret")
	}
	upserted, err := apiSvc.ImportAPIJSON("pagos", exportedAPI, models.ImportModeUpsert)
	if err != nil || upserted.Action != "updated" {
		t.Fatalf("expected updated api import; got %+v err=%v", upserted, err)
	}
	copied, err := apiSvc.ImportAPIJSON("pagos", exportedAPI, models.ImportModeCopy)
	if err != nil || copied.Action != "copied" || copied.APIID != "authorize-payment-copy" {
		t.Fatalf("expected copied api import; got %+v err=%v", copied, err)
	}
}

// TestPhase2JWTAndPostmanImport verifies HS256 JWT signing, login refresh, and Postman v2.1 collection import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase2JWTAndPostmanImport(t *testing.T) {
	mockClient := &http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth/login":
					tok, _ := services.SignHS256JWT(map[string]any{"sub": "liliana", "exp": 4102444800}, "my-jwt-key")
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"token": tok}})
				case "/v1/me":
					if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"user":"liliana"}`))
				}
			}),
		},
	}

	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	projRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	logger := services.NewLoggerService(tmp)
	projSvc := services.NewProjectService(projRepo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	authSvc := services.NewAuthService()
	authSvc.SetHTTPClient(mockClient)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, authSvc, logger)
	apiSvc.SetHTTPClient(mockClient)

	postmanJSON := `{
		"info": { "name": "Demo Postman Suite", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json" },
		"item": [
			{
				"name": "Users",
				"item": [
					{
						"name": "Get Current User",
						"request": {
							"method": "GET",
							"header": [{ "key": "Accept", "value": "application/json" }],
							"url": { "raw": "{{baseUrl}}/v1/me?active=1", "path": ["v1", "me"], "query": [{ "key": "active", "value": "1" }] }
						}
					}
				]
			}
		]
	}`

	res, err := apiSvc.ImportPostmanCollection("", postmanJSON)
	if err != nil {
		t.Fatalf("ImportPostmanCollection: %v", err)
	}
	if res.ProjectID != "demo-postman-suite" || res.ImportedAPIs != 1 || res.APIIDs[0] != "get-current-user" {
		t.Fatalf("unexpected postman import result: %+v", res)
	}

	if _, err := projSvc.UpsertEnvironment("demo-postman-suite", "Local Test", "https://local.test", true); err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}

	api, err := apiSvc.GetAPI("demo-postman-suite", "get-current-user")
	if err != nil {
		t.Fatalf("GetAPI: %v", err)
	}
	if api.Folder != "Users" || api.Path != "/v1/me" {
		t.Fatalf("unexpected imported postman api: %+v", api)
	}

	api.Auth = models.AuthConfig{
		Type:           "jwt",
		JWTMode:        "login",
		JWTLoginURL:    "{{baseUrl}}/auth/login",
		JWTLoginMethod: "POST",
		JWTLoginBody:   `{"user":"liliana"}`,
		JWTTokenPath:   "$.data.token",
	}
	api.Assertions = []models.AssertionRule{
		{ID: "a1", Type: "status", Expected: "200", Enabled: true},
		{ID: "a2", Type: "json_equals", Path: "$.user", Expected: "liliana", Enabled: true},
	}
	if _, err := apiSvc.SaveAPI(*api); err != nil {
		t.Fatalf("SaveAPI: %v", err)
	}

	rec, err := apiSvc.ExecuteAPI("demo-postman-suite", "get-current-user", "", "")
	if err != nil {
		t.Fatalf("ExecuteAPI JWT login: %v", err)
	}
	if rec.StatusCode != 200 || !rec.AssertionsPass {
		t.Fatalf("expected 200 + passing assertions; got %+v", rec)
	}
}
