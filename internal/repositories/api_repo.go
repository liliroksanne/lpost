// Package repositories implements parameterized SQLite persistence for Phase 2 APIs and execution history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lpost/internal/models"
)

// APIRepository handles SQL operations for project-scoped API definitions and run history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type APIRepository struct {
	db *sql.DB
}

// NewAPIRepository constructs an APIRepository backed by the shared SQLite handle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewAPIRepository(db *sql.DB) *APIRepository {
	return &APIRepository{db: db}
}

// ListAPISummaries returns lightweight sidebar entries for only the specified active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ListAPISummaries(projectID string) ([]models.APISummary, error) {
	rows, err := r.db.Query(`
		SELECT id, project_id, folder, variant, name, method, path, sort_order, updated_at
		FROM apis
		WHERE project_id = ? AND deleted_at IS NULL
		ORDER BY folder ASC, sort_order ASC, name ASC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list api summaries for %q: %w", projectID, err)
	}
	defer rows.Close()

	list := make([]models.APISummary, 0)
	for rows.Next() {
		var s models.APISummary
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Folder, &s.Variant, &s.Name, &s.Method, &s.Path, &s.SortOrder, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan api summary: %w", err)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate api summaries: %w", err)
	}
	return list, nil
}

// ListAllAPIs returns full APIDefinition records for project bundle export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ListAllAPIs(projectID string) ([]models.APIDefinition, error) {
	summaries, err := r.ListAPISummaries(projectID)
	if err != nil {
		return nil, err
	}
	out := make([]models.APIDefinition, 0, len(summaries))
	for _, s := range summaries {
		full, err := r.GetAPI(projectID, s.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, *full)
	}
	return out, nil
}

// GetAPI hydrates a single API definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) GetAPI(projectID, apiID string) (*models.APIDefinition, error) {
	row := r.db.QueryRow(`
		SELECT id, project_id, folder, variant, name, description, method, path,
		       query_params_json, headers_json, raw_body, schema_json, response_view_json, auth_json, assertions_json,
		       sort_order, created_at, updated_at, deleted_at, pending_sync
		FROM apis
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, apiID)

	var a models.APIDefinition
	var qpJSON, hdrJSON, schemaJSON, respViewJSON, authJSON, assertJSON string
	var deletedAt sql.NullString
	var pendingSync int

	err := row.Scan(
		&a.ID, &a.ProjectID, &a.Folder, &a.Variant, &a.Name, &a.Description, &a.Method, &a.Path,
		&qpJSON, &hdrJSON, &a.RawBody, &schemaJSON, &respViewJSON, &authJSON, &assertJSON,
		&a.SortOrder, &a.CreatedAt, &a.UpdatedAt, &deletedAt, &pendingSync,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan api %q/%q: %w", projectID, apiID, err)
	}

	a.PendingSync = pendingSync == 1
	if deletedAt.Valid {
		v := deletedAt.String
		a.DeletedAt = &v
	}
	_ = json.Unmarshal([]byte(qpJSON), &a.QueryParams)
	_ = json.Unmarshal([]byte(hdrJSON), &a.Headers)
	_ = json.Unmarshal([]byte(schemaJSON), &a.Schema)
	var rv models.ResponseViewDef
	if strings.TrimSpace(respViewJSON) != "" && strings.TrimSpace(respViewJSON) != "{}" {
		if json.Unmarshal([]byte(respViewJSON), &rv) == nil && (rv.Title != "" || rv.Subtitle != "" || len(rv.Fields) > 0) {
			if rv.Fields == nil {
				rv.Fields = []models.ResponseFieldDef{}
			}
			a.ResponseView = &rv
		}
	}
	_ = json.Unmarshal([]byte(authJSON), &a.Auth)
	_ = json.Unmarshal([]byte(assertJSON), &a.Assertions)

	if a.QueryParams == nil {
		a.QueryParams = []models.KeyValueItem{}
	}
	if a.Headers == nil {
		a.Headers = []models.KeyValueItem{}
	}
	if a.Schema == nil {
		a.Schema = []models.SchemaFieldDef{}
	}
	if a.Assertions == nil {
		a.Assertions = []models.AssertionRule{}
	}
	if a.Auth.Type == "" {
		a.Auth.Type = "none"
	}
	return &a, nil
}

