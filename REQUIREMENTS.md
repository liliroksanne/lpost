<!--
  LPost Phased Requirements & AI Agent Execution Guidelines
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phased Requirements & AI Agent Execution Guidelines (`REQUIREMENTS.md`)

## 1. Product Overview, Ownership & License

**LPost** is a local-first cross-platform (**Windows** & **Linux**) API client, visual QA automated flow builder (**FLUJO AUTOMATIZADO QA**), concurrent load/stress runner (**PRUEBAS DE ESTRÉS**), AI database/seed prompt assistant, local JWT-protected Server API, and **user-owned Cloud Drive synchronized workspace**—with a planned **Android companion app** built with **Android Studio** scheduled **after** the desktop version is solid.

Instead of requiring a self-hosted custom web server, LPost stores all operational state locally in SQLite and backs up / synchronizes the workspace directly to a **user-chosen folder inside their own Cloud Drive** (**Google Drive**, **Dropbox**, or **OneDrive** — starting with **Google Drive** login & folder selection in Phase 5, backed by a pluggable provider architecture so **Dropbox** and **OneDrive** drop in cleanly afterwards).

### 1.1 Ownership, Attribution & Licensing
* **Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**
* **License & Mandatory Credits:** All source code, builds, UI "About" sections, CLI banners, and derivative distributions **MUST** include a `LICENSE` file and visible attribution crediting **Liliana Roksanne Diaz Maldonado** as the author and owner of LPost.

### 1.2 Global Orchestrator (`run.bat` / `run.sh`)
* **Single Global Entrypoint (`run.bat` on Windows & `run.sh` on Linux):** Replaces separate `start.bat` launchers with a single smart global runner that orchestrates setup, dependency checks, incremental builds, and application startup across phases.
* **Change Detection & Smart Rebuild:** Tracks file hashes/timestamps per module (`frontend/`, `go core`):
  * If changes are detected in **frontend** or **Go backend**, it **automatically recompiles** the affected artifact before launching while **preserving all local SQLite data and encrypted settings**.

---

## 2. Code Documentation & Clean MVC Architecture Standards (Mandatory for All Code)

Every agent or contributor writing code in **Go**, **Vue/TypeScript**, **Batch/Shell**, or **Android (Kotlin/Java)** MUST enforce these rules:

### 2.1 Mandatory Ownership, Date & Human-Style Comments
1. **Owner & Modification Date on Every File, Class, and Function:**
   * Every file header, class/struct definition, and function/method **MUST** document:
     * **Owner:** `Liliana Roksanne Diaz Maldonado`
     * **Last Modified Date:** Exact `YYYY-MM-DD` date whenever created or edited.
2. **Strict Ban on AI-Sounding / Filler Comments:**
   * **FORBIDDEN:** Narrated AI-style comments such as *"Here we change X"*, *"Aquí cambiamos tal cosa"*, *"Added function to handle..."*, *"Updated logic as requested"*, or redundant restatements of obvious code.
   * **REQUIRED:** Concise, authentic engineering comments written like a senior developer—explaining business rules, protocol constraints, edge cases, or non-obvious architectural decisions.

### 2.2 Clean, Readable MVC-Style Architecture Across All Stacks
Even when lightweight runtimes are used without heavy third-party frameworks, **every layer of LPost must follow a clean, readable MVC-inspired structure**:
* **Frontend (`frontend/src/`):**
  * `models/` — Typed domain interfaces, JSON schemas (`lpost.*`), and state definitions.
  * `views/` — Page-level workspaces and layout screens (`WorkspaceView`, `FlowBuilderView`, `StressTestView`, `DbPromptView`, Cloud Sync settings view).
  * `components/` — Reusable UI widgets (tabs, combobox, block canvas, 3-way editor, Cloud Drive folder picker modal).
  * `controllers/` — Presentation/workflow controllers and Pinia stores coordinating UI actions with Go bindings.
  * `services/` — Wails RPC adapters, i18n loader, and local helpers.
* **Desktop, Cloud Sync & Local Server Backend (`internal/`):**
  * `models/` — Domain structs, SQLite entities, sync manifests, and JSON portability contracts.
  * `controllers/` — Wails app bindings, CLI command handlers, and local JWT Server API HTTP handlers.
  * `services/` — Business logic (HTTP runner, OAuth2/JWT, flow engine, stress engine, DB prompt builder, AES crypto, i18n, and pluggable **Cloud Drive Sync** providers: `GoogleDriveProvider`, future `DropboxProvider` & `OneDriveProvider`).
  * `repositories/` — Parameterized SQLite data access (`projects`, `environments`, `apis`, `flows`, `stress_profiles`, `history`, `app_meta`).
