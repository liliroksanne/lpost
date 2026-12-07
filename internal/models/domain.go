// Package models defines core domain entities, SQLite contracts, and portable lpost.* JSON schemas.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

import (
	"regexp"
	"strings"
	"unicode"
)

const (
	// AppName is the canonical product name.
	AppName = "LPost"
	// AppVersion tracks the current semantic release across GUI and CLI.
	AppVersion = "0.5.0-phase5"
	// AppOwner is the mandatory sole author and owner attribution.
	AppOwner = "Liliana Roksanne Diaz Maldonado"
	// SchemaVersion identifies the lpost.* JSON contract revision.
	SchemaVersion = 1
	// KindProject identifies full project export bundles.
	KindProject = "lpost.project"
	// KindRun identifies structured execution and failure snapshots.
	KindRun = "lpost.run"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// SlugifyName converts a human-readable entity name into a deterministic canonical name-ID.
// Accented Latin characters are folded to ASCII before slugification so IDs remain URL- and CLI-safe.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func SlugifyName(raw string) string {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range trimmed {
		b.WriteRune(foldLatinRune(r))
	}

	slug := nonSlugChars.ReplaceAllString(b.String(), "-")
	return strings.Trim(slug, "-")
}

// foldLatinRune maps common Latin diacritics to base ASCII letters without external unicode tables.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func foldLatinRune(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã', 'å':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	default:
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			return r
		}
		return ' '
	}
}

// ProjectTabSummary holds lightweight metadata for top-bar tabs so inactive projects stay unloaded.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectTabSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SortOrder  int    `json:"sortOrder"`
	IsOpen     bool   `json:"isOpen"`
	UpdatedAt  string `json:"updatedAt"`
}

// ProjectEnvironment represents a named Base URL profile scoped to a single project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectEnvironment struct {
	ID        string            `json:"id"`
	ProjectID string            `json:"projectId"`
	Name      string            `json:"name"`
	BaseURL   string            `json:"baseUrl"`
	Variables map[string]string `json:"variables"`
	IsDefault bool              `json:"isDefault"`
	SortOrder int               `json:"sortOrder"`
	CreatedAt string            `json:"createdAt"`
	UpdatedAt string            `json:"updatedAt"`
}