// APIExists reports whether an active API with canonical apiID exists inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) APIExists(projectID, apiID string) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(1) FROM apis
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, apiID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check api existence: %w", err)
	}
	return count > 0, nil
}

// NextAPISortOrder returns the next sort_order index for newly created APIs inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) NextAPISortOrder(projectID string) (int, error) {
	var maxOrder sql.NullInt64
	if err := r.db.QueryRow(`
		SELECT MAX(sort_order) FROM apis WHERE project_id = ? AND deleted_at IS NULL
	`, projectID).Scan(&maxOrder); err != nil {
		return 0, err
	}
	if !maxOrder.Valid {
		return 0, nil
	}
	return int(maxOrder.Int64) + 1, nil
}

// UpsertAPI inserts or updates an API definition keyed by (project_id, id).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) UpsertAPI(a *models.APIDefinition) error {
	now := nowUTC()
	if a.CreatedAt == "" {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	if a.Method == "" {
		a.Method = "GET"
	}
	if a.Auth.Type == "" {
		a.Auth.Type = "none"
	}

	qpJSON := mustMarshalJSON(a.QueryParams, "[]")
	hdrJSON := mustMarshalJSON(a.Headers, "[]")
	schemaJSON := mustMarshalJSON(a.Schema, "[]")
	respViewJSON := "{}"
	if a.ResponseView != nil {
		respViewJSON = mustMarshalJSON(a.ResponseView, "{}")
	}
	authJSON := mustMarshalJSON(a.Auth, `{"type":"none"}`)
	assertJSON := mustMarshalJSON(a.Assertions, "[]")

	_, err := r.db.Exec(`
		INSERT INTO apis (
			project_id, id, folder, variant, name, description, method, path,
			query_params_json, headers_json, raw_body, schema_json, response_view_json, auth_json, assertions_json,
			sort_order, created_at, updated_at, deleted_at, pending_sync
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
		ON CONFLICT(project_id, id) DO UPDATE SET
			folder = excluded.folder,
			variant = excluded.variant,
			name = excluded.name,
			description = excluded.description,
			method = excluded.method,
			path = excluded.path,
			query_params_json = excluded.query_params_json,
			headers_json = excluded.headers_json,
			raw_body = excluded.raw_body,
			schema_json = excluded.schema_json,
			response_view_json = excluded.response_view_json,
			auth_json = excluded.auth_json,
			assertions_json = excluded.assertions_json,
			sort_order = excluded.sort_order,
			updated_at = excluded.updated_at,
			deleted_at = NULL,
			pending_sync = 1
	`, a.ProjectID, a.ID, a.Folder, strings.TrimSpace(a.Variant), a.Name, a.Description, a.Method, a.Path,
		qpJSON, hdrJSON, a.RawBody, schemaJSON, respViewJSON, authJSON, assertJSON,
		a.SortOrder, a.CreatedAt, a.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert api %q/%q: %w", a.ProjectID, a.ID, err)
	}
	return nil
}

