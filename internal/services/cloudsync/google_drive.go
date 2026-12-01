// Package cloudsync implements Google Drive OAuth 2.0 PKCE and Drive API v3 folder/file sync operations.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package cloudsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"lpost/internal/models"
)

const (
	googleAuthEndpoint   = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenEndpoint  = "https://oauth2.googleapis.com/token"
	googleDriveAPIBase   = "https://www.googleapis.com/drive/v3"
	googleDriveUploadURL = "https://www.googleapis.com/upload/drive/v3"
	googleDriveScope     = "https://www.googleapis.com/auth/drive"
	googleFolderMimeType = "application/vnd.google-apps.folder"
)

// GoogleDriveProvider implements Provider using Google OAuth 2.0 PKCE and Google Drive REST API v3.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type GoogleDriveProvider struct {
	client     *http.Client
	authURL    string
	tokenURL   string
	apiBase    string
	uploadBase string
}

// NewGoogleDriveProvider constructs a GoogleDriveProvider with standard Google API v3 endpoints.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewGoogleDriveProvider() *GoogleDriveProvider {
	return &GoogleDriveProvider{
		client:     &http.Client{Timeout: 30 * time.Second},
		authURL:    googleAuthEndpoint,
		tokenURL:   googleTokenEndpoint,
		apiBase:    googleDriveAPIBase,
		uploadBase: googleDriveUploadURL,
	}
}

// SetHTTPClient overrides the HTTP client for hermetic testing or custom transport configuration.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) SetHTTPClient(client *http.Client) {
	if client != nil {
		g.client = client
	}
}

// ID returns the canonical provider key ("google-drive").
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) ID() string { return models.ProviderGoogleDrive }

// DisplayName returns the user-facing provider name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) DisplayName() string { return "Google Drive" }

// Available reports that Google Drive is fully operational in Phase 5.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) Available() bool { return true }

// Description summarizes Google Drive backup capabilities.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) Description() string {
	return "Google Drive OAuth 2.0 PKCE login, folder browser, and workspace JSON backup"
}

// BuildAuthURL creates the Google OAuth 2.0 PKCE authorization URL targeting the loopback callback.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) BuildAuthURL(cfg models.CloudDriveConfig, redirectURI, state, codeChallenge string) (string, error) {
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		return "", errors.New("google OAuth Client ID is required")
	}
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", googleDriveScope)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	return g.authURL + "?" + q.Encode(), nil
}

// ExchangeCode swaps an authorization code + PKCE verifier for Google access and refresh tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) ExchangeCode(ctx context.Context, cfg models.CloudDriveConfig, code, redirectURI, codeVerifier string) (*OAuthTokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", strings.TrimSpace(cfg.ClientID))
	if secret := strings.TrimSpace(cfg.ClientSecret); secret != "" {
		form.Set("client_secret", secret)
	}
	form.Set("code", code)
	form.Set("code_verifier", codeVerifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)
	return g.postTokenForm(ctx, form)
}

// RefreshAccessToken obtains a fresh Google access token from a stored refresh token.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) RefreshAccessToken(ctx context.Context, cfg models.CloudDriveConfig) (*OAuthTokenResponse, error) {
	if strings.TrimSpace(cfg.RefreshToken) == "" {
		return nil, errors.New("no refresh token stored; sign in with Google Drive again")
	}
	form := url.Values{}
	form.Set("client_id", strings.TrimSpace(cfg.ClientID))
	if secret := strings.TrimSpace(cfg.ClientSecret); secret != "" {
		form.Set("client_secret", secret)
	}
	form.Set("refresh_token", cfg.RefreshToken)
	form.Set("grant_type", "refresh_token")
	return g.postTokenForm(ctx, form)
}

