<!--
  LPost Project README
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost

**Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**  
**License:** MIT License with Mandatory Attribution — see [LICENSE](./LICENSE)

**LPost** is a local-first cross-platform (**Windows** & **Linux**) API client, visual QA automated flow tool (**FLUJO AUTOMATIZADO QA**), AI database/seed prompt assistant, concurrent load/stress runner (**PRUEBAS DE ESTRÉS**), local JWT Server API, and **user-owned Cloud Drive synchronized workspace** (starting with **Google Drive** login & folder selection, architected to plug in **Dropbox** and **OneDrive**) styled in a unified **Light Cyberpunk Console** aesthetic (`#F6F3F6` soft off-white canvas + `#EB5E9B` hot-pink console accents + dark terminal monogram `L` logo).

---

## Project Status

| Phase | Scope | Status |
| :--- | :--- | :--- |
| **Phase 1** | Global Smart Runner (`run.bat`/`run.sh`), `LICENSE`, AES-256 local config, Wails + Vue 3 + Go MVC shell, OS locale detection (`en`/`es`), lazy-loaded project tabs, user-defined environments/Base URLs, `lpost.project` JSON upsert | Completed |
| **Phase 2** | Left API tree, `{{baseUrl}}` + relative path composition, 3-way synchronized editor (`Form View` / `Raw JSON` / `JSON Definition`), OAuth2 & JWT auth, response assertions, execution history + restore, `lpost.api`/`lpost.schema`/`lpost.run`, Postman v2.1 import | Completed |
| **Phase 3** | Visual block workflow canvas (**FLUJO AUTOMATIZADO QA** / `API` + `If/Else` blocks), JSONPath variable extraction/injection, quick overrides, CSV/JSON batch scenarios, AI DB & Seed Prompt Assistant, validation pop-ups, delete confirmations, auto-save & UI state persistence, Advanced JSON fields (`Random`, `Timestamp/RRN`, `Sequential`, `Device Model`, `Device Serial`, `Enum`), Raw JSON syntax highlighting, Linux-terminal request overlay, Copy/Paste API without history, Send Fields to another API, collapsible folders + folder combobox | Completed |
| **Phase 4** | Go concurrent load/stress runner (**PRUEBAS DE ESTRÉS**) targeting APIs or QA Automated Flows, dynamic device/dataset pools (`Round-Robin` / `Random` / `Unique`), OAuth2/JWT concurrency safety, live Wails metrics streaming + SVG chart, `lpost.stress` profiles & CLI parity | Completed |
| **Phase 5** | User-owned Cloud Drive workspace backup & bidirectional sync (**RESPALDO EN LA NUBE** — easy Desktop Cloud Folder `G:\Mi unidad\lpost` / OneDrive / Dropbox + direct Google Drive API OAuth2) + foolproof `configurar-nube.bat` wizard | Completed |
| **Phase 6** | Responsive Windows/Linux Desktop UI + Portrait-First Android Companion App in Android Studio (`androidapp/`) with Light Cyberpunk Console theme, Global Auth, QA Flows, Dashboard, MIDI tones, and Cloud folder sync | **Completed** |

---

## Quick Start

### Windows
```bat
run.bat
```
Optional flags:
- `run.bat --build` — Force full frontend + Go/Wails compilation without launching GUI.
- `run.bat --no-launch` — Smart incremental build only (skips compilation when no source files changed).
- `run.bat --dev` — Launch Wails hot-reload development mode.

### Linux
```bash
chmod +x run.sh
./run.sh
```

### Simple Binary Installation & Guided Cloud Setup (Windows & Linux)
- **Windows:** Run `install.bat` (installs to `%LOCALAPPDATA%\Programs\LPost`, adds `lpost` to your user `PATH`, and creates Start Menu + Desktop shortcuts without admin rights; uninstall cleanly anytime with `install.bat --uninstall`).
- **Linux:** Run `chmod +x install.sh && ./install.sh` (installs to `~/.local/bin/lpost` with an XDG desktop launcher; uninstall anytime with `./install.sh --uninstall`).
- **Foolproof Cloud Backup Wizard (`RESPALDO EN LA NUBE`):** Double-click `configurar-nube.bat` on Windows (or `./configurar-nube.sh` on Linux) for a step-by-step guided walkthrough that opens each Google Cloud screen automatically and configures your Google Drive backup in 2 minutes.

