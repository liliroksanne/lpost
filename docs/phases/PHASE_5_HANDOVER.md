<!--
  LPost Phase 5 Handover Document
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 5 Handover (`CONFIGURAR DRIVE DE RESPALDO` / Cloud Drive Sync & Local JWT Server API)

- **Project:** `LPost` (`0.5.0-phase5`)
- **Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**
- **Modified:** `2026-12-01`
- **Phase Gate Status:** **Phase 5 Completed** — Phase 6 (`Android Companion App` via Android Studio) is **LOCKED** until explicit authorization from **Liliana Roksanne Diaz Maldonado**.

---

## 1. Completed Scope

1. **Architectural Pivot — User-Owned Cloud Drive Backup (Zero Self-Hosted Server):**
   - Removed the obsolete PHP/XAMPP placeholder (`cloud/lpost/`) and replaced the old `CONFIG AES` / `BootstrapModal.vue` button with **`CONFIGURAR DRIVE DE RESPALDO`** (`es`) / **`CONFIGURE DRIVE BACKUP`** (`en`) featuring a live colored status dot in the top workspace header.
2. **Pluggable Cloud Drive Provider Registry (`internal/services/cloudsync/`):**
   - Created provider-agnostic `cloudsync.Provider` interface (`BuildAuthURL`, `ExchangeCode`, `RefreshAccessToken`, `GetAccountInfo`, `ListFolders`, `CreateFolder`, `ListFiles`, `ReadFile`, `WriteFile`, `DeleteFile`).
   - Implemented **Google Drive** (`GoogleDriveProvider`) using Go stdlib HTTP with OAuth 2.0 PKCE + Google Drive REST API v3 (multipart uploads, folder queries, folder creation, `/about` account info).
   - Registered **Dropbox** and **OneDrive** adapters as planned providers in the selector so future adapters drop in cleanly without altering sync or UI flows.
3. **CloudSyncService & Local-First Bidirectional Sync (`internal/services/cloud_sync_service.go`):**
   - Interactive OAuth 2.0 PKCE browser sign-in flow using a temporary `127.0.0.1` loopback callback server with a Light Cyberpunk Console confirmation page; tokens and OAuth client credentials are stored encrypted on disk inside `config.enc` (AES-256-GCM under the hood) with automatic access-token refresh.
   - Browsable Google Drive folder picker & inline folder creator (`+ CREAR Y USAR`), persisting the user's chosen `folderId` / `folderName` / `folderPath`.
   - Deterministic bidirectional manifest diffing (`lpost-manifest.json` + `projects/<project-id>.lpost.project.json`) with `sync`, `push`, and `pull` modes, optional auth secret redaction (`scrubSecrets`), soft-delete tombstone propagation, `MarkProjectSynced` cleanup, and a 60-second background auto-sync loop emitting live Wails `"sync:status"` events.
4. **Drive Backup Modal UI (`frontend/src/components/DriveBackupModal.vue`):**
   - Two-tab Light Cyberpunk Console modal: **RESPALDO EN DRIVE** (provider selector, Google Drive sign-in/disconnect, interactive Drive folder browser with breadcrumbs/search/create-folder, auto-sync & secret-scrubbing toggles, `SYNC` / `PUSH` / `PULL` buttons, and sync summary) and **SERVIDOR LOCAL** (credentials & port for `lpost server`, with zero technical AES wording in UI labels).
5. **Optional Local JWT Server API (`internal/controllers/server_controller.go`):**
   - `lpost server [--host 127.0.0.1] [--port 8787]` exposing `GET /health`, `POST /auth/login` (issuing HS256 JWTs verified via `VerifyHS256JWT`), and JWT-protected `/api/v1/projects`, `/api/v1/run`, `/api/v1/flow`, `/api/v1/stress`, and `/api/v1/sync`.
6. **Headless CLI Parity (`internal/controllers/cli_controller.go`):**
   - Added `lpost sync status|config|login|disconnect|folders|create-folder|select-folder|now|push|pull` and `lpost server`.

---

## 2. Files Created / Modified

