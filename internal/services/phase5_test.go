// Package services verifies Phase 5 Cloud Drive backup, folder browsing, manifest sync, and secret scrubbing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
	"lpost/internal/services/cloudsync"
)

// memoryDriveProvider simulates Google Drive folders and files in memory for hermetic sync tests.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type memoryDriveProvider struct {
	mu      sync.Mutex
	seq     int
	folders map[string]models.CloudDriveFolder
	files   map[string]memoryDriveFile
}

type memoryDriveFile struct {
	meta    models.CloudDriveFile
	parent  string
	content []byte
}

func newMemoryDriveProvider() *memoryDriveProvider {
	return &memoryDriveProvider{
		folders: map[string]models.CloudDriveFolder{},
		files:   map[string]memoryDriveFile{},
	}
}

func (m *memoryDriveProvider) ID() string          { return models.ProviderGoogleDrive }
func (m *memoryDriveProvider) DisplayName() string { return "Google Drive" }
func (m *memoryDriveProvider) Available() bool     { return true }
func (m *memoryDriveProvider) Description() string { return "In-memory Drive test double" }
func (m *memoryDriveProvider) BuildAuthURL(cfg models.CloudDriveConfig, redirectURI, state, challenge string) (string, error) {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state, nil
}
func (m *memoryDriveProvider) ExchangeCode(context.Context, models.CloudDriveConfig, string, string, string) (*cloudsync.OAuthTokenResponse, error) {
	return &cloudsync.OAuthTokenResponse{AccessToken: "tok-1", RefreshToken: "ref-1", ExpiresIn: 3600}, nil
}
func (m *memoryDriveProvider) RefreshAccessToken(context.Context, models.CloudDriveConfig) (*cloudsync.OAuthTokenResponse, error) {
	return &cloudsync.OAuthTokenResponse{AccessToken: "tok-refreshed", ExpiresIn: 3600}, nil
}
func (m *memoryDriveProvider) GetAccountInfo(context.Context, string) (string, string, error) {
	return "liliana@example.com", "Liliana Roksanne", nil
}
func (m *memoryDriveProvider) ListFolders(_ context.Context, _, parentID, search string) ([]models.CloudDriveFolder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if parentID == "" {
		parentID = "root"
	}
	out := []models.CloudDriveFolder{}
	for _, f := range m.folders {
		if f.ParentID != parentID {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(f.Name), strings.ToLower(search)) {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}
func (m *memoryDriveProvider) CreateFolder(_ context.Context, _, parentID, name string) (*models.CloudDriveFolder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if parentID == "" {
		parentID = "root"
	}
	m.seq++
	f := models.CloudDriveFolder{
		ID:           fmt.Sprintf("dir-%d", m.seq),
		Name:         name,
		ParentID:     parentID,
		ModifiedTime: time.Now().UTC().Format(time.RFC3339),
	}
	m.folders[f.ID] = f
	// Mirror folders into files listing for parent lookup (matching Google Drive API v3 behavior).
	m.files[f.ID] = memoryDriveFile{
		meta:   models.CloudDriveFile{ID: f.ID, Name: f.Name, MimeType: "application/vnd.google-apps.folder"},
		parent: parentID,
	}
	return &f, nil
}
func (m *memoryDriveProvider) ListFiles(_ context.Context, _, folderID string) ([]models.CloudDriveFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.CloudDriveFile{}
	for _, f := range m.files {
		if f.parent == folderID {
			out = append(out, f.meta)
		}
	}
	return out, nil
}
func (m *memoryDriveProvider) ReadFile(_ context.Context, _, fileID string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[fileID]
	if !ok {
		return nil, fmt.Errorf("file %q not found", fileID)
	}
	return append([]byte(nil), f.content...), nil
}
func (m *memoryDriveProvider) WriteFile(_ context.Context, _, folderID, existingID, name, mimeType string, content []byte) (*models.CloudDriveFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := existingID
	if id == "" {
		m.seq++
		id = fmt.Sprintf("file-%d", m.seq)
	}
	meta := models.CloudDriveFile{
		ID:           id,
		Name:         name,
		MimeType:     mimeType,
		ModifiedTime: time.Now().UTC().Format(time.RFC3339),
	}
	parent := folderID
	if prev, ok := m.files[id]; ok && parent == "" {
		parent = prev.parent
	}
	m.files[id] = memoryDriveFile{
		meta:    meta,
		parent:  parent,
		content: append([]byte(nil), content...),
	}
	return &meta, nil
}
func (m *memoryDriveProvider) DeleteFile(_ context.Context, _, fileID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, fileID)
	return nil
}

// TestPhase5CloudDriveBackupAndBidirectionalSync verifies Drive folder creation, push with secret scrubbing, and pull into a clean workspace.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestPhase5CloudDriveBackupAndBidirectionalSync(t *testing.T) {
	sharedDrive := newMemoryDriveProvider()
	ctx := context.Background()

	// Machine A creates project + secret-bearing API, selects a Drive folder, and backs up.
	dirA := t.TempDir()
	dbA, err := repositories.OpenDatabase(filepath.Join(dirA, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase A: %v", err)
	}
	defer func() { _ = dbA.Close() }()

	loggerA := services.NewLoggerService(dirA)
	cryptoA := services.NewCryptoService(filepath.Join(dirA, "lpost.key"))
	cfgSvcA := services.NewConfigService(filepath.Join(dirA, "config.enc"), cryptoA, loggerA)
	projRepoA := repositories.NewProjectRepository(dbA.DB)
	apiRepoA := repositories.NewAPIRepository(dbA.DB)
	flowRepoA := repositories.NewFlowRepository(dbA.DB)
	stressRepoA := repositories.NewStressRepository(dbA.DB)
	projSvcA := services.NewProjectService(projRepoA, loggerA)
	projSvcA.AttachAPIRepository(apiRepoA)
	projSvcA.AttachFlowRepository(flowRepoA)
	projSvcA.AttachStressRepository(stressRepoA)
	apiSvcA := services.NewAPIService(apiRepoA, projRepoA, projSvcA, services.NewAuthService(), loggerA)

	if _, err := projSvcA.CreateProject("Pagos Drive", "Respaldo nube", "https://qa.pagos.local"); err != nil {
		t.Fatalf("CreateProject A: %v", err)
	}
	createdAPI, err := apiSvcA.CreateAPI("pagos-drive", "Cobro POS", "POST", "/v1/cobro", "Pagos")
	if err != nil {
		t.Fatalf("CreateAPI A: %v", err)
	}
	createdAPI.Auth = models.AuthConfig{Type: "bearer", Token: "super-secret-token"}
	if _, err := apiSvcA.SaveAPI(*createdAPI); err != nil {
		t.Fatalf("SaveAPI A: %v", err)
	}

	syncA := services.NewCloudSyncService(cfgSvcA, projRepoA, projSvcA, loggerA)
	syncA.RegisterProvider(sharedDrive)

	if _, err := syncA.SaveConfig(models.CloudDriveConfigInput{
		Provider:     models.ProviderGoogleDrive,
		ClientID:     "demo-client-id.apps.googleusercontent.com",
		AutoSync:     true,
		ScrubSecrets: true,
	}); err != nil {
		t.Fatalf("SaveConfig A: %v", err)
	}

	// Simulate completed OAuth login tokens persisted in encrypted config.enc.
	cfgA, err := cfgSvcA.LoadOrDefault()
	if err != nil {
		t.Fatalf("LoadOrDefault A: %v", err)
	}
	cfgA.CloudDrive.AccessToken = "access-a"
	cfgA.CloudDrive.RefreshToken = "refresh-a"
	cfgA.CloudDrive.AccountEmail = "liliana@example.com"
	cfgA.CloudDrive.AccountName = "Liliana Roksanne"
	if err := cfgSvcA.Save(cfgA); err != nil {
		t.Fatalf("Save encrypted tokens A: %v", err)
	}

	backupFolder, err := syncA.CreateFolder(ctx, "root", "LPost Respaldo")
	if err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}
	folders, err := syncA.ListFolders(ctx, "root", "LPost")
	if err != nil || len(folders) != 1 {
		t.Fatalf("expected 1 matching folder, got %d (err=%v)", len(folders), err)
	}
	if _, err := syncA.SelectFolder(backupFolder.ID, backupFolder.Name, "Mi Unidad / "+backupFolder.Name); err != nil {
		t.Fatalf("SelectFolder A: %v", err)
	}

	pushRes, err := syncA.SyncNow(ctx, "sync")
	if err != nil {
		t.Fatalf("SyncNow A: %v", err)
	}
	if len(pushRes.Uploaded) != 1 || pushRes.Uploaded[0] != "pagos-drive" {
		t.Fatalf("expected pagos-drive uploaded, got %+v", pushRes)
	}
	if st := syncA.GetStatus(); st.PendingCount != 0 || st.State != "synced" {
		t.Fatalf("expected synced with 0 pending, got state=%q pending=%d", st.State, st.PendingCount)
	}

	// Machine B connects to the same Google Drive folder and pulls the backed-up workspace.
	dirB := t.TempDir()
	dbB, err := repositories.OpenDatabase(filepath.Join(dirB, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase B: %v", err)
	}
	defer func() { _ = dbB.Close() }()

	loggerB := services.NewLoggerService(dirB)
	cryptoB := services.NewCryptoService(filepath.Join(dirB, "lpost.key"))
	cfgSvcB := services.NewConfigService(filepath.Join(dirB, "config.enc"), cryptoB, loggerB)
	projRepoB := repositories.NewProjectRepository(dbB.DB)
	apiRepoB := repositories.NewAPIRepository(dbB.DB)
	projSvcB := services.NewProjectService(projRepoB, loggerB)
	projSvcB.AttachAPIRepository(apiRepoB)

	syncB := services.NewCloudSyncService(cfgSvcB, projRepoB, projSvcB, loggerB)
	syncB.RegisterProvider(sharedDrive)
	_, _ = syncB.SaveConfig(models.CloudDriveConfigInput{Provider: models.ProviderGoogleDrive, ClientID: "demo"})
	cfgB, _ := cfgSvcB.LoadOrDefault()
	cfgB.CloudDrive.AccessToken = "access-b"
	cfgB.CloudDrive.RefreshToken = "refresh-b"
	_ = cfgSvcB.Save(cfgB)
	_, _ = syncB.SelectFolder(backupFolder.ID, backupFolder.Name, "Mi Unidad / "+backupFolder.Name)

	pullRes, err := syncB.SyncNow(ctx, "sync")
	if err != nil {
		t.Fatalf("SyncNow B: %v", err)
	}
	if len(pullRes.Downloaded) != 1 || pullRes.Downloaded[0] != "pagos-drive" {
		t.Fatalf("expected pagos-drive downloaded on Machine B, got %+v", pullRes)
	}
	pulledAPI, err := apiRepoB.GetAPI("pagos-drive", "cobro-pos")
	if err != nil {
		t.Fatalf("expected cobro-pos restored on Machine B: %v", err)
	}
	if pulledAPI.Auth.Token != "" {
		t.Fatalf("expected secret scrubbed on Drive backup, got token=%q", pulledAPI.Auth.Token)
	}

	// Verify all registered providers (Desktop Folder, Google Drive, Dropbox, OneDrive) appear in registry.
	status := syncB.GetStatus()
	if len(status.Providers) != 4 {
		t.Fatalf("expected 4 registered providers (Local Folder, Google Drive, Dropbox, OneDrive), got %d", len(status.Providers))
	}
}

// TestReorderAPIsAndDashboardAnalytics verifies drag-and-drop API reordering/folder moves and SQLite Dashboard stats.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestReorderAPIsAndDashboardAnalytics(t *testing.T) {
	dir := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(dir, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	logger := services.NewLoggerService(dir)
	projRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	projSvc := services.NewProjectService(projRepo, logger)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, services.NewAuthService(), logger)

	if _, err := projSvc.CreateProject("Dash Demo", "", "https://dash.local"); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	a1, _ := apiSvc.CreateAPI("dash-demo", "Alpha", "GET", "/v1/alpha", "Core")
	a2, _ := apiSvc.CreateAPI("dash-demo", "Beta", "POST", "/v1/beta", "Core")

	// Move Beta ahead of Alpha and into a new folder "Pagos".
	reordered, err := apiSvc.ReorderAPIs("dash-demo", []models.APIOrderItem{
		{ID: a2.ID, Folder: "Pagos", SortOrder: 0},
		{ID: a1.ID, Folder: "Core", SortOrder: 1},
	})
	if err != nil {
		t.Fatalf("ReorderAPIs: %v", err)
	}
	foundBeta := false
	for _, s := range reordered {
		if s.ID == a2.ID && s.Folder == "Pagos" && s.SortOrder == 0 {
			foundBeta = true
		}
	}
	if !foundBeta {
		t.Fatalf("expected Beta moved to Pagos with sortOrder=0, got %+v", reordered)
	}

	// Seed 3 execution records: 2 approved (200) and 1 error (500).
	_ = apiRepo.SaveExecutionRecord(&models.ExecutionRecord{
		ID: "r1", ProjectID: "dash-demo", APIID: a1.ID, APIName: a1.Name, Method: "GET",
		StatusCode: 200, LatencyMs: 50, AssertionsPass: true, ExecutedAt: "2026-12-01T10:00:00Z",
	})
	_ = apiRepo.SaveExecutionRecord(&models.ExecutionRecord{
		ID: "r2", ProjectID: "dash-demo", APIID: a1.ID, APIName: a1.Name, Method: "GET",
		StatusCode: 200, LatencyMs: 150, AssertionsPass: true, ExecutedAt: "2026-12-01T10:01:00Z",
	})
	_ = apiRepo.SaveExecutionRecord(&models.ExecutionRecord{
		ID: "r3", ProjectID: "dash-demo", APIID: a2.ID, APIName: a2.Name, Method: "POST",
		StatusCode: 500, LatencyMs: 300, AssertionsPass: false, ExecutedAt: "2026-12-01T10:02:00Z",
	})

	analytics, err := apiSvc.GetProjectAnalytics("dash-demo", "")
	if err != nil {
		t.Fatalf("GetProjectAnalytics: %v", err)
	}
	if analytics.TotalRuns != 3 || analytics.ApprovedRuns != 2 || analytics.ErrorRuns != 1 {
		t.Fatalf("unexpected analytics totals: %+v", analytics)
	}
	if analytics.MinLatencyMs != 50 || analytics.MaxLatencyMs != 300 || analytics.P95LatencyMs != 300 {
		t.Fatalf("unexpected latency percentiles: %+v", analytics)
	}
	if len(analytics.PerAPI) != 2 || analytics.StatusGroups["2xx"] != 2 || analytics.StatusGroups["5xx"] != 1 {
		t.Fatalf("unexpected breakdown: %+v", analytics)
	}
}

