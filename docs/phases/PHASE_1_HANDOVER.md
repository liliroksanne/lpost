<!--
  LPost Phase 1 Mandatory Handover Document
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 1 Handover (`PHASE_1_HANDOVER.md`)

**Author & Sole Owner:** Liliana Roksanne Diaz Maldonado  
**Phase Completed:** Phase 1 — Global Smart Runner (`run.bat`/`run.sh`), MVC Desktop Shell, OS Locale, Project Tabs & Base URL Combobox  
**Date:** 2026-12-01

---

## 1. Completed Scope

- [x] **Licensing & Attribution Foundation:**
  - Created repository-root `LICENSE` crediting **Liliana Roksanne Diaz Maldonado** with mandatory attribution requirements.
  - Added `Owner: Liliana Roksanne Diaz Maldonado` and `Modified: 2026-12-01` headers across all Go, Vue, TypeScript, CSS, PowerShell, Batch, and Bash source files, structs/classes, and functions.
  - Surfaced visible attribution in the desktop workspace footer, `LPOST // ABOUT & LICENSE` modal, CLI `--version` / `--help` outputs, and `run.bat` / `run.sh` console banners.
- [x] **Global Smart Runner (`run.bat` + `scripts/runner.ps1` for Windows, `run.sh` for Linux):**
  - Unified entrypoint supporting `--phase`, `--dev`, `--build`, `--deploy-api`, `--no-launch`, and `--help`.
  - Automatic dependency detection & installation for Go, Node.js, `npm`, `frontend/node_modules`, and Wails CLI.
  - SHA-256 module change detection (`frontend/`, Go core, `cloud/lpost/`) stored in `.lpost-state/` with automatic incremental recompilation only on changed modules.
  - Explicit console alert (`LPOST // CLOUD API UPDATE NOTICE`) before copying modified `cloud/lpost/` assets into XAMPP `htdocs/lpost`.
  - Interactive first-time AES-256 configuration bootstrap (`USERNAME`, `PASSWORD`, `INITIAL API BASE URL`, `LOCAL SERVER API PORT`) styled in Light Cyberpunk Console ANSI colors and localized to host OS locale.
- [x] **Go MVC Backend & Headless CLI Parity:**
  - Strict separation across `internal/models/`, `internal/repositories/`, `internal/services/`, and `internal/controllers/`.
  - Local pure-Go SQLite (`modernc.org/sqlite`) with WAL mode, foreign key cascade (`ON UPDATE CASCADE`), and sync-ready columns (`updated_at`, `deleted_at`, `pending_sync`).
  - AES-256-GCM local key generation (`lpost.key`) and encrypted configuration persistence (`config.enc`) with bcrypt password hashing and generated JWT secret.
  - Native OS locale detection (`GetUserDefaultLocaleName` on Windows, POSIX `LC_ALL`/`LANG`/`LANGUAGE` on Linux) normalizing `es-*` → `es`, `en-*` → `en`, fallback `en`, plus manual override persistence.
  - Structured JSON daily logging with automatic secret redaction and reproducible `lpost.run` failure snapshots.
  - Headless CLI subcommands (`--version`, `init`, `config`, `locale`, `projects`, `env`, `export`, `import`) outputting structured JSON from the same `lpost` binary.
- [x] **Vue 3 + TypeScript + Pinia MVC Desktop Shell (Light Cyberpunk Console Theme):**
  - Organized cleanly into `models/`, `views/`, `components/`, `controllers/`, `services/`, `styles/`, and `locales/`.
  - Canonical soft off-white canvas (`#F6F3F6`), bordered surfaces (`#EFEAEF` / `#FAF8FA`, `#D6CAD3`), vibrant hot-pink accent (`#EB5E9B` / `#D94686`), muted plum (`#9E3B6B`), deep plum-charcoal text (`#1E161B`), and monospaced technical typography.
  - Zero hardcoded UI strings: full `en.json` and `es.json` dictionaries synced with host OS locale detection and manual override switcher.
  - Top Project Tab Bar with `+` creation, switching, safe canonical name-ID inline rename, close tab, and closed-projects reopen menu.
  - Strict lazy loading: only the active tab hydrates its full project state and environments from SQLite; inactive tabs hold lightweight headers only.
  - Editable Base URL / Environment Combobox supporting 1-click switching (`Dev`, `Dev Variant 2`, `QA`, `Prod`), inline custom Base URL override, and add/delete custom profiles.
  - 1-click `lpost.project` v1 JSON Export (clipboard copy / file download) and Import (file upload / raw paste) with name-based **Upsert (default)** and **Copy (`-copy`)** modes.

---

## 2. Files Created / Modified

