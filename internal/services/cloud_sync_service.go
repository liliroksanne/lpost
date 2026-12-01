// Package services implements user-owned Cloud Drive backup and bidirectional workspace synchronization.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services/cloudsync"
)

const (
	syncManifestFileName = "lpost-manifest.json"
	syncProjectsDirName  = "projects"
)

// CloudSyncService orchestrates pluggable Cloud Drive authentication, folder selection, and local-first workspace sync.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudSyncService struct {
	mu          sync.Mutex
	syncing     bool
	configSvc   *ConfigService
	projectRepo *repositories.ProjectRepository
	projectSvc  *ProjectService
	logger      *LoggerService
	providers   map[string]cloudsync.Provider
	providerSeq []string
	onStatus    func(models.CloudDriveStatus)
	browserOpen func(string) error
}

// NewCloudSyncService constructs a CloudSyncService pre-registered with Google Drive plus Dropbox/OneDrive stubs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewCloudSyncService(
	configSvc *ConfigService,
	projectRepo *repositories.ProjectRepository,
	projectSvc *ProjectService,
	logger *LoggerService,
) *CloudSyncService {
	svc := &CloudSyncService{
		configSvc:   configSvc,
		projectRepo: projectRepo,
		projectSvc:  projectSvc,
		logger:      logger,
		providers:   make(map[string]cloudsync.Provider),
		browserOpen: openSystemBrowser,
	}
	svc.RegisterProvider(cloudsync.NewLocalFolderProvider())
	svc.RegisterProvider(cloudsync.NewGoogleDriveProvider())
	svc.RegisterProvider(cloudsync.NewDropboxStub())
	svc.RegisterProvider(cloudsync.NewOneDriveStub())
	return svc
}

// RegisterProvider adds or replaces a CloudDriveProvider adapter in the service registry.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) RegisterProvider(p cloudsync.Provider) {
	if p == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.providers[p.ID()]; !exists {
		s.providerSeq = append(s.providerSeq, p.ID())
	}
	s.providers[p.ID()] = p
}

// SetStatusCallback registers an optional callback invoked whenever Cloud Drive sync state transitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SetStatusCallback(cb func(models.CloudDriveStatus)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onStatus = cb
}

// SetBrowserOpener overrides system browser launching for tests or headless setups.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SetBrowserOpener(fn func(string) error) {
	if fn != nil {
		s.browserOpen = fn
	}
}

// GetStatus returns redacted Cloud Drive backup status safe for UI badges and CLI output.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) GetStatus() models.CloudDriveStatus {
	s.mu.Lock()
	isSyncing := s.syncing
	opts := s.providerOptionsLocked()
	s.mu.Unlock()

	cfg := s.readCloudConfig()
	pending, _ := s.projectRepo.CountPendingSyncProjects()

	connected := false
	if cfg.Provider == models.ProviderLocalFolder {
		connected = strings.TrimSpace(cfg.FolderID) != ""
	} else {
		connected = strings.TrimSpace(cfg.AccessToken) != "" || strings.TrimSpace(cfg.RefreshToken) != ""
	}
	state := "disconnected"
	if isSyncing {
		state = "syncing"
	} else if connected {
		if cfg.LastSyncState == "error" {
			state = "error"
		} else if cfg.FolderID == "" || pending > 0 {
			state = "pending"
		} else {
			state = "synced"
		}
	}

	return models.CloudDriveStatus{
		Provider:        cfg.Provider,
		Providers:       opts,
		HasClientID:     strings.TrimSpace(cfg.ClientID) != "",
		ClientID:        strings.TrimSpace(cfg.ClientID),
		HasClientSecret: strings.TrimSpace(cfg.ClientSecret) != "",
		Connected:       connected,
		AccountEmail:    cfg.AccountEmail,
		AccountName:     cfg.AccountName,
		FolderID:        cfg.FolderID,
		FolderName:      cfg.FolderName,
		FolderPath:      cfg.FolderPath,
		AutoSync:        cfg.AutoSync,
		ScrubSecrets:    cfg.ScrubSecrets,
		PendingCount:    pending,
		State:           state,
		LastSyncAt:      cfg.LastSyncAt,
		LastSyncMessage: cfg.LastSyncMessage,
	}
}

