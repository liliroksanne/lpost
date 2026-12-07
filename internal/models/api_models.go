// Package models defines Phase 2 API definitions, 3-way schema fields, auth configs, assertions, and execution history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

const (
	// KindAPI identifies single-API portable JSON artifacts.
	KindAPI = "lpost.api"
	// KindSchema identifies standalone JSON Form Schema artifacts.
	KindSchema = "lpost.schema"
	// KindResponseView identifies a portable Ticket/Voucher response label layout definition.
	KindResponseView = "lpost.response.view"
)

// ResponseFieldDef defines one read-only ticket/voucher label rendered from a JSON response path.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ResponseFieldDef struct {
	Path        string `json:"path"`
	Label       string `json:"label"`
	Section     string `json:"section,omitempty"`
	LabelColor  string `json:"labelColor,omitempty"`
	Format      string `json:"format,omitempty"` // text | currency | badge | mono | date | masked
	Highlight   bool   `json:"highlight,omitempty"`
	Collapsible bool   `json:"collapsible,omitempty"`
}

// ResponseViewDef defines the complete Ticket/Voucher read-only layout for an API response.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ResponseViewDef struct {
	Title    string             `json:"title,omitempty"`
	Subtitle string             `json:"subtitle,omitempty"`
	Fields   []ResponseFieldDef `json:"fields"`
}

// KeyValueItem represents an ordered, toggleable query parameter or HTTP header pair.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type KeyValueItem struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// SchemaFieldAdvanced configures dynamic generation (random, timestamp RRN, date, sequential, EMV TLV, JS script, device model/serial) or enum constraints.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SchemaFieldAdvanced struct {
	Mode           string   `json:"mode,omitempty"`   // none | random_numeric | random_alphanumeric | timestamp_rrn | date_formatted | sequential | enum | device_model | device_serial | emv_tlv | js_script | pool
	PoolID         string   `json:"poolId,omitempty"` // linked VariablePool.ID when mode == "pool"
	Length         int      `json:"length,omitempty"`
	MinLength      int      `json:"minLength,omitempty"`
	MaxLength      int      `json:"maxLength,omitempty"`
	MaxDigits      int      `json:"maxDigits,omitempty"`
	Prefix         string   `json:"prefix,omitempty"`
	DateFormat     string   `json:"dateFormat,omitempty"` // e.g. YYYY-MM-DD, YYYYMMDD, YYYY-MM-DDTHH:mm:ssZ, YYMMDDHHmmss, UNIX, UNIX_MS
	UseUTC         bool     `json:"useUtc,omitempty"`
	SeqStart       int64    `json:"seqStart,omitempty"`
	SeqCurrent     int64    `json:"seqCurrent,omitempty"`
	AutoGenerate   bool     `json:"autoGenerate,omitempty"`
	EnumValues     []string `json:"enumValues,omitempty"`
	DevicePlatform string   `json:"devicePlatform,omitempty"` // any | android | ios | pc
	IncludeHyphens bool     `json:"includeHyphens,omitempty"` // true -> XXXX-XXXX, false -> XXXXXXXX
	GroupSize      int      `json:"groupSize,omitempty"`      // segment length when IncludeHyphens is true (default 4)
	Charset        string   `json:"charset,omitempty"`        // alphanumeric | hex | numeric
	// EMV TLV approved-sale generator parameters (mode == "emv_tlv").
	EMVAmount   string `json:"emvAmount,omitempty"`   // e.g. "100.00" -> 9F02 BCD 000000010000
	EMVCurrency string `json:"emvCurrency,omitempty"` // ISO 4217 numeric, default "0484" (MXN)
	EMVCountry  string `json:"emvCountry,omitempty"`  // ISO 3166 numeric, default "0484" (MX)
	EMVAID      string `json:"emvAid,omitempty"`      // Application Identifier hex, default "A0000000031010" (Visa)
	EMVCVM      string `json:"emvCvm,omitempty"`      // Tag 9F34 CVM Results hex, default "420300"
	// Programmable JavaScript generator source code (mode == "js_script").
	Script string `json:"script,omitempty"`
}

// SchemaFieldDef drives Form View rendering, validation, dynamic generators, and enums from JSON Definition View.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SchemaFieldDef struct {
	Path         string               `json:"path"`
	Type         string               `json:"type"`
	Label        string               `json:"label"`
	LabelColor   string               `json:"labelColor,omitempty"`
	Required     bool                 `json:"required"`
	DefaultValue string               `json:"defaultValue"`
	Description  string               `json:"description,omitempty"`
	Advanced     *SchemaFieldAdvanced `json:"advanced,omitempty"`
}

