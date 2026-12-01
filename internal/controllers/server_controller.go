// Package controllers implements the optional Local JWT Server API for local scripting and automation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"lpost/internal/models"
	"lpost/internal/services"
)

// ServerController exposes LPost domain actions over a local HTTP API protected by HS256 JWT tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ServerController struct {
	projectService   *services.ProjectService
	apiService       *services.APIService
	flowService      *services.FlowService
	stressService    *services.StressService
	cloudSyncService *services.CloudSyncService
	configService    *services.ConfigService
	logger           *services.LoggerService
}

// NewServerController creates a Local JWT Server API controller.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewServerController(
	projectService *services.ProjectService,
	apiService *services.APIService,
	flowService *services.FlowService,
	stressService *services.StressService,
	cloudSyncService *services.CloudSyncService,
	configService *services.ConfigService,
	logger *services.LoggerService,
) *ServerController {
	return &ServerController{
		projectService:   projectService,
		apiService:       apiService,
		flowService:      flowService,
		stressService:    stressService,
		cloudSyncService: cloudSyncService,
		configService:    configService,
		logger:           logger,
	}
}

// Handler builds the HTTP router for health, JWT authentication, and protected /api/v1 endpoints.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/auth/login", s.handleLogin)
	mux.Handle("/api/v1/projects", s.requireJWT(http.HandlerFunc(s.handleProjects)))
	mux.Handle("/api/v1/run", s.requireJWT(http.HandlerFunc(s.handleRunAPI)))
	mux.Handle("/api/v1/flow", s.requireJWT(http.HandlerFunc(s.handleRunFlow)))
	mux.Handle("/api/v1/stress", s.requireJWT(http.HandlerFunc(s.handleRunStress)))
	mux.Handle("/api/v1/sync", s.requireJWT(http.HandlerFunc(s.handleSync)))
	return mux
}

// ListenAndServe starts the local JWT HTTP server on host:port until ctx is canceled.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) ListenAndServe(ctx context.Context, host string, port int) error {
	if strings.TrimSpace(host) == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		status := s.configService.GetStatus()
		if status.ServerPort > 0 {
			port = status.ServerPort
		} else {
			port = 8787
		}
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	if s.logger != nil {
		s.logger.LogEvent("info", "server.start", map[string]any{"addr": addr})
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// handleHealth reports server readiness and mandatory product attribution.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeHTTPJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"name":    models.AppName,
		"version": models.AppVersion,
		"owner":   models.AppOwner,
	})
}

// handleLogin authenticates local credentials from config.enc and issues an HS256 JWT token.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "use POST"})
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json body"})
		return
	}
	cfg, valid := s.configService.VerifyCredentials(req.Username, req.Password)
	if !valid {
		writeHTTPJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid credentials"})
		return
	}
	now := time.Now().Unix()
	token, err := services.SignHS256JWT(map[string]any{
		"sub":  cfg.Username,
		"role": "owner",
		"iat":  now,
		"exp":  now + 86400,
	}, cfg.JWTSecret)
	if err != nil {
		writeHTTPJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"token":     token,
		"tokenType": "Bearer",
		"expiresIn": 86400,
		"username":  cfg.Username,
	})
}

// requireJWT validates Authorization: Bearer <jwt> tokens against the local encrypted JWT secret.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) requireJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			writeHTTPJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "missing bearer token"})
			return
		}
		token := strings.TrimSpace(authHeader[7:])
		cfg, err := s.configService.Load()
		if err != nil || cfg == nil || cfg.JWTSecret == "" {
			writeHTTPJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "local server credentials not initialized"})
			return
		}
		if _, err := services.VerifyHS256JWT(token, cfg.JWTSecret); err != nil {
			writeHTTPJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// handleProjects lists all workspace project summaries.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := s.projectService.ListAllProjects()
	if err != nil {
		writeHTTPJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "projects": projects})
}

// handleRunAPI executes an API definition on demand via POST /api/v1/run.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleRunAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "use POST"})
		return
	}
	var req struct {
		ProjectID       string `json:"projectId"`
		APIID           string `json:"apiId"`
		EnvOverride     string `json:"envOverride"`
		BaseURLOverride string `json:"baseUrlOverride"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json body"})
		return
	}
	rec, err := s.apiService.ExecuteAPI(req.ProjectID, req.APIID, req.EnvOverride, req.BaseURLOverride)
	if err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "execution": rec})
}

// handleRunFlow executes a QA Automated Flow via POST /api/v1/flow.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleRunFlow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "use POST"})
		return
	}
	var req struct {
		ProjectID       string            `json:"projectId"`
		FlowID          string            `json:"flowId"`
		EnvOverride     string            `json:"envOverride"`
		BaseURLOverride string            `json:"baseUrlOverride"`
		VarOverrides    map[string]string `json:"varOverrides"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json body"})
		return
	}
	res, err := s.flowService.ExecuteFlow(req.ProjectID, req.FlowID, req.EnvOverride, req.BaseURLOverride, req.VarOverrides)
	if err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "flowRun": res})
}

// handleRunStress executes a saved stress profile via POST /api/v1/stress.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleRunStress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "use POST"})
		return
	}
	var req struct {
		ProjectID string `json:"projectId"`
		ProfileID string `json:"profileId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json body"})
		return
	}
	profile, err := s.stressService.GetProfile(req.ProjectID, req.ProfileID)
	if err != nil {
		writeHTTPJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	res, err := s.stressService.ExecuteStress(r.Context(), *profile, nil)
	if err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "stressRun": res})
}

// handleSync triggers a Cloud Drive sync cycle via POST /api/v1/sync.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ServerController) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "status": s.cloudSyncService.GetStatus()})
		return
	}
	var req struct {
		Direction string `json:"direction"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	res, err := s.cloudSyncService.SyncNow(r.Context(), req.Direction)
	if err != nil {
		writeHTTPJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeHTTPJSON(w, http.StatusOK, map[string]any{"ok": true, "sync": res})
}

// writeHTTPJSON serializes a JSON response with status code and UTF-8 Content-Type header.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func writeHTTPJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
