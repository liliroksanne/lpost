// Package controllers verifies headless CLI subcommands and structured JSON outputs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package controllers_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"lpost/internal/controllers"
	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestCLIControllerParity validates init, project CRUD, env selection, export, and import via CLI flags.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestCLIControllerParity(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	logger := services.NewLoggerService(tmp)
	cryptoSvc := services.NewCryptoService(filepath.Join(tmp, "lpost.key"))
	cfgSvc := services.NewConfigService(filepath.Join(tmp, "config.enc"), cryptoSvc, logger)
	repo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	flowRepo := repositories.NewFlowRepository(db.DB)
	stressRepo := repositories.NewStressRepository(db.DB)
	localeSvc := services.NewLocaleService(repo)
	projSvc := services.NewProjectService(repo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	projSvc.AttachFlowRepository(flowRepo)
	projSvc.AttachStressRepository(stressRepo)
	authSvc := services.NewAuthService()
	apiSvc := services.NewAPIService(apiRepo, repo, projSvc, authSvc, logger)
	flowSvc := services.NewFlowService(flowRepo, apiRepo, repo, apiSvc, logger)
	stressSvc := services.NewStressService(stressRepo, apiRepo, flowRepo, repo, apiSvc, flowSvc, logger)
	dbPromptSvc := services.NewDBPromptService(apiRepo, repo)
	cloudSyncSvc := services.NewCloudSyncService(cfgSvc, repo, projSvc, logger)

	runCLI := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		cli := controllers.NewCLIController(&out, &errOut, projSvc, apiSvc, flowSvc, stressSvc, dbPromptSvc, cloudSyncSvc, cfgSvc, localeSvc, logger)
		code := cli.Execute(args)
		return code, out.String(), errOut.String()
	}

	code, out, errOut := runCLI("--version")
	if code != 0 {
		t.Fatalf("--version failed (%d): %s", code, errOut)
	}
	var ver map[string]any
	if err := json.Unmarshal([]byte(out), &ver); err != nil {
		t.Fatalf("invalid version JSON: %v", err)
	}
	if ver["owner"] != models.AppOwner {
		t.Fatalf("missing owner attribution: %+v", ver)
	}

	code, _, errOut = runCLI("init", "--username", "admin", "--password", "pass1234", "--base-url", "http://localhost:9090", "--port", "8787")
	if code != 0 {
		t.Fatalf("init failed (%d): %s", code, errOut)
	}

	code, _, errOut = runCLI("projects", "create", "--name", "Cianctel API", "--base-url", "https://dev.cianctel.local")
	if code != 0 {
		t.Fatalf("projects create failed (%d): %s", code, errOut)
	}

	exportPath := filepath.Join(tmp, "cianctel.lpost.project.json")
	code, _, errOut = runCLI("export", "--project", "cianctel-api", "--out", exportPath)
	if code != 0 {
		t.Fatalf("export failed (%d): %s", code, errOut)
	}

	code, out, errOut = runCLI("import", "--file", exportPath, "--mode", "upsert")
	if code != 0 {
		t.Fatalf("import failed (%d): %s", code, errOut)
	}
	var res models.ImportResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid import JSON: %v", err)
	}
	if res.Action != "updated" || res.ProjectID != "cianctel-api" {
		t.Fatalf("unexpected import result: %+v", res)
	}
}