* **Android Companion (`android/` — Phase 6, Android Studio):**
  * Structured cleanly with `model/`, `view/` (UI screens/components), `controller/` (ViewModels/presenters), and `service/` (Cloud Drive sync + HTTP runner client).

---

## 3. Unified Design System & Palette (Light Cyberpunk Console Theme)

All user-facing surfaces across **Desktop App (Vue)**, **Global Console Runner (`run.bat` / `run.sh`)**, and **Android App (Phase 6, Android Studio)** MUST share a unified **Light Cyberpunk Console** aesthetic:

### 3.1 Layout & Typography Style
* **Console Card Structure:** Clean bordered cards, `//` technical section headers (e.g., `LPOST // AUTH`, `LPOST // SYNC`, `LPOST // WORKSPACE`, `LPOST // RUNNER`), uppercase tracked field labels (`USERNAME`, `PASSWORD`, `TOKEN`, `BASE URL`, `DRIVE FOLDER`), and monospaced typography for inputs, JSON payloads, URLs, and logs.
* **Non-Glaring Soft Off-White Surfaces:** Uses a warm/tinted off-white canvas instead of harsh pure `#FFFFFF` to prevent eye strain during long debugging and testing sessions.

### 3.2 Canonical Color Palette (Shared Across Desktop, Console & Android)
* **Primary Canvas Background:** `#F6F3F6` (soft off-white with subtle rose-slate undertone — never harsh `#FFFFFF`).
* **Elevated Surface / Card / Input Fill:** `#EFEAEF` / `#FAF8FA` with crisp `1px` borders (`#D6CAD3`).
* **Primary Accent (Buttons, Active Tabs, Focus Rings, `//` Headers):** Vibrant Hot Pink `#EB5E9B` (hover/active `#D94686`), paired with high-contrast dark plum-charcoal text (`#1B1318`) or crisp light text depending on element contrast.
* **Secondary / Subtle Accent:** Muted Magenta / Plum `#9E3B6B` for badges, active indicators, and focus outlines.
* **Primary Text:** Deep Plum-Charcoal `#1E161B`.
* **Muted / Secondary Text & Placeholders:** `#6E5D68`.
* **Semantic Status Colors (Harmonized):** Success `#1F8A5B`, Warning `#C87D18`, Error `#D6365C`.
* **Console (`run.bat` / `run.sh`):** Uses matching ANSI hot-pink headers/borders and soft light-toned prompts for a friendly, cohesive terminal experience, including build notices and author attribution.

---

## 4. Automatic Multi-Language Localization (OS Locale Detection)

### 4.1 Language Detection Rules
* **Host OS Locale Detection:** On startup, LPost detects the operating system / machine language setting (e.g., `Intl.DateTimeFormat().resolvedOptions().locale`, system environment variables like `LC_ALL` / `LANG` on Linux, or Windows UI culture exposed by Go).
* **Normalization & Fallback:** Normalizes locale tags (e.g., `es-MX`, `es-ES` -> `es`; `en-US`, `en-GB` -> `en`) and falls back cleanly to a default supported language (`en` or `es`) if an unsupported system locale is encountered.
* **Manual Override:** Users can optionally switch the interface language in settings; if unset or set to `auto`, it dynamically follows the PC's configured language.

### 4.2 Localized Scope
* **Desktop UI & Android Companion (Phase 6):** Tabs, menus, buttons, base URL / environment combobox, request/response panels, JSON schema form labels/validation messages, assertions, history view, QA automated flow builder, parameter override dialogs, stress test metrics, DB prompt assistant, Cloud Drive login & folder picker, local Server API / JWT status, import/export dialogs, and sync status badges.
* **Global Runner (`run.bat` / `run.sh`):** Displays localized dependency checks, rebuild messages, and interactive setup prompts.
* **Translation Structure:** Centralized key-value dictionary files (e.g., `locales/en.json`, `locales/es.json`) with zero hardcoded UI strings scattered across components.

---

## 5. Name-Based Identification & Granular JSON Import/Export Specification

