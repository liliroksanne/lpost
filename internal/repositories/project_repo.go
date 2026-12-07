// Package repositories implements parameterized SQLite queries for projects, environments, and settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"lpost/internal/models"
)

// ErrNotFound signals that a requested entity does not exist or has been soft-deleted.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
var ErrNotFound = errors.New("entity not found")

// ProjectRepository encapsulates all SQL operations for projects, environments, and app settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type ProjectRepository struct {
	db *sql.DB
}

// NewProjectRepository constructs a ProjectRepository backed by the given SQLite database.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// nowUTC returns an RFC3339 UTC timestamp string for deterministic sorting and sync comparison.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

// ListTabSummaries returns lightweight project headers so inactive tabs remain dormant on disk.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) ListTabSummaries(includeClosed bool) ([]models.ProjectTabSummary, error) {
	query := `
		SELECT id, name, sort_order, is_open, updated_at
		FROM projects
		WHERE deleted_at IS NULL`
	if !includeClosed {
		query += ` AND is_open = 1`
	}
	query += ` ORDER BY sort_order ASC, name ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list project tabs: %w", err)
	}
	defer rows.Close()

	summaries := make([]models.ProjectTabSummary, 0)
	for rows.Next() {
		var s models.ProjectTabSummary
		var isOpen int
		if err := rows.Scan(&s.ID, &s.Name, &s.SortOrder, &isOpen, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project tab summary: %w", err)
		}
		s.IsOpen = isOpen == 1
		summaries = append(summaries, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate project tab summaries: %w", err)
	}
	return summaries, nil
}

// GetProjectByID hydrates a single active project and its environments from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) GetProjectByID(id string) (*models.Project, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, active_env_id, custom_base_url, variables_json, global_auth_json, variants_json, pools_json,
		       sort_order, is_open, created_at, updated_at, deleted_at, pending_sync
		FROM projects
		WHERE id = ? AND deleted_at IS NULL
	`, id)

	var p models.Project
	var varsJSON, globalAuthJSON, variantsJSON, poolsJSON string
	var isOpen, pendingSync int
	var deletedAt sql.NullString

	err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.ActiveEnvID, &p.CustomBaseURL, &varsJSON, &globalAuthJSON, &variantsJSON, &poolsJSON,
		&p.SortOrder, &isOpen, &p.CreatedAt, &p.UpdatedAt, &deletedAt, &pendingSync,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan project %q: %w", id, err)
	}

	p.IsOpen = isOpen == 1
	p.PendingSync = pendingSync == 1
	if deletedAt.Valid {
		v := deletedAt.String
		p.DeletedAt = &v
	}
	p.Variables = decodeStringMap(varsJSON)
	if err := json.Unmarshal([]byte(globalAuthJSON), &p.GlobalAuth); err != nil || p.GlobalAuth.Type == "" {
		p.GlobalAuth = models.AuthConfig{Type: "none"}
	}
	p.Variants = decodeVariants(variantsJSON)
	p.Pools = decodePools(poolsJSON)

	envs, err := r.ListEnvironments(p.ID)
	if err != nil {
		return nil, err
	}
	p.Environments = envs
	return &p, nil
}

// ProjectExists checks whether an active project exists for the given canonical name-ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) ProjectExists(id string) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(1) FROM projects WHERE id = ? AND deleted_at IS NULL`, id).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check project existence: %w", err)
	}
	return count > 0, nil
}

// NextProjectSortOrder returns the next sequential sort order value for new project tabs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) NextProjectSortOrder() (int, error) {
	var maxOrder sql.NullInt64
	if err := r.db.QueryRow(`SELECT MAX(sort_order) FROM projects WHERE deleted_at IS NULL`).Scan(&maxOrder); err != nil {
		return 0, fmt.Errorf("query max project sort_order: %w", err)
	}
	if !maxOrder.Valid {
		return 0, nil
	}
	return int(maxOrder.Int64) + 1, nil
}

