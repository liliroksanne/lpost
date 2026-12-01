// Package models defines Cloud Drive backup, sync manifest, and local JWT server contracts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

const (
	// KindSyncManifest identifies the workspace revision index stored inside the user's Cloud Drive folder.
	KindSyncManifest = "lpost.sync.manifest"

	// ProviderLocalFolder backs up directly into a mounted desktop cloud folder (Google Drive G:\Mi unidad, OneDrive, Dropbox).
	ProviderLocalFolder = "local-folder"
	// ProviderGoogleDrive is the Phase 5 direct Google Drive API v3 provider.
	ProviderGoogleDrive = "google-drive"
	// ProviderDropbox is a planned direct API cloud backup provider.
	ProviderDropbox = "dropbox"
	// ProviderOneDrive is a planned direct API cloud backup provider.
	ProviderOneDrive = "onedrive"
)

// DetectedCloudFolder describes an auto-detected desktop cloud sync folder (e.g. G:\Mi unidad\lpost or OneDrive\lpost).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type DetectedCloudFolder struct {
	Label         string `json:"label"`
	ProviderHint  string `json:"providerHint"`
	BasePath      string `json:"basePath"`
	SuggestedPath string `json:"suggestedPath"`
}

// CloudProviderOption describes a registered cloud backup provider for UI and CLI selection.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudProviderOption struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Available   bool   `json:"available"`
	Description string `json:"description"`
}

// CloudDriveConfig persists encrypted OAuth credentials, selected Drive folder, and sync preferences inside config.enc.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudDriveConfig struct {
	Provider        string `json:"provider"`
	ClientID        string `json:"clientId,omitempty"`
	ClientSecret    string `json:"clientSecret,omitempty"`
	AccessToken     string `json:"accessToken,omitempty"`
	RefreshToken    string `json:"refreshToken,omitempty"`
	TokenExpiry     string `json:"tokenExpiry,omitempty"`
	AccountEmail    string `json:"accountEmail,omitempty"`
	AccountName     string `json:"accountName,omitempty"`
	FolderID        string `json:"folderId,omitempty"`
	FolderName      string `json:"folderName,omitempty"`
	FolderPath      string `json:"folderPath,omitempty"`
	AutoSync        bool   `json:"autoSync"`
	ScrubSecrets    bool   `json:"scrubSecrets"`
	LastSyncAt      string            `json:"lastSyncAt,omitempty"`
	LastSyncState   string            `json:"lastSyncState,omitempty"`
	LastSyncMessage string            `json:"lastSyncMessage,omitempty"`
	SyncedHashes    map[string]string `json:"syncedHashes,omitempty"`
}

// CloudDriveConfigInput carries user-editable Cloud Drive backup settings from UI or CLI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudDriveConfigInput struct {
	Provider     string `json:"provider"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	AutoSync     bool   `json:"autoSync"`
	ScrubSecrets bool   `json:"scrubSecrets"`
}

// CloudDriveStatus exposes redacted backup connection and folder state to UI and CLI without leaking tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudDriveStatus struct {
	Provider        string                `json:"provider"`
	Providers       []CloudProviderOption `json:"providers"`
	HasClientID     bool                  `json:"hasClientId"`
	ClientID        string                `json:"clientId,omitempty"`
	HasClientSecret bool                  `json:"hasClientSecret"`
	Connected       bool                  `json:"connected"`
	AccountEmail    string                `json:"accountEmail,omitempty"`
	AccountName     string                `json:"accountName,omitempty"`
	FolderID        string                `json:"folderId,omitempty"`
	FolderName      string                `json:"folderName,omitempty"`
	FolderPath      string                `json:"folderPath,omitempty"`
	AutoSync        bool                  `json:"autoSync"`
	ScrubSecrets    bool                  `json:"scrubSecrets"`
	PendingCount    int                   `json:"pendingCount"`
	State           string                `json:"state"`
	LastSyncAt      string                `json:"lastSyncAt,omitempty"`
	LastSyncMessage string                `json:"lastSyncMessage,omitempty"`
}

// CloudDriveFolder represents a browsable directory inside the user's Cloud Drive.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudDriveFolder struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ParentID     string `json:"parentId,omitempty"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
}

// CloudDriveFile represents a stored backup file inside the selected Cloud Drive folder.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CloudDriveFile struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MimeType     string `json:"mimeType,omitempty"`
	ModifiedTime string `json:"modifiedTime,omitempty"`
}

// SyncManifest is written to lpost-manifest.json inside the selected Cloud Drive folder for deterministic sync.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SyncManifest struct {
	Kind          string                         `json:"kind"`
	SchemaVersion int                            `json:"schemaVersion"`
	UpdatedAt     string                         `json:"updatedAt"`
	Attribution   string                         `json:"attribution"`
	Projects      map[string]SyncManifestProject `json:"projects"`
}

// SyncManifestProject tracks revision timestamps, content hashes, and tombstones for one name-keyed project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SyncManifestProject struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	FileName  string  `json:"fileName"`
	UpdatedAt string  `json:"updatedAt"`
	SHA256    string  `json:"sha256,omitempty"`
	DeletedAt *string `json:"deletedAt,omitempty"`
}

// ProjectSyncMeta captures local SQLite revision metadata (including child entities) for sync diffing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectSyncMeta struct {
	ID          string
	Name        string
	UpdatedAt   string
	DeletedAt   *string
	PendingSync bool
}

// SyncConflict describes a project modified independently on both local SQLite and Cloud Drive (e.g. desktop + Android).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SyncConflict struct {
	ProjectID       string `json:"projectId"`
	ProjectName     string `json:"projectName"`
	LocalUpdatedAt  string `json:"localUpdatedAt"`
	RemoteUpdatedAt string `json:"remoteUpdatedAt"`
	LocalDeleted    bool   `json:"localDeleted"`
	RemoteDeleted   bool   `json:"remoteDeleted"`
	Reason          string `json:"reason"` // both_modified | local_modified_remote_deleted | remote_modified_local_deleted
}

// SyncRunResult summarizes the outcome of a manual or automatic Cloud Drive sync cycle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SyncRunResult struct {
	Direction     string         `json:"direction"`
	Status        string         `json:"status"` // synced | conflict
	Uploaded      []string       `json:"uploaded"`
	Downloaded    []string       `json:"downloaded"`
	DeletedRemote []string       `json:"deletedRemote"`
	DeletedLocal  []string       `json:"deletedLocal"`
	Unchanged     []string       `json:"unchanged"`
	Conflicts     []SyncConflict `json:"conflicts"`
	Timestamp     string         `json:"timestamp"`
	Message       string         `json:"message"`
}
