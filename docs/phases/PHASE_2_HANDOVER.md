<!--
  LPost Phase 2 Mandatory Handover Document
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 2 Handover (`PHASE_2_HANDOVER.md`)

**Author & Sole Owner:** Liliana Roksanne Diaz Maldonado  
**Phase Completed:** Phase 2 — API Requests, 3-Way Form/JSON Editor, OAuth2 & JWT Auth, Assertions, History & API JSON Portability (plus User-Defined SQLite Environments)  
**Date:** 2026-12-01

---

## 1. Completed Scope

- [x] **User-Defined SQLite Environments & Base URL Combobox:**
  - Removed forced `example.com` placeholder environments when creating new projects.
  - Users define their own environment names (e.g., `Dev Local`, `QA Bancos`, `Prod`) and Base URLs directly into SQLite (`project_environments`), with inline create, edit/rename (atomically updating canonical `id`, `name`, `base_url`, and `projects.active_env_id`), delete, 1-click switching, and optional temporary URL override.
- [x] **Left Sidebar API Tree (`ApiSidebar.vue`):**
  - Project-scoped lazy-loaded API tree grouped by folder, with live search filter, `+ API` creator, duplicate (`-copy`), inline canonical rename, delete, and semantic HTTP method badges.
- [x] **Base URL Composition (`{{baseUrl}}` + Relative Path):**
  - APIs store relative paths (e.g., `/v1/payments/authorize`) or `{{baseUrl}}/...` templates that resolve immediately against the active SQLite environment Base URL, while still supporting full `http://` / `https://` URL overrides.
- [x] **3-Way Synchronized Request Editor (`RequestEditor.vue`):**
  1. **Form View:** Dynamic form inputs generated from the JSON Definition schema (dot-path support, type coercion for `string|number|boolean|object|array`, required field highlighting) plus Query Params and Headers tables — bidirectionally synced with Raw JSON.
  2. **Raw JSON View:** Direct JSON payload editor with syntax status badge, 1-click JSON formatter, and 1-click **Infer Schema from JSON**.
  3. **JSON Definition (Schema) View:** Visual schema table (`path`, `type`, `label`, `defaultValue`, `required`) driving Form View rendering and validation, plus **Sync Defaults to JSON**.
- [x] **Authentication Engine (`auth_service.go`):**
  - Supports `None`, `JWT Bearer` (Static JWT, RFC 7519 HS256 signing, and Login/Auto-Refresh endpoint with JSONPath extraction and `exp`-aware caching), `OAuth2` (`client_credentials`, `password`, `refresh_token`, supporting `{{baseUrl}}` token URLs and automatic token caching/renewal scoped per Base URL/environment), `Bearer`, `Basic`, and `API Key` (header or query param).
- [x] **Response Viewer, Expected Values (Assertions) & Execution History (`ResponseViewer.vue`):**
  - Displays HTTP status badge, latency (`ms`), response size, resolved URL, formatted JSON/text body, response headers, and per-assertion `PASS`/`FAIL` indicators (`status` including `2xx` ranges, `json_exists`, `json_not_empty`, `json_equals`, `json_contains`).
  - Persists every run in SQLite (`execution_history`) with redacted `Authorization`/secret request headers, and allows **1-click Restore to Workspace** plus `lpost.run` JSON snapshot export.
- [x] **Modular Name-Based Upsert JSON Portability & Postman v2.1 Importer:**
  - `lpost.project` v1 now bundles project-scoped `apis` on export and upserts them on import.
  - Added single-API export/import (`lpost.api` v1 with optional auth secret scrubbing and `upsert` vs `copy` `-copy` modes), standalone schema export (`lpost.schema` v1), and run snapshot export (`lpost.run` v1).
  - Added Postman Collection v2.1 JSON importer (`ImportPostmanCollection`) mapping folders, requests, URLs, query params, headers, raw JSON body (with inferred form schema), and bearer/basic/apikey auth into name-keyed LPost APIs.
- [x] **Headless CLI Parity:**
  - Added `lpost run --project <id> --api <id> [--env <env> | --base-url <url>]`, `lpost api list|create|get|rename|duplicate|delete`, `lpost env rename`, `lpost history list|export`, `lpost export --project <id> --api <id> [--scrub-secrets]`, `lpost import` (auto-detecting `lpost.project` vs `lpost.api`), and `lpost import-postman`.

---

## 2. Files Created / Modified

