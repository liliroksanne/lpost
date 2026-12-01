<!--
  LPost Phase 3 Mandatory Handover Document
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 3 Handover (`PHASE_3_HANDOVER.md`)

**Author & Sole Owner:** Liliana Roksanne Diaz Maldonado  
**Phase Status:** Phase 3 — **In Progress (UX Polish Pass — Locked until explicit owner authorization before Phase 4)**  
**Date:** 2026-12-01

> **Phase Gate Rule:** Do **NOT** advance to Phase 4 (or any subsequent phase) until **Liliana Roksanne Diaz Maldonado** explicitly authorizes closing Phase 3 after completing desktop UX refinements.

---

## 1. Completed Scope

- [x] **UX Hardening (User Feedback Implemented Across the App):**
  - **Form Validation & Error Pop-Up Modal (`AlertConfirmModal.vue`):** Displays clear blocking Light Cyberpunk Console pop-ups whenever any form is incomplete or invalid (e.g., missing Environment Name or Base URL, invalid URL missing `http://`/`https://`, missing Base URL when pressing `SEND`, missing required JSON schema fields, missing Project/API/Flow name, empty workflow blocks, or empty DB Prompt inputs).
  - **Confirm-Before-Delete Pop-Ups:** Prompts for explicit confirmation before deleting any SQLite Environment/Base URL, API, Workflow, or Execution History.
  - **Explicit Environment/URL Editing:** Added an explicit `✎ EDIT ENVIRONMENT` button directly beside the active Base URL combobox (in addition to `✎` on each saved environment pill) updating both name and Base URL atomically in SQLite.
  - **Persistent UI State Across Restarts (`ui.workspace_state` in SQLite `app_settings`):** Automatically persists and restores active project tab, active main section (`APIS` | `WORKFLOWS` | `DB PROMPT AI`), active API per project, active `RequestEditor` tab, active `ResponseViewer` tab, active workflow per project, collapsed sidebar folders, and DB Prompt dialect/seed format—plus debounced auto-save (450ms) on API/Flow edits, immediate save-before-switch, and close-time WAL checkpoint (`PRAGMA wal_checkpoint(TRUNCATE)`).
  - **Clean Local-First UI Copy:** Removed redundant "SQLite" wording from buttons, badges, and confirmation messages (clean `SAVE` / `GUARDAR`, `UPDATE` / `ACTUALIZAR`).
  - **Unicode-Safe SQLite Persistence:** Fixed `OpenDatabase` to pass native filesystem paths directly (avoiding URI encoding issues with accented Windows user directories like `Díaz`) with `PRAGMA synchronous = FULL`, `PRAGMA wal_checkpoint(TRUNCATE)` on close, and atomic sequence suffixes on execution IDs (`run-<unixNano>-<seq>`).
  - **Advanced JSON Field Configuration (`AdvancedFieldModal.vue` + `field_generator.go`):** Per-field pop-up in **JSON Definition (Schema) View** supporting:
    - `Random Numeric` (custom length, max digits, optional prefix, auto-generate on send)
    - `Random Alphanumeric` (custom length, max digits, optional prefix, auto-generate on send)
    - `Timestamp / RRN` (ISO-8583 / RRN style combining UTC timestamp + rolling sequence constrained to max digits, e.g., 12 digits)
    - `Sequential` (auto-incrementing counter persisted locally across runs with zero-padding and max-digit cap)
    - `Device Model` (`Android-Model`, `iOS-Model`, `PC-Model`, or random across platforms)
    - `Device Serial` (configurable length, max digits, alphanumeric/hex/numeric charset, optional prefix, with or without hyphens and configurable group size)
    - `Enum` (user-defined allowed values rendered automatically as a Combobox `<select>` in Form View)
  - **Live JSON & `{{variable}}` Syntax Highlighting (`jsonHighlight.ts` + `JsonSyntaxEditor.vue`):**
    - Colorizes JSON keys, strings, numbers, booleans, `null`, punctuation, and `{{variables}}` (regex-highlighted in cyberpunk pink pills) in both the editable Raw JSON view and the Response Body viewer.
  - **Zero-Fatigue Reuse (`CopyFieldsModal.vue` + Copy/Paste API):**
    - Copy full API definition (headers, params, body, schema + advanced rules, auth, assertions) **excluding execution history** and paste into the project with 1 click.
    - Send 1 field or multiple schema fields (including RRN/random/enum rules) directly to another API in the project.
  - **Collapsible Folders & Existing-Folder Combobox (`ApiSidebar.vue` & `RequestEditor.vue`):**
    - Sidebar folders expand/collapse (`▾` / `▸`) and remember their collapsed state across restarts.
    - Create API form includes a folder selector listing existing project folders plus `+ New folder...`, and the editor header includes an autocomplete folder combobox.
  - **Linux-Terminal Blocking Spinner Overlay (`TerminalSpinnerOverlay.vue`):**
    - Blocks interaction across the entire Request panel (and Flow canvas during flow runs) while transmitting, showing a pink-accented Linux terminal box (`lpost@local:~$ ...`), animated Braille spinner (`⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏`), localized waiting copy, blinking block cursor, and live elapsed timer.