// UpsertProject inserts or updates a project and synchronizes its environments atomically.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpsertProject(p *models.Project) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin project upsert transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := nowUTC()
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	varsJSON := encodeStringMap(p.Variables)
	if p.GlobalAuth.Type == "" {
		p.GlobalAuth.Type = "none"
	}
	globalAuthBytes, _ := json.Marshal(p.GlobalAuth)
	globalAuthJSON := string(globalAuthBytes)
	variantsJSON := encodeVariants(p.Variants)
	poolsJSON := encodePools(p.Pools)

	isOpen := 0
	if p.IsOpen {
		isOpen = 1
	}

	_, err = tx.Exec(`
		INSERT INTO projects (
			id, name, description, active_env_id, custom_base_url, variables_json, global_auth_json, variants_json, pools_json,
			sort_order, is_open, created_at, updated_at, deleted_at, pending_sync
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			active_env_id = excluded.active_env_id,
			custom_base_url = excluded.custom_base_url,
			variables_json = excluded.variables_json,
			global_auth_json = excluded.global_auth_json,
			variants_json = excluded.variants_json,
			pools_json = excluded.pools_json,
			sort_order = excluded.sort_order,
			is_open = excluded.is_open,
			updated_at = excluded.updated_at,
			deleted_at = NULL,
			pending_sync = 1
	`, p.ID, p.Name, p.Description, p.ActiveEnvID, p.CustomBaseURL, varsJSON, globalAuthJSON, variantsJSON, poolsJSON,
		p.SortOrder, isOpen, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert project %q: %w", p.ID, err)
	}

	for i := range p.Environments {
		env := &p.Environments[i]
		env.ProjectID = p.ID
		if env.CreatedAt == "" {
			env.CreatedAt = now
		}
		env.UpdatedAt = now
		envVars := encodeStringMap(env.Variables)
		isDefault := 0
		if env.IsDefault {
			isDefault = 1
		}
		_, err = tx.Exec(`
			INSERT INTO project_environments (
				project_id, id, name, base_url, variables_json,
				is_default, sort_order, created_at, updated_at, deleted_at, pending_sync
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
			ON CONFLICT(project_id, id) DO UPDATE SET
				name = excluded.name,
				base_url = excluded.base_url,
				variables_json = excluded.variables_json,
				is_default = excluded.is_default,
				sort_order = excluded.sort_order,
				updated_at = excluded.updated_at,
				deleted_at = NULL,
				pending_sync = 1
		`, env.ProjectID, env.ID, env.Name, env.BaseURL, envVars, isDefault, env.SortOrder, env.CreatedAt, env.UpdatedAt)
		if err != nil {
			return fmt.Errorf("upsert environment %q for project %q: %w", env.ID, p.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit project upsert transaction: %w", err)
	}
	return nil
}

// RenameProject updates a project's canonical ID and display name while cascading foreign keys.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) RenameProject(oldID, newID, newName string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin project rename transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if oldID != newID {
		var collision int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM projects WHERE id = ? AND deleted_at IS NULL`, newID).Scan(&collision); err != nil {
			return fmt.Errorf("check rename target collision: %w", err)
		}
		if collision > 0 {
			return fmt.Errorf("project id %q already exists", newID)
		}
		// Remove any previously soft-deleted tombstone occupying the target primary key.
		if _, err := tx.Exec(`DELETE FROM projects WHERE id = ? AND deleted_at IS NOT NULL`, newID); err != nil {
			return fmt.Errorf("clear tombstone for %q: %w", newID, err)
		}
	}

	now := nowUTC()
	res, err := tx.Exec(`
		UPDATE projects
		SET id = ?, name = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, newID, newName, now, oldID)
	if err != nil {
		return fmt.Errorf("rename project %q -> %q: %w", oldID, newID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rename rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit project rename transaction: %w", err)
	}
	return nil
}

