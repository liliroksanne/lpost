// Package services verifies Phase 1 domain logic, AES-256 encryption, locale detection, and project JSON upsert.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

// TestSlugifyName verifies deterministic canonical name-ID generation across accents and punctuation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestSlugifyName(t *testing.T) {
	cases := map[string]string{
		"Consulta Cianctel":  "consulta-cianctel",
		"  Pagos QA / v2  ":  "pagos-qa-v2",
		"Facturación México": "facturacion-mexico",
		"Dev Variant 2":      "dev-variant-2",
		"---":                "",
	}
	for input, expected := range cases {
		if got := models.SlugifyName(input); got != expected {
			t.Fatalf("SlugifyName(%q) = %q; want %q", input, got, expected)
		}
	}
}

// TestCryptoAndConfigService verifies AES-256 key generation, encrypted config persistence, and password hashing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestCryptoAndConfigService(t *testing.T) {
	tmp := t.TempDir()
	logger := services.NewLoggerService(tmp)
	cryptoSvc := services.NewCryptoService(filepath.Join(tmp, "lpost.key"))
	cfgSvc := services.NewConfigService(filepath.Join(tmp, "config.enc"), cryptoSvc, logger)

	if cfgSvc.IsInitialized() {
		t.Fatal("expected fresh config service to report uninitialized")
	}

	status, err := cfgSvc.Initialize(models.BootstrapInput{
		Username:       "liliana",
		Password:       "s3cr3t-pass",
		DefaultBaseURL: "https://dev.api.local",
		ServerPort:     8787,
		Language:       "es",
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if !status.Initialized || status.Username != "liliana" || status.ServerPort != 8787 {
		t.Fatalf("unexpected bootstrap status: %+v", status)
	}

	rawCipher, err := os.ReadFile(filepath.Join(tmp, "config.enc"))
	if err != nil {
		t.Fatalf("read config.enc: %v", err)
	}
	if strings.Contains(string(rawCipher), "s3cr3t-pass") || strings.Contains(string(rawCipher), "liliana") {
		t.Fatal("config.enc must be encrypted and not leak plaintext values")
	}

	loaded, err := cfgSvc.Load()
	if err != nil {
		t.Fatalf("Load decrypted config failed: %v", err)
	}
	if !cryptoSvc.VerifyPassword(loaded.PasswordHash, "s3cr3t-pass") {
		t.Fatal("stored bcrypt hash did not verify original password")
	}
	if loaded.JWTSecret == "" {
		t.Fatal("expected generated JWT secret in encrypted config")
	}
}

// TestLocaleNormalization verifies regional locale folding and preference persistence.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestLocaleNormalization(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	if got := services.NormalizeLocale("es-MX"); got != "es" {
		t.Fatalf("NormalizeLocale(es-MX) = %q; want es", got)
	}
	if got := services.NormalizeLocale("es_ES.UTF-8"); got != "es" {
		t.Fatalf("NormalizeLocale(es_ES.UTF-8) = %q; want es", got)
	}
	if got := services.NormalizeLocale("en-GB"); got != "en" {
		t.Fatalf("NormalizeLocale(en-GB) = %q; want en", got)
	}
	if got := services.NormalizeLocale("ja-JP"); got != "en" {
		t.Fatalf("NormalizeLocale(ja-JP) = %q; want fallback en", got)
	}

	repo := repositories.NewProjectRepository(db.DB)
	localeSvc := services.NewLocaleService(repo)
	info, err := localeSvc.SetLanguagePreference("es")
	if err != nil {
		t.Fatalf("SetLanguagePreference: %v", err)
	}
	if info.Effective != "es" || info.Preference != "es" {
		t.Fatalf("unexpected locale info: %+v", info)
	}
}