### 5.1 Name-Based Natural IDs & Upsert Behavior
* **Deterministic Name ID:** Projects, Environments/Base URLs, APIs, QA Automated Flows, and Stress Profiles use their **normalized name** (trimmed, lowercase/slugified canonical key, e.g., `"Consulta Cianctel"` -> `id: "consulta-cianctel"`, `name: "Consulta Cianctel"`) as their primary identifier instead of random UUIDs.
* **Automatic Upsert on Import / Sync:**
  * When importing or syncing any JSON artifact into a workspace/project where an item with the same name-ID already exists, LPost **updates the existing record in place** (default behavior) instead of creating duplicates.
  * Optional UI toggle during import: *Update existing (default)* vs. *Import as copy (suffix `-copy`)*.
  * Within a single project scope, API/Flow/Stress/Environment names are unique keys; project names are unique keys at the workspace/user level.

### 5.2 Portable JSON Artifacts
Every unit in LPost supports **1-click Export to JSON** (file download or copy to clipboard) and **Import from JSON** (file upload or paste raw JSON) — and these exact same JSON contracts serve as the synchronization payload stored inside the user's Cloud Drive folder:

* **Full Project Bundle (`kind: "lpost.project"`, `schemaVersion: 1`):** Exports the complete project (`id` = project name), base URL profiles / environments, project variables, all APIs, form definitions, QA automated flows, and stress profiles in a single portable JSON file.
* **Single API Definition (`kind: "lpost.api"`, `schemaVersion: 1`):** Exports the API (`id` = API name), HTTP method, relative path / URL template (`{{baseUrl}}/...`), params, headers, OAuth2 / JWT auth config, raw body, **JSON Form Definition schema** (including advanced field generators), and expected response assertions.
* **QA Automated Flow (`kind: "lpost.flow"`, `schemaVersion: 1`):** Exports the flow (`id` = flow name), visual blocks, linked API references (matched by API name-ID), variable extractors (`cianctel`), `if/else` conditions, input parameters, and batch scenario table. *(Option to bundle embedded API definitions so missing APIs are auto-upserted on import).*
* **Stress & Device Pool Profile (`kind: "lpost.stress"`, `schemaVersion: 1`):** Exports stress profile (`id` = profile name), target API/flow name-ID, concurrency settings, allocation strategy, and device/variable dataset.
* **Execution / History Snapshot (`kind: "lpost.run"`, `schemaVersion: 1`):** Exports a resolved request (including resolved base URL) + response + trace log entry so bugs can be shared with teammates or fed directly to AI agents.
* **Cloud Sync Manifest (`kind: "lpost.sync.manifest"`, `schemaVersion: 1`):** Lightweight workspace index written to the user's selected Cloud Drive folder tracking project bundle revisions (`updatedAt`), content hashes, and soft-delete tombstones (`deletedAt`) for deterministic bidirectional sync.
* **Postman v2.1 Import Adapter (Phase 2+):** Best-effort importer to convert standard Postman Collection v2.1 JSON files into LPost name-keyed project/API structures.

---

## 6. Mandatory Guidelines for AI Agents Working on LPost

Any AI agent implementing, debugging, or extending a phase **MUST** follow these rules:

### 6.1 Code & Architecture Rules
1. **Enforce MVC Readability & Layer Separation:** Follow the `models / views / controllers / services / repositories` organization across Go, Vue, and Android. Never mix raw SQL into views/controllers or business logic inside UI components.
2. **Enforce Ownership & Date Headers + Clean Human Comments:** Every file, class/struct, and function must state `Owner: Liliana Roksanne Diaz Maldonado` and `Modified: YYYY-MM-DD`, using concise, authentic technical comments—never AI-narrated filler comments.
3. **CLI / Headless Parity:** Every core capability introduced in a phase must also be invocable via CLI flags/subcommands using human-readable name-IDs (e.g., `lpost run ...`, `lpost flow ...`, `lpost stress ...`, `lpost db-prompt ...`, `lpost sync ...`, `lpost server ...`, `lpost import ...`, `lpost export ...`) outputting structured JSON.
4. **Strict Lazy Loading:** Never preload inactive project tabs into memory. Only the currently selected project tab hydrates its base URL environments, API list, form definitions, and active state from local SQLite.
5. **No Hardcoded UI Strings:** All labels, buttons, statuses, and errors in Vue must use i18n keys resolved from host OS locale detection (with fallback to `en`/`es`).
6. **Follow the Canonical Theme Tokens:** Never introduce glaring `#FFFFFF` backgrounds or off-brand color schemes; use the shared CSS/theme variables defined in Section 3 across Vue, console scripts, and Android.
7. **Structured Debug Logs & Failure Snapshots:** Every execution (API call, workflow step, load test, local Server API request, Cloud Drive sync cycle) must emit structured JSON logs and save reproducible failure snapshots (`lpost.run` JSON).

