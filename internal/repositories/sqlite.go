// Package repositories provides parameterized SQLite persistence for LPost entities.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package repositories

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Database wraps the SQLite connection handle and lifecycle management.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type Database struct {
	DB   *sql.DB
	Path string
}

// OpenDatabase initializes the SQLite database file, enables foreign keys and WAL mode, and applies migrations.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func OpenDatabase(dbPath string) (*Database, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	// Pass raw filesystem path (safe with Unicode user folders such as Díaz) and apply PRAGMAs explicitly after open.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	// SQLite serializes writes; single open connection avoids lock contention under concurrent UI/CLI calls.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	pragmas := []string{
		`PRAGMA busy_timeout = 5000;`,
		`PRAGMA foreign_keys = ON;`,
		`PRAGMA journal_mode = WAL;`,
		`PRAGMA synchronous = FULL;`,
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("configure sqlite pragma %q: %w", p, err)
		}
	}

	database := &Database{DB: db, Path: dbPath}
	if err := database.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run sqlite migrations: %w", err)
	}

	return database, nil
}

// Close checkpoints the SQLite WAL cleanly into the main database file and releases the handle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (d *Database) Close() error {
	if d == nil || d.DB == nil {
		return nil
	}
	_, _ = d.DB.Exec(`PRAGMA wal_checkpoint(TRUNCATE);`)
	return d.DB.Close()
}