> **Local Data Persistence:** All projects, user-defined environments, APIs, schemas, workflows, history, and UI state persist automatically in your local user config directory (`%APPDATA%\LPost` on Windows, `~/.config/LPost` on Linux, or custom `LPOST_DATA_DIR`). Rebuilding with `run.bat` / `run.sh` never deletes local data.

---

## Key Capabilities Implemented So Far

- **Frameless Light Cyberpunk Console UI:** Native-style Windows titlebar (`Minimize`, `Maximize/Restore`, `Close`), pink Linux-console `L` monogram logo, soft off-white surfaces (`#F6F3F6`), hot-pink controls (`#EB5E9B`), automatic OS language detection (`en` / `es`), pop-up form validations, and delete confirmations.
- **Strict Lazy Loading & Auto-Save:** Only the active project tab hydrates from local storage; edits to APIs, workflows, active tabs, and collapsed folders auto-save continuously and survive restarts.
- **User-Defined Environments & Base URLs:** Create, rename, edit, switch, and delete custom environment names + Base URLs per project.
- **3-Way Synchronized Request Editor & Advanced JSON Fields:**
  - `Form View` ↔ `Raw JSON` (with live syntax highlighting for keys, strings, numbers, `{{variables}}`, and regex) ↔ `JSON Definition (Schema)`.
  - Per-field **Advanced Config Pop-Up**: `Random Numeric`, `Random Alphanumeric`, `Timestamp / RRN` (with max-digit constraint), `Sequential` auto-incrementing counter, `Device Model` (`Android-Model` / `IOS-Model` / `PC-Model`), `Device Serial` (length, charset, with/without hyphens), and user-defined `Enum` comboboxes.
  - Blocking Linux-terminal request overlay (`ENVIANDO ... ESPERE`) while executing API calls.
  - Copy/Paste complete API definitions **without history**, or send selected JSON field definitions (including advanced rules) directly to another API.
  - Collapsible API sidebar folders with existing-folder combobox when creating/editing APIs, plus **drag-and-drop reordering** for folders and APIs (including dragging APIs across folders).
- **MIDI UX Sound Feedback:** Built-in Web Audio MIDI synthesizer providing subtle musical feedback on clicks, sends, successes, errors, saves, and drag-and-drop placements, with a 1-click `🔊 MIDI` / `🔇 MIDI` toggle in the top bar.
- **API Analytics Dashboard (`DASHBOARD`):** Project-wide and per-API statistics aggregated from local execution history (total runs, approved vs. error counts, pass rate %, avg/min/max/P95 latency, SVG latency trend chart, HTTP status distribution, and per-API health table with 1-click jump to endpoint).
- **Project-Wide Global API Authentication & Per-API Auth:** Configure **`AUTENTICACIÓN GLOBAL APIS`** once per project (`OAuth2` cached per Base URL, `JWT Bearer` static/HS256/login auto-refresh, `Bearer`, `Basic`, `API Key`) right next to the Base URL bar so every API inherits it automatically, while individual APIs can still override it or opt out (`Sin Auth`). Plus response assertions and execution history restore.
- **QA Automated Flow (`FLUJO AUTOMATIZADO QA`) & AI DB Prompt Assistant:** Chain API blocks with `$.path` variable extractors, `If/Else` branching, single-run parameter/Base URL overrides, CSV/JSON batch scenarios, and copy-ready SQL/seed prompts for AI database agents.
- **Concurrent Stress Testing (`PRUEBAS DE ESTRÉS`):** Go goroutine load runner targeting APIs or QA Automated Flows with `Iterations` or `Duration` modes, dynamic device/dataset variable pools (`JSON` / `CSV` / newline) with `Round-Robin`, `Random`, or `Unique` strategies, thread-safe OAuth2/JWT token sharing, real-time RPS/P95/P99 streaming metrics + SVG chart, and `lpost.stress` JSON portability.
- **User-Owned Cloud Drive Backup (`CONFIGURAR DRIVE DE RESPALDO`) & Local JWT Server:** Pluggable Cloud Drive backup architecture starting with **Google Drive** (OAuth 2.0 PKCE browser sign-in, interactive Drive folder browser/creator, bidirectional local-first workspace sync using `lpost-manifest.json` + `projects/<id>.lpost.project.json`, optional secret scrubbing, background auto-sync, and live status badge) with **Dropbox** and **OneDrive** registered as pluggable upcoming adapters, plus optional `lpost server` HS256 JWT API.

