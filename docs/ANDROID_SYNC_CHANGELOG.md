<!--
  Desktop-to-Android Parity & Porting Changelog for LPost
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
# LPost — Registro de Cambios Desktop → Android (`ANDROID_SYNC_CHANGELOG.md`)

**Autora y Propietaria Única:** **Liliana Roksanne Diaz Maldonado**  
**Última actualización:** `2026-12-01`  
**Propósito:** Documentar de forma exacta y accionable **todos los cambios agregados en Desktop (`C:\Git\lpost`) desde la creación inicial de `androidapp/`**, para portarlos 1-a-1 a Kotlin / Jetpack Compose sin perder contratos JSON ni paridad de UX.

---

## Resumen Ejecutivo de Cambios Pendientes por Portar a Android

| # | Cambio / Funcionalidad | Prioridad | Impacto en Contrato JSON / Almacenamiento | Destino en `androidapp/` |
|---|---|---|---|---|
| 1 | **Detección y Resolución Interactiva de Conflictos en Drive (3-way SHA-256)** | **ALTA (Crítico PC↔Android)** | Agrega `syncedHashes: Map<String, String>` en config local y `SyncConflict` en resultado de sync. Compatible con `lpost-manifest.json` actual (`sha256` + `updatedAt`). | `LocalWorkspaceStore.kt`, `WorkspaceController.kt`, `CloudSettingsScreen.kt`, `LPostApp.kt` |
| 2 | **Modo Claro / Modo Oscuro (`Light` / `Dark`) persistente** | **ALTA** | Nuevo campo `themeMode: "light" | "dark"` en preferencias locales. | `LPostTheme.kt`, `LPostModels.kt`, `WorkspaceController.kt`, `LPostApp.kt`, `CloudSettingsScreen.kt` |
| 3 | **Consola de carga de peticiones clara/adaptable al tema** | **MEDIA** | Sin cambio de datos (solo estilos UI). | `ApiWorkbenchScreen.kt`, `QaFlowScreen.kt`, `LPostTheme.kt` |
| 4 | **Eliminación de carpetas de APIs con pop-up de confirmación** | **ALTA** | Soft-delete de todas las APIs donde `api.folder.trim() == folderName` + limpieza de orden/estado colapsado. | `WorkspaceController.kt`, `ApiWorkbenchScreen.kt` |
| 5 | **Menú `⚙` expandible por API (en lugar de botones apretados)** | **MEDIA** | Sin cambio de datos (solo UI en lista de APIs). | `ApiWorkbenchScreen.kt` |
| 6 | **Sección exclusiva de Importar Flujo QA (JSON `lpost.flow` v1)** | **ALTA** | Usa contrato `lpost.flow` v1 (`kind`, `schemaVersion`, `flow`, `embeddedApis`). Permite cargar `.lpost.flow.json` (SAF) o pegar JSON + botón ejemplo. | `LPostModels.kt`, `LocalWorkspaceStore.kt`, `WorkspaceController.kt`, `QaFlowScreen.kt` |
| 7 | **Generador de Prompt para Agente IA de Flujos QA** | **ALTA** | Genera texto Markdown con `projectId`, `effectiveBaseUrl`, catálogo real de APIs (`apiId`, `method`, `path`, `rawBody`, `schema`) y esquema `lpost.flow` v1 + botón Copiar/Compartir. | `QaFlowScreen.kt`, `WorkspaceController.kt` |
| 8 | **Botones contextuales `?` de ayuda con ejemplos en pop-up** | **MEDIA** | Solo strings localizados (`es`/`en`) + `AlertDialog` reutilizable `HelpTipButton`. | `LPostTheme.kt` / `HelpTipButton.kt`, `QaFlowScreen.kt`, `CloudSettingsScreen.kt` |
| 9 | **Color personalizado y aleatorizador (`🎲`) por etiqueta de parámetro (`SchemaFieldDef.labelColor`)** | **MEDIA** | Agrega campo opcional `labelColor: String = ""` en `SchemaFieldDef` (persistente en JSON/Drive). Colorea etiqueta + borde izquierdo en Formulario e incluye botón `🎲 Aleatorizar Colores` sin repetir consecutivos. | `LPostModels.kt`, `ApiWorkbenchScreen.kt` |
| 10 | **Buscador rápido de parámetros en Formulario, JSON Crudo y Definición JSON** | **ALTA** | Sin cambio de datos; agrega botón `🔍 Buscar` para filtrar campos en Formulario/Esquema y buscar/resaltar coincidencias en JSON Crudo. | `ApiWorkbenchScreen.kt` |
| 11 | **Paridad HTTP Postman (`Content-Type: application/json`, `Accept: */*`, `User-Agent`) + Consola inferior HTTP Wire Log** | **ALTA** | Auto-inyecta `Content-Type: application/json` cuando el body es JSON y no está en headers; guarda log en sesión con request/response reales + Copiar cURL + alertas de diagnóstico. | `HttpRunnerService.kt`, `WorkspaceController.kt`, `LPostApp.kt` |
| 12 | **Paneles redimensionables con divisores arrastrables** | **SOLO DESKTOP / TABLET** | En teléfono vertical no se requiere; opcional en tablets Android (modo paisaje ≥ 840dp). | Opcional (`LPostApp.kt` tablet layout) |