// migrate creates Phase 1 core tables with sync-ready timestamp and soft-delete columns.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (d *Database) migrate() error {
	statements := []string{
		`PRAGMA foreign_keys = ON;`,
		`CREATE TABLE IF NOT EXISTS projects (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			active_env_id TEXT NOT NULL DEFAULT '',
			custom_base_url TEXT NOT NULL DEFAULT '',
			variables_json TEXT NOT NULL DEFAULT '{}',
			global_auth_json TEXT NOT NULL DEFAULT '{"type":"none"}',
			variants_json TEXT NOT NULL DEFAULT '[]',
			pools_json TEXT NOT NULL DEFAULT '[]',
			sort_order INTEGER NOT NULL DEFAULT 0,
			is_open INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT,
			pending_sync INTEGER NOT NULL DEFAULT 1
		);`,
		`CREATE TABLE IF NOT EXISTS project_environments (
			project_id TEXT NOT NULL,
			id TEXT NOT NULL,
			name TEXT NOT NULL,
			base_url TEXT NOT NULL DEFAULT '',
			variables_json TEXT NOT NULL DEFAULT '{}',
			is_default INTEGER NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT,
			pending_sync INTEGER NOT NULL DEFAULT 1,
			PRIMARY KEY (project_id, id),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_projects_open_order ON projects(deleted_at, is_open, sort_order);`,
		`CREATE INDEX IF NOT EXISTS idx_project_envs_order ON project_environments(project_id, deleted_at, sort_order);`,
		`CREATE TABLE IF NOT EXISTS apis (
			project_id TEXT NOT NULL,
			id TEXT NOT NULL,
			folder TEXT NOT NULL DEFAULT '',
			variant TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL DEFAULT 'GET',
			path TEXT NOT NULL DEFAULT '',
			query_params_json TEXT NOT NULL DEFAULT '[]',
			headers_json TEXT NOT NULL DEFAULT '[]',
			raw_body TEXT NOT NULL DEFAULT '',
			schema_json TEXT NOT NULL DEFAULT '[]',
			response_view_json TEXT NOT NULL DEFAULT '{}',
			auth_json TEXT NOT NULL DEFAULT '{"type":"none"}',
			assertions_json TEXT NOT NULL DEFAULT '[]',
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT,
			pending_sync INTEGER NOT NULL DEFAULT 1,
			PRIMARY KEY (project_id, id),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS execution_history (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			api_id TEXT NOT NULL DEFAULT '',
			api_name TEXT NOT NULL DEFAULT '',
			env_id TEXT NOT NULL DEFAULT '',
			base_url TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL,
			resolved_url TEXT NOT NULL,
			request_headers_json TEXT NOT NULL DEFAULT '{}',
			request_body TEXT NOT NULL DEFAULT '',
			status_code INTEGER NOT NULL DEFAULT 0,
			status_text TEXT NOT NULL DEFAULT '',
			latency_ms INTEGER NOT NULL DEFAULT 0,
			response_size INTEGER NOT NULL DEFAULT 0,
			response_headers_json TEXT NOT NULL DEFAULT '{}',
			response_body TEXT NOT NULL DEFAULT '',
			assertions_json TEXT NOT NULL DEFAULT '[]',
			assertions_pass INTEGER NOT NULL DEFAULT 1,
			error_text TEXT NOT NULL DEFAULT '',
			executed_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_apis_project_order ON apis(project_id, deleted_at, folder, sort_order);`,
		`CREATE INDEX IF NOT EXISTS idx_history_project_time ON execution_history(project_id, executed_at DESC);`,
		`CREATE TABLE IF NOT EXISTS flows (
			project_id TEXT NOT NULL,
			id TEXT NOT NULL,
			variant TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			input_params_json TEXT NOT NULL DEFAULT '[]',
			blocks_json TEXT NOT NULL DEFAULT '[]',
			batch_scenarios_json TEXT NOT NULL DEFAULT '[]',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT,
			pending_sync INTEGER NOT NULL DEFAULT 1,
			PRIMARY KEY (project_id, id),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_flows_project_name ON flows(project_id, deleted_at, name);`,
		`CREATE TABLE IF NOT EXISTS stress_profiles (
			project_id TEXT NOT NULL,
			id TEXT NOT NULL,
			variant TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			target_type TEXT NOT NULL DEFAULT 'api',
			target_id TEXT NOT NULL DEFAULT '',
			env_override TEXT NOT NULL DEFAULT '',
			base_url_override TEXT NOT NULL DEFAULT '',
			concurrency INTEGER NOT NULL DEFAULT 5,
			mode TEXT NOT NULL DEFAULT 'iterations',
			total_iterations INTEGER NOT NULL DEFAULT 20,
			duration_seconds INTEGER NOT NULL DEFAULT 10,
			allocation_strategy TEXT NOT NULL DEFAULT 'round_robin',
			device_pool_json TEXT NOT NULL DEFAULT '[]',
			pool_updates_json TEXT NOT NULL DEFAULT '[]',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT,
			pending_sync INTEGER NOT NULL DEFAULT 1,
			PRIMARY KEY (project_id, id),
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_stress_project_name ON stress_profiles(project_id, deleted_at, name);`,
		`CREATE TABLE IF NOT EXISTS stress_runs (
			id TEXT PRIMARY KEY, project_id TEXT NOT NULL, profile_id TEXT NOT NULL,
			profile_name TEXT NOT NULL, completed INTEGER NOT NULL, errors INTEGER NOT NULL,
			executed_at TEXT NOT NULL, report_json TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_stress_runs_project_profile ON stress_runs(project_id, profile_id, executed_at DESC);`,
		`CREATE TABLE IF NOT EXISTS stress_run_exchanges (
			run_id TEXT NOT NULL, iteration INTEGER NOT NULL, step INTEGER NOT NULL, execution_id TEXT NOT NULL,
			PRIMARY KEY (run_id, iteration, step),
			FOREIGN KEY (run_id) REFERENCES stress_runs(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS flow_runs (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			flow_id TEXT NOT NULL,
			flow_name TEXT NOT NULL,
			scenario_name TEXT NOT NULL DEFAULT '',
			success INTEGER NOT NULL DEFAULT 0,
			total_steps INTEGER NOT NULL DEFAULT 0,
			passed_steps INTEGER NOT NULL DEFAULT 0,
			failed_steps INTEGER NOT NULL DEFAULT 0,
			total_latency_ms INTEGER NOT NULL DEFAULT 0,
			error_text TEXT NOT NULL DEFAULT '',
			executed_at TEXT NOT NULL,
			result_json TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_flow_runs_project_flow ON flow_runs(project_id, flow_id, executed_at DESC);`,
	}

	for _, stmt := range statements {
		if _, err := d.DB.Exec(stmt); err != nil {
			return fmt.Errorf("execute migration statement: %w", err)
		}
	}
	// Non-destructive column migrations for existing SQLite databases.
	_, _ = d.DB.Exec(`ALTER TABLE projects ADD COLUMN global_auth_json TEXT NOT NULL DEFAULT '{"type":"none"}';`)
	_, _ = d.DB.Exec(`ALTER TABLE projects ADD COLUMN variants_json TEXT NOT NULL DEFAULT '[]';`)
	_, _ = d.DB.Exec(`ALTER TABLE projects ADD COLUMN pools_json TEXT NOT NULL DEFAULT '[]';`)
	_, _ = d.DB.Exec(`ALTER TABLE apis ADD COLUMN response_view_json TEXT NOT NULL DEFAULT '{}';`)
	_, _ = d.DB.Exec(`ALTER TABLE apis ADD COLUMN variant TEXT NOT NULL DEFAULT '';`)
	_, _ = d.DB.Exec(`ALTER TABLE flows ADD COLUMN variant TEXT NOT NULL DEFAULT '';`)
	_, _ = d.DB.Exec(`ALTER TABLE flows ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0;`)
	_, _ = d.DB.Exec(`ALTER TABLE stress_profiles ADD COLUMN variant TEXT NOT NULL DEFAULT '';`)
	_, _ = d.DB.Exec(`ALTER TABLE stress_profiles ADD COLUMN pool_updates_json TEXT NOT NULL DEFAULT '[]';`)
	return nil
}