---

## Headless CLI Parity

Every core capability runs headless from `build/bin/lpost.exe` (or `build/bin/lpost`) outputting structured JSON:

```powershell
# Version & mandatory owner attribution
.\build\bin\lpost.exe --version

# Projects & user-defined environments
.\build\bin\lpost.exe projects create --name "Pagos Core"
.\build\bin\lpost.exe env upsert --project pagos-core --name "QA" --base-url "https://qa.api.local" --activate

# API execution & JSON portability (upsert by name-ID)
.\build\bin\lpost.exe run --project pagos-core --api consulta-cianctel --env qa
.\build\bin\lpost.exe export --project pagos-core --api consulta-cianctel --scrub-secrets --out consulta.lpost.api.json
.\build\bin\lpost.exe import --project pagos-core --file consulta.lpost.api.json --mode upsert
.\build\bin\lpost.exe import-postman --file collection.json --project pagos-core

# QA Automated Flows, AI DB Prompt & Stress Testing
.\build\bin\lpost.exe flow --project pagos-core --flow flujo-pago --var cianctel=CN123 --base-url "https://qa.api.local"
.\build\bin\lpost.exe flow --project pagos-core --flow flujo-pago --vars-file scenarios.csv
.\build\bin\lpost.exe db-prompt --project pagos-core --dialect postgres --format sql --out db-prompt.md
.\build\bin\lpost.exe stress create --project pagos-core --name "Carga POS 20x" --target-type api --target consulta-cianctel
.\build\bin\lpost.exe stress run --project pagos-core --profile carga-pos-20x --concurrency 20 --iterations 100 --strategy round_robin --devices-file devices.csv
.\build\bin\lpost.exe stress export --project pagos-core --profile carga-pos-20x --out carga.lpost.stress.json

# Cloud Drive Backup Sync & Optional Local JWT Server
.\build\bin\lpost.exe sync status
.\build\bin\lpost.exe sync config --provider google-drive --client-id "<google-desktop-client-id>" --auto-sync=true
.\build\bin\lpost.exe sync login
.\build\bin\lpost.exe sync folders
.\build\bin\lpost.exe sync select-folder --id "<folder-id>" --name "LPost Respaldo"
.\build\bin\lpost.exe sync now
.\build\bin\lpost.exe server --port 8787
```

---

## Clean MVC Repository Layout

```text
lpost/
├── LICENSE                    # Mandatory license & credits to Liliana Roksanne Diaz Maldonado
├── README.md                  # Project overview & status
├── REQUIREMENTS.md            # Phased requirements & agent guidelines
├── run.bat / run.sh           # Global smart runners (Windows & Linux)
├── main.go                    # Dual Wails GUI + headless CLI entrypoint
├── docs/phases/               # Mandatory PHASE_<N>_HANDOVER.md records
├── internal/
│   ├── models/                # Domain entities, advanced schema rules, lpost.* contracts
│   ├── repositories/          # Parameterized SQLite persistence
│   ├── services/              # HTTP runner, OAuth2/JWT, AES-256, field generators, flows, stress, DB prompt, i18n
│   │   └── cloudsync/         # [Phase 5] Pluggable Cloud Drive sync (Google Drive first; Dropbox & OneDrive adapters)
│   └── controllers/           # Wails RPC bindings & CLI subcommands
├── frontend/src/
│   ├── models/                # TypeScript domain contracts
│   ├── views/                 # WorkspaceView, FlowBuilderView, StressTestView, DbPromptView
│   ├── components/            # ProjectTabBar, BaseUrlCombobox, ApiSidebar, RequestEditor, ResponseViewer, Modals
│   ├── controllers/           # Pinia workspaceStore (lazy loading, auto-save, dialogs, UI state)
│   ├── services/              # Wails bridge & i18n loader
│   ├── styles/                # Canonical Light Cyberpunk Console tokens
│   └── locales/               # en.json, es.json
└── androidapp/                # [Phase 6] Android Studio Companion App (model/, view/, controller/, service/)
```
