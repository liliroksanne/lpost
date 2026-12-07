<!--
  LPost Phase 6 Handover Document (Full Desktop Parity Android App + Auto-Sync Drive + Compiled APK)
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Phase 6 Handover (Full Desktop-Parity Android App at `androidapp/`)

- **Project:** `LPost` (`0.6.1-phase6`)
- **Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**
- **Modified:** `2026-12-01`
- **Status:** **Phase 6 Completed & APK Compiled (`app-debug.apk`)**

---

## 1. Completed Scope (Desktop Parity on Android)

1. **Dynamic Light & Dark Cyberpunk Console Theme (`LPostTheme.kt`, `MainActivity.kt`):**
   - Full Rosa Polvo / Magenta Ciruela Light Mode (`#E8D9E2` / `#EFE3EA` / `#F8F2F5` / `#A90B6A`) + Dark Mode (`#181016` / `#231720` / `#2E1F2A` / `#C81D82`) persisted across launches with 1-tap `☀ / 🌙` switcher.
   - Collapsible `LPostGuideBanner` quick-start tutorial embedded in every screen (Dashboard, APIs, Flujos QA, Estrés, Config/Pools).
2. **Automatic Cloud Drive Sync + 3-Way SHA-256 Conflict Resolution (`LocalWorkspaceStore.kt`, `WorkspaceController.kt`, `LPostApp.kt`):**
   - Links directly to any Google Drive / OneDrive / local folder via Android SAF (`lpost-manifest.json` + `projects/<id>.lpost.project.json`).
   - Auto-syncs on app startup and after local edits (debounced 2.5s) when Auto-Sync is enabled, with a live top-bar sync indicator (`☁ ✓`, `☁ ↻`, `☁ ⚠`).
   - Detects bidirectional conflicts using 3-way SHA-256 hashes (`synced_hashes_json`) and prompts per project (`⬇ NUBE` vs `⬆ LOCAL`) without silently overwriting data.
   - Includes **Single-JSON Solution Export** and **Smart Merge / Inject into Active Project** (never deletes local teammate extras).
3. **Full API Workbench Parity (`ApiWorkbenchScreen.kt`, `HttpRunnerService.kt`):**
   - 5-tab portrait-first navigation with **Dashboard (`Stats`) first** and **APIs** open by default.
   - Collapsible Folders & APIs tree with instant search, folder deletion confirmation, **`🔀 Send folder to QA Flow`**, expandable `⚙` per-API tools (`Copy`, `Duplicate`, `Rename`, `Delete`), and `📥 Paste API`.
   - Clickable **`⚠️` QA Failure Warning Badges** on both Folders and APIs opening a diagnostic pop-up distinguishing **LPost config** vs **API Provider (5xx/429)** vs **Network** with 1-tap jump to the API or failing QA Flow.
   - Project **Variants** strip with notes & color accents, **Variable Pools** (List + Generators including **EMV Data TLV approved sale `9F26`..`5F34`**, RRN, formatted dates, random, device serial/model, auto-bind by name, 1-tap propagate, soft-delete & restore).
   - Smart Auth TTL caching (1h default / `expires_in` / JWT `exp`) + automatic retry on `HTTP 401`, Postman parity headers, collapsible nested Form sections with `labelColor` + color randomizer, Assertions editor, **Ticket/Voucher** response view, **Wire Log / Share cURL**, and scoped execution history.
4. **QA Automated Flows (`QaFlowScreen.kt`):**
   - Persistent top **Last Run status + date/time** banner, **Summary & History** tab with KPIs, **Most-Failing APIs ranking**, and clickable historical run traces.
   - Downstream-only `pool_update` blocks, `api` blocks with overrides & extractors, `condition` branching (`eq/neq/contains/gt/lt/jump`), JSON `lpost.flow` import, and **AI Agent Prompt** generator.
5. **Concurrent Stress Testing (`StressTestScreen.kt`):**
   - Coroutine-based parallel Virtual Users targeting QA Flows with isolated per-VU Pool contexts, 4 quick presets (**Mínimo / Medio / Máximo / Ultra**), live **Stopwatch (`⏱ MM:SS.d`)**, performance grade (`EXCELENTE / BUENO / MALO / PÉSIMO`), persisted history, and **Excel/CSV report sharing**.
6. **DB Prompt IA (`CloudSettingsScreen.kt`):**
   - Generates SQL schema + seed data prompts for SQLite, PostgreSQL, SQL Server, and MySQL directly from project APIs.

---

## 2. Key Files Updated / Added (`C:\Git\lpost\androidapp\`)

- `app/build.gradle.kts` (`versionCode = 2`, `versionName = "0.6.1-phase6"`)
- `app/src/main/java/com/lpost/android/MainActivity.kt`
- `app/src/main/java/com/lpost/android/model/LPostModels.kt`
- `app/src/main/java/com/lpost/android/service/LocalWorkspaceStore.kt`
- `app/src/main/java/com/lpost/android/service/HttpRunnerService.kt`
- `app/src/main/java/com/lpost/android/controller/WorkspaceController.kt`
- `app/src/main/java/com/lpost/android/view/LPostApp.kt`
- `app/src/main/java/com/lpost/android/view/theme/LPostTheme.kt`
- `app/src/main/java/com/lpost/android/view/screens/DashboardScreen.kt`
- `app/src/main/java/com/lpost/android/view/screens/ApiWorkbenchScreen.kt`
- `app/src/main/java/com/lpost/android/view/screens/QaFlowScreen.kt`
- `app/src/main/java/com/lpost/android/view/screens/StressTestScreen.kt` *(new)*
- `app/src/main/java/com/lpost/android/view/screens/CloudSettingsScreen.kt`
- `app/src/main/res/values/strings.xml` & `app/src/main/res/values-es/strings.xml`

---

## 3. Verification

- Compiled directly with Gradle 8.9 (`assembleDebug --offline --no-daemon`, JDK 21, Android SDK 35) producing `C:\Git\lpost\androidapp\app\build\outputs\apk\debug\app-debug.apk`.
- Verified wire compatibility of `lpost.project` v1, `lpost.flow` v1, `lpost-manifest.json` (with SHA-256), `variants`, `pools`, `poolUpdates`, `responseView`, and `stressProfiles` between Desktop (`C:\Git\lpost`) and Android (`C:\Git\lpost\androidapp`).