// SaveConfig persists Cloud Drive provider selection, OAuth client credentials, and backup options encrypted locally.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SaveConfig(in models.CloudDriveConfigInput) (models.CloudDriveStatus, error) {
	providerID := strings.TrimSpace(strings.ToLower(in.Provider))
	if providerID == "" {
		providerID = models.ProviderGoogleDrive
	}
	if _, err := s.getProvider(providerID); err != nil {
		return s.GetStatus(), err
	}

	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return s.GetStatus(), err
	}
	cloud := s.ensureCloudStruct(localCfg)
	cloud.Provider = providerID
	if trimmedID := strings.TrimSpace(in.ClientID); trimmedID != "" {
		cloud.ClientID = trimmedID
	}
	if strings.TrimSpace(in.ClientSecret) != "" {
		cloud.ClientSecret = strings.TrimSpace(in.ClientSecret)
	}
	cloud.AutoSync = in.AutoSync
	cloud.ScrubSecrets = in.ScrubSecrets
	localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.configSvc.Save(localCfg); err != nil {
		return s.GetStatus(), err
	}

	status := s.GetStatus()
	s.emitStatus(status)
	return status, nil
}

// StartInteractiveLogin runs an OAuth 2.0 PKCE loopback browser sign-in flow and saves encrypted tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) StartInteractiveLogin(ctx context.Context) (models.CloudDriveStatus, error) {
	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return s.GetStatus(), err
	}
	cloud := s.ensureCloudStruct(localCfg)
	provider, err := s.getProvider(cloud.Provider)
	if err != nil {
		return s.GetStatus(), err
	}
	if !provider.Available() {
		return s.GetStatus(), fmt.Errorf("%s is not yet available; select Google Drive", provider.DisplayName())
	}
	if strings.TrimSpace(cloud.ClientID) == "" {
		return s.GetStatus(), errors.New("configure your Google OAuth Client ID before signing in")
	}

	verifier, challenge, err := generatePKCE()
	if err != nil {
		return s.GetStatus(), err
	}
	stateToken, err := generateRandomURLSafe(24)
	if err != nil {
		return s.GetStatus(), err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return s.GetStatus(), fmt.Errorf("start local oauth callback listener: %w", err)
	}
	defer listener.Close()

	redirectURI := fmt.Sprintf("http://%s/oauth2/callback", listener.Addr().String())
	authURL, err := provider.BuildAuthURL(*cloud, redirectURI, stateToken, challenge)
	if err != nil {
		return s.GetStatus(), err
	}

	type cbResult struct {
		code string
		err  error
	}
	ch := make(chan cbResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errMsg := q.Get("error"); errMsg != "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(renderOAuthHTML(false, errMsg)))
			select {
			case ch <- cbResult{err: fmt.Errorf("oauth consent declined: %s", errMsg)}:
			default:
			}
			return
		}
		if q.Get("state") != stateToken {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(renderOAuthHTML(false, "Invalid OAuth state")))
			select {
			case ch <- cbResult{err: errors.New("oauth state mismatch")}:
			default:
			}
			return
		}
		code := q.Get("code")
		if code == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(renderOAuthHTML(false, "Missing authorization code")))
			select {
			case ch <- cbResult{err: errors.New("oauth callback missing code")}:
			default:
			}
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(renderOAuthHTML(true, "")))
		select {
		case ch <- cbResult{code: code}:
		default:
		}
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(listener) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := s.browserOpen(authURL); err != nil {
		return s.GetStatus(), fmt.Errorf("open browser for Google Drive login: %w", err)
	}

	waitCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	var res cbResult
	select {
	case res = <-ch:
	case <-waitCtx.Done():
		return s.GetStatus(), errors.New("google drive login timed out; please try again")
	}
	if res.err != nil {
		return s.GetStatus(), res.err
	}

	tok, err := provider.ExchangeCode(ctx, *cloud, res.code, redirectURI, verifier)
	if err != nil {
		return s.GetStatus(), err
	}

	email, name, _ := provider.GetAccountInfo(ctx, tok.AccessToken)
	cloud.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		cloud.RefreshToken = tok.RefreshToken
	}
	if tok.ExpiresIn > 0 {
		cloud.TokenExpiry = time.Now().UTC().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
	}
	cloud.AccountEmail = email
	cloud.AccountName = name
	cloud.LastSyncState = "pending"
	cloud.LastSyncMessage = "Connected to " + provider.DisplayName()
	localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.configSvc.Save(localCfg); err != nil {
		return s.GetStatus(), err
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "cloudsync.login", map[string]any{
			"provider": provider.ID(),
			"email":    email,
		})
	}

	status := s.GetStatus()
	s.emitStatus(status)
	return status, nil
}

// Disconnect removes stored Cloud Drive tokens while keeping local SQLite workspace data untouched.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) Disconnect() (models.CloudDriveStatus, error) {
	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return s.GetStatus(), err
	}
	cloud := s.ensureCloudStruct(localCfg)
	cloud.AccessToken = ""
	cloud.RefreshToken = ""
	cloud.TokenExpiry = ""
	cloud.AccountEmail = ""
	cloud.AccountName = ""
	if cloud.Provider == models.ProviderLocalFolder {
		cloud.FolderID = ""
		cloud.FolderName = ""
		cloud.FolderPath = ""
	}
	cloud.LastSyncState = "disconnected"
	cloud.LastSyncMessage = ""
	localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.configSvc.Save(localCfg); err != nil {
		return s.GetStatus(), err
	}
	status := s.GetStatus()
	s.emitStatus(status)
	return status, nil
}