### Backend (Go MVC)
- `internal/models/cloudsync_models.go` *(new)* — `KindSyncManifest`, `CloudDriveConfig`, `CloudDriveStatus`, `CloudDriveFolder`, `CloudDriveFile`, `SyncManifest`, `SyncRunResult`.
- `internal/models/domain.go` — Bumped `AppVersion = "0.5.0-phase5"` and added `CloudDrive` to `LocalConfig`.
- `internal/services/cloudsync/provider.go` *(new)* — Pluggable `Provider` interface + `Dropbox` and `OneDrive` planned registrations.
- `internal/services/cloudsync/google_drive.go` *(new)* — Real Google OAuth 2.0 PKCE + Google Drive API v3 client.
- `internal/services/cloud_sync_service.go` *(new)* — OAuth loopback login, folder browser/creator, manifest diff engine, and background sync ticker.
- `internal/services/config_service.go` — Added `LoadOrDefault`, `VerifyCredentials`, and preserved `CloudDrive` across re-initializations.
- `internal/services/auth_service.go` — Added `VerifyHS256JWT` and `scrubAuthSecrets`.
- `internal/services/project_service.go` — Added `ExportProjectJSONWithOptions(projectID, scrubSecrets)`.
- `internal/repositories/project_repo.go` — Added `ListSyncProjectStates`, `MarkProjectSynced`, and `CountPendingSyncProjects`.
- `internal/controllers/server_controller.go` *(new)* — Local JWT HTTP Server API.
- `internal/controllers/app_controller.go` — Added 8 Cloud Drive Wails RPC methods, `"sync:status"` event emission, background sync startup, and `Phase: 5`.
- `internal/controllers/cli_controller.go` — Added `lpost sync ...`, `lpost server ...`, and `phase: 5`.
- `main.go` — Wired `CloudSyncService` into CLI and Wails GUI.
- `internal/services/phase5_test.go` *(new)* & `internal/controllers/server_controller_test.go` *(new)* & `internal/controllers/cli_controller_test.go`.

### Frontend (Vue 3 + TypeScript + Pinia MVC) & Runners
- `frontend/src/components/DriveBackupModal.vue` *(new; replaced `BootstrapModal.vue`)* — Full Google Drive backup & folder picker UI + Local Server tab.
- `frontend/src/views/WorkspaceView.vue` — Replaced `CONFIG AES` with **`CONFIGURAR DRIVE DE RESPALDO`** + live sync dot.
- `frontend/src/models/workspace.ts`, `frontend/src/services/wailsBridge.ts`, `frontend/src/controllers/workspaceStore.ts` — Added Cloud Drive types, RPC bridge, `"sync:status"` listener, and store actions.
- `frontend/src/locales/es.json` & `frontend/src/locales/en.json` — Clean Drive Backup copy, Phase 5 badge, zero AES UI jargon.
- `wails.json`, `scripts/runner.ps1`, `run.sh` — Updated to Phase 5 (`0.5.0`) and removed legacy `cloud/lpost/` placeholder.

---

## 3. Database / JSON Schema Changes

- **SQLite (`lpost.db`):** No breaking schema migrations required — reused existing `pending_sync`, `updated_at`, and `deleted_at` columns across `projects`, `project_environments`, `apis`, `flows`, and `stress_profiles`.
- **Encrypted Config (`config.enc`):** Extended `LocalConfig` with optional `cloudDrive` object storing OAuth credentials, encrypted tokens, selected folder ID/path, `autoSync`, and `scrubSecrets`.
- **Portable Drive Folder Contract:**
  - `<chosen-drive-folder>/lpost-manifest.json` (`kind: "lpost.sync.manifest"`, `schemaVersion: 1`)
  - `<chosen-drive-folder>/projects/<project-name-id>.lpost.project.json` (`kind: "lpost.project"`, `schemaVersion: 1`)

---

## 4. Verification & Test Commands

- `.\run.bat --no-launch` — `vue-tsc --noEmit && vite build` (87 modules, 0 TS errors) + Wails production build (`C:\Git\lpost\build\bin\lpost.exe`).
- `go test -v ./internal/...` — **12/12 suites passed**, including `TestPhase5CloudDriveBackupAndBidirectionalSync` (multi-machine Drive push/pull + secret scrubbing) and `TestLocalJWTServerAPI` (health, JWT login, 401 unauthorized, 200 authorized).
- `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./internal/...` — Passed (`exit 0`).
- Compiled CLI Phase 5 smoke test (isolated temp `LPOST_DATA_DIR`): verified `--version` (`0.5.0-phase5`, `phase: 5`), `sync status`, `sync config`, and `sync select-folder`.

---

## 5. Known Limitations / Technical Debt

- **Google Cloud OAuth Client ID:** Because LPost is a local open-source desktop workspace without a centralized backend, the user pastes their own free Google Cloud Desktop OAuth Client ID once inside **CONFIGURAR DRIVE DE RESPALDO** (persisted encrypted locally) before signing in.
- **Dropbox & OneDrive Adapters:** Registered as planned pluggable providers in `internal/services/cloudsync/provider.go`; implementing their OAuth2 + REST folder/file adapters requires zero changes to `CloudSyncService` or the Vue UI.

---

## 6. Next Phase Entry Criteria (Phase 6 — LOCKED Pending Owner Authorization)

> **STOP GATE:** Do **NOT** begin Phase 6 until **Liliana Roksanne Diaz Maldonado** explicitly grants authorization.

When authorized, Phase 6 will create the **Android Companion App** in `android/` (Android Studio MVC structure: `model/`, `view/`, `controller/`, `service/`) styled with the Light Cyberpunk Console palette and synchronizing directly with the same user-chosen Cloud Drive folder (`lpost-manifest.json` + `projects/<id>.lpost.project.json`).
