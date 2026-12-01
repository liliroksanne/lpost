<!--
  LPost Android Companion App README
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost Android Companion (`androidapp/`)

**Author & Sole Owner:** **Liliana Roksanne Diaz Maldonado**  
**Design System:** Light Cyberpunk Console (`#F6F3F6` soft off-white + `#EB5E9B` hot pink with white text + light-gray selected tabs) — portrait-first vertical mobile UX.

## How to Open & Build APK in Android Studio

1. Open **Android Studio** (Ladybug / Meerkat or newer).
2. Click **Open** and select `C:\Git\lpost\androidapp`.
3. Wait for Gradle Sync (downloads Compose BOM, OkHttp, and AndroidX DocumentFile automatically — Android Studio uses its bundled JDK 17/21 and Gradle 8.9).
4. Click **Run ▶** on a vertical phone emulator or USB Android device (Android 8.0+ / API 26+), or generate a shareable APK via **Build → Build Bundle(s) / APK(s) → Build APK(s)**.

## Clean MVC Package Structure (`com.lpost.android`)
- `model/` — `LPostModels.kt` (100% compatible with Desktop `lpost.project` v1 & `lpost-manifest.json` contracts).
- `service/` — `HttpRunnerService.kt` (OkHttp, Global Auth, OAuth2/JWT, advanced field generators, QA Flows), `LocalWorkspaceStore.kt` (Android SAF Cloud folder sync), `MidiFeedbackService.kt`.
- `controller/` — `WorkspaceController.kt` (Android `ViewModel` + Compose `StateFlow`).
- `view/` — `LPostTheme.kt`, `BootSplashScreen.kt`, `ApiWorkbenchScreen.kt`, `DashboardScreen.kt`, `QaFlowScreen.kt`, `CloudSettingsScreen.kt`, `LPostApp.kt`.

## Syncing With Your Desktop Workspace
1. On Desktop LPost, back up to your Google Drive / OneDrive / Dropbox folder (e.g. `G:\Mi unidad\lpost`).
2. On Android LPost, open **⚙ Config** → **Elegir Carpeta Nube (Drive / OneDrive / Local)** → pick that same `lpost` folder (or import any `.lpost.project.json` file directly).
3. Tap **Sincronizar y Respaldar Ahora** to load all your projects, environments, Global Auth, APIs, and QA Flows!

## Porting Latest Desktop Changes to Android
See [`docs/ANDROID_SYNC_CHANGELOG.md`](../docs/ANDROID_SYNC_CHANGELOG.md) for the complete technical changelog, JSON contracts, color tokens, and checklist to mirror the latest Desktop features into Android.