### Go Backend (`internal/` & Root)
- `internal/models/api_models.go` — Phase 2 domain structs (`APIDefinition`, `APISummary`, `KeyValueItem`, `SchemaFieldDef`, `AuthConfig`, `AssertionRule`, `AssertionResult`, `ExecutionRecord`, `APIExportBundle`, `SchemaExportBundle`, `RunExportBundle`, `PostmanImportResult`).
- `internal/models/domain.go` — Bumped `AppVersion` to `0.2.0-phase2` and added optional `APIs` slice to `ProjectExportPayload`.
- `internal/repositories/sqlite.go` — Added `apis` and `execution_history` tables with `ON UPDATE CASCADE ON DELETE CASCADE` foreign keys and indexes.
- `internal/repositories/project_repo.go` — Added `RenameEnvironment` transactional SQLite update.
- `internal/repositories/api_repo.go` — Parameterized SQLite repository for `apis` and `execution_history`.
- `internal/services/assertion_service.go` — JSONPath evaluator (`LookupJSONPath`, `ExtractJSONPathString`) and `EvaluateAssertions`.
- `internal/services/auth_service.go` — Thread-safe OAuth2/JWT token cache, HS256 JWT signer, login-refresh flow, Bearer/Basic/API Key injection, and `InterpolateTemplate`.
- `internal/services/api_service.go` — API CRUD, `ComposeURL`, HTTP execution with history & redacted logging, `lpost.api`/`lpost.schema`/`lpost.run` export/import, schema inference, and Postman v2.1 importer.
- `internal/services/project_service.go` — Clean user-defined environment creation, `RenameEnvironment`, and `AttachAPIRepository` for bundled project export/import.
- `internal/controllers/app_controller.go` — Exposed all Phase 2 Wails bindings (`RenameEnvironment`, API CRUD, `ExecuteAPI`, history, export/import, Postman import, schema inference).
- `internal/controllers/cli_controller.go` — Added `run`, `api`, `history`, `env rename`, `import-postman`, and API-aware `export`/`import`.
- `main.go`, `wails.json`, `scripts/runner.ps1`, `run.sh` — Wired Phase 2 services and updated release metadata to `0.2.0-phase2`.
- `internal/services/phase2_test.go`, `phase1_test.go`, `internal/controllers/cli_controller_test.go` — Full Phase 1 & Phase 2 unit/integration tests.

### Vue 3 Frontend (`frontend/`)
- `frontend/src/models/workspace.ts` — Phase 2 TypeScript models.
- `frontend/src/services/wailsBridge.ts` — Typed RPC methods for all Phase 2 Go bindings.
- `frontend/src/locales/en.json`, `es.json` — Complete localized Phase 2 UI strings (zero hardcoded labels).
- `frontend/src/controllers/workspaceStore.ts` — Lazy project-scoped API summaries, active API state, execution, history restore, and environment rename.
- `frontend/src/components/BaseUrlCombobox.vue` — Upgraded for user-defined environment names + Base URLs with inline SQLite create/edit/rename/delete.
- `frontend/src/components/ApiSidebar.vue` — Folder-grouped API tree with search, create, duplicate, rename, delete.
- `frontend/src/components/RequestEditor.vue` — 3-way synchronized Form / Raw JSON / JSON Definition editor + Auth + Assertions.
- `frontend/src/components/ResponseViewer.vue` — Response viewer, assertion pass/fail breakdown, headers, and history with 1-click Restore & `lpost.run` export.
- `frontend/src/components/ImportExportModal.vue` — Upgraded for `lpost.project`, `lpost.api`, `lpost.schema`, secret scrubbing, upsert/copy, and Postman v2.1 import.
- `frontend/src/views/WorkspaceView.vue` — Full 3-column Phase 2 workbench retaining the frameless Windows titlebar controls and pink Linux-console `L` logo.

---

## 3. Database / JSON Schema Changes

### SQLite DDL Added (`internal/repositories/sqlite.go`)
```sql
CREATE TABLE IF NOT EXISTS apis (
    project_id TEXT NOT NULL,
    id TEXT NOT NULL,
    folder TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    method TEXT NOT NULL DEFAULT 'GET',
    path TEXT NOT NULL DEFAULT '',
    query_params_json TEXT NOT NULL DEFAULT '[]',
    headers_json TEXT NOT NULL DEFAULT '[]',
    raw_body TEXT NOT NULL DEFAULT '',
    schema_json TEXT NOT NULL DEFAULT '[]',
    auth_json TEXT NOT NULL DEFAULT '{"type":"none"}',
    assertions_json TEXT NOT NULL DEFAULT '[]',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    pending_sync INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (project_id, id),
    FOREIGN KEY (project_id) REFERENCES projects(id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS execution_history (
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
);
```