- [x] **Visual Block-Based Workflow Automation (`FlowService` + `FlowBuilderView.vue`):**
  - Project-scoped visual workflows keyed by canonical name-ID in SQLite (`flows` table with `ON UPDATE CASCADE ON DELETE CASCADE` to `projects(id)`).
  - **Visual Block Sequence Canvas:** Add, reorder (`↑`/`↓`), toggle enable/disable, and delete connected API Template blocks and `If / Else` conditional blocks with live step status highlights (`passed`, `failed`, `skipped`).
  - **API Template Blocks:** Reference Phase 2 APIs by `apiId`, inheriting Base URL, headers, auth, and body while allowing per-block JSON field overrides (`key=value` supporting `{{var}}`) and response variable extractors (`variableName` ← `$.data.cianctel`).
  - **Visual Conditional Blocks (`If / Else`):** Evaluate `status`, flow variables, or `$.jsonPath` with `==`, `!=`, `contains`, `not_empty`, `empty`, `>`, `<` and choose branch actions (`continue`, `stop_success`, `stop_fail`, or `jump:<blockId>`).
  - **Flow Input Parameters & Quick Single-Parameter / Base URL Override:** Define default input variables and run end-to-end with temporary single-parameter and/or Environment/Base URL overrides without altering saved workflow defaults.
  - **Batch Scenario Table (Data-Driven Runs):** Define scenario rows visually or parse pasted CSV/JSON tables to execute the workflow across multiple client test cases with a clear pass/fail summary.
  - **Step-by-Step Execution Trace & `lpost.flow` Portability:** Displays per-block status, HTTP codes, latencies, extracted variables, and 1-click JSON trace copy; exports/imports `lpost.flow` v1 JSON with optional embedded API definitions that auto-upsert on import.
- [x] **AI Database & Seed Prompt Assistant (`DBPromptService` + `DbPromptView.vue`):**
  - Combines selected active project APIs (schemas, request samples, latest observed responses) with pasted raw/unstructured developer inputs (Postman JSON, payloads, free-form notes).
  - Supports target SQL dialects (`SQLite`, `PostgreSQL`, `SQL Server`, `MySQL`) and seed formats (`CREATE TABLE + INSERT SQL`, `JSON/CSV Seed Files`, `Migrations + Easy Import Steps`), producing a copy-ready & downloadable `.md` prompt for AI database agents.
- [x] **Headless CLI Parity:**
  - `lpost flow --project <id> --flow <id> [--env <env> | --base-url <url>] [--var k=v ...] [--vars-file <json|csv>]`
  - `lpost flow list|create|get|delete|export` + auto-detected `lpost.flow` in `lpost import`
  - `lpost db-prompt --project <id> --dialect <sqlite|postgres|sqlserver|mysql> [--format sql|json_csv|steps] [--input-file <path>] [--out <path>]`

---

## 2. Files Created / Modified

### Go Backend (`internal/` & Root)
- `internal/models/flow_models.go` — Phase 3 models (`FlowDefinition`, `FlowSummary`, `FlowBlock`, `ConditionSpec`, `VariableExtractor`, `BatchScenarioRow`, `FlowRunResult`, `FlowBatchRunResult`, `FlowExportBundle`, `FlowImportResult`, `DBPromptRequest`, `DBPromptResult`).
- `internal/models/domain.go` — Bumped `AppVersion` to `0.3.0-phase3` and added `Flows` to `ProjectExportPayload`.
- `internal/repositories/sqlite.go` — Added `flows` table with cascade FK and index.
- `internal/repositories/flow_repo.go` — Parameterized SQLite CRUD for `flows`.
- `internal/services/flow_service.go` — Workflow execution engine, variable interpolation/extraction, conditional branching, CSV/JSON batch runner, and `lpost.flow` export/import.
- `internal/services/db_prompt_service.go` — Structured AI database schema & seed prompt generator.
- `internal/services/project_service.go` — Added `AttachFlowRepository`, `GetUIState`, and `SaveUIState`.
- `internal/controllers/app_controller.go` — Exposed UI state, Flow CRUD/execution/batch/portability, and DB Prompt Wails bindings.
- `internal/controllers/cli_controller.go` — Added `flow` (with repeatable `--var` and `--vars-file`), `db-prompt`, and `lpost.flow` import detection.
- `main.go`, `wails.json`, `scripts/runner.ps1`, `run.sh` — Wired Phase 3 services and updated release metadata to `0.3.0-phase3`.
- `internal/services/phase3_test.go`, `internal/controllers/cli_controller_test.go` — Automated tests for Phase 3 workflows, batch runs, `lpost.flow`, DB prompts, and UI state persistence.