// postTokenForm executes an x-www-form-urlencoded POST to Google's OAuth token endpoint.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) postTokenForm(ctx context.Context, form url.Values) (*OAuthTokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build google token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("google oauth error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode google token response: %w", err)
	}
	if parsed.AccessToken == "" {
		return nil, errors.New("google oauth response did not include access_token")
	}
	return &OAuthTokenResponse{
		AccessToken:  parsed.AccessToken,
		RefreshToken: parsed.RefreshToken,
		ExpiresIn:    parsed.ExpiresIn,
	}, nil
}

// GetAccountInfo retrieves the signed-in user's email and display name via Drive API /about.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) GetAccountInfo(ctx context.Context, accessToken string) (string, string, error) {
	endpoint := g.apiBase + "/about?fields=user(displayName,emailAddress)"
	raw, err := g.doAuthorizedJSON(ctx, http.MethodGet, endpoint, accessToken, nil)
	if err != nil {
		return "", "", err
	}
	var parsed struct {
		User struct {
			DisplayName  string `json:"displayName"`
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", fmt.Errorf("decode google drive account info: %w", err)
	}
	return parsed.User.EmailAddress, parsed.User.DisplayName, nil
}

// ListFolders lists non-trashed subfolders inside parentID (or "root" when empty), optionally filtered by name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) ListFolders(ctx context.Context, accessToken, parentID, search string) ([]models.CloudDriveFolder, error) {
	parent := strings.TrimSpace(parentID)
	if parent == "" {
		parent = "root"
	}
	queryParts := []string{
		fmt.Sprintf("mimeType='%s'", googleFolderMimeType),
		"trashed=false",
		fmt.Sprintf("'%s' in parents", escapeDriveQuery(parent)),
	}
	if trimmedSearch := strings.TrimSpace(search); trimmedSearch != "" {
		queryParts = append(queryParts, fmt.Sprintf("name contains '%s'", escapeDriveQuery(trimmedSearch)))
	}

	params := url.Values{}
	params.Set("q", strings.Join(queryParts, " and "))
	params.Set("fields", "files(id,name,parents,modifiedTime)")
	params.Set("orderBy", "name")
	params.Set("pageSize", "100")

	endpoint := g.apiBase + "/files?" + params.Encode()
	raw, err := g.doAuthorizedJSON(ctx, http.MethodGet, endpoint, accessToken, nil)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Files []struct {
			ID           string   `json:"id"`
			Name         string   `json:"name"`
			Parents      []string `json:"parents"`
			ModifiedTime string   `json:"modifiedTime"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode drive folders: %w", err)
	}

	out := make([]models.CloudDriveFolder, 0, len(parsed.Files))
	for _, f := range parsed.Files {
		pid := parent
		if len(f.Parents) > 0 {
			pid = f.Parents[0]
		}
		out = append(out, models.CloudDriveFolder{
			ID:           f.ID,
			Name:         f.Name,
			ParentID:     pid,
			ModifiedTime: f.ModifiedTime,
		})
	}
	return out, nil
}

// CreateFolder creates a new folder under parentID (or "root" when empty) in Google Drive.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) CreateFolder(ctx context.Context, accessToken, parentID, name string) (*models.CloudDriveFolder, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return nil, errors.New("folder name is required")
	}
	parent := strings.TrimSpace(parentID)
	if parent == "" {
		parent = "root"
	}

	payload := map[string]any{
		"name":     cleanName,
		"mimeType": googleFolderMimeType,
		"parents":  []string{parent},
	}
	bodyBytes, _ := json.Marshal(payload)
	endpoint := g.apiBase + "/files?fields=id,name,parents,modifiedTime"
	raw, err := g.doAuthorizedJSON(ctx, http.MethodPost, endpoint, accessToken, bodyBytes)
	if err != nil {
		return nil, err
	}

	var created struct {
		ID           string   `json:"id"`
		Name         string   `json:"name"`
		Parents      []string `json:"parents"`
		ModifiedTime string   `json:"modifiedTime"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		return nil, fmt.Errorf("decode created drive folder: %w", err)
	}
	return &models.CloudDriveFolder{
		ID:           created.ID,
		Name:         created.Name,
		ParentID:     parent,
		ModifiedTime: created.ModifiedTime,
	}, nil
}