// DetectDesktopCloudFolders scans mounted Google Drive (e.g. G:\Mi unidad), OneDrive, and Dropbox desktop folders.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) DetectDesktopCloudFolders() []models.DetectedCloudFolder {
	return cloudsync.DetectDesktopCloudFolders()
}

// SelectLocalFolder binds a local/mounted cloud desktop folder (such as G:\Mi unidad\lpost) for zero-OAuth backup.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SelectLocalFolder(dirPath string, autoSync, scrubSecrets bool) (models.CloudDriveStatus, error) {
	cleanPath := filepath.Clean(strings.TrimSpace(dirPath))
	if cleanPath == "" || cleanPath == "." {
		return s.GetStatus(), errors.New("backup folder path is required (e.g. G:\\Mi unidad\\lpost)")
	}
	if err := os.MkdirAll(cleanPath, 0o755); err != nil {
		return s.GetStatus(), fmt.Errorf("cannot access or create folder %q: %w", cleanPath, err)
	}

	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return s.GetStatus(), err
	}
	cloud := s.ensureCloudStruct(localCfg)
	cloud.Provider = models.ProviderLocalFolder
	cloud.FolderID = cleanPath
	cloud.FolderName = filepath.Base(cleanPath)
	cloud.FolderPath = cleanPath
	cloud.AccountName = "Carpeta Escritorio"
	cloud.AccountEmail = ""
	cloud.AutoSync = autoSync
	cloud.ScrubSecrets = scrubSecrets
	cloud.LastSyncState = "pending"
	cloud.LastSyncMessage = "Carpeta configurada: " + cleanPath
	localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.configSvc.Save(localCfg); err != nil {
		return s.GetStatus(), err
	}
	status := s.GetStatus()
	s.emitStatus(status)
	return status, nil
}

// ListFolders queries subfolders inside parentID ("root" if empty) for the interactive Drive folder picker.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) ListFolders(ctx context.Context, parentID, search string) ([]models.CloudDriveFolder, error) {
	provider, accessToken, _, err := s.resolveConnectedProvider(ctx)
	if err != nil {
		return nil, err
	}
	return provider.ListFolders(ctx, accessToken, parentID, search)
}

// CreateFolder creates a new folder inside parentID ("root" if empty) on the connected Cloud Drive.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) CreateFolder(ctx context.Context, parentID, name string) (*models.CloudDriveFolder, error) {
	provider, accessToken, _, err := s.resolveConnectedProvider(ctx)
	if err != nil {
		return nil, err
	}
	return provider.CreateFolder(ctx, accessToken, parentID, name)
}

// SelectFolder binds a user-chosen Cloud Drive folder as the active workspace backup destination.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SelectFolder(folderID, folderName, folderPath string) (models.CloudDriveStatus, error) {
	cleanID := strings.TrimSpace(folderID)
	if cleanID == "" {
		return s.GetStatus(), errors.New("folder id is required")
	}
	cleanName := strings.TrimSpace(folderName)
	if cleanName == "" {
		cleanName = cleanID
	}
	cleanPath := strings.TrimSpace(folderPath)
	if cleanPath == "" {
		cleanPath = cleanName
	}

	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return s.GetStatus(), err
	}
	cloud := s.ensureCloudStruct(localCfg)
	cloud.FolderID = cleanID
	cloud.FolderName = cleanName
	cloud.FolderPath = cleanPath
	localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.configSvc.Save(localCfg); err != nil {
		return s.GetStatus(), err
	}
	status := s.GetStatus()
	s.emitStatus(status)
	return status, nil
}

// SyncNow synchronizes local SQLite projects against the selected Cloud Drive folder ("sync", "push", or "pull").
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SyncNow(ctx context.Context, direction string) (*models.SyncRunResult, error) {
	return s.SyncWithResolutions(ctx, direction, nil)
}