### Vue 3 Frontend (`frontend/`)
- `frontend/src/models/workspace.ts` — Phase 3 TypeScript contracts (`Flow*`, `DBPrompt*`, `WorkspaceUIState`, `DialogState`).
- `frontend/src/services/wailsBridge.ts` — Typed bindings for UI state, flows, batch parsing, and DB prompt generation.
- `frontend/src/locales/en.json`, `es.json` — Complete localized strings for pop-ups, confirmations, visual flows, and DB Prompt Assistant.
- `frontend/src/controllers/workspaceStore.ts` — Added `dialog` manager (`showError`, `askConfirm`), SQLite `uiState` persistence + close flush, flow actions, and DB prompt action.
- `frontend/src/components/AlertConfirmModal.vue` — Global Light Cyberpunk Console validation error & delete confirmation pop-up modal.
- `frontend/src/components/BaseUrlCombobox.vue`, `ApiSidebar.vue`, `RequestEditor.vue`, `ResponseViewer.vue`, `ProjectTabBar.vue`, `ImportExportModal.vue` — Integrated form validation pop-ups, delete confirmations, explicit environment edit button, persistent sub-tabs, and `lpost.flow` export/import.
- `frontend/src/views/FlowBuilderView.vue` — Visual block workflow canvas, override panel, batch scenario table, and live trace viewer.
- `frontend/src/views/DbPromptView.vue` — AI Database & Seed Prompt Assistant screen.
- `frontend/src/views/WorkspaceView.vue` — Top section switcher (`APIS` | `WORKFLOWS` | `DB PROMPT AI`), close-time state flush, and global `<AlertConfirmModal />`.

---

## 3. Database / JSON Schema Changes

### SQLite DDL Added (`internal/repositories/sqlite.go`)
```sql
CREATE TABLE IF NOT EXISTS flows (
    project_id TEXT NOT NULL,
    id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    input_params_json TEXT NOT NULL DEFAULT '[]',
    blocks_json TEXT NOT NULL DEFAULT '[]',
    batch_scenarios_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    pending_sync INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (project_id, id),
    FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
);
```

### Portable JSON Contract Added (`schemaVersion: 1`)
- **`lpost.flow`:** `{ kind: "lpost.flow", schemaVersion: 1, exportedAt, attribution, flow: FlowDefinition, embeddedApis?: APIDefinition[] }`
- **SQLite `app_settings` key:** `ui.workspace_state` stores serialized `WorkspaceUIState` JSON.

---

## 4. Verification & Test Commands

1. **Go Unit & Integration Tests:**
   ```powershell
   go test -v ./internal/...
   ```
   - Result: `PASS` across all 8 test suites including `TestPhase3FlowChainingConditionsBatchAndExport`.
2. **Linux Cross-Compilation Verification:**
   ```powershell
   $env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build ./internal/...
   ```
   - Result: Exit code `0`.
3. **Vue 3 Typecheck + Production Wails Binary Build:**
   ```powershell
   .\run.bat --no-launch
   ```
   - Result: `vue-tsc --noEmit && vite build` (71 modules, 0 errors) and `C:\Git\lpost\build\bin\lpost.exe` built cleanly in `6.01s`.
4. **Compiled Phase 3 CLI Smoke Test:**
   ```powershell
   .\build\bin\lpost.exe flow create --project flujos-demo --name "Flujo Cliente" --desc "E2E test" | Out-String
   .\build\bin\lpost.exe flow export --project flujos-demo --flow flujo-cliente --bundle-apis --out "$env:TEMP\flujo.lpost.flow.json" | Out-String
   .\build\bin\lpost.exe import --project flujos-demo --file "$env:TEMP\flujo.lpost.flow.json" --mode upsert | Out-String
   .\build\bin\lpost.exe import --project flujos-demo --file "$env:TEMP\flujo.lpost.flow.json" --mode copy | Out-String
   .\build\bin\lpost.exe db-prompt --project flujos-demo --dialect postgres --format sql --out "$env:TEMP\db-prompt.md" | Out-String
   ```
   - Result: Exit code `0` across all commands.

---

## 5. Known Limitations / Technical Debt

- **Visual Canvas Reordering:** Blocks reorder via `↑` / `↓` buttons and support `jump:<blockId>` branching; drag-and-drop node graph coordinates can be layered cleanly on top of `FlowBlock` without schema breakage if desired later.
- **Batch Scenario Cell Editing:** Batch scenario rows can be added individually or bulk-loaded from CSV/JSON; inline editing of individual map keys inside a batch row is handled via CSV/JSON re-import.

---

## 6. Next-Phase Entry Notes (Phase 4)

- **Concurrent Load Engine Hooks:**
  - Phase 4's Go goroutine stress runner (`StressService`) can execute either a single API via `APIService.ExecuteDefinition` or an end-to-end flow via `FlowService.ExecuteFlowDefinition`, injecting dynamic device pool variables (`deviceId`, `terminalId`) directly into the `varOverrides` map per iteration/worker!
  - `AuthService` is already protected by `sync.RWMutex` and safe for concurrent goroutine token sharing/renewal across workers.
- **Database Extension:**
  - Add `stress_profiles` table in `internal/repositories/sqlite.go` referencing `projects(id) ON UPDATE CASCADE ON DELETE CASCADE`, and add `STRESS` (`stress`) to `WorkspaceSection` in `WorkspaceView.vue` (persisted automatically by `ui.workspace_state`).
