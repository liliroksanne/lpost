// Package models defines API drag-and-drop ordering and Dashboard analytics statistics contracts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package models

// APIOrderItem specifies the persisted folder and display order for a single API after drag-and-drop.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIOrderItem struct {
	ID        string `json:"id"`
	Folder    string `json:"folder"`
	SortOrder int    `json:"sortOrder"`
}

// AnalyticsRawRow holds a lightweight execution_history projection without request/response payload bodies.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type AnalyticsRawRow struct {
	APIID          string
	APIName        string
	Method         string
	StatusCode     int
	LatencyMs      int64
	AssertionsPass bool
	ErrorText      string
	ExecutedAt     string
}

// DashboardLatencyPoint represents a single chronological sample for the Dashboard latency chart.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type DashboardLatencyPoint struct {
	ExecutedAt string `json:"executedAt"`
	APIID      string `json:"apiId"`
	APIName    string `json:"apiName"`
	Method     string `json:"method"`
	StatusCode int    `json:"statusCode"`
	LatencyMs  int64  `json:"latencyMs"`
	Approved   bool   `json:"approved"`
}

// EndpointStat aggregates reliability and latency metrics for one API endpoint in the Dashboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type EndpointStat struct {
	APIID          string  `json:"apiId"`
	APIName        string  `json:"apiName"`
	Method         string  `json:"method"`
	TotalRuns      int     `json:"totalRuns"`
	ApprovedRuns   int     `json:"approvedRuns"`
	ErrorRuns      int     `json:"errorRuns"`
	SuccessRatePct float64 `json:"successRatePct"`
	AvgLatencyMs   float64 `json:"avgLatencyMs"`
	MinLatencyMs   int64   `json:"minLatencyMs"`
	MaxLatencyMs   int64   `json:"maxLatencyMs"`
	LastStatusCode int     `json:"lastStatusCode"`
	LastExecutedAt string  `json:"lastExecutedAt"`
}

// DashboardAnalytics summarizes execution volume, pass/error ratio, latency percentiles, and per-API health.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type DashboardAnalytics struct {
	ProjectID      string                  `json:"projectId"`
	FilterAPIID    string                  `json:"filterApiId,omitempty"`
	TotalRuns      int                     `json:"totalRuns"`
	ApprovedRuns   int                     `json:"approvedRuns"`
	ErrorRuns      int                     `json:"errorRuns"`
	SuccessRatePct float64                 `json:"successRatePct"`
	AvgLatencyMs   float64                 `json:"avgLatencyMs"`
	MinLatencyMs   int64                   `json:"minLatencyMs"`
	MaxLatencyMs   int64                   `json:"maxLatencyMs"`
	P95LatencyMs   int64                   `json:"p95LatencyMs"`
	StatusGroups   map[string]int          `json:"statusGroups"`
	RecentPoints   []DashboardLatencyPoint `json:"recentPoints"`
	PerAPI         []EndpointStat          `json:"perApi"`
}
