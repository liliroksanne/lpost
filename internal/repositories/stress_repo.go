// Package repositories implements parameterized SQLite persistence for Phase 4 stress test profiles.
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

// StressRepository handles SQLite CRUD for project-scoped concurrent stress profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type StressRepository struct {
	db *sql.DB
}

// NewStressRepository constructs a StressRepository backed by the shared SQLite handle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewStressRepository(db *sql.DB) *StressRepository {
	return &StressRepository{db: db}
}

// ListStressSummaries returns lightweight stress profile headers strictly for projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) ListStressSummaries(projectID string) ([]models.StressProfileSummary, error) {
	rows, err := r.db.Query(`
		SELECT id, project_id, variant, name, target_type, target_id, concurrency, updated_at
		FROM stress_profiles
		WHERE project_id = ? AND deleted_at IS NULL
		ORDER BY name ASC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list stress profiles for %q: %w", projectID, err)
	}
	defer rows.Close()

	out := make([]models.StressProfileSummary, 0)
	for rows.Next() {
		var s models.StressProfileSummary
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Variant, &s.Name, &s.TargetType, &s.TargetID, &s.Concurrency, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan stress profile summary: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ListAllStressProfiles hydrates every active stress profile in projectID for full project export.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) ListAllStressProfiles(projectID string) ([]models.StressProfile, error) {
	summaries, err := r.ListStressSummaries(projectID)
	if err != nil {
		return nil, err
	}
	out := make([]models.StressProfile, 0, len(summaries))
	for _, s := range summaries {
		full, err := r.GetStressProfile(projectID, s.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, *full)
	}
	return out, nil
}

// GetStressProfile hydrates a single StressProfile from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) GetStressProfile(projectID, profileID string) (*models.StressProfile, error) {
	row := r.db.QueryRow(`
		SELECT id, project_id, variant, name, description, target_type, target_id, env_override, base_url_override,
		       concurrency, mode, total_iterations, duration_seconds, allocation_strategy, device_pool_json, pool_updates_json,
		       created_at, updated_at, deleted_at, pending_sync
		FROM stress_profiles
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, profileID)

	var p models.StressProfile
	var poolJSON string
	var poolUpdatesJSON string
	var deletedAt sql.NullString
	var pendingSync int

	err := row.Scan(
		&p.ID, &p.ProjectID, &p.Variant, &p.Name, &p.Description, &p.TargetType, &p.TargetID, &p.EnvOverride, &p.BaseURLOverride,
		&p.Concurrency, &p.Mode, &p.TotalIterations, &p.DurationSeconds, &p.AllocationStrategy, &poolJSON, &poolUpdatesJSON,
		&p.CreatedAt, &p.UpdatedAt, &deletedAt, &pendingSync,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan stress profile %q/%q: %w", projectID, profileID, err)
	}

	p.PendingSync = pendingSync == 1
	if deletedAt.Valid {
		v := deletedAt.String
		p.DeletedAt = &v
	}
	_ = json.Unmarshal([]byte(poolJSON), &p.DevicePool)
	if p.DevicePool == nil {
		p.DevicePool = []map[string]string{}
	}
	_ = json.Unmarshal([]byte(poolUpdatesJSON), &p.PoolUpdates)
	if p.PoolUpdates == nil {
		p.PoolUpdates = []models.PoolUpdateEntry{}
	}
	return &p, nil
}

// StressProfileExists reports whether an active stress profile exists for (projectID, profileID).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) StressProfileExists(projectID, profileID string) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(1) FROM stress_profiles WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, projectID, profileID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpsertStressProfile inserts or updates a stress profile keyed by (project_id, id).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) UpsertStressProfile(p *models.StressProfile) error {
	now := nowUTC()
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	if p.TargetType == "" {
		p.TargetType = "api"
	}
	if p.Mode == "" {
		p.Mode = "iterations"
	}
	if p.Concurrency <= 0 {
		p.Concurrency = 5
	}
	if p.AllocationStrategy == "" {
		p.AllocationStrategy = "round_robin"
	}

	_, err := r.db.Exec(`
		INSERT INTO stress_profiles (
			project_id, id, variant, name, description, target_type, target_id, env_override, base_url_override,
			concurrency, mode, total_iterations, duration_seconds, allocation_strategy, device_pool_json, pool_updates_json,
			created_at, updated_at, deleted_at, pending_sync
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
		ON CONFLICT(project_id, id) DO UPDATE SET
			variant = excluded.variant,
			name = excluded.name,
			description = excluded.description,
			target_type = excluded.target_type,
			target_id = excluded.target_id,
			env_override = excluded.env_override,
			base_url_override = excluded.base_url_override,
			concurrency = excluded.concurrency,
			mode = excluded.mode,
			total_iterations = excluded.total_iterations,
			duration_seconds = excluded.duration_seconds,
			allocation_strategy = excluded.allocation_strategy,
			device_pool_json = excluded.device_pool_json,
			pool_updates_json = excluded.pool_updates_json,
			updated_at = excluded.updated_at,
			deleted_at = NULL,
			pending_sync = 1
	`, p.ProjectID, p.ID, strings.TrimSpace(p.Variant), p.Name, p.Description, p.TargetType, p.TargetID, p.EnvOverride, p.BaseURLOverride,
		p.Concurrency, p.Mode, p.TotalIterations, p.DurationSeconds, p.AllocationStrategy,
		mustMarshalJSON(p.DevicePool, "[]"), mustMarshalJSON(p.PoolUpdates, "[]"), p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert stress profile %q/%q: %w", p.ProjectID, p.ID, err)
	}
	return nil
}

// ClearVariantFromStress unassigns variantID from stress profiles in projectID so they move to General.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) ClearVariantFromStress(projectID, variantID string) error {
	_, err := r.db.Exec(`
		UPDATE stress_profiles SET variant = '', updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, nowUTC(), projectID, strings.TrimSpace(variantID))
	return err
}

// SoftDeleteStressByVariant soft-deletes all stress profiles belonging to variantID in projectID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) SoftDeleteStressByVariant(projectID, variantID string) error {
	now := nowUTC()
	_, err := r.db.Exec(`
		UPDATE stress_profiles SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND variant = ? AND deleted_at IS NULL
	`, now, now, projectID, strings.TrimSpace(variantID))
	return err
}

// SoftDeleteStressProfile marks a stress profile as deleted for sync propagation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *StressRepository) SoftDeleteStressProfile(projectID, profileID string) error {
	now := nowUTC()
	res, err := r.db.Exec(`
		UPDATE stress_profiles SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, now, now, projectID, profileID)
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