// RenameAPI updates an API's canonical name-ID and display name atomically within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) RenameAPI(projectID, oldID, newID, newName string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin rename api: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if oldID != newID {
		var collision int
		if err := tx.QueryRow(`
			SELECT COUNT(1) FROM apis WHERE project_id = ? AND id = ? AND deleted_at IS NULL
		`, projectID, newID).Scan(&collision); err != nil {
			return err
		}
		if collision > 0 {
			return fmt.Errorf("api %q already exists in project %q", newID, projectID)
		}
		if _, err := tx.Exec(`
			DELETE FROM apis WHERE project_id = ? AND id = ? AND deleted_at IS NOT NULL
		`, projectID, newID); err != nil {
			return err
		}
	}

	now := nowUTC()
	res, err := tx.Exec(`
		UPDATE apis SET id = ?, name = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, newID, newName, now, projectID, oldID)
	if err != nil {
		return fmt.Errorf("rename api %q -> %q: %w", oldID, newID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	if oldID != newID {
		_, _ = tx.Exec(`
			UPDATE execution_history SET api_id = ?, api_name = ?
			WHERE project_id = ? AND api_id = ?
		`, newID, newName, projectID, oldID)
	}

	return tx.Commit()
}

// SoftDeleteAPI marks an API record as deleted for sync propagation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) SoftDeleteAPI(projectID, apiID string) error {
	now := nowUTC()
	res, err := r.db.Exec(`
		UPDATE apis SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, now, now, projectID, apiID)
	if err != nil {
		return fmt.Errorf("soft delete api %q/%q: %w", projectID, apiID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ReorderAPIs atomically persists folder assignments and sort_order values after drag-and-drop.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ReorderAPIs(projectID string, items []models.APIOrderItem) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin reorder apis: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := nowUTC()
	stmt, err := tx.Prepare(`
		UPDATE apis
		SET folder = ?, sort_order = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`)
	if err != nil {
		return fmt.Errorf("prepare reorder apis: %w", err)
	}
	defer stmt.Close()

	for _, item := range items {
		if _, err := stmt.Exec(item.Folder, item.SortOrder, now, projectID, item.ID); err != nil {
			return fmt.Errorf("update sort order for api %q: %w", item.ID, err)
		}
	}
	return tx.Commit()
}

// UpdateAPIVariants reassigns the variant tag on multiple APIs atomically inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) UpdateAPIVariants(projectID string, apiIDs []string, targetVariantID string) error {
	if len(apiIDs) == 0 {
		return nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin update api variants: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := nowUTC()
	stmt, err := tx.Prepare(`
		UPDATE apis
		SET variant = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`)
	if err != nil {
		return fmt.Errorf("prepare update api variants: %w", err)
	}
	defer stmt.Close()

	cleanVariant := strings.TrimSpace(targetVariantID)
	for _, apiID := range apiIDs {
		if _, err := stmt.Exec(cleanVariant, now, projectID, apiID); err != nil {
			return fmt.Errorf("update variant for api %q: %w", apiID, err)
		}
	}
	return tx.Commit()
}

// ClearVariantFromAPIs moves all APIs assigned to variantID back to unassigned (general) inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ClearVariantFromAPIs(projectID, variantID string) error {
	_, err := r.db.Exec(`
		UPDATE apis
		SET variant = '', updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, nowUTC(), projectID, strings.TrimSpace(variantID))
	return err
}

// SoftDeleteAPIsByVariant soft-deletes all active APIs belonging to variantID inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) SoftDeleteAPIsByVariant(projectID, variantID string) error {
	now := nowUTC()
	_, err := r.db.Exec(`
		UPDATE apis
		SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, now, now, projectID, strings.TrimSpace(variantID))
	return err
}