### 6.2 Mandatory Phase Handover Protocol (Agent Documentation Rule)
Before concluding work on **any phase**, the executing agent **MUST** write/update a handover document at `docs/phases/PHASE_<N>_HANDOVER.md` containing:
1. **Completed Scope:** Exact checklist of features implemented in the phase.
2. **Files Created / Modified:** Summary of key Go packages, Vue MVC modules, SQLite migrations, `run.bat`/`run.sh` updates, or Android classes touched.
3. **Database / JSON Schema Changes:** Exact SQLite DDL statements and versioned `lpost.*` JSON contract structures introduced.
4. **Verification & Test Commands:** Exact CLI commands, unit tests, and manual/headless checks executed to prove the phase works.
5. **Known Limitations / Technical Debt:** Anything intentionally deferred to later phases.
6. **Next-Phase Entry Notes:** Interfaces, hooks, or extension points prepared for Phase `N + 1`.

---

## 7. Phased Implementation Plan

---

### Phase 1: Global Smart Runner (`run.bat`/`run.sh`), MVC Desktop Shell, OS Locale, Project Tabs & Base URL Combobox *(Completed)*
**Goal:** Deliver the unified global `run.bat` (Windows) and `run.sh` (Linux) orchestrator, smart dependency checks/installs, change-detection auto-recompilation, AES-encrypted local config, MVC-structured Vue 3 + Go desktop shell in the Light Cyberpunk Console theme (`#F6F3F6` + `#EB5E9B`), OS language detection, top project tabs, user-defined editable Base URL combobox, lazy loading, project JSON upsert, and `LICENSE` crediting **Liliana Roksanne Diaz Maldonado**.

* **Agent Handover:** `docs/phases/PHASE_1_HANDOVER.md`.

---

### Phase 2: API Requests, 3-Way Form/JSON Editor, OAuth2 & JWT Auth, Assertions, History & API JSON Portability *(Completed)*
**Goal:** Enable full API definition (keyed by API name and composed with the active Base URL combobox), execution, OAuth2 and JWT authentication, expected response validation, execution history, and name-based upsert JSON import/export of APIs, schemas, and run snapshots, plus Postman v2.1 import.

* **Agent Handover:** `docs/phases/PHASE_2_HANDOVER.md`.

---

### Phase 3: QA Automated Flows (`FLUJO AUTOMATIZADO QA`), Parameterized Runs, UX Polish & DB Prompt Assistant *(Completed)*
**Goal:** Allow users to chain existing project APIs visually using template-based blocks, variable extraction, conditional logic (`If / Else`), single-parameter & base URL overrides, batch scenario runs, AI prompt generation for database schemas and data loading, plus advanced JSON field generators (`Random`, `Timestamp/RRN`, `Sequential`, `Device Model`, `Device Serial`, `Enum`), syntax-highlighted Raw JSON editor, Linux-terminal sending overlay, Copy/Paste API without history, Send Fields to another API, collapsible folders + folder combobox, validation pop-ups, delete confirmations, and continuous auto-save + UI state persistence.

* **Agent Handover:** `docs/phases/PHASE_3_HANDOVER.md`.

---

### Phase 4: Concurrent Load & Stress Testing (`PRUEBAS DE ESTRÉS`) with Dynamic Device Variables *(Completed)*
**Goal:** Execute high-concurrency stress tests in Go against the selected Base URL environment targeting either a single API or a full QA Automated Flow while dynamically rotating/injecting device identifiers (`Round-Robin`, `Random`, `Unique`) into JSON request payloads, streaming live RPS/P95/P99 metrics to Vue SVG charts, with `lpost.stress` JSON portability and CLI parity.

* **Agent Handover:** `docs/phases/PHASE_4_HANDOVER.md`.

---

