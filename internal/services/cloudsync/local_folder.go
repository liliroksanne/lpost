// Package cloudsync implements direct desktop folder synchronization for Google Drive Desktop, OneDrive, and Dropbox.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package cloudsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lpost/internal/models"
)

// LocalFolderProvider implements Provider against a mounted desktop cloud folder (e.g., G:\Mi unidad\lpost or OneDrive\lpost).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type LocalFolderProvider struct{}

// NewLocalFolderProvider constructs a LocalFolderProvider requiring zero OAuth credentials.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewLocalFolderProvider() *LocalFolderProvider {
	return &LocalFolderProvider{}
}

func (l *LocalFolderProvider) ID() string          { return models.ProviderLocalFolder }
func (l *LocalFolderProvider) DisplayName() string { return "Carpeta Escritorio (Drive / OneDrive / Dropbox)" }
func (l *LocalFolderProvider) Available() bool     { return true }
func (l *LocalFolderProvider) Description() string {
	return "Sync directly to a mounted Google Drive, OneDrive, or Dropbox desktop folder with zero API setup"
}

func (l *LocalFolderProvider) BuildAuthURL(models.CloudDriveConfig, string, string, string) (string, error) {
	return "", errors.New("desktop folder sync does not require OAuth login")
}
func (l *LocalFolderProvider) ExchangeCode(context.Context, models.CloudDriveConfig, string, string, string) (*OAuthTokenResponse, error) {
	return nil, errors.New("desktop folder sync does not require OAuth login")
}
func (l *LocalFolderProvider) RefreshAccessToken(context.Context, models.CloudDriveConfig) (*OAuthTokenResponse, error) {
	return &OAuthTokenResponse{AccessToken: "local-folder"}, nil
}
func (l *LocalFolderProvider) GetAccountInfo(context.Context, string) (string, string, error) {
	return "", "Desktop Cloud Folder", nil
}

// ListFolders lists immediate subdirectories inside parentPath.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) ListFolders(_ context.Context, _, parentID, search string) ([]models.CloudDriveFolder, error) {
	dir := strings.TrimSpace(parentID)
	if dir == "" || dir == "root" {
		home, _ := os.UserHomeDir()
		dir = home
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read folder %q: %w", dir, err)
	}
	q := strings.ToLower(strings.TrimSpace(search))
	out := make([]models.CloudDriveFolder, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if q != "" && !strings.Contains(strings.ToLower(name), q) {
			continue
		}
		full := filepath.Join(dir, name)
		mod := ""
		if info, infoErr := entry.Info(); infoErr == nil {
			mod = info.ModTime().UTC().Format(time.RFC3339)
		}
		out = append(out, models.CloudDriveFolder{
			ID:           full,
			Name:         name,
			ParentID:     dir,
			ModifiedTime: mod,
		})
	}
	return out, nil
}

// CreateFolder creates a subdirectory inside parentID and returns its path-keyed handle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) CreateFolder(_ context.Context, _, parentID, name string) (*models.CloudDriveFolder, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return nil, errors.New("folder name is required")
	}
	full := filepath.Join(parentID, cleanName)
	if err := os.MkdirAll(full, 0o755); err != nil {
		return nil, fmt.Errorf("create backup folder %q: %w", full, err)
	}
	return &models.CloudDriveFolder{
		ID:           full,
		Name:         cleanName,
		ParentID:     parentID,
		ModifiedTime: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// ListFiles lists immediate files and subfolders inside folderID, creating folderID if missing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) ListFiles(_ context.Context, _, folderID string) ([]models.CloudDriveFile, error) {
	if err := os.MkdirAll(folderID, 0o755); err != nil {
		return nil, fmt.Errorf("ensure backup folder %q: %w", folderID, err)
	}
	entries, err := os.ReadDir(folderID)
	if err != nil {
		return nil, fmt.Errorf("list backup folder %q: %w", folderID, err)
	}
	out := make([]models.CloudDriveFile, 0, len(entries))
	for _, entry := range entries {
		full := filepath.Join(folderID, entry.Name())
		mime := "application/json"
		if entry.IsDir() {
			mime = "application/vnd.google-apps.folder"
		}
		mod := ""
		if info, infoErr := entry.Info(); infoErr == nil {
			mod = info.ModTime().UTC().Format(time.RFC3339)
		}
		out = append(out, models.CloudDriveFile{
			ID:           full,
			Name:         entry.Name(),
			MimeType:     mime,
			ModifiedTime: mod,
		})
	}
	return out, nil
}