// SetProjectOpenState toggles whether a project tab is visible in the top tab bar without deleting data.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) SetProjectOpenState(id string, open bool) error {
	flag := 0
	if open {
		flag = 1
	}
	res, err := r.db.Exec(`
		UPDATE projects SET is_open = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, flag, nowUTC(), id)
	if err != nil {
		return fmt.Errorf("set project open state: %w", err)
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

// SoftDeleteProject marks a project and its environments as deleted for deterministic sync propagation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) SoftDeleteProject(id string) error {
	now := nowUTC()
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin soft delete project: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		UPDATE projects SET deleted_at = ?, updated_at = ?, is_open = 0, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, now, now, id)
	if err != nil {
		return fmt.Errorf("soft delete project %q: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.Exec(`
		UPDATE project_environments SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND deleted_at IS NULL
	`, now, now, id); err != nil {
		return fmt.Errorf("soft delete environments for %q: %w", id, err)
	}

	return tx.Commit()
}

// UpdateActiveBaseURL persists the selected environment ID and/or custom inline base URL for a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpdateActiveBaseURL(projectID, activeEnvID, customBaseURL string) error {
	res, err := r.db.Exec(`
		UPDATE projects
		SET active_env_id = ?, custom_base_url = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, activeEnvID, customBaseURL, nowUTC(), projectID)
	if err != nil {
		return fmt.Errorf("update active base url: %w", err)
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

// UpdateGlobalAuth persists project-wide default API authentication settings in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpdateGlobalAuth(projectID string, auth models.AuthConfig) error {
	if auth.Type == "" {
		auth.Type = "none"
	}
	raw, err := json.Marshal(auth)
	if err != nil {
		return fmt.Errorf("marshal global auth: %w", err)
	}
	res, err := r.db.Exec(`
		UPDATE projects
		SET global_auth_json = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, string(raw), nowUTC(), projectID)
	if err != nil {
		return fmt.Errorf("update project global auth: %w", err)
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

// UpdateVariants persists the project's named client/host variants list in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpdateVariants(projectID string, variants []models.ProjectVariant) error {
	raw := encodeVariants(variants)
	res, err := r.db.Exec(`
		UPDATE projects
		SET variants_json = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, raw, nowUTC(), projectID)
	if err != nil {
		return fmt.Errorf("update project variants: %w", err)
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

// UpdatePools persists the project's global and variant-local Variable Pools in SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpdatePools(projectID string, pools []models.VariablePool) error {
	raw := encodePools(pools)
	res, err := r.db.Exec(`
		UPDATE projects
		SET pools_json = ?, updated_at = ?, pending_sync = 1
		WHERE id = ? AND deleted_at IS NULL
	`, raw, nowUTC(), projectID)
	if err != nil {
		return fmt.Errorf("update project pools: %w", err)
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

// ListEnvironments returns all active base URL environments ordered for a single project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) ListEnvironments(projectID string) ([]models.ProjectEnvironment, error) {
	rows, err := r.db.Query(`
		SELECT project_id, id, name, base_url, variables_json, is_default, sort_order, created_at, updated_at
		FROM project_environments
		WHERE project_id = ? AND deleted_at IS NULL
		ORDER BY sort_order ASC, name ASC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list environments for %q: %w", projectID, err)
	}
	defer rows.Close()

	envs := make([]models.ProjectEnvironment, 0)
	for rows.Next() {
		var e models.ProjectEnvironment
		var varsJSON string
		var isDefault int
		if err := rows.Scan(
			&e.ProjectID, &e.ID, &e.Name, &e.BaseURL, &varsJSON, &isDefault, &e.SortOrder, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan environment: %w", err)
		}
		e.IsDefault = isDefault == 1
		e.Variables = decodeStringMap(varsJSON)
		envs = append(envs, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate environments: %w", err)
	}
	return envs, nil
}

// UpsertEnvironment creates or updates a named base URL profile within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) UpsertEnvironment(env *models.ProjectEnvironment) error {
	now := nowUTC()
	if env.CreatedAt == "" {
		env.CreatedAt = now
	}
	env.UpdatedAt = now
	isDefault := 0
	if env.IsDefault {
		isDefault = 1
	}

	_, err := r.db.Exec(`
		INSERT INTO project_environments (
			project_id, id, name, base_url, variables_json,
			is_default, sort_order, created_at, updated_at, deleted_at, pending_sync
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1)
		ON CONFLICT(project_id, id) DO UPDATE SET
			name = excluded.name,
			base_url = excluded.base_url,
			variables_json = excluded.variables_json,
			is_default = excluded.is_default,
			sort_order = excluded.sort_order,
			updated_at = excluded.updated_at,
			deleted_at = NULL,
			pending_sync = 1
	`, env.ProjectID, env.ID, env.Name, env.BaseURL, encodeStringMap(env.Variables),
		isDefault, env.SortOrder, env.CreatedAt, env.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert environment %q: %w", env.ID, err)
	}
	return nil
}

// RenameEnvironment updates an environment's display name, canonical ID, and Base URL atomically.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) RenameEnvironment(projectID, oldID, newID, newName, newBaseURL string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin rename environment: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if oldID != newID {
		var collision int
		if err := tx.QueryRow(`
			SELECT COUNT(1) FROM project_environments
			WHERE project_id = ? AND id = ? AND deleted_at IS NULL
		`, projectID, newID).Scan(&collision); err != nil {
			return fmt.Errorf("check env rename collision: %w", err)
		}
		if collision > 0 {
			return fmt.Errorf("environment %q already exists in project %q", newID, projectID)
		}
		if _, err := tx.Exec(`
			DELETE FROM project_environments
			WHERE project_id = ? AND id = ? AND deleted_at IS NOT NULL
		`, projectID, newID); err != nil {
			return fmt.Errorf("clear env tombstone: %w", err)
		}
	}

	now := nowUTC()
	res, err := tx.Exec(`
		UPDATE project_environments
		SET id = ?, name = ?, base_url = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, newID, newName, newBaseURL, now, projectID, oldID)
	if err != nil {
		return fmt.Errorf("update environment %q: %w", oldID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}

	if oldID != newID {
		if _, err := tx.Exec(`
			UPDATE projects SET active_env_id = ?, updated_at = ?, pending_sync = 1
			WHERE id = ? AND active_env_id = ?
		`, newID, now, projectID, oldID); err != nil {
			return fmt.Errorf("update active_env_id after rename: %w", err)
		}
	}

	return tx.Commit()
}

// DeleteEnvironment soft-deletes a base URL environment within a project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) DeleteEnvironment(projectID, envID string) error {
	now := nowUTC()
	res, err := r.db.Exec(`
		UPDATE project_environments
		SET deleted_at = ?, updated_at = ?, pending_sync = 1
		WHERE project_id = ? AND id = ? AND deleted_at IS NULL
	`, now, now, projectID, envID)
	if err != nil {
		return fmt.Errorf("delete environment %q: %w", envID, err)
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

// GetSetting reads a persistent key-value preference from app_settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) GetSetting(key string) (string, bool, error) {
	var val string
	err := r.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read app setting %q: %w", key, err)
	}
	return val, true, nil
}

// SetSetting writes or updates a persistent key-value preference in app_settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) SetSetting(key, value string) error {
	_, err := r.db.Exec(`
		INSERT INTO app_settings (key, value, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, key, value, nowUTC())
	if err != nil {
		return fmt.Errorf("write app setting %q: %w", key, err)
	}
	return nil
}

// ListSyncProjectStates returns all active and soft-deleted projects with their latest effective timestamp and pending status.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) ListSyncProjectStates() ([]models.ProjectSyncMeta, error) {
	rows, err := r.db.Query(`
		SELECT
			p.id,
			p.name,
			MAX(
				p.updated_at,
				COALESCE((SELECT MAX(e.updated_at) FROM project_environments e WHERE e.project_id = p.id), ''),
				COALESCE((SELECT MAX(a.updated_at) FROM apis a WHERE a.project_id = p.id), ''),
				COALESCE((SELECT MAX(w.updated_at) FROM flows w WHERE w.project_id = p.id), ''),
				COALESCE((SELECT MAX(s.updated_at) FROM stress_profiles s WHERE s.project_id = p.id), '')
			) AS effective_updated_at,
			p.deleted_at,
			CASE WHEN p.pending_sync = 1
				OR EXISTS(SELECT 1 FROM project_environments e WHERE e.project_id = p.id AND e.pending_sync = 1)
				OR EXISTS(SELECT 1 FROM apis a WHERE a.project_id = p.id AND a.pending_sync = 1)
				OR EXISTS(SELECT 1 FROM flows w WHERE w.project_id = p.id AND w.pending_sync = 1)
				OR EXISTS(SELECT 1 FROM stress_profiles s WHERE s.project_id = p.id AND s.pending_sync = 1)
			THEN 1 ELSE 0 END AS any_pending
		FROM projects p
		ORDER BY p.sort_order ASC, p.id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list project sync states: %w", err)
	}
	defer rows.Close()

	out := make([]models.ProjectSyncMeta, 0)
	for rows.Next() {
		var m models.ProjectSyncMeta
		var deletedAt sql.NullString
		var pending int
		if err := rows.Scan(&m.ID, &m.Name, &m.UpdatedAt, &deletedAt, &pending); err != nil {
			return nil, fmt.Errorf("scan project sync state: %w", err)
		}
		if deletedAt.Valid {
			v := deletedAt.String
			m.DeletedAt = &v
		}
		m.PendingSync = pending == 1
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate project sync states: %w", err)
	}
	return out, nil
}

// MarkProjectSynced clears pending_sync flags across a project and all its child definitions after Cloud Drive backup.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) MarkProjectSynced(projectID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := []string{
		`UPDATE projects SET pending_sync = 0 WHERE id = ?`,
		`UPDATE project_environments SET pending_sync = 0 WHERE project_id = ?`,
		`UPDATE apis SET pending_sync = 0 WHERE project_id = ?`,
		`UPDATE flows SET pending_sync = 0 WHERE project_id = ?`,
		`UPDATE stress_profiles SET pending_sync = 0 WHERE project_id = ?`,
	}
	for _, q := range queries {
		if _, err := tx.Exec(q, projectID); err != nil {
			return fmt.Errorf("mark project %q synced: %w", projectID, err)
		}
	}
	return tx.Commit()
}