// SyncWithResolutions synchronizes local SQLite projects against Cloud Drive, applying per-project conflict choices ("local" | "remote" | "skip") when provided.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) SyncWithResolutions(
	ctx context.Context,
	direction string,
	resolutions map[string]string,
) (*models.SyncRunResult, error) {
	dir := strings.ToLower(strings.TrimSpace(direction))
	if dir == "" {
		dir = "sync"
	}
	if dir != "sync" && dir != "push" && dir != "pull" {
		return nil, fmt.Errorf("unsupported sync direction %q: use sync, push, or pull", dir)
	}

	s.mu.Lock()
	if s.syncing {
		s.mu.Unlock()
		return nil, errors.New("a cloud drive sync is already in progress")
	}
	s.syncing = true
	s.mu.Unlock()
	s.emitStatus(s.GetStatus())

	defer func() {
		s.mu.Lock()
		s.syncing = false
		s.mu.Unlock()
		s.emitStatus(s.GetStatus())
	}()

	provider, accessToken, cloudCfg, err := s.resolveConnectedProvider(ctx)
	if err != nil {
		s.recordSyncOutcome("error", err.Error(), nil)
		return nil, err
	}
	if strings.TrimSpace(cloudCfg.FolderID) == "" {
		err = errors.New("select a Drive backup folder before syncing")
		s.recordSyncOutcome("error", err.Error(), nil)
		return nil, err
	}

	result, updatedHashes, err := s.executeSync(ctx, provider, accessToken, cloudCfg, dir, resolutions)
	if err != nil {
		s.recordSyncOutcome("error", err.Error(), nil)
		if s.logger != nil {
			s.logger.WriteFailureSnapshot("cloudsync."+dir, "", "", err, map[string]any{
				"provider": provider.ID(),
				"folderId": cloudCfg.FolderID,
			})
		}
		return nil, err
	}

	outcomeState := "synced"
	if len(result.Conflicts) > 0 {
		outcomeState = "pending"
	}
	s.recordSyncOutcome(outcomeState, result.Message, updatedHashes)
	if s.logger != nil {
		s.logger.LogEvent("info", "cloudsync."+dir, map[string]any{
			"provider":   provider.ID(),
			"folderId":   cloudCfg.FolderID,
			"uploaded":   len(result.Uploaded),
			"downloaded": len(result.Downloaded),
			"conflicts":  len(result.Conflicts),
		})
	}
	return result, nil
}

// StartBackgroundLoop periodically synchronizes pending local changes when AutoSync is enabled and connected.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) StartBackgroundLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				st := s.GetStatus()
				if st.Connected && st.AutoSync && st.FolderID != "" && st.State != "syncing" {
					_, _ = s.SyncNow(ctx, "sync")
				}
			}
		}
	}()
}

