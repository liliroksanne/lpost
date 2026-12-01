<!--
  LPost Phase 4 Handover Document
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 4 Handover (`PRUEBAS DE ESTRÉS` / Concurrent Stress Engine & `FLUJO AUTOMATIZADO QA`)

- **Project:** `LPost` (`0.4.0-phase4`)
- **Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**
- **Modified:** `2026-12-01`
- **Phase Gate Status:** **Phase 4 Completed** — Phase 5 (**User-Owned Cloud Drive Backup & Sync** — Google Drive login & folder picker first, with pluggable Dropbox/OneDrive architecture — + Local JWT Server API) is **LOCKED** until explicit authorization from **Liliana Roksanne Diaz Maldonado**.

---

## 1. Completed Scope

1. **Navigation & QA Clarity Rename (`FLUJO AUTOMATIZADO QA` / `QA AUTOMATED FLOW`):**
   - Renamed the Visual Workflows navigation tab and titles across `es.json` (`FLUJO AUTOMATIZADO QA`) and `en.json` (`QA AUTOMATED FLOW`) to clarify its automated QA chaining role.
   - Added the dedicated **`PRUEBAS DE ESTRÉS`** (`es`) / **`STRESS TESTING`** (`en`) workspace tab directly alongside `APIS`, `FLUJO AUTOMATIZADO QA`, and `PROMPT BD IA`.
2. **Go Concurrent Load & Stress Engine (`internal/services/stress_service.go`):**
   - High-throughput Go goroutine worker pool capable of targeting either a single **API** (`targetType = "api"`) or a full **QA Automated Flow** (`targetType = "flow"`).
   - Supports **Iterations** (`mode = "iterations"`) and **Duration** (`mode = "duration"`, seconds) execution modes, plus real-time cancellation (`StopActiveRun`).
   - **Dynamic Device / Dataset Variable Pool:** Accepts JSON arrays, CSV rows with headers, or newline-delimited values (`ParseDevicePool`), injecting per-worker/per-request variables (`{{deviceId}}`, `{{deviceSerial}}`, `{{token}}`, etc.) using **`round_robin`**, **`random`**, or **`unique`** allocation strategies.
   - **OAuth2 & JWT Concurrency Safety:** Reuses the thread-safe `AuthService` token cache keyed per `baseUrl + auth` across concurrent workers without race conditions.
   - **Metrics Aggregation & Live Streaming:** Emits throttled live metric ticks (`stress:metrics` Wails event every 250ms) and computes final `completed`, `succeeded`, `failed`, `errorRatePct`, `requestsPerSecond`, `avgLatencyMs`, `minLatencyMs`, `maxLatencyMs`, `p95LatencyMs`, `p99LatencyMs`, HTTP status code counts, and top failure summaries.
3. **SQLite Persistence & `lpost.stress` Portability:**
   - Added parameterized `stress_profiles` table with project foreign key cascade and index (`internal/repositories/sqlite.go`, `internal/repositories/stress_repo.go`).
   - Implemented `lpost.stress` JSON export and `upsert` / `copy` import modes, plus inclusion inside full `lpost.project` project export/import bundles (`ProjectService.AttachStressRepository`).
4. **Light Cyberpunk Console Stress UI (`StressTestView.vue`):**
   - Three-column Light Cyberpunk Console layout (`#F6F3F6` + `#EB5E9B` + `#1E161B`): profile sidebar, load & device pool configuration (with 10-device sample generator, strategy selector, target/environment overrides, continuous debounced auto-save), and live metrics monitor with KPIs, real-time SVG **RPS & P95 Latency** chart, status/error breakdown, and one-click JSON report copy.
   - Added `EXPORT STRESS` tab and `lpost.stress` auto-detection to `ImportExportModal.vue`.
   - Persists selected stress profile and active `stress` section across restarts via `ui.workspace_state`.
5. **Headless CLI Parity:**
   - Added `lpost stress list|create|run|export|delete` subcommands and `lpost.stress` auto-detection inside `lpost import --project <id> --file <path> --mode upsert|copy`.
   - Updated `wails.json`, `scripts/runner.ps1`, and `run.sh` to Phase 4 (`0.4.0-phase4`).

---

## 2. File & Architecture Map

### Backend (Go MVC)
- `internal/models/stress_models.go` — `KindStress`, `StressProfileSummary`, `StressProfile`, `StressMetricsTick`, `StressRunResult`, `StressExportBundle`, `StressImportResult`.
- `internal/models/domain.go` — Updated `AppVersion = "0.4.0-phase4"` and added `StressProfiles` to `ProjectExportPayload`.
- `internal/repositories/sqlite.go` — Added `stress_profiles` schema migration and index.
- `internal/repositories/stress_repo.go` — Parameterized SQLite CRUD for `stress_profiles`.
- `internal/services/stress_service.go` — Concurrent goroutine stress engine, `ParseDevicePool`, allocation strategies (`round_robin`, `random`, `unique`), latency percentile stats (`p95`/`p99`), live tick emission, `ExportStressJSON`, `ImportStressJSON`.
- `internal/services/project_service.go` — Attached `StressRepository` for bundled `lpost.project` portability.
- `internal/controllers/app_controller.go` — Wails RPC bindings (`ListStressProfiles`, `GetStressProfile`, `SaveStressProfile`, `DeleteStressProfile`, `RunStressProfile`, `StopStressRun`, `ParseStressDevicePool`, `ExportStressJSON`, `ImportStressJSON`) and Wails `"stress:metrics"` event broadcasting.
- `internal/controllers/cli_controller.go` — Headless `lpost stress` subcommands and `lpost.stress` auto-detection in `lpost import`.
- `internal/services/phase4_test.go` — Concurrent OAuth2 + `round_robin`/`unique` device pool + `lpost.stress` upsert/copy unit tests.
- `internal/controllers/cli_controller_test.go` — Extended CLI parity test with `stress create/list/export` and `import` (`upsert`/`copy`).
- `main.go` — Wired `StressRepository` and `StressService` into both Wails GUI and headless CLI.