// CountPendingSyncProjects returns how many projects have unbacked-up local changes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *ProjectRepository) CountPendingSyncProjects() (int, error) {
	states, err := r.ListSyncProjectStates()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, st := range states {
		if st.PendingSync {
			count++
		}
	}
	return count, nil
}

// encodeStringMap serializes a string dictionary to compact JSON, defaulting nil maps to "{}".
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func encodeStringMap(m map[string]string) string {
	if len(m) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// decodeStringMap parses a JSON object into a non-nil map.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func decodeStringMap(raw string) map[string]string {
	out := make(map[string]string)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return make(map[string]string)
	}
	return out
}

// encodeVariants serializes project variants to compact JSON, defaulting nil slices to "[]".
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func encodeVariants(variants []models.ProjectVariant) string {
	if len(variants) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(variants)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

// decodeVariants parses a JSON array of ProjectVariant into a non-nil slice.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func decodeVariants(raw string) []models.ProjectVariant {
	out := make([]models.ProjectVariant, 0)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return make([]models.ProjectVariant, 0)
	}
	return out
}

// encodePools serializes VariablePool entries to compact JSON, defaulting nil slices to "[]".
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func encodePools(pools []models.VariablePool) string {
	if len(pools) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(pools)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

// decodePools parses a JSON array of VariablePool into a non-nil slice.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func decodePools(raw string) []models.VariablePool {
	out := make([]models.VariablePool, 0)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return make([]models.VariablePool, 0)
	}
	for i := range out {
		if out[i].Values == nil {
			out[i].Values = []string{}
		}
		if out[i].Scope == "" {
			out[i].Scope = "global"
		}
	}
	return out
}
