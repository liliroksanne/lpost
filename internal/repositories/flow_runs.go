// Package repositories persists QA workflow run history and computes per-API failure analytics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"lpost/internal/models"
)

// SaveFlowRun stores a completed QA workflow run and its full step trace in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) SaveFlowRun(res *models.FlowRunResult) error {
	if r == nil || r.db == nil || res == nil || strings.TrimSpace(res.RunID) == "" {
		return nil
	}
	passed, failed := 0, 0
	for _, st := range res.Steps {
		switch st.Status {
		case "passed":
			passed++
		case "failed":
			failed++
		}
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return fmt.Errorf("marshal flow run: %w", err)
	}
	okInt := 0
	if res.Success {
		okInt = 1
	}
	_, err = r.db.Exec(`
		INSERT OR REPLACE INTO flow_runs (
			id, project_id, flow_id, flow_name, scenario_name,
			success, total_steps, passed_steps, failed_steps, total_latency_ms,
			error_text, executed_at, result_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, res.RunID, res.ProjectID, res.FlowID, res.FlowName, res.ScenarioName,
		okInt, len(res.Steps), passed, failed, res.TotalLatencyMs,
		res.Error, res.ExecutedAt, string(raw))
	if err != nil {
		return fmt.Errorf("insert flow run %q: %w", res.RunID, err)
	}
	return nil
}

// ListFlowRuns returns recent saved QA workflow run summaries (optionally filtered to a single flowID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) ListFlowRuns(projectID, flowID string, limit int) ([]models.FlowRunSummary, error) {
	if limit <= 0 {
		limit = 50
	}
	var (
		rows *sql.Rows
		err  error
	)
	if strings.TrimSpace(flowID) != "" {
		rows, err = r.db.Query(`
			SELECT id, project_id, flow_id, flow_name, scenario_name,
			       success, total_steps, passed_steps, failed_steps, total_latency_ms,
			       error_text, executed_at
			FROM flow_runs
			WHERE project_id = ? AND flow_id = ?
			ORDER BY executed_at DESC
			LIMIT ?
		`, projectID, flowID, limit)
	} else {
		rows, err = r.db.Query(`
			SELECT id, project_id, flow_id, flow_name, scenario_name,
			       success, total_steps, passed_steps, failed_steps, total_latency_ms,
			       error_text, executed_at
			FROM flow_runs
			WHERE project_id = ?
			ORDER BY executed_at DESC
			LIMIT ?
		`, projectID, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("list flow runs: %w", err)
	}
	defer rows.Close()

	out := make([]models.FlowRunSummary, 0)
	for rows.Next() {
		var s models.FlowRunSummary
		var okInt int
		if err := rows.Scan(
			&s.RunID, &s.ProjectID, &s.FlowID, &s.FlowName, &s.ScenarioName,
			&okInt, &s.TotalSteps, &s.PassedSteps, &s.FailedSteps, &s.TotalLatencyMs,
			&s.Error, &s.ExecutedAt,
		); err != nil {
			return nil, fmt.Errorf("scan flow run summary: %w", err)
		}
		s.Success = okInt == 1
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetFlowRun hydrates a complete persisted FlowRunResult by runID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) GetFlowRun(projectID, runID string) (*models.FlowRunResult, error) {
	var raw string
	err := r.db.QueryRow(`
		SELECT result_json FROM flow_runs WHERE project_id = ? AND id = ?
	`, projectID, runID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get flow run %q: %w", runID, err)
	}
	var res models.FlowRunResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return nil, fmt.Errorf("unmarshal flow run %q: %w", runID, err)
	}
	return &res, nil
}

// GetFlowAnalytics aggregates persisted QA workflow runs and ranks APIs by failure count and fail rate.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) GetFlowAnalytics(projectID, flowID string) (*models.FlowHistoryAnalytics, error) {
	analytics := &models.FlowHistoryAnalytics{
		ProjectID:   projectID,
		FlowID:      flowID,
		FailingAPIs: []models.FlowAPIFailureStat{},
		RecentRuns:  []models.FlowRunSummary{},
	}

	var (
		rows *sql.Rows
		err  error
	)
	if strings.TrimSpace(flowID) != "" {
		rows, err = r.db.Query(`
			SELECT id, project_id, flow_id, flow_name, scenario_name,
			       success, total_steps, passed_steps, failed_steps, total_latency_ms,
			       error_text, executed_at, result_json
			FROM flow_runs
			WHERE project_id = ? AND flow_id = ?
			ORDER BY executed_at DESC
			LIMIT 150
		`, projectID, flowID)
	} else {
		rows, err = r.db.Query(`
			SELECT id, project_id, flow_id, flow_name, scenario_name,
			       success, total_steps, passed_steps, failed_steps, total_latency_ms,
			       error_text, executed_at, result_json
			FROM flow_runs
			WHERE project_id = ?
			ORDER BY executed_at DESC
			LIMIT 150
		`, projectID)
	}
	if err != nil {
		return nil, fmt.Errorf("query flow analytics: %w", err)
	}
	defer rows.Close()

	type apiAgg struct {
		stat       models.FlowAPIFailureStat
		latencySum int64
	}
	byAPI := make(map[string]*apiAgg)
	var totalLatency int64

	for rows.Next() {
		var s models.FlowRunSummary
		var okInt int
		var raw string
		if err := rows.Scan(
			&s.RunID, &s.ProjectID, &s.FlowID, &s.FlowName, &s.ScenarioName,
			&okInt, &s.TotalSteps, &s.PassedSteps, &s.FailedSteps, &s.TotalLatencyMs,
			&s.Error, &s.ExecutedAt, &raw,
		); err != nil {
			return nil, fmt.Errorf("scan flow analytics row: %w", err)
		}
		s.Success = okInt == 1
		analytics.TotalRuns++
		totalLatency += s.TotalLatencyMs
		if s.Success {
			analytics.PassedRuns++
		} else {
			analytics.FailedRuns++
		}
		if analytics.LastRun == nil {
			cp := s
			analytics.LastRun = &cp
		}
		if len(analytics.RecentRuns) < 40 {
			analytics.RecentRuns = append(analytics.RecentRuns, s)
		}

		var full models.FlowRunResult
		if json.Unmarshal([]byte(raw), &full) == nil {
			for _, st := range full.Steps {
				if st.BlockType != "api" || st.Status == "skipped" {
					continue
				}
				key := strings.TrimSpace(st.APIID)
				if key == "" {
					key = strings.TrimSpace(st.Label)
				}
				if key == "" {
					continue
				}
				agg, ok := byAPI[key]
				if !ok {
					lbl := strings.TrimSpace(st.Label)
					if lbl == "" {
						lbl = key
					}
					agg = &apiAgg{
						stat: models.FlowAPIFailureStat{
							APIID: st.APIID,
							Label: lbl,
						},
					}
					byAPI[key] = agg
				}
				agg.stat.TotalCalls++
				agg.latencySum += st.LatencyMs
				if st.Status == "failed" {
					agg.stat.FailedCalls++
					if agg.stat.LastError == "" {
						errMsg := strings.TrimSpace(st.Error)
						if errMsg == "" && st.HTTPStatus > 0 {
							errMsg = fmt.Sprintf("HTTP %d", st.HTTPStatus)
						}
						agg.stat.LastError = errMsg
						agg.stat.LastFailedAt = s.ExecutedAt
					}
				} else if st.Status == "passed" {
					agg.stat.PassedCalls++
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if analytics.TotalRuns > 0 {
		analytics.PassRatePct = math.Round((float64(analytics.PassedRuns)/float64(analytics.TotalRuns))*1000) / 10
		analytics.AvgLatencyMs = math.Round((float64(totalLatency)/float64(analytics.TotalRuns))*10) / 10
	}

	for _, agg := range byAPI {
		if agg.stat.TotalCalls > 0 {
			agg.stat.FailRatePct = math.Round((float64(agg.stat.FailedCalls)/float64(agg.stat.TotalCalls))*1000) / 10
			agg.stat.AvgLatencyMs = math.Round((float64(agg.latencySum)/float64(agg.stat.TotalCalls))*10) / 10
		}
		analytics.FailingAPIs = append(analytics.FailingAPIs, agg.stat)
	}
	sort.Slice(analytics.FailingAPIs, func(i, j int) bool {
		if analytics.FailingAPIs[i].FailedCalls != analytics.FailingAPIs[j].FailedCalls {
			return analytics.FailingAPIs[i].FailedCalls > analytics.FailingAPIs[j].FailedCalls
		}
		if analytics.FailingAPIs[i].FailRatePct != analytics.FailingAPIs[j].FailRatePct {
			return analytics.FailingAPIs[i].FailRatePct > analytics.FailingAPIs[j].FailRatePct
		}
		return analytics.FailingAPIs[i].TotalCalls > analytics.FailingAPIs[j].TotalCalls
	})

	return analytics, nil
}

// attachLastRunToSummaries populates LastRunSuccess, LastRunAt, LastRunLatencyMs, LastRunPassed, and LastRunFailed on each FlowSummary.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) attachLastRunToSummaries(projectID string, summaries []models.FlowSummary) {
	if len(summaries) == 0 {
		return
	}
	rows, err := r.db.Query(`
		SELECT fr.flow_id, fr.success, fr.executed_at, fr.total_latency_ms, fr.passed_steps, fr.failed_steps
		FROM flow_runs fr
		INNER JOIN (
			SELECT flow_id, MAX(executed_at) AS max_at
			FROM flow_runs
			WHERE project_id = ?
			GROUP BY flow_id
		) latest ON fr.flow_id = latest.flow_id AND fr.executed_at = latest.max_at
		WHERE fr.project_id = ?
	`, projectID, projectID)
	if err != nil {
		return
	}
	defer rows.Close()

	type lastInfo struct {
		success bool
		at      string
		latMs   int64
		passed  int
		failed  int
	}
	byFlow := make(map[string]lastInfo)
	for rows.Next() {
		var fid, at string
		var okInt, passed, failed int
		var lat int64
		if rows.Scan(&fid, &okInt, &at, &lat, &passed, &failed) == nil {
			byFlow[fid] = lastInfo{
				success: okInt == 1,
				at:      at,
				latMs:   lat,
				passed:  passed,
				failed:  failed,
			}
		}
	}
	for i := range summaries {
		if info, ok := byFlow[summaries[i].ID]; ok {
			b := info.success
			summaries[i].LastRunSuccess = &b
			summaries[i].LastRunAt = info.at
			summaries[i].LastRunLatencyMs = info.latMs
			summaries[i].LastRunPassed = info.passed
			summaries[i].LastRunFailed = info.failed
		}
	}
}

// classifyQAAPIIssue categorizes whether a failed QA API step likely needs a fix in LPost config, the remote API provider, or network connectivity.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func classifyQAAPIIssue(st models.FlowStepTrace) (string, string) {
	errLow := strings.ToLower(strings.TrimSpace(st.Error))
	switch {
	case st.HTTPStatus >= 500:
		return "provider", "http_5xx_provider"
	case st.HTTPStatus == 429:
		return "provider", "http_429_ratelimit"
	case st.HTTPStatus == 401 || st.HTTPStatus == 403:
		return "lpost", "http_401_auth"
	case st.HTTPStatus == 404 || st.HTTPStatus == 405:
		return "lpost", "http_404_route"
	case st.HTTPStatus >= 400 && st.HTTPStatus < 500:
		return "lpost", "http_4xx_payload"
	case st.HTTPStatus >= 200 && st.HTTPStatus < 400:
		return "lpost", "assertion_mismatch"
	default:
		if strings.Contains(errLow, "connection refused") ||
			strings.Contains(errLow, "no such host") ||
			strings.Contains(errLow, "timeout") ||
			strings.Contains(errLow, "deadline exceeded") ||
			strings.Contains(errLow, "dial tcp") ||
			strings.Contains(errLow, "tls") ||
			strings.Contains(errLow, "certificate") ||
			strings.Contains(errLow, "eof") ||
			strings.Contains(errLow, "reset by peer") {
			return "network", "network_timeout"
		}
		return "lpost", "lpost_config"
	}
}

// GetLatestQAAPIIssues inspects the latest saved QA run per active flow in projectID and returns currently failing APIs with actionable diagnostics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) GetLatestQAAPIIssues(projectID string) ([]models.QAAPIIssue, error) {
	rows, err := r.db.Query(`
		SELECT fr.id, fr.flow_id, fr.flow_name, fr.executed_at, fr.result_json
		FROM flow_runs fr
		INNER JOIN (
			SELECT flow_id, MAX(executed_at) AS max_at
			FROM flow_runs
			WHERE project_id = ?
			GROUP BY flow_id
		) latest ON fr.flow_id = latest.flow_id AND fr.executed_at = latest.max_at
		INNER JOIN flows f ON f.project_id = fr.project_id AND f.id = fr.flow_id AND f.deleted_at IS NULL
		WHERE fr.project_id = ?
		ORDER BY fr.executed_at DESC
	`, projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("query latest qa api issues: %w", err)
	}
	defer rows.Close()

	byAPI := make(map[string]models.QAAPIIssue)
	for rows.Next() {
		var runID, flowID, flowName, executedAt, raw string
		if err := rows.Scan(&runID, &flowID, &flowName, &executedAt, &raw); err != nil {
			return nil, fmt.Errorf("scan latest qa run: %w", err)
		}
		var full models.FlowRunResult
		if json.Unmarshal([]byte(raw), &full) != nil {
			continue
		}
		for _, st := range full.Steps {
			if st.BlockType != "api" || st.Status != "failed" {
				continue
			}
			apiID := strings.TrimSpace(st.APIID)
			if apiID == "" {
				continue
			}
			if _, exists := byAPI[apiID]; exists {
				continue
			}
			source, reasonCode := classifyQAAPIIssue(st)
			errMsg := strings.TrimSpace(st.Error)
			if errMsg == "" && st.HTTPStatus > 0 {
				errMsg = fmt.Sprintf("HTTP %d", st.HTTPStatus)
			}
			snippet := strings.TrimSpace(st.ResponseSnippet)
			if len(snippet) > 400 {
				snippet = snippet[:400] + "..."
			}
			label := strings.TrimSpace(st.Label)
			if label == "" {
				label = apiID
			}
			byAPI[apiID] = models.QAAPIIssue{
				APIID:           apiID,
				APILabel:        label,
				FlowID:          flowID,
				FlowName:        flowName,
				RunID:           runID,
				ExecutedAt:      executedAt,
				HTTPStatus:      st.HTTPStatus,
				Error:           errMsg,
				ResponseSnippet: snippet,
				Source:          source,
				ReasonCode:      reasonCode,
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]models.QAAPIIssue, 0, len(byAPI))
	for _, issue := range byAPI {
		out = append(out, issue)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ExecutedAt > out[j].ExecutedAt
	})
	return out, nil
}