### Portable JSON Contracts Added (`schemaVersion: 1`)
- **`lpost.api`:** `{ kind: "lpost.api", schemaVersion: 1, exportedAt, attribution, api: APIDefinition }`
- **`lpost.schema`:** `{ kind: "lpost.schema", schemaVersion: 1, exportedAt, attribution, name, schema: SchemaFieldDef[] }`
- **`lpost.run`:** `{ kind: "lpost.run", schemaVersion: 1, exportedAt, attribution, run: ExecutionRecord }`

---

## 4. Verification & Test Commands

1. **Go Unit & Integration Test Suite:**
   ```powershell
   go test -v ./internal/...
   ```
   - Result: `PASS` across all 7 suites including `TestPhase2ExecuteWithOAuth2AssertionsAndHistory` (live OAuth2 token caching per Base URL, assertions, redacted history, `lpost.api` upsert/copy) and `TestPhase2JWTAndPostmanImport` (Postman v2.1 collection import + JWT login-refresh execution).
2. **Linux Cross-Compilation Check:**
   ```powershell
   $env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build ./internal/...
   ```
   - Result: Exit code `0`.
3. **Full Frontend Typecheck + Production Wails Build via Global Runner:**
   ```powershell
   .\run.bat --no-launch
   ```
   - Result: `vue-tsc --noEmit && vite build` (62 modules, 0 errors) and `C:\Git\lpost\build\bin\lpost.exe` built cleanly in `5.69s`.
4. **Compiled Binary Phase 2 CLI Parity Smoke Test:**
   ```powershell
   .\build\bin\lpost.exe projects create --name "Pagos MX" | Out-String
   .\build\bin\lpost.exe env upsert --project pagos-mx --name "QA Bancos" --base-url "https://qa.bancos.mx" --activate | Out-String
   .\build\bin\lpost.exe env rename --project pagos-mx --env qa-bancos --name "QA Bancos v2" --base-url "https://qa2.bancos.mx" | Out-String
   .\build\bin\lpost.exe api create --project pagos-mx --name "Consulta Cianctel" --folder "Cianctel" --method POST --path "/v1/cianctel/consulta" | Out-String
   .\build\bin\lpost.exe export --project pagos-mx --api consulta-cianctel --scrub-secrets --out "$env:TEMP\consulta.lpost.api.json" | Out-String
   .\build\bin\lpost.exe import --project pagos-mx --file "$env:TEMP\consulta.lpost.api.json" --mode upsert | Out-String
   .\build\bin\lpost.exe import --project pagos-mx --file "$env:TEMP\consulta.lpost.api.json" --mode copy | Out-String
   ```
   - Result: Exit code `0` on every subcommand with valid structured JSON outputs.

---

## 5. Known Limitations / Technical Debt

- **OAuth2 Authorization Code (Interactive Browser) Grant:** Phase 2 implements `client_credentials`, `password`, and `refresh_token` OAuth2 grants directly in Go; interactive browser-based PKCE/Authorization Code flows are deferred unless required later.
- **Form View Array/Nested Object Inputs:** Primitive (`string`, `number`, `boolean`) schema attributes render dedicated typed inputs; `object` and `array` schema fields render JSON text inputs parsed back into the body on edit.
- **Standalone Browser Dev Preview:** `wailsBridge.ts` now calls the native Wails runtime directly (`window.go.controllers.AppController`) so all Phase 2 SQLite/HTTP/Auth logic runs against the real Go backend via `run.bat` / `run.bat --dev`.

---

## 6. Next-Phase Entry Notes (Phase 3)

- **Reusable Execution & Variable Primitives:**
  - Phase 3's Visual Workflow Engine should invoke `APIService.ExecuteDefinition` directly and reuse `ExtractJSONPathString` (`internal/services/assertion_service.go`) and `InterpolateTemplate` (`internal/services/auth_service.go`) for `$.data.cianctel` variable extraction and `{{cianctel}}` injection across chained blocks.
- **Reusable Auth Token Cache:**
  - `AuthService` is already concurrency-safe (`sync.RWMutex`) and scoped by `(projectId, baseUrl, apiId)`, ready for both Phase 3 sequential flows and Phase 4 concurrent goroutine load tests.
- **Database Extension:**
  - Add `workflows` table in `internal/repositories/sqlite.go` referencing `projects(id) ON UPDATE CASCADE ON DELETE CASCADE`, matching `apis` and `project_environments`.
- **Frontend Navigation:**
  - Add a clean workspace view switcher (`APIs` | `Workflows` | `DB Prompt`) in the top bar of `WorkspaceView.vue` while keeping `ProjectTabBar` and `BaseUrlCombobox` shared across all project views.