// TestProjectGlobalAuthInheritanceAndOverride verifies Project.GlobalAuth applies automatically to APIs and respects no_auth/custom overrides.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestProjectGlobalAuthInheritanceAndOverride(t *testing.T) {
	dir := t.TempDir()
	db, err := repositories.OpenDatabase(filepath.Join(dir, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase: %v", err)
	}
	defer func() { _ = db.Close() }()

	logger := services.NewLoggerService(dir)
	projRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	projSvc := services.NewProjectService(projRepo, logger)
	projSvc.AttachAPIRepository(apiRepo)
	apiSvc := services.NewAPIService(apiRepo, projRepo, projSvc, services.NewAuthService(), logger)

	var seenAuth []string
	apiSvc.SetHTTPClient(&http.Client{
		Transport: handlerRoundTripper{
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seenAuth = append(seenAuth, r.Header.Get("Authorization"))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, `{"ok":true}`)
			}),
		},
	})

	if _, err := projSvc.CreateProject("Auth Global Demo", "", "https://auth.local"); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if _, err := projSvc.SaveGlobalAuth("auth-global-demo", models.AuthConfig{
		Type:  "bearer",
		Token: "global-token-999",
	}); err != nil {
		t.Fatalf("SaveGlobalAuth: %v", err)
	}

	// API 1 keeps default auth ("none") -> inherits Global Auth automatically.
	aInherit, _ := apiSvc.CreateAPI("auth-global-demo", "Listado", "", "GET", "/v1/list")
	// API 2 opts out via "no_auth" -> sends no Authorization header.
	aPublic, _ := apiSvc.CreateAPI("auth-global-demo", "Salud", "", "GET", "/v1/health")
	aPublic.Auth = models.AuthConfig{Type: "no_auth"}
	_, _ = apiSvc.SaveAPI(*aPublic)
	// API 3 overrides with its own bearer token.
	aCustom, _ := apiSvc.CreateAPI("auth-global-demo", "Admin", "", "GET", "/v1/admin")
	aCustom.Auth = models.AuthConfig{Type: "bearer", Token: "custom-token-777"}
	_, _ = apiSvc.SaveAPI(*aCustom)

	if _, err := apiSvc.ExecuteAPI("auth-global-demo", aInherit.ID, "", ""); err != nil {
		t.Fatalf("ExecuteAPI inherit: %v", err)
	}
	if _, err := apiSvc.ExecuteAPI("auth-global-demo", aPublic.ID, "", ""); err != nil {
		t.Fatalf("ExecuteAPI public: %v", err)
	}
	if _, err := apiSvc.ExecuteAPI("auth-global-demo", aCustom.ID, "", ""); err != nil {
		t.Fatalf("ExecuteAPI custom: %v", err)
	}

	if len(seenAuth) != 3 || seenAuth[0] != "Bearer global-token-999" || seenAuth[1] != "" || seenAuth[2] != "Bearer custom-token-777" {
		t.Fatalf("unexpected Authorization sequence: %#v", seenAuth)
	}
}