// AuthConfig defines per-API authentication settings supporting None, JWT Bearer, OAuth2, Bearer, Basic, and API Key.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AuthConfig struct {
	Type string `json:"type"` // none | jwt | oauth2 | bearer | basic | apikey

	// Bearer / static JWT
	Token string `json:"token,omitempty"`

	// JWT signing or login-refresh configuration
	JWTMode        string `json:"jwtMode,omitempty"` // static | hs256 | login
	JWTSecret      string `json:"jwtSecret,omitempty"`
	JWTClaimsJSON  string `json:"jwtClaimsJson,omitempty"`
	JWTLoginURL    string `json:"jwtLoginUrl,omitempty"`
	JWTLoginMethod string `json:"jwtLoginMethod,omitempty"`
	JWTLoginBody   string `json:"jwtLoginBody,omitempty"`
	JWTTokenPath   string `json:"jwtTokenPath,omitempty"` // e.g. $.access_token

	// OAuth2 configuration (token cache scoped per baseUrl)
	OAuth2GrantType    string `json:"oauth2GrantType,omitempty"` // client_credentials | password | refresh_token
	OAuth2TokenURL     string `json:"oauth2TokenUrl,omitempty"`
	OAuth2ClientID     string `json:"oauth2ClientId,omitempty"`
	OAuth2ClientSecret string `json:"oauth2ClientSecret,omitempty"`
	OAuth2Username     string `json:"oauth2Username,omitempty"`
	OAuth2Password     string `json:"oauth2Password,omitempty"`
	OAuth2RefreshToken string `json:"oauth2RefreshToken,omitempty"`
	OAuth2Scope        string `json:"oauth2Scope,omitempty"`

	// Basic Auth
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`

	// API Key
	APIKeyName     string `json:"apiKeyName,omitempty"`
	APIKeyValue    string `json:"apiKeyValue,omitempty"`
	APIKeyLocation string `json:"apiKeyLocation,omitempty"` // header | query

	// Optional explicit token cache lifetime in seconds (0 = auto-detect from expires_in / JWT exp, default 3600s / 1h).
	TokenTTLSeconds int64 `json:"tokenTtlSeconds,omitempty"`
}

// AssertionRule defines an expected HTTP status or JSON response validation rule.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AssertionRule struct {
	ID       string `json:"id"`
	Type     string `json:"type"`     // status | json_exists | json_equals | json_contains | json_not_empty
	Path     string `json:"path"`     // JSON path e.g. $.data.id (unused for status)
	Expected string `json:"expected"` // Expected status code or value
	Enabled  bool   `json:"enabled"`
}

// AssertionResult records the pass/fail evaluation of a single AssertionRule against an HTTP response.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AssertionResult struct {
	RuleID   string `json:"ruleId"`
	Type     string `json:"type"`
	Path     string `json:"path,omitempty"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Passed   bool   `json:"passed"`
	Message  string `json:"message"`
}

// APISummary provides lightweight sidebar metadata for APIs within the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APISummary struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Folder    string `json:"folder"`
	Variant   string `json:"variant,omitempty"`
	Name      string `json:"name"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	SortOrder int    `json:"sortOrder"`
	UpdatedAt string `json:"updatedAt"`
}

// APIDefinition represents a complete API specification uniquely keyed by normalized name within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIDefinition struct {
	ID           string           `json:"id"`
	ProjectID    string           `json:"projectId"`
	Folder       string           `json:"folder"`
	Variant      string           `json:"variant,omitempty"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	Method       string           `json:"method"`
	Path         string           `json:"path"`
	QueryParams  []KeyValueItem   `json:"queryParams"`
	Headers      []KeyValueItem   `json:"headers"`
	RawBody      string           `json:"rawBody"`
	Schema       []SchemaFieldDef `json:"schema"`
	ResponseView *ResponseViewDef `json:"responseView,omitempty"`
	Auth         AuthConfig       `json:"auth"`
	Assertions   []AssertionRule  `json:"assertions"`
	SortOrder    int              `json:"sortOrder"`
	CreatedAt    string           `json:"createdAt"`
	UpdatedAt    string           `json:"updatedAt"`
	DeletedAt    *string          `json:"deletedAt,omitempty"`
	PendingSync  bool             `json:"pendingSync"`
}

