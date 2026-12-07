// Package repositories implements parameterized SQLite persistence for Phase 3 visual workflows.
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

// FlowRepository handles SQL CRUD for project-scoped visual workflows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type FlowRepository struct {
	db *sql.DB
}

// NewFlowRepository constructs a FlowRepository backed by the shared SQLite handle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewFlowRepository(db *sql.DB) *FlowRepository {
	return &FlowRepository{db: db}
}

// ListFlowSummaries returns lightweight workflow headers strictly for projectID ordered by user sort_order then name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) ListFlowSummaries(projectID string) ([]models.FlowSummary, error) {
	rows, err := r.db.Query(`
		SELECT id, project_id, variant, name, description, blocks_json, sort_order, updated_at
		FROM flows
		WHERE project_id = ? AND deleted_at IS NULL
		ORDER BY sort_order ASC, name ASC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list flows for %q: %w", projectID, err)
	}
	defer rows.Close()

	out := make([]models.FlowSummary, 0)
	for rows.Next() {
		var s models.FlowSummary
		var blocksJSON string
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Variant, &s.Name, &s.Description, &blocksJSON, &s.SortOrder, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan flow summary: %w", err)
		}
		var blocks []models.FlowBlock
		_ = json.Unmarshal([]byte(blocksJSON), &blocks)
		s.BlockCount = len(blocks)
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	r.attachLastRunToSummaries(projectID, out)
	return out, nil
}

// NextFlowSortOrder computes the next sequential sort_order for a new workflow inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) NextFlowSortOrder(projectID string) (int, error) {
	var maxOrder sql.NullInt64
	err := r.db.QueryRow(`
		SELECT MAX(sort_order) FROM flows WHERE project_id = ? AND deleted_at IS NULL
	`, projectID).Scan(&maxOrder)
	if err != nil {
		return 0, err
	}
	if !maxOrder.Valid {
		return 0, nil
	}
	return int(maxOrder.Int64) + 1, nil
}

// ReorderFlows updates sort_order across active workflows in projectID matching orderedIDs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) ReorderFlows(projectID string, orderedIDs []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := nowUTC()
	for idx, id := range orderedIDs {
		cleanID := strings.TrimSpace(id)
		if cleanID == "" {
			continue
		}
		if _, err := tx.Exec(`
			UPDATE flows SET sort_order = ?, updated_at = ?, pending_sync = 1
			WHERE project_id = ? AND id = ? AND deleted_at IS NULL
		`, idx, now, projectID, cleanID); err != nil {
			return fmt.Errorf("reorder flow %q: %w", cleanID, err)
		}
	}
	return tx.Commit()
}

// ListAllFlows hydrates every active workflow inside projectID for full project bundle export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) ListAllFlows(projectID string) ([]models.FlowDefinition, error) {
	summaries, err := r.ListFlowSummaries(projectID)
	if err != nil {
		return nil, err
	}
	out := make([]models.FlowDefinition, 0, len(summaries))
	for _, s := range summaries {
		full, err := r.GetFlow(projectID, s.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, *full)
	}
	return out, nil
}

// GetFlow hydrates a single workflow definition from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) GetFlow(projectID, flowID string) (*models.FlowDefinition, error) {
	row := r.db.QueryRow(`
		SELECT id, project_id, variant, name, description, sort_order, input_params_json, blocks_json, batch_scenarios_json,
		       created_at, updated_at, deleted_at, pending_sync
		FROM flows
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, flowID)

	var f models.FlowDefinition
	var paramsJSON, blocksJSON, batchJSON string
	var deletedAt sql.NullString
	var pendingSync int

	err := row.Scan(
		&f.ID, &f.ProjectID, &f.Variant, &f.Name, &f.Description, &f.SortOrder, &paramsJSON, &blocksJSON, &batchJSON,
		&f.CreatedAt, &f.UpdatedAt, &deletedAt, &pendingSync,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan flow %q/%q: %w", projectID, flowID, err)
	}

	f.PendingSync = pendingSync == 1
	if deletedAt.Valid {
		v := deletedAt.String
		f.DeletedAt = &v
	}
	_ = json.Unmarshal([]byte(paramsJSON), &f.InputParams)
	_ = json.Unmarshal([]byte(blocksJSON), &f.Blocks)
	_ = json.Unmarshal([]byte(batchJSON), &f.BatchScenarios)

	if f.InputParams == nil {
		f.InputParams = []models.FlowInputParam{}
	}
	if f.Blocks == nil {
		f.Blocks = []models.FlowBlock{}
	}
	if f.BatchScenarios == nil {
		f.BatchScenarios = []models.BatchScenarioRow{}
	}
	return &f, nil
}