// executeSync diffs local SQLite projects against lpost-manifest.json, detects genuine two-way conflicts, and applies resolved actions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) executeSync(
	ctx context.Context,
	provider cloudsync.Provider,
	accessToken string,
	cloudCfg models.CloudDriveConfig,
	direction string,
	resolutions map[string]string,
) (*models.SyncRunResult, map[string]string, error) {
	rootFiles, err := provider.ListFiles(ctx, accessToken, cloudCfg.FolderID)
	if err != nil {
		return nil, nil, fmt.Errorf("list backup folder files: %w", err)
	}

	var manifestFileID string
	var projectsFolderID string
	for _, f := range rootFiles {
		if f.Name == syncManifestFileName {
			manifestFileID = f.ID
		}
		if f.Name == syncProjectsDirName {
			projectsFolderID = f.ID
		}
	}

	if projectsFolderID == "" {
		created, cErr := provider.CreateFolder(ctx, accessToken, cloudCfg.FolderID, syncProjectsDirName)
		if cErr != nil {
			return nil, nil, fmt.Errorf("create remote projects subfolder: %w", cErr)
		}
		projectsFolderID = created.ID
	}

	manifest := models.SyncManifest{
		Kind:          models.KindSyncManifest,
		SchemaVersion: models.SchemaVersion,
		Attribution:   fmt.Sprintf("%s by %s", models.AppName, models.AppOwner),
		Projects:      make(map[string]models.SyncManifestProject),
	}
	if manifestFileID != "" {
		rawManifest, rErr := provider.ReadFile(ctx, accessToken, manifestFileID)
		if rErr != nil {
			return nil, nil, fmt.Errorf("read remote sync manifest: %w", rErr)
		}
		if len(rawManifest) > 0 {
			_ = json.Unmarshal(rawManifest, &manifest)
			if manifest.Projects == nil {
				manifest.Projects = make(map[string]models.SyncManifestProject)
			}
		}
	}

	remoteFiles, err := provider.ListFiles(ctx, accessToken, projectsFolderID)
	if err != nil {
		return nil, nil, fmt.Errorf("list remote project bundles: %w", err)
	}
	remoteFileByName := make(map[string]models.CloudDriveFile, len(remoteFiles))
	for _, rf := range remoteFiles {
		remoteFileByName[rf.Name] = rf
	}

	localStates, err := s.projectRepo.ListSyncProjectStates()
	if err != nil {
		return nil, nil, err
	}
	localByID := make(map[string]models.ProjectSyncMeta, len(localStates))
	allIDsMap := make(map[string]struct{})
	for _, st := range localStates {
		localByID[st.ID] = st
		allIDsMap[st.ID] = struct{}{}
	}
	for id := range manifest.Projects {
		allIDsMap[id] = struct{}{}
	}

	allIDs := make([]string, 0, len(allIDsMap))
	for id := range allIDsMap {
		allIDs = append(allIDs, id)
	}
	sort.Strings(allIDs)

	res := &models.SyncRunResult{
		Direction:     direction,
		Status:        "synced",
		Uploaded:      []string{},
		Downloaded:    []string{},
		DeletedRemote: []string{},
		DeletedLocal:  []string{},
		Unchanged:     []string{},
		Conflicts:     []models.SyncConflict{},
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	}

	nextHashes := make(map[string]string, len(cloudCfg.SyncedHashes)+len(allIDs))
	for k, v := range cloudCfg.SyncedHashes {
		nextHashes[k] = v
	}

	manifestDirty := manifestFileID == ""
	for _, id := range allIDs {
		localMeta, hasLocal := localByID[id]
		remoteMeta, hasRemote := manifest.Projects[id]
		fileName := id + ".lpost.project.json"

		// Precompute local bundle hash when both sides exist during bidirectional sync for exact 3-way conflict detection.
		localBundleJSON := ""
		localHash := ""
		if direction == "sync" && hasLocal && hasRemote && localMeta.DeletedAt == nil {
			if raw, expErr := s.projectSvc.ExportProjectJSONWithOptions(id, cloudCfg.ScrubSecrets); expErr == nil {
				localBundleJSON = raw
				sum := sha256.Sum256([]byte(raw))
				localHash = hex.EncodeToString(sum[:])
			}
		}

		resolutionChoice := ""
		if resolutions != nil {
			resolutionChoice = strings.ToLower(strings.TrimSpace(resolutions[id]))
		}

		action, conflictReason := decideSyncActionWithConflict(
			direction,
			hasLocal,
			localMeta,
			localHash,
			hasRemote,
			remoteMeta,
			nextHashes[id],
			cloudCfg.LastSyncAt,
			resolutionChoice,
		)

		switch action {
		case "conflict":
			projName := localMeta.Name
			if projName == "" {
				projName = remoteMeta.Name
			}
			if projName == "" {
				projName = id
			}
			res.Conflicts = append(res.Conflicts, models.SyncConflict{
				ProjectID:       id,
				ProjectName:     projName,
				LocalUpdatedAt:  localMeta.UpdatedAt,
				RemoteUpdatedAt: remoteMeta.UpdatedAt,
				LocalDeleted:    hasLocal && localMeta.DeletedAt != nil,
				RemoteDeleted:   hasRemote && remoteMeta.DeletedAt != nil,
				Reason:          conflictReason,
			})

		case "upload":
			bundleJSON := localBundleJSON
			if bundleJSON == "" {
				var expErr error
				bundleJSON, expErr = s.projectSvc.ExportProjectJSONWithOptions(id, cloudCfg.ScrubSecrets)
				if expErr != nil {
					return nil, nil, fmt.Errorf("export project %q for backup: %w", id, expErr)
				}
			}
			sum := sha256.Sum256([]byte(bundleJSON))
			hashHex := hex.EncodeToString(sum[:])
			existingID := ""
			if rf, ok := remoteFileByName[fileName]; ok {
				existingID = rf.ID
			}
			saved, wErr := provider.WriteFile(ctx, accessToken, projectsFolderID, existingID, fileName, "application/json", []byte(bundleJSON))
			if wErr != nil {
				return nil, nil, fmt.Errorf("upload project %q to Drive: %w", id, wErr)
			}
			remoteFileByName[fileName] = *saved
			manifest.Projects[id] = models.SyncManifestProject{
				ID:        id,
				Name:      localMeta.Name,
				FileName:  fileName,
				UpdatedAt: localMeta.UpdatedAt,
				SHA256:    hashHex,
				DeletedAt: nil,
			}
			nextHashes[id] = hashHex
			_ = s.projectRepo.MarkProjectSynced(id)
			res.Uploaded = append(res.Uploaded, id)
			manifestDirty = true

		case "delete_remote":
			if rf, ok := remoteFileByName[fileName]; ok {
				_ = provider.DeleteFile(ctx, accessToken, rf.ID)
				delete(remoteFileByName, fileName)
			}
			delAt := localMeta.UpdatedAt
			if localMeta.DeletedAt != nil {
				delAt = *localMeta.DeletedAt
			}
			manifest.Projects[id] = models.SyncManifestProject{
				ID:        id,
				Name:      localMeta.Name,
				FileName:  fileName,
				UpdatedAt: localMeta.UpdatedAt,
				DeletedAt: &delAt,
			}
			delete(nextHashes, id)
			_ = s.projectRepo.MarkProjectSynced(id)
			res.DeletedRemote = append(res.DeletedRemote, id)
			manifestDirty = true

		case "download":
			targetName := remoteMeta.FileName
			if targetName == "" {
				targetName = fileName
			}
			rf, ok := remoteFileByName[targetName]
			if !ok {
				continue
			}
			rawBundle, rErr := provider.ReadFile(ctx, accessToken, rf.ID)
			if rErr != nil {
				return nil, nil, fmt.Errorf("download project %q from Drive: %w", id, rErr)
			}
			if _, impErr := s.projectSvc.ImportProjectJSON(string(rawBundle), models.ImportModeUpsert); impErr != nil {
				return nil, nil, fmt.Errorf("import remote project %q: %w", id, impErr)
			}
			if remoteMeta.SHA256 != "" {
				nextHashes[id] = remoteMeta.SHA256
			} else {
				sum := sha256.Sum256(rawBundle)
				nextHashes[id] = hex.EncodeToString(sum[:])
			}
			_ = s.projectRepo.MarkProjectSynced(id)
			res.Downloaded = append(res.Downloaded, id)

		case "delete_local":
			if hasLocal && localMeta.DeletedAt == nil {
				_ = s.projectRepo.SoftDeleteProject(id)
				_ = s.projectRepo.MarkProjectSynced(id)
				delete(nextHashes, id)
				res.DeletedLocal = append(res.DeletedLocal, id)
			}

		default:
			if hasLocal && localMeta.PendingSync && direction != "pull" && resolutionChoice != "skip" {
				_ = s.projectRepo.MarkProjectSynced(id)
			}
			if localHash != "" {
				nextHashes[id] = localHash
			} else if remoteMeta.SHA256 != "" {
				nextHashes[id] = remoteMeta.SHA256
			}
			res.Unchanged = append(res.Unchanged, id)
		}
	}

	if manifestDirty {
		manifest.Kind = models.KindSyncManifest
		manifest.SchemaVersion = models.SchemaVersion
		manifest.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		manifest.Attribution = fmt.Sprintf("%s by %s", models.AppName, models.AppOwner)
		rawManifest, _ := json.MarshalIndent(manifest, "", "  ")
		if _, err := provider.WriteFile(ctx, accessToken, cloudCfg.FolderID, manifestFileID, syncManifestFileName, "application/json", rawManifest); err != nil {
			return nil, nil, fmt.Errorf("write remote sync manifest: %w", err)
		}
	}

	if len(res.Conflicts) > 0 {
		res.Status = "conflict"
		res.Message = fmt.Sprintf(
			"Conflicts: %d | Uploaded: %d | Downloaded: %d | Unchanged: %d",
			len(res.Conflicts), len(res.Uploaded), len(res.Downloaded), len(res.Unchanged),
		)
	} else {
		res.Message = fmt.Sprintf(
			"Uploaded: %d | Downloaded: %d | Unchanged: %d",
			len(res.Uploaded), len(res.Downloaded), len(res.Unchanged),
		)
	}
	return res, nextHashes, nil
}