// TestLocalFolderDesktopDriveSync verifies zero-OAuth backup & restore directly through a mounted desktop cloud folder.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestLocalFolderDesktopDriveSync(t *testing.T) {
	desktopDriveDir := filepath.Join(t.TempDir(), "Mi unidad", "lpost")
	ctx := context.Background()

	// Workspace A pushes to the desktop Drive folder without any OAuth tokens.
	dirA := t.TempDir()
	dbA, err := repositories.OpenDatabase(filepath.Join(dirA, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase A: %v", err)
	}
	defer func() { _ = dbA.Close() }()
	loggerA := services.NewLoggerService(dirA)
	cfgA := services.NewConfigService(filepath.Join(dirA, "config.enc"), services.NewCryptoService(filepath.Join(dirA, "lpost.key")), loggerA)
	repoA := repositories.NewProjectRepository(dbA.DB)
	apiRepoA := repositories.NewAPIRepository(dbA.DB)
	projSvcA := services.NewProjectService(repoA, loggerA)
	projSvcA.AttachAPIRepository(apiRepoA)
	apiSvcA := services.NewAPIService(apiRepoA, repoA, projSvcA, services.NewAuthService(), loggerA)

	_, _ = projSvcA.CreateProject("Drive Escritorio", "Zero OAuth", "https://api.local")
	_, _ = apiSvcA.CreateAPI("drive-escritorio", "Ping", "", "GET", "/health")

	syncA := services.NewCloudSyncService(cfgA, repoA, projSvcA, loggerA)
	stA, err := syncA.SelectLocalFolder(desktopDriveDir, true, false)
	if err != nil || !stA.Connected || stA.Provider != models.ProviderLocalFolder {
		t.Fatalf("SelectLocalFolder A failed: st=%+v err=%v", stA, err)
	}
	pushRes, err := syncA.SyncNow(ctx, "sync")
	if err != nil || len(pushRes.Uploaded) != 1 {
		t.Fatalf("SyncNow A failed: res=%+v err=%v", pushRes, err)
	}

	// Workspace B points to the exact same desktop folder and restores the project automatically.
	dirB := t.TempDir()
	dbB, err := repositories.OpenDatabase(filepath.Join(dirB, "lpost.db"))
	if err != nil {
		t.Fatalf("OpenDatabase B: %v", err)
	}
	defer func() { _ = dbB.Close() }()
	loggerB := services.NewLoggerService(dirB)
	cfgB := services.NewConfigService(filepath.Join(dirB, "config.enc"), services.NewCryptoService(filepath.Join(dirB, "lpost.key")), loggerB)
	repoB := repositories.NewProjectRepository(dbB.DB)
	apiRepoB := repositories.NewAPIRepository(dbB.DB)
	projSvcB := services.NewProjectService(repoB, loggerB)
	projSvcB.AttachAPIRepository(apiRepoB)

	syncB := services.NewCloudSyncService(cfgB, repoB, projSvcB, loggerB)
	if _, err := syncB.SelectLocalFolder(desktopDriveDir, true, false); err != nil {
		t.Fatalf("SelectLocalFolder B: %v", err)
	}
	pullRes, err := syncB.SyncNow(ctx, "sync")
	if err != nil || len(pullRes.Downloaded) != 1 || pullRes.Downloaded[0] != "drive-escritorio" {
		t.Fatalf("SyncNow B failed: res=%+v err=%v", pullRes, err)
	}
	if _, err := apiRepoB.GetAPI("drive-escritorio", "ping"); err != nil {
		t.Fatalf("expected Ping API restored from desktop Drive folder: %v", err)
	}
}