// ListAnalyticsRows fetches lightweight execution_history rows for Dashboard statistical aggregation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ListAnalyticsRows(projectID, apiID string, limit int) ([]models.AnalyticsRawRow, error) {
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	query := `
		SELECT api_id, api_name, method, status_code, latency_ms, assertions_pass, error_text, executed_at
		FROM execution_history
		WHERE project_id = ?`
	args := []any{projectID}
	if apiID != "" {
		query += ` AND api_id = ?`
		args = append(args, apiID)
	}
	query += ` ORDER BY executed_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list analytics rows: %w", err)
	}
	defer rows.Close()

	out := make([]models.AnalyticsRawRow, 0)
	for rows.Next() {
		var row models.AnalyticsRawRow
		var passInt int
		if err := rows.Scan(
			&row.APIID, &row.APIName, &row.Method, &row.StatusCode,
			&row.LatencyMs, &passInt, &row.ErrorText, &row.ExecutedAt,
		); err != nil {
			return nil, fmt.Errorf("scan analytics row: %w", err)
		}
		row.AssertionsPass = passInt == 1
		out = append(out, row)
	}
	return out, rows.Err()
}

// SaveExecutionRecord inserts a completed HTTP execution run into execution_history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) SaveExecutionRecord(rec *models.ExecutionRecord) error {
	if rec.ExecutedAt == "" {
		rec.ExecutedAt = nowUTC()
	}
	passFlag := 0
	if rec.AssertionsPass {
		passFlag = 1
	}

	_, err := r.db.Exec(`
		INSERT INTO execution_history (
			id, project_id, api_id, api_name, env_id, base_url, method, resolved_url,
			request_headers_json, request_body, status_code, status_text, latency_ms, response_size,
			response_headers_json, response_body, assertions_json, assertions_pass, error_text, executed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, rec.ID, rec.ProjectID, rec.APIID, rec.APIName, rec.EnvID, rec.BaseURL, rec.Method, rec.ResolvedURL,
		encodeStringMap(rec.RequestHeaders), rec.RequestBody, rec.StatusCode, rec.StatusText, rec.LatencyMs, rec.ResponseSize,
		encodeStringMap(rec.ResponseHeaders), rec.ResponseBody, mustMarshalJSON(rec.Assertions, "[]"),
		passFlag, rec.Error, rec.ExecutedAt)
	if err != nil {
		return fmt.Errorf("save execution record %q: %w", rec.ID, err)
	}
	return nil
}

// LatestResponseBody returns the latest response in the same project and environment.
func (r *APIRepository) LatestResponseBody(projectID, apiID, envID, baseURL string) (string, error) {
	var body string
	err := r.db.QueryRow(`
		SELECT response_body FROM execution_history
		WHERE project_id = ? AND api_id = ? AND env_id = ? AND base_url = ?
		ORDER BY executed_at DESC, rowid DESC LIMIT 1
	`, projectID, apiID, envID, baseURL).Scan(&body)
	return body, err
}

// ListExecutionHistory returns recent execution runs for a project (optionally filtered by apiID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) ListExecutionHistory(projectID, apiID string, limit int) ([]models.ExecutionRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	query := `
		SELECT id, project_id, api_id, api_name, env_id, base_url, method, resolved_url,
		       request_headers_json, request_body, status_code, status_text, latency_ms, response_size,
		       response_headers_json, response_body, assertions_json, assertions_pass, error_text, executed_at
		FROM execution_history
		WHERE project_id = ?`
	args := []any{projectID}
	if apiID != "" {
		query += ` AND api_id = ?`
		args = append(args, apiID)
	}
	query += ` ORDER BY executed_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list execution history: %w", err)
	}
	defer rows.Close()

	records := make([]models.ExecutionRecord, 0)
	for rows.Next() {
		rec, err := scanExecutionRecord(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

// GetExecutionRecord loads a single execution snapshot by ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) GetExecutionRecord(id string) (*models.ExecutionRecord, error) {
	row := r.db.QueryRow(`
		SELECT id, project_id, api_id, api_name, env_id, base_url, method, resolved_url,
		       request_headers_json, request_body, status_code, status_text, latency_ms, response_size,
		       response_headers_json, response_body, assertions_json, assertions_pass, error_text, executed_at
		FROM execution_history
		WHERE id = ?
	`, id)

	var rec models.ExecutionRecord
	var reqHdr, respHdr, assertJSON string
	var passFlag int
	err := row.Scan(
		&rec.ID, &rec.ProjectID, &rec.APIID, &rec.APIName, &rec.EnvID, &rec.BaseURL, &rec.Method, &rec.ResolvedURL,
		&reqHdr, &rec.RequestBody, &rec.StatusCode, &rec.StatusText, &rec.LatencyMs, &rec.ResponseSize,
		&respHdr, &rec.ResponseBody, &assertJSON, &passFlag, &rec.Error, &rec.ExecutedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan execution record %q: %w", id, err)
	}
	rec.RequestHeaders = decodeStringMap(reqHdr)
	rec.ResponseHeaders = decodeStringMap(respHdr)
	rec.AssertionsPass = passFlag == 1
	_ = json.Unmarshal([]byte(assertJSON), &rec.Assertions)
	if rec.Assertions == nil {
		rec.Assertions = []models.AssertionResult{}
	}
	return &rec, nil
}

// DeleteExecutionHistory clears history rows for a project (or a single history entry when recordID is non-empty).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) DeleteExecutionHistory(projectID, recordID string) error {
	if recordID != "" {
		_, err := r.db.Exec(`DELETE FROM execution_history WHERE project_id = ? AND id = ?`, projectID, recordID)
		return err
	}
	_, err := r.db.Exec(`DELETE FROM execution_history WHERE project_id = ?`, projectID)
	return err
}