// decideSyncActionWithConflict evaluates 3-way sync state (local, remote, last synced hash) and flags genuine conflicts only when both sides diverged.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func decideSyncActionWithConflict(
	direction string,
	hasLocal bool,
	localMeta models.ProjectSyncMeta,
	localHash string,
	hasRemote bool,
	remoteMeta models.SyncManifestProject,
	baseHash string,
	lastSyncAtRaw string,
	resolutionChoice string,
) (string, string) {
	localDeleted := hasLocal && localMeta.DeletedAt != nil
	remoteDeleted := hasRemote && remoteMeta.DeletedAt != nil

	// Explicit user conflict resolution overrides automatic diffing.
	if resolutionChoice == "local" {
		if !hasLocal {
			return "noop", ""
		}
		if localDeleted {
			if hasRemote && !remoteDeleted {
				return "delete_remote", ""
			}
			return "noop", ""
		}
		return "upload", ""
	}
	if resolutionChoice == "remote" {
		if !hasRemote {
			return "noop", ""
		}
		if remoteDeleted {
			if hasLocal && !localDeleted {
				return "delete_local", ""
			}
			return "noop", ""
		}
		return "download", ""
	}
	if resolutionChoice == "skip" {
		return "noop", ""
	}

	switch direction {
	case "push":
		if !hasLocal {
			return "noop", ""
		}
		if localDeleted {
			if hasRemote && !remoteDeleted {
				return "delete_remote", ""
			}
			return "noop", ""
		}
		return "upload", ""

	case "pull":
		if !hasRemote {
			return "noop", ""
		}
		if remoteDeleted {
			if hasLocal && !localDeleted {
				return "delete_local", ""
			}
			return "noop", ""
		}
		return "download", ""

	default: // bidirectional "sync"
		if hasLocal && !hasRemote {
			if localDeleted {
				return "noop", ""
			}
			return "upload", ""
		}
		if !hasLocal && hasRemote {
			if remoteDeleted {
				return "noop", ""
			}
			return "download", ""
		}

		// Both local and remote exist: check if identical first (never a conflict).
		if !localDeleted && !remoteDeleted && localHash != "" && remoteMeta.SHA256 != "" && localHash == remoteMeta.SHA256 {
			return "noop", ""
		}
		if localDeleted && remoteDeleted {
			return "noop", ""
		}

		localTime := parseRFC3339(localMeta.UpdatedAt)
		remoteTime := parseRFC3339(remoteMeta.UpdatedAt)
		lastSyncTime := parseRFC3339(lastSyncAtRaw)

		localChanged := localMeta.PendingSync ||
			(baseHash != "" && localHash != "" && localHash != baseHash) ||
			(baseHash == "" && !lastSyncTime.IsZero() && localTime.After(lastSyncTime))

		remoteChanged := (baseHash != "" && remoteMeta.SHA256 != "" && remoteMeta.SHA256 != baseHash) ||
			(baseHash == "" && !lastSyncTime.IsZero() && remoteTime.After(lastSyncTime)) ||
			(baseHash == "" && remoteTime.After(localTime))

		// First-time sync where both devices already hold different versions of the same project -> ask user!
		if baseHash == "" && !localDeleted && !remoteDeleted && localHash != "" && remoteMeta.SHA256 != "" && localHash != remoteMeta.SHA256 {
			if localMeta.PendingSync || (!localTime.IsZero() && !remoteTime.IsZero() && !localTime.Equal(remoteTime)) {
				if localChanged && remoteChanged {
					return "conflict", "both_modified"
				}
				if lastSyncTime.IsZero() && localMeta.PendingSync {
					return "conflict", "both_modified"
				}
			}
		}

		if localDeleted && !remoteDeleted {
			if remoteChanged {
				return "conflict", "remote_modified_local_deleted"
			}
			return "delete_remote", ""
		}
		if remoteDeleted && !localDeleted {
			if localChanged {
				return "conflict", "local_modified_remote_deleted"
			}
			return "delete_local", ""
		}

		if localChanged && remoteChanged {
			return "conflict", "both_modified"
		}
		if localChanged {
			return "upload", ""
		}
		if remoteChanged {
			return "download", ""
		}
		if localTime.After(remoteTime) {
			return "upload", ""
		}
		if remoteTime.After(localTime) {
			return "download", ""
		}
		return "noop", ""
	}
}

