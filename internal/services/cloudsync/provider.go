// Package cloudsync defines the pluggable Cloud Drive storage provider contract and provider registry.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package cloudsync

import (
	"context"
	"fmt"

	"lpost/internal/models"
)

// OAuthTokenResponse holds normalized OAuth2 token exchange or refresh results across providers.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type OAuthTokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// Provider abstracts Cloud Drive OAuth authentication, folder browsing, and file backup operations.
// Google Drive is implemented first; Dropbox and OneDrive plug into this identical contract.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type Provider interface {
	ID() string
	DisplayName() string
	Available() bool
	Description() string
	BuildAuthURL(cfg models.CloudDriveConfig, redirectURI, state, codeChallenge string) (string, error)
	ExchangeCode(ctx context.Context, cfg models.CloudDriveConfig, code, redirectURI, codeVerifier string) (*OAuthTokenResponse, error)
	RefreshAccessToken(ctx context.Context, cfg models.CloudDriveConfig) (*OAuthTokenResponse, error)
	GetAccountInfo(ctx context.Context, accessToken string) (email, name string, err error)
	ListFolders(ctx context.Context, accessToken, parentID, search string) ([]models.CloudDriveFolder, error)
	CreateFolder(ctx context.Context, accessToken, parentID, name string) (*models.CloudDriveFolder, error)
	ListFiles(ctx context.Context, accessToken, folderID string) ([]models.CloudDriveFile, error)
	ReadFile(ctx context.Context, accessToken, fileID string) ([]byte, error)
	WriteFile(ctx context.Context, accessToken, folderID, existingFileID, name, mimeType string, content []byte) (*models.CloudDriveFile, error)
	DeleteFile(ctx context.Context, accessToken, fileID string) error
}

// plannedProvider represents upcoming cloud drive adapters (Dropbox, OneDrive) registered in the UI selector.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type plannedProvider struct {
	id          string
	displayName string
	description string
}

// NewDropboxStub registers Dropbox as a planned pluggable provider.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewDropboxStub() Provider {
	return &plannedProvider{
		id:          models.ProviderDropbox,
		displayName: "Dropbox",
		description: "Dropbox App Folder / Workspace sync adapter (planned)",
	}
}

// NewOneDriveStub registers OneDrive as a planned pluggable provider.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewOneDriveStub() Provider {
	return &plannedProvider{
		id:          models.ProviderOneDrive,
		displayName: "OneDrive",
		description: "Microsoft Graph OneDrive folder sync adapter (planned)",
	}
}

func (p *plannedProvider) ID() string          { return p.id }
func (p *plannedProvider) DisplayName() string { return p.displayName }
func (p *plannedProvider) Available() bool     { return false }
func (p *plannedProvider) Description() string { return p.description }

func (p *plannedProvider) notReady() error {
	return fmt.Errorf("%s provider is planned for a future update; use Google Drive right now", p.displayName)
}

func (p *plannedProvider) BuildAuthURL(models.CloudDriveConfig, string, string, string) (string, error) {
	return "", p.notReady()
}
func (p *plannedProvider) ExchangeCode(context.Context, models.CloudDriveConfig, string, string, string) (*OAuthTokenResponse, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) RefreshAccessToken(context.Context, models.CloudDriveConfig) (*OAuthTokenResponse, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) GetAccountInfo(context.Context, string) (string, string, error) {
	return "", "", p.notReady()
}
func (p *plannedProvider) ListFolders(context.Context, string, string, string) ([]models.CloudDriveFolder, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) CreateFolder(context.Context, string, string, string) (*models.CloudDriveFolder, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) ListFiles(context.Context, string, string) ([]models.CloudDriveFile, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) ReadFile(context.Context, string, string) ([]byte, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) WriteFile(context.Context, string, string, string, string, string, []byte) (*models.CloudDriveFile, error) {
	return nil, p.notReady()
}
func (p *plannedProvider) DeleteFile(context.Context, string, string) error {
	return p.notReady()
}