// DeleteExecutionHistoryByScope clears execution history scoped strictly to a single API or a single Variant so other variants are never wiped.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *APIRepository) DeleteExecutionHistoryByScope(projectID, apiID, variantID string) error {
	cleanAPI := strings.TrimSpace(apiID)
	if cleanAPI != "" {
		_, err := r.db.Exec(`DELETE FROM execution_history WHERE project_id = ? AND api_id = ?`, projectID, cleanAPI)
		return err
	}
	cleanVar := strings.TrimSpace(variantID)
	if cleanVar != "" {
		if cleanVar == "__general__" {
			_, err := r.db.Exec(`
				DELETE FROM execution_history
				WHERE project_id = ?
				  AND api_id IN (SELECT id FROM apis WHERE project_id = ? AND variant = '')
			`, projectID, projectID)
			return err
		}
		_, err := r.db.Exec(`
			DELETE FROM execution_history
			WHERE project_id = ?
			  AND api_id IN (SELECT id FROM apis WHERE project_id = ? AND variant = ?)
		`, projectID, projectID, cleanVar)
		return err
	}
	_, err := r.db.Exec(`DELETE FROM execution_history WHERE project_id = ?`, projectID)
	return err
}

// scanExecutionRecord decodes a single row from execution_history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func scanExecutionRecord(rows *sql.Rows) (*models.ExecutionRecord, error) {
	var rec models.ExecutionRecord
	var reqHdr, respHdr, assertJSON string
	var passFlag int
	if err := rows.Scan(
		&rec.ID, &rec.ProjectID, &rec.APIID, &rec.APIName, &rec.EnvID, &rec.BaseURL, &rec.Method, &rec.ResolvedURL,
		&reqHdr, &rec.RequestBody, &rec.StatusCode, &rec.StatusText, &rec.LatencyMs, &rec.ResponseSize,
		&respHdr, &rec.ResponseBody, &assertJSON, &passFlag, &rec.Error, &rec.ExecutedAt,
	); err != nil {
		return nil, fmt.Errorf("scan execution history row: %w", err)
	}
	rec.RequestHeaders = decodeStringMap(reqHdr)
	rec.ResponseHeaders = decodeStringMap(respHdr)
	rec.AssertionsPass = passFlag == 1
	_ = json.Unmarshal([]byte(assertJSON), &rec.Assertions)
	if rec.Assertions == nil {
		rec.Assertions = []models.AssertionResult{}
	}
	return &rec, nil
}

// mustMarshalJSON serializes v into JSON, returning fallback on marshal error or nil slices.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func mustMarshalJSON(v any, fallback string) string {
	raw, err := json.Marshal(v)
	if err != nil || string(raw) == "null" {
		return fallback
	}
	return string(raw)
}