// resolveConnectedProvider loads the active provider and refreshes the access token when near expiry.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) resolveConnectedProvider(ctx context.Context) (cloudsync.Provider, string, models.CloudDriveConfig, error) {
	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return nil, "", models.CloudDriveConfig{}, err
	}
	cloud := s.ensureCloudStruct(localCfg)
	provider, err := s.getProvider(cloud.Provider)
	if err != nil {
		return nil, "", *cloud, err
	}
	if cloud.Provider == models.ProviderLocalFolder {
		if strings.TrimSpace(cloud.FolderID) == "" {
			return nil, "", *cloud, errors.New("select a desktop cloud folder before syncing")
		}
		return provider, "local-folder", *cloud, nil
	}
	if strings.TrimSpace(cloud.AccessToken) == "" && strings.TrimSpace(cloud.RefreshToken) == "" {
		return nil, "", *cloud, errors.New("not signed in to Cloud Drive")
	}

	needsRefresh := strings.TrimSpace(cloud.AccessToken) == ""
	if !needsRefresh && cloud.TokenExpiry != "" {
		if exp := parseRFC3339(cloud.TokenExpiry); !exp.IsZero() && time.Until(exp) < 90*time.Second {
			needsRefresh = true
		}
	}
	if needsRefresh && strings.TrimSpace(cloud.RefreshToken) != "" {
		tok, rErr := provider.RefreshAccessToken(ctx, *cloud)
		if rErr != nil {
			return nil, "", *cloud, fmt.Errorf("refresh cloud drive token: %w", rErr)
		}
		cloud.AccessToken = tok.AccessToken
		if tok.RefreshToken != "" {
			cloud.RefreshToken = tok.RefreshToken
		}
		if tok.ExpiresIn > 0 {
			cloud.TokenExpiry = time.Now().UTC().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
		}
		localCfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = s.configSvc.Save(localCfg)
	}
	return provider, cloud.AccessToken, *cloud, nil
}