// ListFiles lists non-trashed files directly inside folderID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) ListFiles(ctx context.Context, accessToken, folderID string) ([]models.CloudDriveFile, error) {
	q := fmt.Sprintf("'%s' in parents and trashed=false", escapeDriveQuery(folderID))
	params := url.Values{}
	params.Set("q", q)
	params.Set("fields", "files(id,name,mimeType,modifiedTime)")
	params.Set("pageSize", "200")

	endpoint := g.apiBase + "/files?" + params.Encode()
	raw, err := g.doAuthorizedJSON(ctx, http.MethodGet, endpoint, accessToken, nil)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Files []models.CloudDriveFile `json:"files"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode drive files: %w", err)
	}
	if parsed.Files == nil {
		return []models.CloudDriveFile{}, nil
	}
	return parsed.Files, nil
}

// ReadFile downloads the raw byte content of a Google Drive file by ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) ReadFile(ctx context.Context, accessToken, fileID string) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/files/%s?alt=media", g.apiBase, url.PathEscape(fileID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download drive file %q: %w", fileID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("drive download failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// WriteFile creates or updates a file inside folderID using Google Drive multipart upload.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) WriteFile(
	ctx context.Context,
	accessToken, folderID, existingFileID, name, mimeType string,
	content []byte,
) (*models.CloudDriveFile, error) {
	if mimeType == "" {
		mimeType = "application/json"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	metaHeader := make(textproto.MIMEHeader)
	metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
	metaPart, err := writer.CreatePart(metaHeader)
	if err != nil {
		return nil, err
	}
	meta := map[string]any{
		"name":     name,
		"mimeType": mimeType,
	}
	if existingFileID == "" && folderID != "" {
		meta["parents"] = []string{folderID}
	}
	metaJSON, _ := json.Marshal(meta)
	if _, err := metaPart.Write(metaJSON); err != nil {
		return nil, err
	}

	mediaHeader := make(textproto.MIMEHeader)
	mediaHeader.Set("Content-Type", mimeType)
	mediaPart, err := writer.CreatePart(mediaHeader)
	if err != nil {
		return nil, err
	}
	if _, err := mediaPart.Write(content); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	method := http.MethodPost
	endpoint := g.uploadBase + "/files?uploadType=multipart&fields=id,name,mimeType,modifiedTime"
	if existingFileID != "" {
		method = http.MethodPatch
		endpoint = fmt.Sprintf("%s/files/%s?uploadType=multipart&fields=id,name,mimeType,modifiedTime", g.uploadBase, url.PathEscape(existingFileID))
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+writer.Boundary())

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload drive file %q: %w", name, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("drive upload failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var saved models.CloudDriveFile
	if err := json.Unmarshal(body, &saved); err != nil {
		return nil, fmt.Errorf("decode uploaded drive file: %w", err)
	}
	return &saved, nil
}

// DeleteFile permanently removes a file from Google Drive by ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) DeleteFile(ctx context.Context, accessToken, fileID string) error {
	endpoint := fmt.Sprintf("%s/files/%s", g.apiBase, url.PathEscape(fileID))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("delete drive file %q: %w", fileID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("drive delete failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

// doAuthorizedJSON sends a Bearer-authenticated JSON request to Google Drive API v3.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (g *GoogleDriveProvider) doAuthorizedJSON(ctx context.Context, method, endpoint, accessToken string, body []byte) ([]byte, error) {
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google drive request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("google drive api error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return respBody, nil
}

// escapeDriveQuery escapes single quotes and backslashes for Google Drive v3 query strings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func escapeDriveQuery(raw string) string {
	escaped := strings.ReplaceAll(raw, `\`, `\\`)
	return strings.ReplaceAll(escaped, `'`, `\'`)
}
