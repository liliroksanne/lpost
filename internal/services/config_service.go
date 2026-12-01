// Package services manages encrypted local LPost configuration lifecycle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lpost/internal/models"
)

const defaultServerPort = 8787

// ConfigService reads and writes AES-256 encrypted local workspace bootstrap settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ConfigService struct {
	configPath string
	crypto     *CryptoService
	logger     *LoggerService
}

// NewConfigService constructs a ConfigService persisting encrypted settings to configPath.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewConfigService(configPath string, crypto *CryptoService, logger *LoggerService) *ConfigService {
	return &ConfigService{
		configPath: configPath,
		crypto:     crypto,
		logger:     logger,
	}
}

// IsInitialized reports whether encrypted local configuration already exists on disk.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) IsInitialized() bool {
	info, err := os.Stat(s.configPath)
	return err == nil && !info.IsDir() && info.Size() > 0
}

// GetStatus returns redacted bootstrap status safe for UI rendering and CLI inspection.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) GetStatus() models.BootstrapStatus {
	status := models.BootstrapStatus{
		Initialized: false,
		Language:    "auto",
		ConfigPath:  s.configPath,
		KeyPath:     s.crypto.KeyPath(),
	}
	cfg, err := s.Load()
	if err != nil {
		return status
	}
	status.Initialized = true
	status.Username = cfg.Username
	status.DefaultBaseURL = cfg.DefaultBaseURL
	status.ServerPort = cfg.ServerPort
	if cfg.Language != "" {
		status.Language = cfg.Language
	}
	return status
}

// Initialize validates first-run settings, hashes the password, generates a JWT secret, and encrypts config.enc.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) Initialize(in models.BootstrapInput) (*models.BootstrapStatus, error) {
	username := strings.TrimSpace(in.Username)
	if username == "" {
		return nil, errors.New("username is required")
	}
	if len(in.Password) < 4 {
		return nil, errors.New("password must be at least 4 characters")
	}

	baseURL := strings.TrimSpace(in.DefaultBaseURL)
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	port := in.ServerPort
	if port <= 0 || port > 65535 {
		port = defaultServerPort
	}

	lang := strings.TrimSpace(strings.ToLower(in.Language))
	if lang == "" {
		lang = "auto"
	}

	passwordHash, err := s.crypto.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	jwtSecret, err := s.crypto.GenerateRandomHex(32)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	var existingCloud *models.CloudDriveConfig
	if prev, err := s.Load(); err == nil && prev != nil {
		existingCloud = prev.CloudDrive
	}
	cfg := models.LocalConfig{
		Username:       username,
		PasswordHash:   passwordHash,
		DefaultBaseURL: baseURL,
		ServerPort:     port,
		Language:       lang,
		JWTSecret:      jwtSecret,
		CloudDrive:     existingCloud,
		InitializedAt:  now,
		UpdatedAt:      now,
	}

	if err := s.Save(&cfg); err != nil {
		if s.logger != nil {
			s.logger.WriteFailureSnapshot("config.initialize", "", baseURL, err, map[string]any{
				"username":   username,
				"serverPort": port,
			})
		}
		return nil, err
	}

	if s.logger != nil {
		s.logger.LogEvent("info", "config.initialize", map[string]any{
			"username":       username,
			"defaultBaseUrl": baseURL,
			"serverPort":     port,
			"language":       lang,
		})
	}

	status := s.GetStatus()
	return &status, nil
}

// Save encrypts and atomically writes LocalConfig to configPath using AES-256-GCM.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) Save(cfg *models.LocalConfig) error {
	if err := os.MkdirAll(filepath.Dir(s.configPath), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal local config: %w", err)
	}
	encrypted, err := s.crypto.Encrypt(raw)
	if err != nil {
		return fmt.Errorf("encrypt local config: %w", err)
	}
	if err := os.WriteFile(s.configPath, []byte(encrypted), 0o600); err != nil {
		return fmt.Errorf("write encrypted config: %w", err)
	}
	return nil
}

// Load reads and decrypts LocalConfig from disk.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) Load() (*models.LocalConfig, error) {
	raw, err := os.ReadFile(s.configPath)
	if err != nil {
		return nil, fmt.Errorf("read encrypted config: %w", err)
	}
	plaintext, err := s.crypto.Decrypt(string(raw))
	if err != nil {
		return nil, err
	}
	var cfg models.LocalConfig
	if err := json.Unmarshal(plaintext, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal decrypted config: %w", err)
	}
	return &cfg, nil
}

// LoadOrDefault loads LocalConfig or builds a clean default configuration when config.enc does not exist yet.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) LoadOrDefault() (*models.LocalConfig, error) {
	if cfg, err := s.Load(); err == nil {
		return cfg, nil
	}
	jwtSecret, err := s.crypto.GenerateRandomHex(32)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return &models.LocalConfig{
		Username:       "admin",
		DefaultBaseURL: "http://localhost:8080",
		ServerPort:     defaultServerPort,
		Language:       "auto",
		JWTSecret:      jwtSecret,
		InitializedAt:  now,
		UpdatedAt:      now,
	}, nil
}

// VerifyCredentials checks username and plaintext password against the encrypted local configuration.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *ConfigService) VerifyCredentials(username, password string) (*models.LocalConfig, bool) {
	cfg, err := s.Load()
	if err != nil || cfg == nil {
		return nil, false
	}
	if !strings.EqualFold(strings.TrimSpace(cfg.Username), strings.TrimSpace(username)) {
		return nil, false
	}
	if cfg.PasswordHash == "" || !s.crypto.VerifyPassword(cfg.PasswordHash, password) {
		return nil, false
	}
	return cfg, true
}
