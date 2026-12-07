package repositories

import (
	"encoding/json"
	"fmt"

	"lpost/internal/models"
)

func (r *StressRepository) SaveRun(report *models.StressRunResult, links []models.StressExchangeLink) error {
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`INSERT INTO stress_runs
		(id, project_id, profile_id, profile_name, completed, errors, executed_at, report_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		report.RunID, report.ProjectID, report.ProfileID, report.ProfileName,
		report.Completed, report.ErrorCount, report.ExecutedAt, string(raw))
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO stress_run_exchanges (run_id, iteration, step, execution_id) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, link := range links {
		if _, err := stmt.Exec(report.RunID, link.Iteration, link.Step, link.ExecutionID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *StressRepository) ListRuns(projectID, profileID string, offset int) ([]models.StressRunSummary, error) {
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.Query(`SELECT id, profile_name, profile_id, completed, errors, executed_at
		FROM stress_runs WHERE project_id = ? AND profile_id = ?
		ORDER BY executed_at DESC, id DESC LIMIT 30 OFFSET ?`, projectID, profileID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.StressRunSummary, 0)
	for rows.Next() {
		var item models.StressRunSummary
		if err := rows.Scan(&item.RunID, &item.ProfileName, &item.ProfileID, &item.Completed, &item.Errors, &item.ExecutedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *StressRepository) GetRun(projectID, runID string) (*models.StressRunResult, error) {
	var raw string
	if err := r.db.QueryRow(`SELECT report_json FROM stress_runs WHERE project_id = ? AND id = ?`, projectID, runID).Scan(&raw); err != nil {
		return nil, fmt.Errorf("load stress run: %w", err)
	}
	var report models.StressRunResult
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *StressRepository) ListRunExchanges(projectID, runID string, offset int) ([]models.StressExchange, error) {
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.Query(`
		SELECT x.iteration, x.step, h.id, h.method, h.resolved_url, h.status_code, h.latency_ms,
		       substr(h.request_body, 1, 480), substr(h.response_body, 1, 480)
		FROM stress_run_exchanges x
		JOIN stress_runs s ON s.id = x.run_id
		JOIN execution_history h ON h.id = x.execution_id AND h.project_id = s.project_id
		WHERE s.project_id = ? AND s.id = ?
		ORDER BY x.iteration, x.step LIMIT 25 OFFSET ?`, projectID, runID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.StressExchange, 0)
	for rows.Next() {
		var item models.StressExchange
		if err := rows.Scan(&item.Iteration, &item.Step, &item.ExecutionID, &item.Method, &item.URL,
			&item.Status, &item.LatencyMs, &item.RequestPreview, &item.ResponsePreview); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
