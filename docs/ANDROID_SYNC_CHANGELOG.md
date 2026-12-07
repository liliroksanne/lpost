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
| 12 | **Secciones colapsables para JSONs anidados en Formulario + Ctrl+S multi-API** | **ALTA** | Agrupa `SchemaFieldDef` por prefijo de ruta (`emvData.*`, `customer.*`) en bloques colapsables; rastrea APIs con cambios pendientes (`dirtyApiDrafts`) para confirmación de guardado múltiple. | `ApiWorkbenchScreen.kt`, `WorkspaceController.kt` |
| 13 | **Vista Response `🧾 Ticket / Voucher` (labels colapsables) + Diseñador + Prompt IA estricto (`lpost.response.view` v1)** | **ALTA** | Agrega `responseView: ResponseViewDef?` en `APIDefinition` (`apis.response_view_json`) y contrato `lpost.response.view` v1 (`title`, `subtitle`, `fields[{path,label,section,labelColor,format,highlight,collapsible}]`). | `LPostModels.kt`, `ApiWorkbenchScreen.kt`, `LocalWorkspaceStore.kt` |
| 14 | **Menú contextual clic derecho (APIs y Carpetas) + Renombrar API/Carpeta en línea** | **ALTA** | En Android usar long-press (`combinedClickable`) en APIs y carpetas para abrir `DropdownMenu` (Renombrar, Copiar, Duplicar, Eliminar) y clic directo en el título de la API para renombrar. | `ApiWorkbenchScreen.kt`, `WorkspaceController.kt` |
| 15 | **Selección múltiple (`Shift+Clic` / `Ctrl+Clic`) y eliminación masiva de APIs y Carpetas** | **ALTA** | Permite seleccionar múltiples APIs o múltiples carpetas para eliminarlas en lote con confirmación (`deleteApis`, `deleteFolders`). En Android replicar con modo selección múltiple al mantener presionado + barra superior `Eliminar (N)`. | `ApiWorkbenchScreen.kt`, `WorkspaceController.kt` |
| 16 | **Variantes por proyecto (ej. Prosa, Openpay, EVO) en APIs, Flujos QA y Estrés, con Notas, reordenamiento arrastrando y combobox de desbordamiento** | **ALTA** | Agrega `variants: List<ProjectVariant>` (`projects.variants_json`) y `variant: String = ""` en `APIDefinition`, `FlowDefinition` y `StressProfile` (`apis.variant`, `flows.variant`, `stress_profiles.variant`). Incluye barra de Variantes con reordenamiento (`ReorderProjectVariants`), combobox cuando no caben, notas colapsables y clonación con remapeo de `apiId`/`targetId`. | `LPostModels.kt`, `LocalWorkspaceStore.kt`, `WorkspaceController.kt`, `ApiWorkbenchScreen.kt`, `QaFlowScreen.kt`, `StressTestScreen.kt` |
| 17 | **Historial de cambios y Deshacer (`Ctrl+Z`) por sección (Altas, Ediciones, Borrados) + Badge `AUTH [GLOBAL · TIPO]`** | **ALTA** | Registra snapshots reversibles en sesión para revertir altas, ediciones, borrados y movimientos en APIs/Flujos/Estrés/Variantes; además muestra `[GLOBAL · OAUTH2]` (en vez de `[NONE]`) cuando una API hereda el Auth Global del proyecto. | `WorkspaceController.kt`, `ApiWorkbenchScreen.kt`, `LPostApp.kt` |
| 18 | **Pools de Variables (Globales o Locales a Variante) + Propagación masiva a APIs + Aviso en JSON Crudo** | **ALTA** | Agrega `pools: List<VariablePool>` (`projects.pools_json`) y `SchemaFieldAdvanced.mode = "pool"` + `poolId`. Inyecta `activeValue` automáticamente al enviar, propaga en 1 clic a todas las APIs consumidoras y muestra aviso bloqueado en JSON Crudo. Compatible con `lpost.project` y Drive Sync. | `LPostModels.kt`, `LocalWorkspaceStore.kt`, `WorkspaceController.kt`, `HttpRunnerService.kt`, `ApiWorkbenchScreen.kt` |
| 19 | **Aserción Inteligente desde selección en JSON de Respuesta + Historial de ejecuciones aislado por API / Variante** | **ALTA** | Seleccionar texto en el JSON de respuesta abre pop-up con JSONPath y vista previa en vivo (`✓ PASARÍA`); el historial filtra por `Esta API` / `Esta Variante` / `Todo` y limpiar historial solo borra el alcance activo sin tocar otras variantes. | `ApiWorkbenchScreen.kt`, `WorkspaceController.kt` |
| 20 | **Menú contextual universal en inputs (Cortar/Copiar/Pegar/Seleccionar todo/Deshacer) y Paneles redimensionables** | **SOLO DESKTOP / TABLET** | En Android el menú de selección de texto nativo ya cubre Cortar/Copiar/Pegar en `OutlinedTextField`; paneles redimensionables opcionales en tablets ≥ 840dp. | Opcional (`LPostApp.kt` tablet layout) |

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
- **Paleta oficial a replicar en `LPostTheme.kt` (Rosa Polvo / Magenta Ciruela):**
  - **Light Mode (Default):**
    - `canvas = #E8D9E2`, `surface = #EFE3EA`, `surfaceElevated = #F8F2F5`, `border = #D4BCC9`
    - `accent = #A90B6A`, `accentHover = #8C0757`, `accentMuted = #7C1555`
    - `text = #2C1A24`, `textMuted = #6E5262`
    - `selectedBg = #E3CEDB`, `selectedBorder = #B88DA7`, `selectedText = #3A162C`
    - Semánticos pastel: `success = #16794B` (`soft = #DFF4E8`, `border = #97D8B4`), `info = #0E6F8C` (`soft = #DFF2FA`, `border = #92CFE3`), `warning = #8C6410` (`soft = #F9EFCB`, `border = #DFC67A`), `error = #B4234A` (`soft = #F8E2E7`, `border = #DF9BA9`)
  - **Dark Mode:**
    - `canvas = #181016`, `surface = #231720`, `surfaceElevated = #2E1F2A`, `border = #4D3546`
    - `accent = #C81D82`, `accentHover = #DF389B`, `accentMuted = #F08AC5`
    - `text = #F6ECF2`, `textMuted = #BCA3B3`
    - `selectedBg = #402A3A`, `selectedBorder = #7C5270`, `selectedText = #F8EDF4`
    - `success = #4ADE80`, `info = #38BDF8`, `warning = #FBBF24`, `error = #FB7185`
- **Overlay de carga al enviar petición:**
  - Usar `surfaceElevated` (`#F8F2F5` en Light, `#2E1F2A` en Dark) con borde `accent` (`#A90B6A` / `#C81D82`) y texto `text` — nunca negro fijo en Light Mode.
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