### Root & Orchestrators
- `LICENSE` — MIT License with mandatory attribution to Liliana Roksanne Diaz Maldonado.
- `.gitignore` — Excludes binaries, local encrypted state, SQLite files, logs, and `node_modules`.
- `go.mod`, `go.sum` — Go module manifest (`github.com/wailsapp/wails/v2`, `modernc.org/sqlite`, `golang.org/x/crypto`).
- `wails.json` — Wails v2 desktop configuration with product and ownership metadata.
- `main.go` — Dual CLI/Wails GUI entrypoint embedding `frontend/dist`.
- `run.bat`, `scripts/runner.ps1` — Global Windows smart runner & orchestrator.
- `run.sh` — Global Linux smart runner & orchestrator.
- `cloud/lpost/README.md` — Phase 5 PHP MVC target directory marker.

### Go MVC Backend (`internal/`)
- `internal/models/domain.go` — Domain structs, `SlugifyName`, `lpost.project` v1 & `lpost.run` v1 contracts.
- `internal/repositories/sqlite.go` — Pure-Go SQLite connection manager and Phase 1 schema migrations.
- `internal/repositories/project_repo.go` — Parameterized SQLite repository for projects, environments, and settings.
- `internal/services/crypto_service.go` — AES-256-GCM key management, encrypt/decrypt, bcrypt hashing, random hex tokens.
- `internal/services/config_service.go` — Encrypted `config.enc` bootstrap lifecycle and redacted status.
- `internal/services/locale_service.go`, `locale_windows.go`, `locale_unix.go` — Cross-platform OS locale detection and normalization.
- `internal/services/logger_service.go` — Redacted JSONL event logging and `lpost.run` failure snapshot writer.
- `internal/services/project_service.go` — Project lazy-loading, safe cascade rename, Base URL resolution, and `lpost.project` upsert/copy import/export.
- `internal/controllers/app_controller.go` — Wails RPC bindings exposed to Vue 3.
- `internal/controllers/cli_controller.go` — Headless CLI subcommand dispatcher with structured JSON output.
- `internal/services/phase1_test.go`, `internal/controllers/cli_controller_test.go` — Unit and CLI parity test suites.

### Vue 3 MVC Frontend (`frontend/`)
- `frontend/package.json`, `tsconfig.json`, `vite.config.ts`, `index.html` — Build and TypeScript configuration.
- `frontend/src/main.ts`, `App.vue` — Vue + Pinia bootstrap.
- `frontend/src/styles/theme.css` — Canonical Light Cyberpunk Console CSS custom properties and base primitives.
- `frontend/src/locales/en.json`, `es.json` — Centralized English and Spanish UI dictionaries.
- `frontend/src/models/workspace.ts` — Typed frontend contracts mirroring Go models.
- `frontend/src/services/wailsBridge.ts` — Typed Wails RPC adapter with `localStorage` fallback for standalone Vite preview.
- `frontend/src/services/i18nService.ts` — Reactive i18n lookup and browser locale detector.
- `frontend/src/controllers/workspaceStore.ts` — Pinia store enforcing strict lazy tab hydration.
- `frontend/src/components/ProjectTabBar.vue` — Top project tab bar with `+`, rename, close, and reopen menu.
- `frontend/src/components/BaseUrlCombobox.vue` — Editable Base URL & Environment selector/editor.
- `frontend/src/components/ImportExportModal.vue` — 1-click JSON export and upsert/copy import dialog.
- `frontend/src/components/BootstrapModal.vue` — First-run AES-256 configuration modal.
- `frontend/src/components/AboutCreditsModal.vue` — Attribution, LICENSE viewer, and language settings modal.
- `frontend/src/components/LPostLogo.vue` & `build/appicon.png` — Pink Linux-console monogram `L` logo used in the titlebar, footer, About modal, favicon, and embedded Windows executable icon.
- `frontend/src/views/WorkspaceView.vue` — Phase 1 frameless desktop workspace screen with custom draggable Windows titlebar (`Minimize`, `Maximize/Restore`, `Close`) and native Wails runtime controls.

---

## 3. Database / JSON Schema Changes

### SQLite DDL (`internal/repositories/sqlite.go`)
```sql
CREATE TABLE IF NOT EXISTS projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    active_env_id TEXT NOT NULL DEFAULT '',
    custom_base_url TEXT NOT NULL DEFAULT '',
    variables_json TEXT NOT NULL DEFAULT '{}',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_open INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    pending_sync INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS project_environments (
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
);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
```

### Portable JSON Contracts (`schemaVersion: 1`)
- **`lpost.project`:**
  ```json
  {
    "kind": "lpost.project",
    "schemaVersion": 1,
    "exportedAt": "2026-12-01T17:44:20Z",
    "attribution": "LPost by Liliana Roksanne Diaz Maldonado",
    "project": {
      "id": "pagos-qa",
      "name": "Pagos QA",
      "description": "",
      "activeEnvId": "qa",
      "customBaseUrl": "",
      "variables": {},
      "environments": [
        { "id": "dev", "name": "Dev", "baseUrl": "https://dev.pagos.local", "variables": {}, "isDefault": true }
      ]
    }
  }
  ```
- **`lpost.run`:** Structured operation/failure trace contract persisted to `<dataDir>/logs/snapshots/*.lpost.run.json` with secret redaction.

---

## 4. Verification & Test Commands

