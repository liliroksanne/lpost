// Package models defines Phase 4 concurrent load/stress profiles, device pools, live metrics, and lpost.stress contracts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

const (
	// KindStress identifies portable stress profile JSON artifacts.
	KindStress = "lpost.stress"
)

// StressProfileSummary provides lightweight sidebar metadata for stress profiles in the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressProfileSummary struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Variant     string `json:"variant,omitempty"`
	Name        string `json:"name"`
	TargetType  string `json:"targetType"` // api | flow
	TargetID    string `json:"targetId"`
	Concurrency int    `json:"concurrency"`
	UpdatedAt   string `json:"updatedAt"`
}

// StressProfile defines a reusable concurrent load test configuration keyed by normalized name inside a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressProfile struct {
	ID                 string              `json:"id"`
	ProjectID          string              `json:"projectId"`
	Variant            string              `json:"variant,omitempty"`
	Name               string              `json:"name"`
	Description        string              `json:"description"`
	TargetType         string              `json:"targetType"`         // api | flow
	TargetID           string              `json:"targetId"`           // API or Flow canonical name-ID
	EnvOverride        string              `json:"envOverride"`        // optional saved environment ID
	BaseURLOverride    string              `json:"baseUrlOverride"`    // optional custom Base URL
	Concurrency        int                 `json:"concurrency"`        // virtual users / goroutines
	Mode               string              `json:"mode"`               // iterations | duration
	TotalIterations    int                 `json:"totalIterations"`    // used when mode == iterations
	DurationSeconds    int                 `json:"durationSeconds"`    // used when mode == duration
	AllocationStrategy string              `json:"allocationStrategy"` // round_robin | random | unique
	DevicePool         []map[string]string `json:"devicePool"`         // legacy dynamic dataset rows
	PoolUpdates        []PoolUpdateEntry   `json:"poolUpdates"`        // per-VU isolated variable pool & flow variable propagation rules
	CreatedAt          string              `json:"createdAt"`
	UpdatedAt          string              `json:"updatedAt"`
	DeletedAt          *string             `json:"deletedAt,omitempty"`
	PendingSync        bool                `json:"pendingSync"`
}

type StressLocalMetrics struct {
	CPUPercent           *float64 `json:"cpuPercent,omitempty"`
	RAMUsedBytes         uint64   `json:"ramUsedBytes,omitempty"`
	RAMTotalBytes        uint64   `json:"ramTotalBytes,omitempty"`
	NetworkReceivedBytes *uint64  `json:"networkReceivedBytes,omitempty"`
	NetworkSentBytes     *uint64  `json:"networkSentBytes,omitempty"`
}

type StressExchangeLink struct {
	Iteration   int64
	Step        int
	ExecutionID string
}

type StressExchange struct {
	Iteration       int64  `json:"iteration"`
	Step            int    `json:"step"`
	ExecutionID     string `json:"executionId"`
	Method          string `json:"method"`
	URL             string `json:"url"`
	Status          int    `json:"status"`
	LatencyMs       int64  `json:"latencyMs"`
	RequestPreview  string `json:"requestPreview"`
	ResponsePreview string `json:"responsePreview"`
}

type StressRunSummary struct {
	RunID       string `json:"runId"`
	ProfileName string `json:"profileName"`
	ProfileID   string `json:"profileId"`
	Completed   int64  `json:"completed"`
	Errors      int64  `json:"errors"`
	ExecutedAt  string `json:"executedAt"`
}

// StressMetricsTick represents one real-time aggregated metrics point streamed to Vue during execution.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressMetricsTick struct {
	RunID          string              `json:"runId"`
	InFlight       int64               `json:"inFlight"`
	Local          *StressLocalMetrics `json:"local,omitempty"`
	Running        bool                `json:"running"`
	ElapsedMs      int64               `json:"elapsedMs"`
	Completed      int64               `json:"completed"`
	SuccessCount   int64               `json:"successCount"`
	ErrorCount     int64               `json:"errorCount"`
	RPS            float64             `json:"rps"`
	AvgLatencyMs   float64             `json:"avgLatencyMs"`
	P95LatencyMs   float64             `json:"p95LatencyMs"`
	P99LatencyMs   float64             `json:"p99LatencyMs"`
	StatusCounts   map[string]int      `json:"statusCounts"`
	ErrorBreakdown map[string]int      `json:"errorBreakdown"`
}

// StressRunResult captures the final aggregated report and timeline of a concurrent stress test execution.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressRunResult struct {
	RunID              string              `json:"runId"`
	ProjectID          string              `json:"projectId"`
	ProfileID          string              `json:"profileId,omitempty"`
	ProfileName        string              `json:"profileName,omitempty"`
	TargetType         string              `json:"targetType"`
	TargetID           string              `json:"targetId"`
	BaseURL            string              `json:"baseUrl"`
	Concurrency        int                 `json:"concurrency"`
	AllocationStrategy string              `json:"allocationStrategy"`
	RemoteHTTPFailures int64               `json:"remoteHttpFailures"`
	PeakInFlight       int64               `json:"peakInFlight"`
	Cancelled          bool                `json:"cancelled"`
	ElapsedMs          int64               `json:"elapsedMs"`
	Completed          int64               `json:"completed"`
	SuccessCount       int64               `json:"successCount"`
	ErrorCount         int64               `json:"errorCount"`
	RPS                float64             `json:"rps"`
	AvgLatencyMs       float64             `json:"avgLatencyMs"`
	MinLatencyMs       int64               `json:"minLatencyMs"`
	MaxLatencyMs       int64               `json:"maxLatencyMs"`
	P95LatencyMs       float64             `json:"p95LatencyMs"`
	P99LatencyMs       float64             `json:"p99LatencyMs"`
	StatusCounts       map[string]int      `json:"statusCounts"`
	ErrorBreakdown     map[string]int      `json:"errorBreakdown"`
	Timeline           []StressMetricsTick `json:"timeline"`
	ExecutedAt         string              `json:"executedAt"`
}

// StressExportBundle is the portable lpost.stress v1 JSON contract for export and name-based upsert import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressExportBundle struct {
	Kind          string        `json:"kind"`
	SchemaVersion int           `json:"schemaVersion"`
	ExportedAt    string        `json:"exportedAt"`
	Attribution   string        `json:"attribution"`
	Stress        StressProfile `json:"stress"`
}

// StressImportResult reports the outcome of importing an lpost.stress bundle into a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressImportResult struct {
	Action    string        `json:"action"`
	ProfileID string        `json:"profileId"`
	Profile   StressProfile `json:"profile"`
}