### Frontend (Vue 3 + TypeScript + Pinia MVC)
- `frontend/src/models/workspace.ts` — `StressProfile`, `StressMetricsTick`, `StressRunResult`, `WorkspaceSection` (`'stress'`), `selectedStressByProject`.
- `frontend/src/services/wailsBridge.ts` — Wails Go bindings for stress operations and `onStressMetrics` event subscription (`window.runtime.EventsOn('stress:metrics', ...)`).
- `frontend/src/controllers/workspaceStore.ts` — Stress profile state, lazy per-project hydration, debounced auto-save, flush-before-close, live metrics subscription, and `lpost.stress` import/export.
- `frontend/src/views/StressTestView.vue` — Full `PRUEBAS DE ESTRÉS` / `STRESS TESTING` workspace view with live SVG chart and device pool tooling.
- `frontend/src/views/WorkspaceView.vue` — Added `PRUEBAS DE ESTRÉS` nav item and view slot.
- `frontend/src/components/ImportExportModal.vue` — Added `EXPORT STRESS` tab and `lpost.stress` import feedback.
- `frontend/src/locales/en.json` & `frontend/src/locales/es.json` — Renamed Flows to `QA AUTOMATED FLOW` / `FLUJO AUTOMATIZADO QA` and added full `stress.*` keys.

---

## 3. Database & Schema State

SQLite database at `<userConfigDir>/LPost/lpost.db` (or `$LPOST_DATA_DIR/lpost.db`), opened using raw Unicode-safe file path with `PRAGMA busy_timeout = 5000`, `PRAGMA journal_mode = WAL`, `PRAGMA foreign_keys = ON`, and `PRAGMA wal_checkpoint(TRUNCATE)` on close:
- `projects`
- `project_environments`
- `api_definitions`
- `execution_history`
- `workflows`
- `stress_profiles` *(new in Phase 4: `id`, `project_id` FK ON DELETE CASCADE, `name`, `description`, `target_type`, `target_id`, `env_override`, `base_url_override`, `concurrency`, `mode`, `total_iterations`, `duration_seconds`, `allocation_strategy`, `device_pool_json`, `created_at`, `updated_at`, `pending_sync`)*
- `app_meta` (stores persisted `ui.workspace_state` including `activeSection`, `selectedStressByProject`, and collapsed folders)

---

## 4. Verification & Test Results

- **Frontend Typecheck & Production Build (`run.bat --no-launch`):** `vue-tsc --noEmit && vite build` compiled 87 modules cleanly (`0` TypeScript or Vite errors).
- **Wails Desktop Binary Build (`run.bat --no-launch`):** Built `C:\Git\lpost\build\bin\lpost.exe` cleanly (`exit 0`).
- **Go Unit Tests (`go test -v ./internal/...`):** **10/10** suites passed, including `TestPhase4ConcurrentStressWithDevicePoolAndOAuth2` and `TestCLIControllerParity`.
- **Linux Cross-Compile (`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./internal/...`):** Passed (`exit 0`).
- **Compiled CLI Phase 4 Smoke Test (isolated temp `LPOST_DATA_DIR`):** Verified `--version` (`0.4.0-phase4`, `phase: 4`), `projects create`, `api create`, `stress create`, `stress list`, `stress export`, `import --mode upsert` (`action: updated`), and `import --mode copy` (`profileId: carga-20x-copy`).

---

## 5. Known Gaps / Tech Debt

- Stress execution results are currently held in memory and copyable as JSON from the UI; historical stress-run archiving in SQLite can be added later if needed.
- On the CLI, `lpost stress create` initializes sensible defaults (`concurrency=5`, `iterations=20`, `round_robin`), and `lpost stress run` accepts runtime overrides (`--concurrency`, `--iterations`, `--duration`, `--mode`, `--strategy`, `--devices-file`, `--base-url`, `--env`). Adding optional create-time flags (`--concurrency`, `--iterations`) to `stress create` would be a minor convenience enhancement.
- In `go.mod`, Wails dependency is `v2.10.1` while the local Wails CLI is `v2.17.1` (non-blocking warning during build).

---

## 6. Next Phase Entry Criteria (Phase 5 — LOCKED Pending Owner Authorization)

> **STOP GATE:** Do **NOT** begin Phase 5 until **Liliana Roksanne Diaz Maldonado** explicitly grants authorization.

When authorized, Phase 5 will implement:
1. Pluggable **Cloud Drive Sync** architecture (`internal/services/cloudsync/`) behind a shared `CloudDriveProvider` interface designed for **Google Drive**, **Dropbox**, and **OneDrive**.
2. **Google Drive** initial provider: OAuth 2.0 PKCE login (tokens encrypted locally with AES-256-GCM), interactive Drive folder browser/picker + folder creation, and bidirectional local-first workspace sync (`lpost-manifest.json` + `projects/<project-id>.lpost.project.json`) with optional secret scrubbing/encryption and subtle desktop sync status badges.
3. Optional **Local JWT Server API** (`lpost server --port <port>`) exposing authenticated local endpoints for scripts/automation.
4. Full CLI parity (`lpost sync login|folders|select-folder|now|push|pull|status|disconnect` and `lpost server`) and removal of legacy `cloud/lpost/` / `--deploy-api` XAMPP placeholders.