// FlowExists reports whether an active workflow exists with canonical flowID inside projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) FlowExists(projectID, flowID string) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(1) FROM flows WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, flowID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpsertFlow inserts or updates a workflow keyed by (project_id, id).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) UpsertFlow(f *models.FlowDefinition) error {
	now := nowUTC()
	if f.CreatedAt == "" {
		f.CreatedAt = now
	}
	f.UpdatedAt = now

	_, err := r.db.Exec(`
		INSERT INTO flows (
			project_id, id, variant, name, description, sort_order, input_params_json, blocks_json, batch_scenarios_json,
			created_at, updated_at, deleted_at, pending_sync
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
		ON CONFLICT(project_id, id) DO UPDATE SET
			variant = excluded.variant,
			name = excluded.name,
			description = excluded.description,
			input_params_json = excluded.input_params_json,
			blocks_json = excluded.blocks_json,
			batch_scenarios_json = excluded.batch_scenarios_json,
			updated_at = excluded.updated_at,
			deleted_at = NULL,
			pending_sync = 1
	`, f.ProjectID, f.ID, strings.TrimSpace(f.Variant), f.Name, f.Description, f.SortOrder,
		mustMarshalJSON(f.InputParams, "[]"),
		mustMarshalJSON(f.Blocks, "[]"),
		mustMarshalJSON(f.BatchScenarios, "[]"),
		f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert flow %q/%q: %w", f.ProjectID, f.ID, err)
	}
	return nil
}

// RenameFlow updates a workflow's canonical ID and display name atomically within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) RenameFlow(projectID, oldID, newID, newName string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if oldID != newID {
		var collision int
		if err := tx.QueryRow(`
			SELECT COUNT(1) FROM flows WHERE project_id = ? AND id = ? AND deleted_at IS NULL
		`, projectID, newID).Scan(&collision); err != nil {
			return err
		}
		if collision > 0 {
			return fmt.Errorf("flow %q already exists in project %q", newID, projectID)
		}
		if _, err := tx.Exec(`
			DELETE FROM flows WHERE project_id = ? AND id = ? AND deleted_at IS NOT NULL
		`, projectID, newID); err != nil {
			return err
		}
	}

	res, err := tx.Exec(`
		UPDATE flows SET id = ?, name = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, newID, newName, nowUTC(), projectID, oldID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// ClearVariantFromFlows unassigns variantID from workflows in projectID so they move to General.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) ClearVariantFromFlows(projectID, variantID string) error {
	_, err := r.db.Exec(`
		UPDATE flows SET variant = '', updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, nowUTC(), projectID, strings.TrimSpace(variantID))
	return err
}

// SoftDeleteFlowsByVariant soft-deletes all workflows belonging to variantID in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) SoftDeleteFlowsByVariant(projectID, variantID string) error {
	now := nowUTC()
	_, err := r.db.Exec(`
		UPDATE flows SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, now, now, projectID, strings.TrimSpace(variantID))
	return err
}

// SoftDeleteFlow marks a workflow deleted for deterministic sync propagation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *FlowRepository) SoftDeleteFlow(projectID, flowID string) error {
	now := nowUTC()
	res, err := r.db.Exec(`
		UPDATE flows SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, now, now, projectID, flowID)
	if err != nil {
		return err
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
