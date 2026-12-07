// Package models defines Phase 3 visual workflow blocks, variable extractors, batch runs, DB prompts, and UI state persistence.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

const (
	// KindFlow identifies portable visual workflow JSON artifacts.
	KindFlow = "lpost.flow"
)

// FlowInputParam defines a workflow-level input variable with a default value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowInputParam struct {
	Name         string `json:"name"`
	DefaultValue string `json:"defaultValue"`
	Description  string `json:"description,omitempty"`
}

// VariableExtractor extracts a JSONPath value from an API block's response into a flow variable.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type VariableExtractor struct {
	VariableName string `json:"variableName"`
	JSONPath     string `json:"jsonPath"`
}

// ConditionSpec defines a visual If/Else rule evaluated against the previous block status or flow variables.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ConditionSpec struct {
	LeftOperand string `json:"leftOperand"` // e.g. "status", "{{cianctel}}", "$.data.ok"
	Operator    string `json:"operator"`    // eq | neq | contains | not_empty | empty | gt | lt
	RightValue  string `json:"rightValue"`
	OnTrue      string `json:"onTrue"`  // continue | stop_success | stop_fail | jump:<blockId>
	OnFalse     string `json:"onFalse"` // continue | stop_success | stop_fail | jump:<blockId>
}

// FlowBlock represents one visual node in a workflow sequence (either an API template block or a conditional block).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowBlock struct {
	ID              string              `json:"id"`
	Type            string              `json:"type"` // api | condition
	Label           string              `json:"label"`
	Enabled         bool                `json:"enabled"`
	OncePerRun      bool                `json:"oncePerRun,omitempty"`
	APIID           string              `json:"apiId,omitempty"`
	BodyOverrides   map[string]string   `json:"bodyOverrides,omitempty"`
	HeaderOverrides map[string]string   `json:"headerOverrides,omitempty"`
	QueryOverrides  map[string]string   `json:"queryOverrides,omitempty"`
	Extractors      []VariableExtractor `json:"extractors,omitempty"`
	Condition       *ConditionSpec      `json:"condition,omitempty"`
}

// BatchScenarioRow holds a named parameter override dataset row for data-driven workflow runs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type BatchScenarioRow struct {
	Name      string            `json:"name"`
	Variables map[string]string `json:"variables"`
	Enabled   bool              `json:"enabled"`
}

// FlowSummary provides lightweight sidebar metadata for workflows within the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowSummary struct {
	ID         string `json:"id"`
	ProjectID  string `json:"projectId"`
	Variant    string `json:"variant,omitempty"`
	Name       string `json:"name"`
	BlockCount int    `json:"blockCount"`
	UpdatedAt  string `json:"updatedAt"`
}