// TestProjectLifecycleAndUpsertExport verifies lazy tab listing, rename cascade, base URL switching, and JSON upsert.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestProjectLifecycleAndUpsertExport(t *testing.T) {
	tmp := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(tmp, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := repositories.NewProjectRepository(db.DB)
	logger := services.NewLoggerService(tmp)
	svc := services.NewProjectService(repo, logger)

	proj, err := svc.CreateProject("Pagos Core", "Payment gateway APIs", "http://localhost:9000")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if proj.ID != "pagos-core" || len(proj.Environments) != 1 {
		t.Fatalf("unexpected created project: %+v", proj)
	}

	tabs, err := svc.ListOpenTabs()
	if err != nil || len(tabs) != 1 || tabs[0].ID != "pagos-core" {
		t.Fatalf("unexpected tabs: %+v err=%v", tabs, err)
	}

	// Select inline custom override, then add and activate a user-defined Staging environment.
	proj, err = svc.SelectActiveBaseURL("pagos-core", "local", "https://custom.local:8443")
	if err != nil {
		t.Fatalf("SelectActiveBaseURL: %v", err)
	}
	if got := svc.ResolveEffectiveBaseURL(proj); got != "https://custom.local:8443" {
		t.Fatalf("ResolveEffectiveBaseURL = %q; want custom override", got)
	}

	proj, err = svc.UpsertEnvironment("pagos-core", "Staging", "https://staging.pagos.local", true)
	if err != nil {
		t.Fatalf("UpsertEnvironment: %v", err)
	}
	if got := svc.ResolveEffectiveBaseURL(proj); got != "https://staging.pagos.local" {
		t.Fatalf("ResolveEffectiveBaseURL = %q; want staging url", got)
	}

	// Rename user-defined environment and verify SQLite update + active_env_id update.
	proj, err = svc.RenameEnvironment("pagos-core", "staging", "QA Bancos", "https://qa-bancos.pagos.local")
	if err != nil {
		t.Fatalf("RenameEnvironment: %v", err)
	}
	if proj.ActiveEnvID != "qa-bancos" || svc.ResolveEffectiveBaseURL(proj) != "https://qa-bancos.pagos.local" {
		t.Fatalf("unexpected renamed env state: %+v", proj)
	}

	// Rename project and confirm environments cascaded cleanly to the new canonical ID.
	renamed, err := svc.RenameProject("pagos-core", "Pagos Latam")
	if err != nil {
		t.Fatalf("RenameProject: %v", err)
	}
	if renamed.ID != "pagos-latam" || len(renamed.Environments) != 2 {
		t.Fatalf("unexpected renamed project: %+v", renamed)
	}

	exported, err := svc.ExportProjectJSON("pagos-latam")
	if err != nil {
		t.Fatalf("ExportProjectJSON: %v", err)
	}
	if !strings.Contains(exported, `"kind": "lpost.project"`) || !strings.Contains(exported, models.AppOwner) {
		t.Fatalf("exported JSON missing kind or attribution: %s", exported)
	}

	// Re-importing with default upsert mode updates in place without duplicating.
	upserted, err := svc.ImportProjectJSON(exported, models.ImportModeUpsert)
	if err != nil {
		t.Fatalf("ImportProjectJSON upsert: %v", err)
	}
	if upserted.Action != "updated" || upserted.ProjectID != "pagos-latam" {
		t.Fatalf("expected updated action; got %+v", upserted)
	}

	// Re-importing with copy mode generates a -copy suffixed name-ID.
	copied, err := svc.ImportProjectJSON(exported, models.ImportModeCopy)
	if err != nil {
		t.Fatalf("ImportProjectJSON copy: %v", err)
	}
	if copied.Action != "copied" || copied.ProjectID != "pagos-latam-copy" {
		t.Fatalf("expected pagos-latam-copy; got %+v", copied)
	}

	// Verify failure snapshot redaction.
	snapPath := logger.WriteFailureSnapshot("test.op", "pagos-latam", "https://staging.pagos.local", errors.New("boom"), map[string]any{
		"password": "hidden",
		"safeKey":  "visible",
	})
	rawSnap, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read failure snapshot: %v", err)
	}
	if strings.Contains(string(rawSnap), "hidden") || !strings.Contains(string(rawSnap), "[REDACTED]") {
		t.Fatalf("snapshot did not redact secret field: %s", string(rawSnap))
	}
}