// recordSyncOutcome persists the last sync timestamp, state, synced project hashes, and summary message to encrypted config.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) recordSyncOutcome(state, message string, syncedHashes map[string]string) {
	localCfg, err := s.configSvc.LoadOrDefault()
	if err != nil {
		return
	}
	cloud := s.ensureCloudStruct(localCfg)
	cloud.LastSyncAt = time.Now().UTC().Format(time.RFC3339)
	cloud.LastSyncState = state
	cloud.LastSyncMessage = message
	if syncedHashes != nil {
		cloud.SyncedHashes = syncedHashes
	}
	localCfg.UpdatedAt = cloud.LastSyncAt
	_ = s.configSvc.Save(localCfg)
}

// readCloudConfig safely loads CloudDriveConfig with Google Drive defaults.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) readCloudConfig() models.CloudDriveConfig {
	localCfg, err := s.configSvc.Load()
	if err != nil || localCfg == nil || localCfg.CloudDrive == nil {
		return models.CloudDriveConfig{Provider: models.ProviderGoogleDrive}
	}
	cp := *localCfg.CloudDrive
	if cp.Provider == "" {
		cp.Provider = models.ProviderGoogleDrive
	}
	return cp
}

// ensureCloudStruct initializes LocalConfig.CloudDrive with Google Drive defaults if nil.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) ensureCloudStruct(localCfg *models.LocalConfig) *models.CloudDriveConfig {
	if localCfg.CloudDrive == nil {
		localCfg.CloudDrive = &models.CloudDriveConfig{
			Provider: models.ProviderGoogleDrive,
		}
	}
	if localCfg.CloudDrive.Provider == "" {
		localCfg.CloudDrive.Provider = models.ProviderGoogleDrive
	}
	return localCfg.CloudDrive
}

// getProvider fetches a registered provider by canonical ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) getProvider(id string) (cloudsync.Provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		id = models.ProviderGoogleDrive
	}
	p, ok := s.providers[id]
	if !ok {
		return nil, fmt.Errorf("unknown cloud provider %q", id)
	}
	return p, nil
}

// providerOptionsLocked returns registered providers in deterministic registration order.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) providerOptionsLocked() []models.CloudProviderOption {
	opts := make([]models.CloudProviderOption, 0, len(s.providerSeq))
	for _, id := range s.providerSeq {
		if p, ok := s.providers[id]; ok {
			opts = append(opts, models.CloudProviderOption{
				ID:          p.ID(),
				Name:        p.DisplayName(),
				Available:   p.Available(),
				Description: p.Description(),
			})
		}
	}
	return opts
}

// emitStatus notifies registered UI listeners of Cloud Drive state transitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *CloudSyncService) emitStatus(st models.CloudDriveStatus) {
	s.mu.Lock()
	cb := s.onStatus
	s.mu.Unlock()
	if cb != nil {
		cb(st)
	}
}

// generatePKCE produces an RFC 7636 verifier and S256 challenge pair.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func generatePKCE() (string, string, error) {
	verifier, err := generateRandomURLSafe(32)
	if err != nil {
		return "", "", err
	}
	digest := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(digest[:])
	return verifier, challenge, nil
}

// generateRandomURLSafe returns a base64url-encoded cryptographic random token.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func generateRandomURLSafe(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// parseRFC3339 parses RFC3339Nano or RFC3339 timestamps safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func parseRFC3339(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t
	}
	return time.Time{}
}

// openSystemBrowser launches the OS default web browser to the given OAuth URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func openSystemBrowser(targetURL string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	case "darwin":
		return exec.Command("open", targetURL).Start()
	default:
		return exec.Command("xdg-open", targetURL).Start()
	}
}

// renderOAuthHTML builds a Light Cyberpunk Console confirmation page for the loopback OAuth callback.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func renderOAuthHTML(success bool, errMsg string) string {
	title := "LPOST // GOOGLE DRIVE CONECTADO"
	body := "Tu cuenta de Google Drive quedó conectada correctamente. Ya puedes cerrar esta pestaña y volver a LPost."
	accent := "#1F8A5B"
	if !success {
		title = "LPOST // ERROR DE CONEXIÓN"
		body = "No se pudo completar el inicio de sesión: " + errMsg
		accent = "#D6365C"
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="es">
<head><meta charset="utf-8"><title>%s</title></head>
<body style="background:#F6F3F6;color:#1E161B;font-family:Consolas,monospace;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;">
  <div style="background:#FAF8FA;border:2px solid #D6CAD3;padding:28px 32px;max-width:480px;border-radius:6px;box-shadow:0 8px 24px rgba(30,22,27,0.08);">
    <div style="color:#EB5E9B;font-weight:700;letter-spacing:1.2px;margin-bottom:10px;">%s</div>
    <p style="margin:0 0 14px 0;line-height:1.5;color:%s;">%s</p>
    <div style="font-size:11px;color:#6E5D68;">LPost &mdash; Liliana Roksanne Diaz Maldonado</div>
  </div>
</body>
</html>`, title, title, accent, body)
}