// FlowDefinition represents a complete visual workflow uniquely keyed by normalized name within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowDefinition struct {
	ID             string             `json:"id"`
	ProjectID      string             `json:"projectId"`
	Variant        string             `json:"variant,omitempty"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	InputParams    []FlowInputParam   `json:"inputParams"`
	Blocks         []FlowBlock        `json:"blocks"`
	BatchScenarios []BatchScenarioRow `json:"batchScenarios"`
	CreatedAt      string             `json:"createdAt"`
	UpdatedAt      string             `json:"updatedAt"`
	DeletedAt      *string            `json:"deletedAt,omitempty"`
	PendingSync    bool               `json:"pendingSync"`
}

// FlowStepTrace captures the execution outcome and extracted variables of a single block during a workflow run.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowStepTrace struct {
	BlockID            string            `json:"blockId"`
	BlockType          string            `json:"blockType"`
	Label              string            `json:"label"`
	APIID              string            `json:"apiId,omitempty"`
	Status             string            `json:"status"` // passed | failed | skipped
	SkipReason         string            `json:"skipReason,omitempty"`
	ExecutionID        string            `json:"executionId,omitempty"`
	HTTPStatus         int               `json:"httpStatus,omitempty"`
	LatencyMs          int64             `json:"latencyMs,omitempty"`
	ResolvedURL        string            `json:"resolvedUrl,omitempty"`
	ConditionResult    *bool             `json:"conditionResult,omitempty"`
	BranchAction       string            `json:"branchAction,omitempty"`
	ExtractedVariables map[string]string `json:"extractedVariables,omitempty"`
	Error              string            `json:"error,omitempty"`
	ResponseSnippet    string            `json:"responseSnippet,omitempty"`
}

// FlowProgress reports one block transition during a run.
type FlowProgress struct {
	RequestID    string        `json:"requestId"`
	RunID        string        `json:"runId"`
	ProjectID    string        `json:"projectId"`
	FlowID       string        `json:"flowId"`
	ScenarioName string        `json:"scenarioName,omitempty"`
	Step         FlowStepTrace `json:"step"`
}

// FlowRunResult summarizes one end-to-end execution of a workflow with step-by-step trace and final variables.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowRunResult struct {
	RunID          string            `json:"runId"`
	ScenarioName   string            `json:"scenarioName,omitempty"`
	ProjectID      string            `json:"projectId"`
	FlowID         string            `json:"flowId"`
	FlowName       string            `json:"flowName"`
	BaseURL        string            `json:"baseUrl"`
	Success        bool              `json:"success"`
	TotalLatencyMs int64             `json:"totalLatencyMs"`
	InputOverrides map[string]string `json:"inputOverrides"`
	FinalVariables map[string]string `json:"finalVariables"`
	Steps          []FlowStepTrace   `json:"steps"`
	Error          string            `json:"error,omitempty"`
	ExecutedAt     string            `json:"executedAt"`
}

// FlowBatchRunResult aggregates multiple scenario runs executed sequentially against a workflow.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowBatchRunResult struct {
	ProjectID   string          `json:"projectId"`
	FlowID      string          `json:"flowId"`
	FlowName    string          `json:"flowName"`
	TotalCases  int             `json:"totalCases"`
	PassedCases int             `json:"passedCases"`
	FailedCases int             `json:"failedCases"`
	Results     []FlowRunResult `json:"results"`
	ExecutedAt  string          `json:"executedAt"`
}

// FlowExportBundle is the portable lpost.flow v1 JSON contract with optional embedded API definitions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowExportBundle struct {
	Kind          string          `json:"kind"`
	SchemaVersion int             `json:"schemaVersion"`
	ExportedAt    string          `json:"exportedAt"`
	Attribution   string          `json:"attribution"`
	Flow          FlowDefinition  `json:"flow"`
	EmbeddedAPIs  []APIDefinition `json:"embeddedApis,omitempty"`
}

// FlowImportResult reports the outcome of importing an lpost.flow bundle into a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowImportResult struct {
	Action           string         `json:"action"`
	FlowID           string         `json:"flowId"`
	UpsertedAPICount int            `json:"upsertedApiCount"`
	Flow             FlowDefinition `json:"flow"`
}

// DBPromptRequest captures inputs for generating a copy-ready AI database schema & seed prompt.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type DBPromptRequest struct {
	ProjectID       string   `json:"projectId"`
	SelectedAPIIDs  []string `json:"selectedApiIds"`
	RawInput        string   `json:"rawInput"`
	Dialect         string   `json:"dialect"`    // sqlite | postgres | sqlserver | mysql
	SeedFormat      string   `json:"seedFormat"` // sql | json_csv | steps
	AdditionalNotes string   `json:"additionalNotes,omitempty"`
}

// DBPromptResult holds the structured AI-ready prompt and summary metadata.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type DBPromptResult struct {
	Dialect      string   `json:"dialect"`
	SeedFormat   string   `json:"seedFormat"`
	IncludedAPIs []string `json:"includedApis"`
	Prompt       string   `json:"prompt"`
	GeneratedAt  string   `json:"generatedAt"`
}