### Phase 5: User-Owned Cloud Drive Sync (Google Drive First, Pluggable Dropbox & OneDrive) & Local JWT Server API
**Goal:** Eliminate any requirement for a self-hosted custom web/PHP server by synchronizing LPost workspaces directly to a **user-chosen folder in their own Cloud Drive**—launching with full **Google Drive** login, folder browser/picker, and bidirectional workspace backup/sync, architected cleanly behind a provider interface ready for **Dropbox** and **OneDrive**—alongside the optional **Local JWT Server API** (`lpost server`).

#### Requirements
* **Pluggable Cloud Drive Provider Architecture (`internal/services/cloudsync/`):**
  * Defines a clean, provider-agnostic `CloudDriveProvider` interface (`ProviderID`, `AuthStatus`, `StartOAuthLogin`, `Disconnect`, `ListFolders`, `CreateFolder`, `ReadFile`, `WriteFile`, `DeleteFile`) so **Google Drive** (Phase 5 initial target), **Dropbox** (planned adapter), and **OneDrive** (planned adapter) share the exact same sync engine and UI flows.
  * Provider selector in the desktop **Cloud Backup & Sync** modal/panel shows **Google Drive** active and clearly lists **Dropbox** & **OneDrive** as upcoming pluggable providers.
* **Google Drive Authentication & Folder Selection (Initial Phase 5 Provider):**
  * **OAuth 2.0 PKCE + Local Loopback Login:** Opens the user's system browser for standard Google sign-in (least-privilege Drive scope so LPost accesses the chosen workspace folder cleanly), receives the callback on a temporary `127.0.0.1` loopback listener, and stores OAuth access/refresh tokens encrypted on disk with the local **AES-256-GCM** key (`config.enc`). Automatic token refresh before expiry.
  * **Drive Folder Picker & Creator:** After signing in, the user can browse their Google Drive folder hierarchy, navigate into subfolders, search/refresh folders, create a new folder (e.g., `LPost-Backup`), and select the exact target folder where their workspace will live (`folderId` + `folderPath`).
  * **Account Management:** Displays connected Google account email/avatar badge, active folder path, manual **Sync Now** / **Push** / **Pull** actions, change-folder action, and **Sign Out / Disconnect** (revoking/clearing local tokens without deleting local SQLite data).
* **Workspace Sync Format & Deterministic Conflict Resolution:**
  * **Local-First Execution:** Desktop always reads/writes local SQLite first—working 100% offline without interruption.
  * **Human-Readable Portable Folder Structure inside the Chosen Cloud Drive Folder:**
    * `lpost-manifest.json` (`kind: "lpost.sync.manifest"`, `schemaVersion: 1`) tracking project `updatedAt` timestamps, SHA-256 hashes, and soft-delete tombstones (`deletedAt`).
    * `projects/<project-name-id>.lpost.project.json` storing each project's full portable bundle (environments/base URLs, APIs, schemas, advanced field rules, QA automated flows, and stress profiles) using deterministic name-ID upsert.
  * **Secret Protection Option:** User-configurable toggle to either **encrypt sensitive credentials/tokens** with a user passphrase/AES envelope before uploading to Drive or **scrub secrets** on cloud backup.
  * **Background & On-Demand Sync Worker (Go):** Pushes pending local changes (`pending_sync`) and pulls newer remote updates when online, retrying safely on transient network failures without blocking the UI.
  * **Subtle Status Indicator in Desktop Header:** Displays *Synced*, *Syncing*, *Offline / Pending*, *Not Connected*, or *Error* in the Light Cyberpunk Console palette.
* **Local JWT Server API (Optional Local Automation Endpoint — `lpost server`):**
  * Runs locally on the configured host/port using the AES-decrypted local configuration and signing key.
  * Implements **JWT authentication** (`POST /auth/login` issuing signed JWTs and middleware validating `Authorization: Bearer <token>` on protected endpoints) so external local tools or scripts can invoke LPost projects/APIs/flows/stress runs securely.
* **CLI Parity:**
  * `lpost sync status`
  * `lpost sync login --provider google-drive`
  * `lpost sync folders [--parent <folder-id>]`
  * `lpost sync select-folder --id <folder-id>`
  * `lpost sync now` / `lpost sync push` / `lpost sync pull`
  * `lpost sync disconnect`
  * `lpost server --port <port>`
* **Agent Handover:** Produce `docs/phases/PHASE_5_HANDOVER.md`.

---