---

## Detalle Técnico y Guía de Portabilidad por Cambio

### 1. Sincronización en la Nube con Detección y Resolución de Conflictos (PC ↔ Android)
- **Referencia Desktop:**
  - Go Models: [`internal/models/cloudsync_models.go`](file:///C:/Git/lpost/internal/models/cloudsync_models.go)
  - Go Engine: [`internal/services/cloud_sync_service.go`](file:///C:/Git/lpost/internal/services/cloud_sync_service.go) (`SyncWithResolutions`, `decideSyncActionWithConflict`)
  - Vue Modal: [`frontend/src/components/SyncConflictModal.vue`](file:///C:/Git/lpost/frontend/src/components/SyncConflictModal.vue)
- **Regla de negocio (3-way diff):**
  1. Guardar localmente `syncedHashes: MutableMap<String, String>` (`projectId -> sha256`) tras cada subida/descarga exitosa.
  2. Al sincronizar (`sync`):
     - Calcular SHA-256 del bundle local (`lpost.project` JSON) y compararlo contra `manifest.projects[id].sha256` y `syncedHashes[id]`.
     - Si `localHash == remoteHash` → `noop` (sin conflicto).
     - Si **solo** cambió local → subir automáticamente (`upload`).
     - Si **solo** cambió nube → descargar automáticamente (`download`).
     - Si **ambos lados cambiaron** (o uno eliminó mientras el otro editó, o primera sincronización con contenidos distintos) → **NO sobrescribir**; agregar a `conflicts: List<SyncConflict>` y mostrar modal preguntando por proyecto:
       - `⬇ DESCARGAR DE LA NUBE ("remote")`
       - `⬆ SUBIR MIS CAMBIOS LOCALES ("local")`
- **Contrato Kotlin sugerido (`LPostModels.kt`):**
  ```kotlin
  data class SyncConflict(
      val projectId: String,
      val projectName: String,
      val localUpdatedAt: String,
      val remoteUpdatedAt: String,
      val localDeleted: Boolean = false,
      val remoteDeleted: Boolean = false,
      val reason: String // "both_modified" | "local_modified_remote_deleted" | "remote_modified_local_deleted"
  )
  ```

---

### 2. Modo Claro (`Light`) y Modo Oscuro (`Dark`) + Consola de Carga Blanca/Adaptable
- **Referencia Desktop:**
  - Tokens CSS: [`frontend/src/styles/theme.css`](file:///C:/Git/lpost/frontend/src/styles/theme.css) (`:root` y `[data-theme="dark"]`)
  - Consola de carga adaptable: [`frontend/src/components/TerminalSpinnerOverlay.vue`](file:///C:/Git/lpost/frontend/src/components/TerminalSpinnerOverlay.vue)
  - Toggle en barra superior y Configuración: [`ProjectTabBar.vue`](file:///C:/Git/lpost/frontend/src/components/ProjectTabBar.vue), [`SettingsHubView.vue`](file:///C:/Git/lpost/frontend/src/views/SettingsHubView.vue)
- **Paleta oficial a replicar en `LPostTheme.kt`:**
  - **Light Mode (Default):**
    - `canvas = #F6F3F6`, `surface = #EFEAEF`, `surfaceElevated = #FAF8FA`, `border = #D6CAD3`
    - `accent = #EB5E9B`, `accentHover = #D94686`, `accentMuted = #9E3B6B`
    - `text = #1E161B`, `textMuted = #6E5D68`
    - `selectedBg = #DFD8DE`, `selectedBorder = #B4A5B1`, `selectedText = #2E232B`
  - **Dark Mode:**
    - `canvas = #161116`, `surface = #211A21`, `surfaceElevated = #2A212A`, `border = #463745`
    - `accent = #EB5E9B`, `accentHover = #F273AB`, `accentMuted = #F396BE`
    - `text = #F4ECF2`, `textMuted = #B6A4B2`
    - `selectedBg = #3D313C`, `selectedBorder = #6F5B6D`, `selectedText = #F4ECF2`
    - `success = #34D399`, `warning = #FBBF24`, `error = #FB7185`
- **Overlay de carga al enviar petición:**
  - Usar `surfaceElevated` (blanco `#FAF8FA` en Light, `#2A212A` en Dark) con borde `accent` (`#EB5E9B`) y texto `text` — nunca negro fijo en Light Mode.
- **Persistencia:** Guardar `themeMode: "light" | "dark"` en `SharedPreferences` / estado local y exponer botón `☀️ / 🌙` en el TopBar y en `CloudSettingsScreen.kt`.

---

### 3. Eliminación de Carpetas de APIs con Pop-up + Menú `⚙` Expandible por API
- **Referencia Desktop:**
  - UI Sidebar: [`frontend/src/components/ApiSidebar.vue`](file:///C:/Git/lpost/frontend/src/components/ApiSidebar.vue) (`confirmDeleteFolder`, `openToolsApiId`)
  - Store: [`frontend/src/controllers/workspaceStore.ts`](file:///C:/Git/lpost/frontend/src/controllers/workspaceStore.ts) (`deleteFolder`)
- **Portado a Android (`ApiWorkbenchScreen.kt` + `WorkspaceController.kt`):**
  1. En cada encabezado de carpeta con nombre (excepto `RAÍZ`), mostrar ícono `×` / `Icons.Default.Delete`.
  2. Al tocarlo, abrir `AlertDialog`: *"¿Realmente deseas eliminar la carpeta '{name}' junto con sus {count} API(s)?"*.
  3. Al confirmar, eliminar todas las APIs del proyecto con `api.folder.trim() == folderName` y persistir proyecto.
  4. En cada fila de API, reemplazar botones inline apretados por un botón `⚙` que despliega un `Row` / `FlowRow` expandible debajo del ítem con: `Copiar`, `Duplicar`, `Renombrar`, `Eliminar` (así el nombre completo de la API siempre se lee bien en vertical).

---

### 4. Flujos Automatizados QA: Importación Exclusiva JSON + Prompt IA Agente + Ayudas `?`
- **Referencia Desktop:**
  - Importador dedicado: [`frontend/src/components/FlowJsonImportModal.vue`](file:///C:/Git/lpost/frontend/src/components/FlowJsonImportModal.vue)
  - Generador Prompt IA: [`frontend/src/components/FlowAiPromptModal.vue`](file:///C:/Git/lpost/frontend/src/components/FlowAiPromptModal.vue)
  - Botón `?` reutilizable: [`frontend/src/components/HelpTipButton.vue`](file:///C:/Git/lpost/frontend/src/components/HelpTipButton.vue)
  - Vista QA Flows: [`frontend/src/views/FlowBuilderView.vue`](file:///C:/Git/lpost/frontend/src/views/FlowBuilderView.vue)
  - Textos con ejemplos: [`frontend/src/locales/es.json`](file:///C:/Git/lpost/frontend/src/locales/es.json) y [`en.json`](file:///C:/Git/lpost/frontend/src/locales/en.json) (`flows.help.*`, `flows.import*`, `flows.aiPrompt*`)
- **Portado a Android (`QaFlowScreen.kt` + `WorkspaceController.kt`):**
  1. Agregar barra superior en `QaFlowScreen.kt` con dos botones dedicados:
     - **`📥 Importar JSON QA`**: abre sheet/dialog exclusivo para `lpost.flow` v1 con selector de archivo SAF (`OpenDocument("application/json")`), caja para pegar JSON, botón **"Cargar Ejemplo JSON"** y selector `Actualizar existente` / `Importar como copia`.
     - **`🤖 Prompt IA Flujo`**: abre sheet/dialog donde el usuario describe el escenario QA, elige qué APIs incluir y genera el prompt Markdown con `projectId`, `baseUrl`, catálogo real de APIs (`apiId`, `method`, `path`, `rawBody`, `schema`) y el esquema exacto `lpost.flow` v1 + botón **Copiar al portapapeles** y **Compartir (`Intent.ACTION_SEND`)**.
  2. Agregar composable `HelpTipButton(title, body)` (botón circular `?` de `20.dp`) que abre un `AlertDialog` con explicación + ejemplo concreto en cada bloque de `QaFlowScreen.kt` (Resumen QA, Parámetros de entrada, Override de Ambiente, Bloque API, Overrides de Campos, Extractores JSONPath, Condición IF/ELSE, Escenarios por Lote, Traza) y en `CloudSettingsScreen.kt` (Sincronización y conflictos).

---

## Checklist Rápido para Aplicar en `C:\Git\lpost\androidapp`
- [ ] Actualizar `LPostTheme.kt` con paleta `Light` + `Dark` y `themeMode` persistente.
- [ ] Actualizar overlay de envío HTTP para usar `surfaceElevated` (claro en Light Mode).
- [ ] Agregar `SyncConflict` + `syncedHashes` en `LocalWorkspaceStore.kt` + `SyncConflictDialog` en `LPostApp.kt`.
- [ ] Agregar `deleteFolder(folderName)` con `AlertDialog` y menú `⚙` expandible por API en `ApiWorkbenchScreen.kt`.
- [ ] Agregar `FlowJsonImportDialog`, `FlowAiPromptDialog` y `HelpTipButton` en `QaFlowScreen.kt`.
- [ ] Agregar `labelColor: String = ""` en `SchemaFieldDef` (`LPostModels.kt`) con selector de color y botón `🔍 Buscar` en Formulario y JSON Crudo (`ApiWorkbenchScreen.kt`).
- [ ] Recompilar APK en Android Studio y probar sincronización bidireccional PC ↔ Android con conflicto inducido.