// ProjectVariant represents a named client/host/profile variant (e.g. Prosa, Openpay, EVO) scoped to a project with its own notes and linked APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectVariant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Notes     string `json:"notes"`
	Color     string `json:"color,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// VariablePool defines a reusable named pool of candidate values (e.g. Terminal Serial Numbers, Merchant IDs) or generative rules (RRN, random, sequential, device serial) that can be global to the project or local to a Variant, bound to schema fields, and propagated across consuming APIs or QA Flows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type VariablePool struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	VariableName string               `json:"variableName,omitempty"` // JSON field name(s) used for bulk auto-binding (e.g. "terminalSerialNumber")
	PoolType     string               `json:"poolType,omitempty"`     // "list" (default) | "generator"
	Generator    *SchemaFieldAdvanced `json:"generator,omitempty"`    // generative rule when poolType == "generator"
	Scope        string               `json:"scope"`                  // "global" | "variant"
	VariantID    string               `json:"variantId,omitempty"`    // non-empty when scope == "variant"
	Values       []string             `json:"values"`
	ActiveValue  string               `json:"activeValue"`
	Description  string               `json:"description,omitempty"`
	UpdatedAt    string               `json:"updatedAt,omitempty"`
	DeletedAt    *string              `json:"deletedAt,omitempty"`
}

// PoolUpdateEntry defines one downstream variable pool or flow-variable update rule used by QA Flow blocks and Stress Profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type PoolUpdateEntry struct {
	ID           string               `json:"id,omitempty"`
	TargetType   string               `json:"targetType,omitempty"`   // "pool" (default) | "variable"
	PoolID       string               `json:"poolId,omitempty"`       // target VariablePool ID when targetType == "pool"
	VariableName string               `json:"variableName,omitempty"` // target flow variable name when targetType == "variable"
	Mode         string               `json:"mode,omitempty"`         // fixed | pool_sequential | counter | pool_generate | random_numeric | random_alphanumeric | timestamp_rrn | device_serial | device_model
	Value        string               `json:"value,omitempty"`        // literal or {{var}} template when mode == "fixed"
	SeqPrefix    string               `json:"seqPrefix,omitempty"`
	SeqStart     int64                `json:"seqStart,omitempty"`
	SeqCurrent   int64                `json:"seqCurrent,omitempty"`
	SeqDigits    int                  `json:"seqDigits,omitempty"`
	Generator    *SchemaFieldAdvanced `json:"generator,omitempty"` // optional generator settings (length, prefix, charset, platform, etc.)
}

// PoolPropagationResult reports how many APIs were updated after propagating a VariablePool's active value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type PoolPropagationResult struct {
	PoolID          string   `json:"poolId"`
	ActiveValue     string   `json:"activeValue"`
	UpdatedAPICount int      `json:"updatedApiCount"`
	UpdatedAPIIDs   []string `json:"updatedApiIds"`
	Project         Project  `json:"project"`
}

// PoolAutoBindResult reports all APIs and fields matched and bound to a VariablePool by variable/field name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type PoolAutoBindResult struct {
	PoolID            string   `json:"poolId"`
	FieldNames        []string `json:"fieldNames"`
	DryRun            bool     `json:"dryRun"`
	MatchedAPICount   int      `json:"matchedApiCount"`
	MatchedFieldCount int      `json:"matchedFieldCount"`
	UpdatedAPIIDs     []string `json:"updatedApiIds"`
	UpdatedAPINames   []string `json:"updatedApiNames"`
	Project           Project  `json:"project"`
}

// Project represents a fully hydrated active project loaded lazily from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type Project struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	ActiveEnvID     string               `json:"activeEnvId"`
	CustomBaseURL   string               `json:"customBaseUrl"`
	Variables       map[string]string    `json:"variables"`
	GlobalAuth      AuthConfig           `json:"globalAuth"`
	Variants        []ProjectVariant     `json:"variants"`
	Pools           []VariablePool       `json:"pools"`
	SortOrder       int                  `json:"sortOrder"`
	IsOpen          bool                 `json:"isOpen"`
	Environments    []ProjectEnvironment `json:"environments"`
	CreatedAt       string               `json:"createdAt"`
	UpdatedAt       string               `json:"updatedAt"`
	DeletedAt       *string              `json:"deletedAt,omitempty"`
	PendingSync     bool                 `json:"pendingSync"`
}

// ProjectExportBundle is the portable lpost.project v1 JSON artifact for export and upsert import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectExportBundle struct {
	Kind          string                  `json:"kind"`
	SchemaVersion int                     `json:"schemaVersion"`
	ExportedAt    string                  `json:"exportedAt"`
	Attribution   string                  `json:"attribution"`
	Project       ProjectExportPayload    `json:"project"`
}

// ProjectExportPayload holds the portable project state keyed by natural name-IDs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectExportPayload struct {
	ID            string                     `json:"id"`
	Name          string                     `json:"name"`
	Description   string                     `json:"description"`
	ActiveEnvID   string                     `json:"activeEnvId"`
	CustomBaseURL string                     `json:"customBaseUrl,omitempty"`
	Variables     map[string]string          `json:"variables"`
	GlobalAuth    AuthConfig                 `json:"globalAuth,omitempty"`
	Variants      []ProjectVariant           `json:"variants,omitempty"`
	Pools         []VariablePool             `json:"pools,omitempty"`
	Environments  []EnvironmentExportPayload `json:"environments"`
	APIs           []APIDefinition            `json:"apis,omitempty"`
	Flows          []FlowDefinition           `json:"flows,omitempty"`
	StressProfiles []StressProfile            `json:"stressProfiles,omitempty"`
}

// EnvironmentExportPayload represents a portable environment entry inside lpost.project bundles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type EnvironmentExportPayload struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	BaseURL   string            `json:"baseUrl"`
	Variables map[string]string `json:"variables"`
	IsDefault bool              `json:"isDefault"`
}

// ImportMode controls conflict resolution when importing name-keyed JSON bundles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ImportMode string

const (
	// ImportModeUpsert updates an existing entity in place when name-ID matches.
	ImportModeUpsert ImportMode = "upsert"
	// ImportModeCopy creates a new entity suffixed with -copy when name-ID collides.
	ImportModeCopy ImportMode = "copy"
	// ImportModeMerge injects bundle contents into the active project, replacing matching items and adding missing ones without deleting existing data.
	ImportModeMerge ImportMode = "merge"
)

// ImportResult reports the outcome of a name-based JSON import operation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ImportResult struct {
	Action    string  `json:"action"`
	ProjectID string  `json:"projectId"`
	Project   Project `json:"project"`
}

// ProjectMergeResult reports granular add/update counters when injecting a full solution bundle into an active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectMergeResult struct {
	Action              string  `json:"action"`
	ProjectID           string  `json:"projectId"`
	ProjectName         string  `json:"projectName"`
	EnvironmentsAdded   int     `json:"environmentsAdded"`
	EnvironmentsUpdated int     `json:"environmentsUpdated"`
	VariantsAdded       int     `json:"variantsAdded"`
	VariantsUpdated     int     `json:"variantsUpdated"`
	PoolsAdded          int     `json:"poolsAdded"`
	PoolsUpdated        int     `json:"poolsUpdated"`
	VariablesAdded      int     `json:"variablesAdded"`
	VariablesUpdated    int     `json:"variablesUpdated"`
	GlobalAuthUpdated   bool    `json:"globalAuthUpdated"`
	APIsAdded           int     `json:"apisAdded"`
	APIsUpdated         int     `json:"apisUpdated"`
	FlowsAdded          int     `json:"flowsAdded"`
	FlowsUpdated        int     `json:"flowsUpdated"`
	StressAdded         int     `json:"stressAdded"`
	StressUpdated       int     `json:"stressUpdated"`
	Project             Project `json:"project"`
}

// LocalConfig stores AES-encrypted bootstrap settings for desktop and local server phases.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type LocalConfig struct {
	Username       string `json:"username"`
	PasswordHash   string `json:"passwordHash"`
	DefaultBaseURL string `json:"defaultBaseUrl"`
	ServerPort     int    `json:"serverPort"`
	Language       string            `json:"language"`
	JWTSecret      string            `json:"jwtSecret"`
	CloudDrive     *CloudDriveConfig `json:"cloudDrive,omitempty"`
	InitializedAt  string            `json:"initializedAt"`
	UpdatedAt      string            `json:"updatedAt"`
}

// BootstrapInput captures first-run initialization parameters from CLI or UI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type BootstrapInput struct {
	Username       string `json:"username"`
	Password       string `json:"password"`
	DefaultBaseURL string `json:"defaultBaseUrl"`
	ServerPort     int    `json:"serverPort"`
	Language       string `json:"language"`
}

// BootstrapStatus exposes redacted configuration status to the frontend and CLI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type BootstrapStatus struct {
	Initialized    bool   `json:"initialized"`
	Username       string `json:"username,omitempty"`
	DefaultBaseURL string `json:"defaultBaseUrl,omitempty"`
	ServerPort     int    `json:"serverPort,omitempty"`
	Language       string `json:"language"`
	ConfigPath     string `json:"configPath"`
	KeyPath        string `json:"keyPath"`
}

// LocaleInfo describes the detected host OS language and active effective UI language.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type LocaleInfo struct {
	OSLocale   string   `json:"osLocale"`
	Preference string   `json:"preference"`
	Effective  string   `json:"effective"`
	Supported  []string `json:"supported"`
}

// AppInfo exposes application metadata, ownership credits, and license text.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Owner       string `json:"owner"`
	LicenseText string `json:"licenseText"`
	DataDir     string `json:"dataDir"`
	Phase       int    `json:"phase"`
}

// RunSnapshot records structured execution traces and reproducible failure artifacts (lpost.run).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type RunSnapshot struct {
	Kind          string         `json:"kind"`
	SchemaVersion int            `json:"schemaVersion"`
	Timestamp     string         `json:"timestamp"`
	Operation     string         `json:"operation"`
	ProjectID     string         `json:"projectId,omitempty"`
	BaseURL       string         `json:"baseUrl,omitempty"`
	Success       bool           `json:"success"`
	Error         string         `json:"error,omitempty"`
	Details       map[string]any `json:"details,omitempty"`
}