All checks executed cleanly on Windows (`go1.27.4`, `node v26.14.0`, `npm 11.21.3`, `Wails CLI v2.17.1`):

1. **Go Unit & CLI Parity Tests:**
   ```powershell
   go test -v ./internal/...
   ```
   - Result: `PASS` (`TestCLIControllerParity`, `TestSlugifyName`, `TestCryptoAndConfigService`, `TestLocaleNormalization`, `TestProjectLifecycleAndUpsertExport`).
2. **Linux Cross-Compilation Verification (Go Core):**
   ```powershell
   $env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build ./internal/...
   ```
   - Result: Exit code `0`.
3. **Vue 3 Typecheck & Production Build:**
   ```powershell
   cd frontend && npm.cmd run build
   ```
   - Result: `vue-tsc --noEmit` + `vite build` succeeded cleanly (`dist/index.html`, CSS, JS generated).
4. **Global Runner Full Build, Change Detection & Incremental Rebuild:**
   ```powershell
   .\run.bat --build
   .\run.bat --no-launch
   ```
   - Verified dependency check, Spanish OS locale detection (`LOCALE: es`), production build of `build\bin\lpost.exe`, hash persistence in `.lpost-state\module-hashes.json`, no-op skip when unchanged, and Go-only rebuild when `sqlite.go` was updated.
5. **Compiled Binary End-to-End CLI Smoke Test:**
   ```powershell
   $env:LPOST_DATA_DIR = "$env:TEMP\lpost-phase1-smoke"
   .\build\bin\lpost.exe --version | Out-String
   .\build\bin\lpost.exe locale | Out-String
   .\build\bin\lpost.exe init --username liliana --password testpass --base-url https://dev.lpost.local --port 8787 | Out-String
   .\build\bin\lpost.exe projects create --name "Pagos QA" --base-url https://dev.pagos.local | Out-String
   .\build\bin\lpost.exe env select --project pagos-qa --env qa | Out-String
   .\build\bin\lpost.exe export --project pagos-qa --out "$env:LPOST_DATA_DIR\pagos-qa.json" | Out-String
   .\build\bin\lpost.exe import --file "$env:LPOST_DATA_DIR\pagos-qa.json" --mode upsert | Out-String
   .\build\bin\lpost.exe import --file "$env:LPOST_DATA_DIR\pagos-qa.json" --mode copy | Out-String
   ```
   - Result: All 8 commands returned exit code `0` with expected JSON outputs (`osLocale: es-MX`, `action: updated`, `action: copied` → `pagos-qa-copy`).

---

## 5. Known Limitations / Technical Debt

- **Windows GUI Subsystem CLI Piping:** Wails compiles `lpost.exe` with the Windows GUI subsystem (`-H windowsgui`) so launching the desktop app does not open an extra console window. In PowerShell, chaining CLI commands sequentially should pipe output (`| Out-String`) or run from `cmd.exe` so the shell waits for each CLI call to exit.
- **Wails Version Alignment:** `go.mod` pins `github.com/wailsapp/wails/v2 v2.10.1` while the globally installed Wails CLI is `v2.17.1`; Wails emits a harmless advisory warning during build and builds cleanly.
- **Linux Full Wails Binary Build:** Go `internal/` packages were verified via Linux cross-compilation; building the full Linux Wails GUI binary requires a Linux host with GTK3/WebKit2GTK headers (`./run.sh --build`).
- **Cloud PHP Sync Activation:** `run.bat` and `run.sh` include complete change detection and XAMPP `htdocs/lpost` update notification logic; actual PHP MVC files under `cloud/lpost/` are intentionally scheduled for Phase 5.

---

## 6. Next-Phase Entry Notes (Phase 2)

- **Database Extension Points (`internal/repositories/sqlite.go`):**
  - Append Phase 2 tables (`apis`, `api_schemas`, `execution_history`) inside `Database.migrate()`, referencing `projects(id) ON UPDATE CASCADE ON DELETE CASCADE` so Phase 1's canonical project rename automatically cascades into Phase 2 APIs and history.
- **Base URL Composition Hook (`internal/services/project_service.go`):**
  - Reuse `ProjectService.ResolveEffectiveBaseURL(project)` when composing `{{baseUrl}}` + relative API paths and scoping OAuth2 token caches per Base URL/environment.
- **Portability Contract Extension (`internal/models/domain.go`):**
  - Extend `ProjectExportPayload` with optional `apis` slices while preserving `schemaVersion: 1` backwards compatibility, and add `KindAPI = "lpost.api"` alongside `KindProject` and `KindRun`.
- **Frontend Workspace Extension (`frontend/src/views/WorkspaceView.vue`):**
  - Replace the Phase 1 roadmap cards with the Phase 2 left API tree sidebar, 3-way synchronized Request Editor (Form / Raw JSON / JSON Schema Definition), Auth panel (OAuth2/JWT/Basic/API Key), and right Response + Assertions + History pane, continuing to read `store.activeProject` and `store.effectiveBaseUrl` lazily.