### Phase 6: Android Companion App via Android Studio (Post-Desktop Stabilization)
**Goal:** Deliver an Android client for LPost **only after the desktop version and Cloud Drive sync are solid**, built and generated with **Android Studio** using a clean MVC-style package layout and styled with the exact same **Light Cyberpunk Console** palette (`#F6F3F6` soft off-white + `#EB5E9B` hot pink), enabling on-the-go API inspection, quick runs, parameter overrides, and synchronization directly against the **same user-chosen Cloud Drive folder** (starting with Google Drive, plus future Dropbox/OneDrive support).

#### Requirements
* **Desktop-First Gate & Android Studio Workflow:** Explicitly scheduled **after** Phases 1–5 are stable on desktop, and structured as an **Android Studio** project with clean `model/`, `view/`, `controller/`, and `service/` packages so it is built and generated directly with **Android Studio**.
* **Unified Visual Identity & Credits:** Uses the same Light Cyberpunk Console design system (`LPOST // AUTH`, `LPOST // WORKSPACE`, `#F6F3F6` soft off-white surfaces, `#EB5E9B` hot-pink actions, monospace technical inputs) and credits **Liliana Roksanne Diaz Maldonado**.
* **Shared Contracts & Cloud Drive Sync:** Reads and writes the exact same `lpost.sync.manifest` and `projects/<project-name-id>.lpost.project.json` files inside the user's chosen Google Drive folder (with pluggable Dropbox/OneDrive support), using deterministic name-ID upsert.
* **Core Mobile Capabilities:** Sign in to Cloud Drive & select the synced LPost folder, browse synced/local projects and APIs, switch base URL / environment variants, execute requests or parameterized QA flows (e.g., quick override of a parameter like `cianctel`), and view responses/history.
* **Agent Handover:** Produce `docs/phases/PHASE_6_HANDOVER.md`.

---

## 8. Non-Functional & Security Baseline Across All Phases

* **Cross-Platform Builds:** Verified builds for Windows (`.exe` + global `run.bat`) and Linux binaries (global `run.sh`) delivered right from **Phase 1**, followed by Android generated in **Android Studio** once desktop and Cloud Drive sync are mature.
* **Security & Privacy:** Auto-generated local AES-256-GCM key + encrypted local config & OAuth refresh tokens, OAuth 2.0 PKCE for Cloud Drive login, optional secret scrubbing or encrypted credential envelope for cloud backups, JWT signature validation for local Server API, parameterized SQL queries in Go, and zero third-party middleman server storing user data (everything lives locally and in the user's own Drive/Dropbox/OneDrive).
* **Predictable MVC-Inspired Repository Layout:**
  ```text
  lpost/
  ├── LICENSE                    # Mandatory license & credits to Liliana Roksanne Diaz Maldonado
  ├── README.md                  # Project overview & status
  ├── REQUIREMENTS.md            # Phased requirements & agent guidelines
  ├── run.bat                    # [Phase 1] Global Windows smart runner (checks deps, recompiles on change, launches app)
  ├── run.sh                     # [Phase 1] Global Linux smart runner (checks deps, recompiles on change, launches app)
  ├── docs/phases/               # Mandatory PHASE_<N>_HANDOVER.md files
  ├── main.go                    # Wails GUI + Local JWT Server API + CLI entrypoint
  ├── internal/                  # Clean Go architecture
  │   ├── models/                # Domain entities, SQLite schemas, sync manifests, lpost.* JSON contracts
  │   ├── controllers/           # Wails bindings, CLI commands, local JWT Server API handlers
  │   ├── services/              # Runner, OAuth2/JWT, AES crypto, flow engine, stress engine, db-prompt, i18n
  │   │   └── cloudsync/         # [Phase 5] Pluggable CloudDriveProvider (Google Drive first; Dropbox & OneDrive adapters)
  │   └── repositories/          # Parameterized SQLite persistence
  ├── frontend/                  # Vue 3 + TypeScript + Vite (MVC-structured)
  │   └── src/
  │       ├── models/            # Typed models & JSON schema definitions
  │       ├── views/             # Workspace, QA Flow, Stress Testing, DB Prompt & Cloud Sync views
  │       ├── components/        # Reusable UI widgets (incl. Cloud Drive Folder Picker)
  │       ├── controllers/       # State & action controllers (Pinia)
  │       ├── services/          # Wails bridge, i18n, theme tokens
  │       └── locales/           # en.json, es.json
  └── android/                   # Android Studio project (Phase 6: model/, view/, controller/, service/)
  ```