// TestCloudSyncConflictDetectionAndResolution verifies that simultaneous Desktop + Android edits trigger a conflict instead of silently overwriting, and honors user local/remote choices.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func TestCloudSyncConflictDetectionAndResolution(t *testing.T) {
	sharedFolder := filepath.Join(t.TempDir(), "Mi unidad", "lpost")
	ctx := context.Background()

	// Device A (Windows) creates project + initial API and syncs to shared folder.
	dirA := t.TempDir()
	dbA, _ := repositories.OpenDatabase(filepath.Join(dirA, "lpost.db"))
	defer func() { _ = dbA.Close() }()
	logA := services.NewLoggerService(dirA)
	cfgA := services.NewConfigService(filepath.Join(dirA, "config.enc"), services.NewCryptoService(filepath.Join(dirA, "lpost.key")), logA)
	repoA := repositories.NewProjectRepository(dbA.DB)
	apiRepoA := repositories.NewAPIRepository(dbA.DB)
	projSvcA := services.NewProjectService(repoA, logA)
	projSvcA.AttachAPIRepository(apiRepoA)
	apiSvcA := services.NewAPIService(apiRepoA, repoA, projSvcA, services.NewAuthService(), logA)

	_, _ = projSvcA.CreateProject("Shared App", "Base", "https://api.local")
	_, _ = apiSvcA.CreateAPI("shared-app", "Base Ping", "", "GET", "/ping")
	syncA := services.NewCloudSyncService(cfgA, repoA, projSvcA, logA)
	_, _ = syncA.SelectLocalFolder(sharedFolder, false, false)
	if res, err := syncA.SyncNow(ctx, "sync"); err != nil || len(res.Uploaded) != 1 {
		t.Fatalf("initial sync A failed: res=%+v err=%v", res, err)
	}

	// Device B (Android) pulls initial project, edits it, and pushes back to shared folder.
	dirB := t.TempDir()
	dbB, _ := repositories.OpenDatabase(filepath.Join(dirB, "lpost.db"))
	defer func() { _ = dbB.Close() }()
	logB := services.NewLoggerService(dirB)
	cfgB := services.NewConfigService(filepath.Join(dirB, "config.enc"), services.NewCryptoService(filepath.Join(dirB, "lpost.key")), logB)
	repoB := repositories.NewProjectRepository(dbB.DB)
	apiRepoB := repositories.NewAPIRepository(dbB.DB)
	projSvcB := services.NewProjectService(repoB, logB)
	projSvcB.AttachAPIRepository(apiRepoB)
	apiSvcB := services.NewAPIService(apiRepoB, repoB, projSvcB, services.NewAuthService(), logB)

	syncB := services.NewCloudSyncService(cfgB, repoB, projSvcB, logB)
	_, _ = syncB.SelectLocalFolder(sharedFolder, false, false)
	if res, err := syncB.SyncNow(ctx, "sync"); err != nil || len(res.Downloaded) != 1 {
		t.Fatalf("initial sync B failed: res=%+v err=%v", res, err)
	}
	_, _ = apiSvcB.CreateAPI("shared-app", "From Android", "", "POST", "/android")
	if res, err := syncB.SyncNow(ctx, "sync"); err != nil || len(res.Uploaded) != 1 {
		t.Fatalf("upload from B failed: res=%+v err=%v", res, err)
	}

	// Device A independently edits the same project before syncing -> MUST report conflict!
	_, _ = apiSvcA.CreateAPI("shared-app", "From Windows", "", "PUT", "/windows")
	conflictRes, err := syncA.SyncNow(ctx, "sync")
	if err != nil {
		t.Fatalf("SyncNow A conflict detection error: %v", err)
	}
	if conflictRes.Status != "conflict" || len(conflictRes.Conflicts) != 1 || conflictRes.Conflicts[0].ProjectID != "shared-app" {
		t.Fatalf("expected 1 conflict for shared-app, got %+v", conflictRes)
	}

	// User chooses "remote" (download Android's cloud version) -> resolves cleanly without error.
	resolvedRes, err := syncA.SyncWithResolutions(ctx, "sync", map[string]string{"shared-app": "remote"})
	if err != nil {
		t.Fatalf("SyncWithResolutions remote error: %v", err)
	}
	if resolvedRes.Status != "synced" || len(resolvedRes.Downloaded) != 1 || len(resolvedRes.Conflicts) != 0 {
		t.Fatalf("expected resolved download, got %+v", resolvedRes)
	}
	if _, err := apiRepoA.GetAPI("shared-app", "from-android"); err != nil {
		t.Fatalf("expected Android API downloaded into Device A after remote resolution: %v", err)
	}
}
