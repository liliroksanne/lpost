// Package services detects host OS locale and resolves LPost language preferences.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"os"
	"strings"

	"lpost/internal/models"
	"lpost/internal/repositories"
)

const settingLanguageKey = "ui.language"

// LocaleService detects the machine's OS locale and persists optional user overrides.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type LocaleService struct {
	repo *repositories.ProjectRepository
}

// NewLocaleService creates a LocaleService backed by persistent app settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewLocaleService(repo *repositories.ProjectRepository) *LocaleService {
	return &LocaleService{repo: repo}
}

// GetLocaleInfo returns the raw detected OS locale, user preference, and normalized effective language.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *LocaleService) GetLocaleInfo() models.LocaleInfo {
	osLocale := DetectOSLocale()
	pref := "auto"
	if s.repo != nil {
		if saved, ok, err := s.repo.GetSetting(settingLanguageKey); err == nil && ok && saved != "" {
			pref = saved
		}
	}

	effective := NormalizeLocale(osLocale)
	if pref != "auto" {
		effective = NormalizeLocale(pref)
	}

	return models.LocaleInfo{
		OSLocale:   osLocale,
		Preference: pref,
		Effective:  effective,
		Supported:  []string{"en", "es"},
	}
}

// SetLanguagePreference persists "auto", "en", or "es" and returns the updated LocaleInfo.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (s *LocaleService) SetLanguagePreference(pref string) (models.LocaleInfo, error) {
	cleaned := strings.TrimSpace(strings.ToLower(pref))
	switch cleaned {
	case "", "auto":
		cleaned = "auto"
	case "en", "es":
	default:
		cleaned = NormalizeLocale(cleaned)
	}

	if s.repo != nil {
		if err := s.repo.SetSetting(settingLanguageKey, cleaned); err != nil {
			return s.GetLocaleInfo(), err
		}
	}
	return s.GetLocaleInfo(), nil
}

// DetectOSLocale inspects environment overrides first, then falls back to OS-native locale APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func DetectOSLocale() string {
	for _, envKey := range []string{"LPOST_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if val := strings.TrimSpace(os.Getenv(envKey)); val != "" && !strings.EqualFold(val, "C") && !strings.EqualFold(val, "POSIX") {
			return val
		}
	}
	if native := detectNativeOSLocale(); native != "" {
		return native
	}
	return "en-US"
}

// NormalizeLocale maps regional locale tags (e.g. es-MX, es_ES.UTF-8, en-GB) to supported language codes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NormalizeLocale(tag string) string {
	cleaned := strings.TrimSpace(strings.ToLower(tag))
	if cleaned == "" {
		return "en"
	}
	// Strip encoding suffixes such as ".utf-8" or "@euro".
	if idx := strings.IndexAny(cleaned, ".@"); idx >= 0 {
		cleaned = cleaned[:idx]
	}
	cleaned = strings.ReplaceAll(cleaned, "_", "-")
	parts := strings.Split(cleaned, "-")
	switch parts[0] {
	case "es":
		return "es"
	case "en":
		return "en"
	default:
		return "en"
	}
}
