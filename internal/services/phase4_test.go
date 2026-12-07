// Package services verifies Phase 4 concurrent goroutine load engine, device pool allocation strategies, OAuth2 thread safety, and lpost.stress portability.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestPhase4ConcurrentStressWithDevicePoolAndOAuth2 verifies concurrent goroutine execution, dynamic device rotation, OAuth2 sharing, and lpost.stress export/import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase4ConcurrentStressWithDevicePoolAndOAuth2(t *testing.T) {
	var seenMu sync.Mutex
	seenDevices := map[string]int{}
	var tokenFetches int32

	mockClient := &http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/oauth/token":
					atomic.AddInt32(&tokenFetches, 1)
					_, _ = w.Write([]byte(`{"access_token":"stress-tok","expires_in":3600}`))
				case "/v1/terminal/ping":
					if r.Header.Get("Authorization") != "Bearer stress-tok" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					devID, _ := body["deviceId"].(string)
					device, _ := body["device"].(map[string]any)
					if device["serial"] != "SIM-"+devID || body["mapped"] != "SIM-"+devID {
						t.Errorf("custom serial was not applied to template and explicit path: %+v", body)
					}
					seenMu.Lock()
					seenDevices[devID]++
					seenMu.Unlock()
					_, _ = w.Write([]byte(`{"ok":true,"deviceId":"` + devID + `"}`))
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
	flowRepo := repositories.NewFlowRepository(db.DB)
	stressRepo := repositories.NewStressRepository(db.DB)
	logger := services.NewLoggerService(tmp)

	projSvc := services.NewProjectService(projRepo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	projSvc.AttachFlowRepository(flowRepo)
	projSvc.AttachStressRepository(stressRepo)

	authSvc := services.NewAuthService()
	authSvc.SetHTTPClient(mockClient)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, authSvc, logger)
	apiSvc.SetHTTPClient(mockClient)
	flowSvc := services.NewFlowService(flowRepo, apiRepo, projRepo, apiSvc, logger)
	stressSvc := services.NewStressService(stressRepo, apiRepo, flowRepo, projRepo, apiSvc, flowSvc, logger)

	if _, err := projSvc.CreateProject("Terminales", "", ""); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if _, err := projSvc.UpsertEnvironment("terminales", "QA Carga", "https://qa.terminales.local", true); err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}

	api, err := apiSvc.CreateAPI("terminales", "Terminal Ping", "POS", "POST", "/v1/terminal/ping")
	if err != nil {
		t.Fatalf("CreateAPI: %v", err)
	}
	api.RawBody = `{"deviceId":"{{deviceId}}","model":"{{deviceModel}}","mapped":"{{customSerial}}","device":{"serial":"old"}}`
	api.Auth = models.AuthConfig{
		Type:               "oauth2",
		OAuth2GrantType:    "client_credentials",
		OAuth2TokenURL:     "{{baseUrl}}/oauth/token",
		OAuth2ClientID:     "pos-client",
		OAuth2ClientSecret: "pos-secret",
	}
	api.Assertions = []models.AssertionRule{{ID: "ok", Type: "status", Expected: "200", Enabled: true}}
	if _, err := apiSvc.SaveAPI(*api); err != nil {
		t.Fatalf("SaveAPI: %v", err)
	}

	pool, err := services.ParseDevicePool("deviceId,deviceModel\nDEV-01,Android-GalaxyS24\nDEV-02,iOS-iPhone16Pro\nDEV-03,PC-Linux-Ubuntu24\n")
	if err != nil || len(pool) != 3 {
		t.Fatalf("ParseDevicePool: %+v err=%v", pool, err)
	}

	prof, err := stressSvc.CreateProfile("terminales", "Carga POS 12x", "api", "terminal-ping")
	if err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	prof.Concurrency = 4
	prof.Mode = "iterations"
	prof.TotalIterations = 12
	prof.AllocationStrategy = "round_robin"
	for _, row := range pool {
		row["customSerial"] = "SIM-" + row["deviceId"]
		row["body:device.serial"] = row["customSerial"]
	}
	prof.DevicePool = pool
	if _, err := stressSvc.SaveProfile(*prof); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}

	var tickCount int32
	res, err := stressSvc.ExecuteStress(context.Background(), *prof, func(models.StressMetricsTick) {
		atomic.AddInt32(&tickCount, 1)
	})
	if err != nil {
		t.Fatalf("ExecuteStress: %v", err)
	}
	if res.Completed != 12 || res.SuccessCount != 12 || res.ErrorCount != 0 {
		t.Fatalf("unexpected stress run result: %+v", res)
	}
	if atomic.LoadInt32(&tickCount) < 1 {
		t.Fatal("expected at least final metrics tick callback")
	}
	if seenDevices["DEV-01"] != 4 || seenDevices["DEV-02"] != 4 || seenDevices["DEV-03"] != 4 {
		t.Fatalf("expected balanced round-robin distribution (4 each); got %+v", seenDevices)
	}

	savedRun, err := stressSvc.GetStressRun(res.ProjectID, res.RunID)
	if err != nil || savedRun.RunID != res.RunID || savedRun.PeakInFlight < 1 {
		t.Fatalf("expected a persisted stress run: %+v, %v", savedRun, err)
	}
	rows, err := stressSvc.ListStressExchanges(res.ProjectID, res.RunID, 0)
	if err != nil || len(rows) != 12 || rows[0].Iteration != 1 || rows[0].ResponsePreview == "" {
		t.Fatalf("expected all 12 linked exchanges: %+v, %v", rows, err)
	}
	if _, err := apiRepo.GetExecutionRecord(rows[0].ExecutionID); err != nil {
		t.Fatalf("exchange does not link to the complete request/response: %v", err)
	}

	// Verify unique allocation strategy caps executions to pool size (3 unique devices).
	seenDevices = map[string]int{}
	prof.AllocationStrategy = "unique"
	prof.TotalIterations = 10
	uniqueRes, err := stressSvc.ExecuteStress(context.Background(), *prof, nil)
	if err != nil {
		t.Fatalf("ExecuteStress unique: %v", err)
	}
	if uniqueRes.Completed != 3 || seenDevices["DEV-01"] != 1 || seenDevices["DEV-02"] != 1 || seenDevices["DEV-03"] != 1 {
		t.Fatalf("expected 3 unique device executions; got completed=%d seen=%+v", uniqueRes.Completed, seenDevices)
	}

	history, err := stressSvc.ListStressRuns(prof.ProjectID, prof.ID, 0)
	if err != nil || len(history) != 2 || history[0].RunID != uniqueRes.RunID || history[1].RunID != res.RunID {
		t.Fatalf("expected both saved runs ordered newest first: %+v, %v", history, err)
	}
	if _, err := stressSvc.GetStressRun("wrong-project", res.RunID); err == nil {
		t.Fatal("read stress run from another project")
	}

	// Verify lpost.stress export and upsert/copy import.
	exported, err := stressSvc.ExportStressJSON("terminales", "carga-pos-12x")
	if err != nil {
		t.Fatalf("ExportStressJSON: %v", err)
	}
	upserted, err := stressSvc.ImportStressJSON("terminales", exported, models.ImportModeUpsert)
	if err != nil || upserted.Action != "updated" {
		t.Fatalf("expected updated stress import; got %+v err=%v", upserted, err)
	}
	copied, err := stressSvc.ImportStressJSON("terminales", exported, models.ImportModeCopy)
	if err != nil || copied.Action != "copied" || copied.ProfileID != "carga-pos-12x-copy" {
		t.Fatalf("expected copied stress import; got %+v err=%v", copied, err)
	}
}
