// Package controllers verifies the Local JWT Server API authentication and protected workspace routes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"lpost/internal/controllers"
	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestLocalJWTServerAPI verifies /health, /auth/login JWT issuance, unauthorized rejection, and /api/v1/projects.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestLocalJWTServerAPI(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	logger := services.NewLoggerService(tmp)
	cryptoSvc := services.NewCryptoService(filepath.Join(tmp, "lpost.key"))
	cfgSvc := services.NewConfigService(filepath.Join(tmp, "config.enc"), cryptoSvc, logger)
	if _, err := cfgSvc.Initialize(models.BootstrapInput{
		Username:       "liliana",
		Password:       "secret123",
		DefaultBaseURL: "http://localhost:8080",
		ServerPort:     8787,
		Language:       "es",
	}); err != nil {
		t.Fatalf("Initialize config: %v", err)
	}

	repo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	flowRepo := repositories.NewFlowRepository(db.DB)
	stressRepo := repositories.NewStressRepository(db.DB)
	projSvc := services.NewProjectService(repo, logger)
	apiSvc := services.NewAPIService(apiRepo, repo, projSvc, services.NewAuthService(), logger)
	flowSvc := services.NewFlowService(flowRepo, apiRepo, repo, apiSvc, logger)
	stressSvc := services.NewStressService(stressRepo, apiRepo, flowRepo, repo, apiSvc, flowSvc, logger)
	cloudSyncSvc := services.NewCloudSyncService(cfgSvc, repo, projSvc, logger)

	_, _ = projSvc.CreateProject("Local API Demo", "", "https://local.test")

	srv := controllers.NewServerController(projSvc, apiSvc, flowSvc, stressSvc, cloudSyncSvc, cfgSvc, logger)
	handler := srv.Handler()

	// 1. Health check requires no auth.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", rec.Code)
	}

	// 2. Protected route rejects missing token.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without JWT, got %d", rec.Code)
	}

	// 3. Login issues a valid HS256 JWT.
	loginBody := bytes.NewBufferString(`{"username":"liliana","password":"secret123"}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth/login", loginBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /auth/login, got %d (%s)", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginResp); err != nil || loginResp.Token == "" {
		t.Fatalf("expected non-empty jwt token, got %q", rec.Body.String())
	}

	// 4. Protected route succeeds with Bearer JWT.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/projects with JWT, got %d (%s)", rec.Code, rec.Body.String())
	}
}