// ExecutionRecord stores a complete request, resolved base URL, HTTP response, and assertion evaluation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ExecutionRecord struct {
	ID              string            `json:"id"`
	ProjectID       string            `json:"projectId"`
	APIID           string            `json:"apiId"`
	APIName         string            `json:"apiName"`
	EnvID           string            `json:"envId"`
	BaseURL         string            `json:"baseUrl"`
	Method          string            `json:"method"`
	ResolvedURL     string            `json:"resolvedUrl"`
	RequestHeaders  map[string]string `json:"requestHeaders"`
	RequestBody     string            `json:"requestBody"`
	StatusCode      int               `json:"statusCode"`
	StatusText      string            `json:"statusText"`
	LatencyMs       int64             `json:"latencyMs"`
	ResponseSize    int64             `json:"responseSize"`
	ResponseHeaders map[string]string `json:"responseHeaders"`
	ResponseBody    string            `json:"responseBody"`
	Assertions      []AssertionResult `json:"assertions"`
	AssertionsPass  bool              `json:"assertionsPass"`
	Error           string            `json:"error,omitempty"`
	ExecutedAt      string            `json:"executedAt"`
}

// HTTPWireLog captures exact outbound HTTP wire details, diagnostics, and raw server response for the bottom debug console.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type HTTPWireLog struct {
	FromFlow        bool              `json:"fromFlow,omitempty"`
	ID              string            `json:"id"`
	Timestamp       string            `json:"timestamp"`
	ProjectID       string            `json:"projectId"`
	APIID           string            `json:"apiId"`
	APIName         string            `json:"apiName"`
	Method          string            `json:"method"`
	ResolvedURL     string            `json:"resolvedUrl"`
	AuthType        string            `json:"authType"`
	RequestHeaders  map[string]string `json:"requestHeaders"`
	RequestBody     string            `json:"requestBody"`
	RequestBytes    int               `json:"requestBytes"`
	StatusCode      int               `json:"statusCode"`
	StatusText      string            `json:"statusText"`
	LatencyMs       int64             `json:"latencyMs"`
	ResponseHeaders map[string]string `json:"responseHeaders"`
	ResponseBody    string            `json:"responseBody"`
	ResponseBytes   int               `json:"responseBytes"`
	AssertionsPass  bool              `json:"assertionsPass"`
	FailedAsserts   []string          `json:"failedAsserts,omitempty"`
	Error           string            `json:"error,omitempty"`
	Warnings        []string          `json:"warnings,omitempty"`
}

// APIExportBundle is the portable lpost.api v1 JSON contract for single-API export and upsert import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIExportBundle struct {
	Kind          string        `json:"kind"`
	SchemaVersion int           `json:"schemaVersion"`
	ExportedAt    string        `json:"exportedAt"`
	Attribution   string        `json:"attribution"`
	API           APIDefinition `json:"api"`
}

// SchemaExportBundle is the portable lpost.schema v1 JSON contract for standalone form schemas.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type SchemaExportBundle struct {
	Kind          string           `json:"kind"`
	SchemaVersion int              `json:"schemaVersion"`
	ExportedAt    string           `json:"exportedAt"`
	Attribution   string           `json:"attribution"`
	Name          string           `json:"name"`
	Schema        []SchemaFieldDef `json:"schema"`
}

// RunExportBundle is the portable lpost.run v1 JSON contract for sharing execution snapshots.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type RunExportBundle struct {
	Kind          string          `json:"kind"`
	SchemaVersion int             `json:"schemaVersion"`
	ExportedAt    string          `json:"exportedAt"`
	Attribution   string          `json:"attribution"`
	Run           ExecutionRecord `json:"run"`
}

// APIImportResult reports the outcome of importing an lpost.api bundle into a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIImportResult struct {
	Action string        `json:"action"`
	APIID  string        `json:"apiId"`
	API    APIDefinition `json:"api"`
}

// PostmanImportResult summarizes a Postman Collection v2.1 import into an LPost project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type PostmanImportResult struct {
	ProjectID    string   `json:"projectId"`
	ProjectName  string   `json:"projectName"`
	ImportedAPIs int      `json:"importedApis"`
	APIIDs       []string `json:"apiIds"`
}