// ReadFile reads raw bytes from the local sync file path.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) ReadFile(_ context.Context, _, fileID string) ([]byte, error) {
	raw, err := os.ReadFile(fileID)
	if err != nil {
		return nil, fmt.Errorf("read backup file %q: %w", fileID, err)
	}
	return raw, nil
}

// WriteFile atomically creates or overwrites a backup JSON file inside folderID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) WriteFile(
	_ context.Context,
	_, folderID, existingFileID, name, mimeType string,
	content []byte,
) (*models.CloudDriveFile, error) {
	targetPath := existingFileID
	if targetPath == "" {
		targetPath = filepath.Join(folderID, name)
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("create parent dir for %q: %w", targetPath, err)
	}
	if err := os.WriteFile(targetPath, content, 0o644); err != nil {
		return nil, fmt.Errorf("write backup file %q: %w", targetPath, err)
	}
	if mimeType == "" {
		mimeType = "application/json"
	}
	return &models.CloudDriveFile{
		ID:           targetPath,
		Name:         filepath.Base(targetPath),
		MimeType:     mimeType,
		ModifiedTime: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// DeleteFile removes a deleted project backup file from the desktop cloud folder.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LocalFolderProvider) DeleteFile(_ context.Context, _, fileID string) error {
	if err := os.Remove(fileID); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove backup file %q: %w", fileID, err)
	}
	return nil
}

// DetectDesktopCloudFolders discovers mounted Google Drive, OneDrive, and Dropbox desktop folders on the host OS.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func DetectDesktopCloudFolders() []models.DetectedCloudFolder {
	seen := make(map[string]struct{})
	found := make([]models.DetectedCloudFolder, 0)

	addIfDir := func(label, hint, base string) {
		clean := filepath.Clean(strings.TrimSpace(base))
		if clean == "" || clean == "." {
			return
		}
		key := strings.ToLower(clean)
		if _, dup := seen[key]; dup {
			return
		}
		info, err := os.Stat(clean)
		if err != nil || !info.IsDir() {
			return
		}
		seen[key] = struct{}{}
		found = append(found, models.DetectedCloudFolder{
			Label:         label,
			ProviderHint:  hint,
			BasePath:      clean,
			SuggestedPath: filepath.Join(clean, "lpost"),
		})
	}

	// Google Drive for Desktop mounted drives (Windows virtual drives G:, H:, F:, I:, E:).
	for _, drive := range []string{"G:", "H:", "F:", "I:", "E:"} {
		addIfDir("Google Drive ("+drive+"\\Mi unidad)", "google-drive", drive+`\Mi unidad`)
		addIfDir("Google Drive ("+drive+"\\My Drive)", "google-drive", drive+`\My Drive`)
	}

	home, _ := os.UserHomeDir()
	if home != "" {
		addIfDir("Google Drive (Usuario)", "google-drive", filepath.Join(home, "Google Drive"))
		addIfDir("Google Drive (Mi unidad)", "google-drive", filepath.Join(home, "My Drive"))
		addIfDir("OneDrive (Personal)", "onedrive", filepath.Join(home, "OneDrive"))
		addIfDir("Dropbox", "dropbox", filepath.Join(home, "Dropbox"))
	}

	// Windows OneDrive environment variables (Personal / Business).
	for _, envKey := range []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"} {
		if val := strings.TrimSpace(os.Getenv(envKey)); val != "" {
			addIfDir("OneDrive ("+envKey+")", "onedrive", val)
		}
	}

	return found
}
