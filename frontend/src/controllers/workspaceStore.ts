// Pinia workspace controller coordinating strict lazy project loading, SQLite UI state persistence, pop-up dialogs, Phase 2 APIs, Phase 3 Workflows, and DB Prompt AI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

import { computed, ref, watch } from 'vue';
import { defineStore } from 'pinia';
import type {
  APIDefinition,
  APIImportResult,
  APIOrderItem,
  APISummary,
  AppInfo,
  AuthConfig,
  BootstrapInput,
  BootstrapStatus,
  ChangeActionKind,
  ChangeHistoryEntry,
  ChangeSection,
  CloudDriveConfigInput,
  CloudDriveFolder,
  CloudDriveStatus,
  DashboardAnalytics,
  DBPromptRequest,
  DBPromptResult,
  DetectedCloudFolder,
  DialogState,
  ExecutionRecord,
  FlowBatchRunResult,
  FlowBlock,
  FlowDefinition,
  FlowImportResult,
  FlowRunResult,
  FlowProgress,
  FlowStepTrace,
  FlowSummary,
  ExtractorDiagnostic,
  WorkspaceLog,
  ImportMode,
  ImportResult,
  LocaleInfo,
  PoolAutoBindResult,
  PoolPropagationResult,
  PoolUpdateEntry,
  PostmanImportResult,
  Project,
  ProjectMergeResult,
  ProjectTabSummary,
  ProjectVariant,
  QAAPIIssue,
  RequestEditorTab,
  ResponseViewerTab,
  SchemaFieldDef,
  StressImportResult,
  StressMetricsTick,
  StressProfile,
  StressProfileSummary,
  StressRunResult,
  SyncConflict,
  SyncRunResult,
  ThemeMode,
  VariablePool,
  WorkspaceSection,
  WorkspaceUIState,
} from '@/models/workspace';
import { wailsBridge } from '@/services/wailsBridge';
import { setActiveLocale } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const defaultUIState = (): WorkspaceUIState => ({
  activeProjectId: '',
  activeSection: 'apis',
  requestTab: 'form',
  responseTab: 'body',
  themeMode: 'light',
  selectedApiByProject: {},
  selectedVariantByProject: {},
  selectedFlowByProject: {},
  selectedStressByProject: {},
  collapsedFoldersByProject: {},
  folderOrderByProject: {},
  midiSoundEnabled: true,
  cloudBackupPromptShown: false,
  sidebarWidthPx: 250,
  responseWidthPx: 360,
  dbPromptDialect: 'sqlite',
  dbPromptSeedFormat: 'sql',
});

// useWorkspaceStore manages lazy-loaded project state, persistent UI selections, pop-up dialogs, APIs, workflows, and DB prompts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export const useWorkspaceStore = defineStore('workspace', () => {
  const appInfo = ref<AppInfo>({
    name: 'LPost',
    version: '0.5.0-phase5',
    owner: 'Liliana Roksanne Diaz Maldonado',
    licenseText: '',
    dataDir: '',
    phase: 5,
  });

  const localeInfo = ref<LocaleInfo>({
    osLocale: 'en-US',
    preference: 'auto',
    effective: 'en',
    supported: ['en', 'es'],
  });

  const bootstrapStatus = ref<BootstrapStatus>({
    initialized: false,
    language: 'auto',
    configPath: '',
    keyPath: '',
  });

  const uiState = ref<WorkspaceUIState>(defaultUIState());

  // Global validation error / confirmation pop-up state.
  const dialog = ref<DialogState>({
    open: false,
    kind: 'info',
    title: '',
    message: '',
  });
  let dialogResolver: ((accepted: boolean) => void) | null = null;

  const openTabs = ref<ProjectTabSummary[]>([]);
  const allProjects = ref<ProjectTabSummary[]>([]);
  const activeProject = ref<Project | null>(null);

  // Phase 2 lazy-loaded state strictly scoped to activeProject.
  const apiSummaries = ref<APISummary[]>([]);
  const activeApi = ref<APIDefinition | null>(null);
  const copiedApiDraft = ref<APIDefinition | null>(null);
  const lastRun = ref<ExecutionRecord | null>(null);
  const executionHistory = ref<ExecutionRecord[]>([]);
  const executing = ref(false);
  const savingApi = ref(false);
  // Tracks APIs modified since the last explicit Save / Ctrl+S so multi-API save prompts accurately.
  const dirtyApiDrafts = ref<Record<string, APIDefinition>>({});
  const lastSaveFlash = ref('');

  // Phase 4 lazy-loaded stress testing state strictly scoped to activeProject.
  const stressSummaries = ref<StressProfileSummary[]>([]);
  const activeStress = ref<StressProfile | null>(null);
  const liveStressTick = ref<StressMetricsTick | null>(null);
  const liveStressTimeline = ref<StressMetricsTick[]>([]);
  const lastStressResult = ref<StressRunResult | null>(null);
  const executingStress = ref(false);
  const savingStress = ref(false);

  // Guard flag preventing debounced auto-save from firing while hydrating records from disk.
  let hydratingEntities = false;
  let apiAutoSaveTimer: ReturnType<typeof setTimeout> | null = null;
  let flowAutoSaveTimer: ReturnType<typeof setTimeout> | null = null;
  let stressAutoSaveTimer: ReturnType<typeof setTimeout> | null = null;

  // Phase 3 lazy-loaded workflow & DB prompt state strictly scoped to activeProject.
  const flowSummaries = ref<FlowSummary[]>([]);
  const qaApiIssues = ref<QAAPIIssue[]>([]);
  const qaApiIssuesById = computed<Record<string, QAAPIIssue>>(() => {
    const map: Record<string, QAAPIIssue> = {};
    for (const issue of qaApiIssues.value) {
      if (issue.apiId) map[issue.apiId] = issue;
    }
    return map;
  });
  const activeFlow = ref<FlowDefinition | null>(null);
  const lastFlowRun = ref<FlowRunResult | null>(null);
  const liveFlow = ref<(Omit<FlowProgress, 'step'> & { steps: Record<string, FlowStepTrace> }) | null>(null);
  const lastFlowBatch = ref<FlowBatchRunResult | null>(null);
  const executingFlow = ref(false);
  const savingFlow = ref(false);
  const lastDBPrompt = ref<DBPromptResult | null>(null);

  const loading = ref(false);
  const errorMessage = ref('');

  const showImportExportModal = ref(false);
  const showAboutModal = ref(false);
  const showBootstrapModal = ref(false);
  const showDriveBackupModal = ref(false);
  const showChangeHistoryModal = ref(false);
  const showVariablePoolsModal = ref(false);
  const showSettingsTab = ref(false);

  // Per-project reversible Change History (supports Ctrl+Z per section and reverting creates, edits, deletes, renames, moves).
  const changeHistory = ref<ChangeHistoryEntry[]>([]);
  let replayingUndo = false;
  let lastApiBaseline: { key: string; json: string; snapshot: APIDefinition } | null = null;
  let lastFlowBaseline: { key: string; json: string; snapshot: FlowDefinition } | null = null;
  let lastStressBaseline: { key: string; json: string; snapshot: StressProfile } | null = null;

  function cloneDeep<T>(obj: T): T {
    return JSON.parse(JSON.stringify(obj));
  }

  function stripTimestamps<T extends Record<string, unknown>>(obj: T): string {
    const copy = { ...obj };
    delete copy.updatedAt;
    delete copy.createdAt;
    delete copy.pendingSync;
    return JSON.stringify(copy);
  }

  function syncApiBaseline(api: APIDefinition | null): void {
    if (!api) {
      lastApiBaseline = null;
      return;
    }
    const snap = cloneDeep(api);
    lastApiBaseline = {
      key: `${snap.projectId}::${snap.id}`,
      json: stripTimestamps(snap as unknown as Record<string, unknown>),
      snapshot: snap,
    };
  }

  function syncFlowBaseline(flow: FlowDefinition | null): void {
    if (!flow) {
      lastFlowBaseline = null;
      return;
    }
    const snap = cloneDeep(flow);
    lastFlowBaseline = {
      key: `${snap.projectId}::${snap.id}`,
      json: stripTimestamps(snap as unknown as Record<string, unknown>),
      snapshot: snap,
    };
  }

  function syncStressBaseline(stress: StressProfile | null): void {
    if (!stress) {
      lastStressBaseline = null;
      return;
    }
    const snap = cloneDeep(stress);
    lastStressBaseline = {
      key: `${snap.projectId}::${snap.id}`,
      json: stripTimestamps(snap as unknown as Record<string, unknown>),
      snapshot: snap,
    };
  }

  // pushChange records a reversible workspace action in changeHistory (capped at 80 entries).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function pushChange(
    section: ChangeSection,
    kind: ChangeActionKind,
    summary: string,
    undo: () => Promise<void>,
    projectIdOverride?: string,
  ): void {
    if (replayingUndo) return;
    const projId = projectIdOverride ?? activeProject.value?.id ?? '';
    if (!projId) return;
    const entry: ChangeHistoryEntry = {
      id: `chg-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
      timestamp: new Date().toISOString(),
      projectId: projId,
      section,
      kind,
      summary,
      undone: false,
      undo,
    };
    changeHistory.value = [entry, ...changeHistory.value].slice(0, 80);
  }

  const activeProjectChangeHistory = computed<ChangeHistoryEntry[]>(() => {
    const projId = activeProject.value?.id;
    if (!projId) return [];
    return changeHistory.value.filter((c) => c.projectId === projId);
  });

  const undoableChangeCount = computed<number>(
    () => activeProjectChangeHistory.value.filter((c) => !c.undone).length,
  );

  function flashNotice(text: string): void {
    lastSaveFlash.value = text;
    setTimeout(() => {
      if (lastSaveFlash.value === text) {
        lastSaveFlash.value = '';
      }
    }, 2400);
  }

  // undoChangeById reverts a specific change entry (edit, create, delete, rename, or move) against SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function undoChangeById(entryId: string): Promise<boolean> {
    const entry = changeHistory.value.find((c) => c.id === entryId && !c.undone);
    if (!entry) return false;
    replayingUndo = true;
    try {
      await entry.undo();
      entry.undone = true;
      midiSound.play('toggle');
      flashNotice(`↶ ${entry.summary}`);
      return true;
    } catch (err) {
      showError('LPOST // UNDO ERROR', err instanceof Error ? err.message : String(err));
      return false;
    } finally {
      replayingUndo = false;
    }
  }

  // undoLastChangeForSection reverts the latest active change for the given workspace section (Ctrl+Z).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function undoLastChangeForSection(section: WorkspaceSection): Promise<boolean> {
    const projId = activeProject.value?.id;
    if (!projId) return false;
    const mapped: ChangeSection | null =
      section === 'apis' || section === 'flows' || section === 'stress' ? section : null;
    let target = mapped
      ? changeHistory.value.find((c) => c.projectId === projId && !c.undone && c.section === mapped)
      : undefined;
    if (!target) {
      target = changeHistory.value.find((c) => c.projectId === projId && !c.undone);
    }
    if (!target) return false;
    return undoChangeById(target.id);
  }

  function clearChangeHistory(): void {
    const projId = activeProject.value?.id;
    if (!projId) {
      changeHistory.value = [];
      return;
    }
    changeHistory.value = changeHistory.value.filter((c) => c.projectId !== projId);
  }
  const sidebarCollapsed = ref(false);
  const editorExpanded = ref(false);

  // Phase 5 Cloud Drive backup & synchronization state.
  const cloudDriveStatus = ref<CloudDriveStatus>({
    provider: 'google-drive',
    providers: [],
    hasClientId: false,
    hasClientSecret: false,
    connected: false,
    autoSync: true,
    scrubSecrets: false,
    pendingCount: 0,
    state: 'disconnected',
  });
  const syncingDrive = ref(false);
  const loggingInDrive = ref(false);
  const lastSyncResult = ref<SyncRunResult | null>(null);
  const pendingSyncConflicts = ref<SyncConflict[]>([]);
  let unsubSyncStatus: (() => void) | null = null;

  // Real-time bottom HTTP Wire & Error Log console state (newest first, capped at 100 entries).
  const httpLogs = ref<WorkspaceLog[]>([]);
  const httpLogOpen = ref(false);
  const selectedHttpLogId = ref('');
  const httpLogFocusRequest = ref(0);

  function focusHttpLog(id: string): void {
    selectedHttpLogId.value = id;
    httpLogOpen.value = true;
    httpLogFocusRequest.value++;
  }
  let unsubHttpLog: (() => void) | null = null;

  // Dashboard analytics state for activeProject.
  const dashboardAnalytics = ref<DashboardAnalytics | null>(null);
  const loadingAnalytics = ref(false);

  const closedProjects = computed(() => allProjects.value.filter((p) => !p.isOpen));

  const existingFolders = computed(() => {
    const set = new Set<string>();
    for (const a of apiSummaries.value) {
      const f = a.folder.trim();
      if (f) set.add(f);
    }
    return Array.from(set).sort((a, b) => a.localeCompare(b));
  });

  // dirtyApiKey builds a unique project+api key for tracking unsaved drafts across API switches.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function dirtyApiKey(projectId: string, apiId: string): string {
    return `${projectId}::${apiId}`;
  }

  // isApiDirty reports whether apiID in activeProject has edits pending explicit Save / Ctrl+S.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function isApiDirty(apiId: string): boolean {
    const projId = activeProject.value?.id;
    if (!projId) return false;
    return Boolean(dirtyApiDrafts.value[dirtyApiKey(projId, apiId)]);
  }

  const dirtyApiCount = computed(() => Object.keys(dirtyApiDrafts.value).length);

  // scheduleApiAutoSave tracks dirty APIs for Ctrl+S multi-API confirmation and debounces safe persistence + Undo snapshot.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  watch(
    activeApi,
    (val) => {
      if (hydratingEntities || replayingUndo || !val) return;
      dirtyApiDrafts.value[dirtyApiKey(val.projectId, val.id)] = cloneDeep(val);
      if (apiAutoSaveTimer) clearTimeout(apiAutoSaveTimer);
      apiAutoSaveTimer = setTimeout(async () => {
        if (!activeApi.value || hydratingEntities || replayingUndo) return;
        const currentSnap = cloneDeep(activeApi.value);
        const curKey = `${currentSnap.projectId}::${currentSnap.id}`;
        const curJson = stripTimestamps(currentSnap as unknown as Record<string, unknown>);
        if (lastApiBaseline && lastApiBaseline.key === curKey && lastApiBaseline.json !== curJson) {
          const prevSnap = cloneDeep(lastApiBaseline.snapshot);
          pushChange(
            'apis',
            'edit',
            `Editar API '${prevSnap.name}'`,
            async () => {
              await wailsBridge.saveAPI(prevSnap);
              await refreshActiveProjectEntities(prevSnap.id, activeFlow.value?.id, activeStress.value?.id);
              syncApiBaseline(activeApi.value);
            },
            prevSnap.projectId,
          );
          syncApiBaseline(currentSnap);
        }
        try {
          savingApi.value = true;
          await wailsBridge.saveAPI(activeApi.value);
          apiSummaries.value = await wailsBridge.listAPIs(activeApi.value.projectId);
        } catch {
          // Silent background save; explicit actions still report errors via pop-up.
        } finally {
          savingApi.value = false;
        }
      }, 900);
    },
    { deep: true },
  );

  // scheduleFlowAutoSave debounces edits to activeFlow so workflow blocks persist and record Undo snapshots.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  watch(
    activeFlow,
    (val) => {
      if (hydratingEntities || replayingUndo || !val) return;
      if (flowAutoSaveTimer) clearTimeout(flowAutoSaveTimer);
      flowAutoSaveTimer = setTimeout(async () => {
        if (!activeFlow.value || hydratingEntities || replayingUndo) return;
        const currentSnap = cloneDeep(activeFlow.value);
        const curKey = `${currentSnap.projectId}::${currentSnap.id}`;
        const curJson = stripTimestamps(currentSnap as unknown as Record<string, unknown>);
        if (lastFlowBaseline && lastFlowBaseline.key === curKey && lastFlowBaseline.json !== curJson) {
          const prevSnap = cloneDeep(lastFlowBaseline.snapshot);
          pushChange(
            'flows',
            'edit',
            `Editar Flujo '${prevSnap.name}'`,
            async () => {
              await wailsBridge.saveFlow(prevSnap);
              await refreshActiveProjectEntities(activeApi.value?.id, prevSnap.id, activeStress.value?.id);
              syncFlowBaseline(activeFlow.value);
            },
            prevSnap.projectId,
          );
          syncFlowBaseline(currentSnap);
        }
        try {
          savingFlow.value = true;
          await wailsBridge.saveFlow(activeFlow.value);
          flowSummaries.value = await wailsBridge.listFlows(activeFlow.value.projectId);
        } catch {
          // Silent background save.
        } finally {
          savingFlow.value = false;
        }
      }, 650);
    },
    { deep: true },
  );

  // scheduleStressAutoSave debounces edits to activeStress so stress profiles persist and record Undo snapshots.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  watch(
    activeStress,
    (val) => {
      if (hydratingEntities || replayingUndo || !val) return;
      if (stressAutoSaveTimer) clearTimeout(stressAutoSaveTimer);
      stressAutoSaveTimer = setTimeout(async () => {
        if (!activeStress.value || hydratingEntities || replayingUndo) return;
        const currentSnap = cloneDeep(activeStress.value);
        const curKey = `${currentSnap.projectId}::${currentSnap.id}`;
        const curJson = stripTimestamps(currentSnap as unknown as Record<string, unknown>);
        if (lastStressBaseline && lastStressBaseline.key === curKey && lastStressBaseline.json !== curJson) {
          const prevSnap = cloneDeep(lastStressBaseline.snapshot);
          pushChange(
            'stress',
            'edit',
            `Editar Estrés '${prevSnap.name}'`,
            async () => {
              await wailsBridge.saveStressProfile(prevSnap);
              await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, prevSnap.id);
              syncStressBaseline(activeStress.value);
            },
            prevSnap.projectId,
          );
          syncStressBaseline(currentSnap);
        }
        try {
          savingStress.value = true;
          await wailsBridge.saveStressProfile(activeStress.value);
          stressSummaries.value = await wailsBridge.listStressProfiles(activeStress.value.projectId);
        } catch {
          // Silent background save.
        } finally {
          savingStress.value = false;
        }
      }, 650);
    },
    { deep: true },
  );

  // isFolderCollapsed reports whether folderName is collapsed in the active project's sidebar.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function isFolderCollapsed(folderName: string): boolean {
    const projId = activeProject.value?.id;
    if (!projId) return false;
    const list = uiState.value.collapsedFoldersByProject[projId] ?? [];
    return list.includes(folderName);
  }

  // toggleFolderCollapsed expands or collapses a sidebar folder and persists the choice.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function toggleFolderCollapsed(folderName: string): Promise<void> {
    const projId = activeProject.value?.id;
    if (!projId) return;
    midiSound.play('click');
    const current = new Set(uiState.value.collapsedFoldersByProject[projId] ?? []);
    if (current.has(folderName)) {
      current.delete(folderName);
    } else {
      current.add(folderName);
    }
    uiState.value.collapsedFoldersByProject[projId] = Array.from(current);
    await persistUIState();
  }

  // getFolderOrder returns the persisted custom folder display sequence for activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function getFolderOrder(): string[] {
    const projId = activeProject.value?.id;
    if (!projId) return [];
    return uiState.value.folderOrderByProject[projId] ?? [];
  }

  // saveFolderOrder persists a drag-and-drop folder sequence for activeProject in SQLite app_settings.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveFolderOrder(order: string[]): Promise<void> {
    const projId = activeProject.value?.id;
    if (!projId) return;
    uiState.value.folderOrderByProject[projId] = order;
    midiSound.play('drop');
    await persistUIState();
  }

  // reorderProjectApis persists drag-and-drop API sortOrder and folder moves atomically in SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function reorderProjectApis(items: APIOrderItem[]): Promise<void> {
    if (!activeProject.value) return;
    try {
      apiSummaries.value = await wailsBridge.reorderAPIs(activeProject.value.id, items);
      if (activeApi.value) {
        const moved = items.find((it) => it.id === activeApi.value?.id);
        if (moved) {
          activeApi.value.folder = moved.folder;
          activeApi.value.sortOrder = moved.sortOrder;
        }
      }
      midiSound.play('drop');
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // applyThemeMode updates the root data-theme attribute for Light/Dark CSS tokens.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function applyThemeMode(mode: ThemeMode): void {
    if (typeof document !== 'undefined') {
      document.documentElement.setAttribute('data-theme', mode);
    }
  }

  // setThemeMode switches explicitly between light and dark workspace themes and persists the choice.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setThemeMode(mode: ThemeMode): Promise<void> {
    uiState.value.themeMode = mode;
    applyThemeMode(mode);
    midiSound.play('toggle');
    await persistUIState();
  }

  // toggleThemeMode flips between Light Mode and Dark Mode and persists the preference.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function toggleThemeMode(): Promise<void> {
    const next: ThemeMode = uiState.value.themeMode === 'dark' ? 'light' : 'dark';
    await setThemeMode(next);
  }

  // toggleMidiSound switches MIDI UX feedback tones on/off and persists the preference.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function toggleMidiSound(): Promise<void> {
    const next = !uiState.value.midiSoundEnabled;
    uiState.value.midiSoundEnabled = next;
    midiSound.setEnabled(next);
    if (next) {
      midiSound.play('toggle');
    }
    await persistUIState();
  }

  // loadDashboardAnalytics fetches aggregated latency, approval, and error statistics for activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function loadDashboardAnalytics(filterApiId = ''): Promise<void> {
    if (!activeProject.value) {
      dashboardAnalytics.value = null;
      return;
    }
    loadingAnalytics.value = true;
    try {
      dashboardAnalytics.value = await wailsBridge.getProjectAnalytics(activeProject.value.id, filterApiId);
    } catch (err) {
      showError('LPOST // DASHBOARD ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      loadingAnalytics.value = false;
    }
  }

  // saveProjectGlobalAuth persists project-wide API authentication inherited automatically by project endpoints.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveProjectGlobalAuth(auth: AuthConfig): Promise<void> {
    if (!activeProject.value) return;
    try {
      const updated = await wailsBridge.saveProjectGlobalAuth(activeProject.value.id, auth);
      activeProject.value = updated;
      midiSound.play('save');
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // projectVariants returns the ordered list of named client/host variants for activeProject.
  const projectVariants = computed<ProjectVariant[]>(() => activeProject.value?.variants ?? []);

  // activeVariantId holds '' (All), '__general__' (Unassigned APIs), or a ProjectVariant.id for activeProject.
  const activeVariantId = computed<string>(() => {
    const projId = activeProject.value?.id;
    if (!projId) return '';
    const saved = uiState.value.selectedVariantByProject?.[projId] ?? '';
    if (!saved || saved === '__general__') return saved;
    return projectVariants.value.some((v) => v.id === saved) ? saved : '';
  });

  // activeVariant returns the currently selected ProjectVariant object, or null when viewing All / General.
  const activeVariant = computed<ProjectVariant | null>(() => {
    const id = activeVariantId.value;
    if (!id || id === '__general__') return null;
    return projectVariants.value.find((v) => v.id === id) ?? null;
  });

  // filteredApiSummaries scopes the sidebar API list to the active Variant (or shows all when All is chosen).
  const filteredApiSummaries = computed<APISummary[]>(() => {
    const sel = activeVariantId.value;
    if (!sel) return apiSummaries.value;
    if (sel === '__general__') {
      return apiSummaries.value.filter((a) => !(a.variant ?? '').trim());
    }
    return apiSummaries.value.filter((a) => (a.variant ?? '').trim() === sel);
  });

  // filteredFlowSummaries scopes QA automated flows to the active Variant (or shows all when All is chosen).
  const filteredFlowSummaries = computed<FlowSummary[]>(() => {
    const sel = activeVariantId.value;
    if (!sel) return flowSummaries.value;
    if (sel === '__general__') {
      return flowSummaries.value.filter((f) => !(f.variant ?? '').trim());
    }
    return flowSummaries.value.filter((f) => (f.variant ?? '').trim() === sel);
  });

  // filteredStressSummaries scopes Stress Test profiles to the active Variant (or shows all when All is chosen).
  const filteredStressSummaries = computed<StressProfileSummary[]>(() => {
    const sel = activeVariantId.value;
    if (!sel) return stressSummaries.value;
    if (sel === '__general__') {
      return stressSummaries.value.filter((s) => !(s.variant ?? '').trim());
    }
    return stressSummaries.value.filter((s) => (s.variant ?? '').trim() === sel);
  });

  // getVariantById resolves a variant metadata entry by its canonical ID.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function getVariantById(variantId?: string): ProjectVariant | null {
    const clean = (variantId ?? '').trim();
    if (!clean) return null;
    return projectVariants.value.find((v) => v.id === clean) ?? null;
  }

  // selectVariant switches the active Variant filter for activeProject, persists it, and focuses matching API/Flow/Stress items.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectVariant(variantId: string): Promise<void> {
    const projId = activeProject.value?.id;
    if (!projId) return;
    midiSound.play('click');
    if (!uiState.value.selectedVariantByProject) {
      uiState.value.selectedVariantByProject = {};
    }
    uiState.value.selectedVariantByProject[projId] = variantId;
    await persistUIState();

    // If active API, Flow, or Stress Profile is outside the selected variant, automatically focus the first matching one.
    const visibleApis = filteredApiSummaries.value;
    if (visibleApis.length > 0 && (!activeApi.value || !visibleApis.some((a) => a.id === activeApi.value?.id))) {
      await selectApi(visibleApis[0].id);
    }
    const visibleFlows = filteredFlowSummaries.value;
    if (visibleFlows.length > 0 && (!activeFlow.value || !visibleFlows.some((f) => f.id === activeFlow.value?.id))) {
      await selectFlow(visibleFlows[0].id);
    }
    const visibleStress = filteredStressSummaries.value;
    if (visibleStress.length > 0 && (!activeStress.value || !visibleStress.some((s) => s.id === activeStress.value?.id))) {
      await selectStressProfile(visibleStress[0].id);
    }
  }

  // saveVariant creates or updates a Variant (optionally cloning APIs and notes from an existing variant).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveVariant(
    variant: ProjectVariant,
    copyFromVariantId = '',
    copyNotes = true,
  ): Promise<ProjectVariant | null> {
    if (!activeProject.value) return null;
    const projId = activeProject.value.id;
    const isCreating = !variant.id;
    const prevVariant = isCreating
      ? null
      : cloneDeep((activeProject.value.variants ?? []).find((v) => v.id === variant.id) ?? null);
    try {
      const prevIds = new Set((activeProject.value.variants ?? []).map((v) => v.id));
      const updated = await wailsBridge.saveProjectVariant(
        projId,
        variant,
        copyFromVariantId,
        copyNotes,
      );
      activeProject.value = updated;
      midiSound.play('save');

      const created = isCreating
        ? (updated.variants ?? []).find((v) => !prevIds.has(v.id)) ?? null
        : (updated.variants ?? []).find((v) => v.id === variant.id) ?? null;

      if (isCreating && created) {
        pushChange(
          'variants',
          'create',
          `Alta Variante '${created.name}'`,
          async () => {
            const after = await wailsBridge.deleteProjectVariant(projId, created.id, true);
            activeProject.value = after;
            if (uiState.value.selectedVariantByProject?.[projId] === created.id) {
              uiState.value.selectedVariantByProject[projId] = '';
              await persistUIState();
            }
            await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      } else if (!isCreating && prevVariant) {
        pushChange(
          'variants',
          'edit',
          `Editar Variante '${prevVariant.name}'`,
          async () => {
            const after = await wailsBridge.saveProjectVariant(projId, prevVariant, '', false);
            activeProject.value = after;
          },
          projId,
        );
      }

      await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
      if (isCreating && created) {
        await selectVariant(created.id);
      }
      return created;
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
      throw err;
    }
  }

  // saveVariantNotes persists updated free-form notes for an existing Variant without altering its APIs.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveVariantNotes(variantId: string, notes: string): Promise<void> {
    if (!activeProject.value) return;
    const existing = (activeProject.value.variants ?? []).find((v) => v.id === variantId);
    if (!existing) return;
    await saveVariant({ ...existing, notes }, '', false);
  }

  // deleteVariant removes a Variant and either soft-deletes its APIs/Flows/Stress or moves them back to General.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteVariant(variantId: string, deleteAPIs = false): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const prevVariant = cloneDeep((activeProject.value.variants ?? []).find((v) => v.id === variantId) ?? null);
    const prevOrder = (activeProject.value.variants ?? []).map((v) => v.id);
    const affectedApis: APIDefinition[] = [];
    const affectedFlows: FlowDefinition[] = [];
    const affectedStress: StressProfile[] = [];
    try {
      for (const a of apiSummaries.value.filter((x) => (x.variant ?? '').trim() === variantId)) {
        try {
          affectedApis.push(await wailsBridge.getAPI(projId, a.id));
        } catch {
          // Ignore unreadable item.
        }
      }
      for (const f of flowSummaries.value.filter((x) => (x.variant ?? '').trim() === variantId)) {
        try {
          affectedFlows.push(await wailsBridge.getFlow(projId, f.id));
        } catch {
          // Ignore unreadable item.
        }
      }
      for (const s of stressSummaries.value.filter((x) => (x.variant ?? '').trim() === variantId)) {
        try {
          affectedStress.push(await wailsBridge.getStressProfile(projId, s.id));
        } catch {
          // Ignore unreadable item.
        }
      }

      const updated = await wailsBridge.deleteProjectVariant(projId, variantId, deleteAPIs);
      activeProject.value = updated;
      if (uiState.value.selectedVariantByProject?.[projId] === variantId) {
        uiState.value.selectedVariantByProject[projId] = '';
        await persistUIState();
      }
      const nextKeep = deleteAPIs && activeApi.value?.variant === variantId ? undefined : activeApi.value?.id;
      await refreshActiveProjectEntities(nextKeep, activeFlow.value?.id, activeStress.value?.id);
      midiSound.play('delete');

      if (prevVariant) {
        pushChange(
          'variants',
          'delete',
          `Borrado Variante '${prevVariant.name}'`,
          async () => {
            let restored = await wailsBridge.saveProjectVariant(
              projId,
              { ...prevVariant, id: '' },
              '',
              false,
            );
            restored = await wailsBridge.reorderProjectVariants(projId, prevOrder);
            activeProject.value = restored;
            for (const api of affectedApis) {
              await wailsBridge.saveAPI(api);
            }
            for (const fl of affectedFlows) {
              await wailsBridge.saveFlow(fl);
            }
            for (const sp of affectedStress) {
              await wailsBridge.saveStressProfile(sp);
            }
            await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // projectPools returns all active (non-deleted) global and variant-local Variable Pools defined on activeProject.
  const projectPools = computed<VariablePool[]>(() => (activeProject.value?.pools ?? []).filter((p) => !p.deletedAt));

  // deletedProjectPools returns soft-deleted Variable Pools that can still be restored without breaking existing APIs/flows.
  const deletedProjectPools = computed<VariablePool[]>(() =>
    (activeProject.value?.pools ?? []).filter((p) => Boolean(p.deletedAt)),
  );

  // availablePoolsForVariant returns Global pools plus pools local to variantId (defaults to activeVariantId).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function availablePoolsForVariant(variantId?: string): VariablePool[] {
    const targetVar = (variantId !== undefined ? variantId : activeVariantId.value).trim();
    return projectPools.value.filter((p) => {
      if ((p.scope || 'global') !== 'variant') return true;
      if (!targetVar || targetVar === '__general__') return true;
      return (p.variantId ?? '').trim() === targetVar;
    });
  }

  // getPoolById resolves a VariablePool entry (including soft-deleted ones so badges remain safe and non-breaking).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function getPoolById(poolId?: string): VariablePool | null {
    const clean = (poolId ?? '').trim();
    if (!clean) return null;
    return (activeProject.value?.pools ?? []).find((p) => p.id === clean) ?? null;
  }

  // saveVariablePool creates or updates a global or variant-local Variable Pool in SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveVariablePool(pool: VariablePool): Promise<Project | null> {
    if (!activeProject.value) return null;
    const projId = activeProject.value.id;
    const isCreating = !pool.id;
    const prevPool = isCreating ? null : cloneDeep(projectPools.value.find((p) => p.id === pool.id) ?? null);
    const prevIds = new Set(projectPools.value.map((p) => p.id));
    try {
      const updated = await wailsBridge.saveVariablePool(projId, pool);
      activeProject.value = updated;
      midiSound.play('save');
      if (isCreating) {
        const created = (updated.pools ?? []).find((p) => !prevIds.has(p.id));
        if (created) {
          pushChange(
            'variants',
            'create',
            `Alta Pool '${created.name}'`,
            async () => {
              activeProject.value = await wailsBridge.deleteVariablePool(projId, created.id);
            },
            projId,
          );
        }
      } else if (prevPool) {
        pushChange(
          'variants',
          'edit',
          `Editar Pool '${prevPool.name}'`,
          async () => {
            activeProject.value = await wailsBridge.saveVariablePool(projId, prevPool);
          },
          projId,
        );
      }
      return updated;
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
      throw err;
    }
  }

  // deleteVariablePool soft-deletes a Variable Pool from activeProject so existing APIs and QA flows keep working safely.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteVariablePool(poolId: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const prevPool = cloneDeep(projectPools.value.find((p) => p.id === poolId) ?? null);
    try {
      activeProject.value = await wailsBridge.deleteVariablePool(projId, poolId);
      midiSound.play('delete');
      if (prevPool) {
        pushChange(
          'variants',
          'delete',
          `Borrado Pool '${prevPool.name}'`,
          async () => {
            activeProject.value = await wailsBridge.restoreVariablePool(projId, prevPool.id);
          },
          projId,
        );
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // restoreVariablePool clears the soft-delete flag on a Variable Pool in activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function restoreVariablePool(poolId: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    try {
      activeProject.value = await wailsBridge.restoreVariablePool(projId, poolId);
      midiSound.play('success');
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // Cross-flow block clipboard so users can copy & paste blocks between different QA flows.
  const copiedFlowBlock = ref<FlowBlock | null>(null);
  function copyFlowBlock(block: FlowBlock): void {
    copiedFlowBlock.value = cloneDeep(block);
    midiSound.play('click');
  }

  // reorderFlows persists drag-and-drop QA workflow order in SQLite and records an Undo entry.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function reorderFlows(orderedIds: string[]): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const prevOrder = flowSummaries.value.map((f) => f.id);
    try {
      flowSummaries.value = await wailsBridge.reorderFlows(projId, orderedIds);
      midiSound.play('drop');
      pushChange(
        'flows',
        'move',
        'Reordenar Flujos QA',
        async () => {
          flowSummaries.value = await wailsBridge.reorderFlows(projId, prevOrder);
        },
        projId,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // propagateVariablePool updates a pool's active value and writes it across all consuming APIs immediately.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function propagateVariablePool(poolId: string, activeValue: string): Promise<PoolPropagationResult | null> {
    if (!activeProject.value) return null;
    const projId = activeProject.value.id;
    const prevPool = cloneDeep(projectPools.value.find((p) => p.id === poolId) ?? null);
    try {
      const res = await wailsBridge.propagateVariablePool(projId, poolId, activeValue);
      activeProject.value = res.project;
      await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
      midiSound.play('success');
      if (prevPool) {
        pushChange(
          'variants',
          'edit',
          `Propagar Pool '${prevPool.name}' = '${activeValue}' (${res.updatedApiCount} APIs)`,
          async () => {
            const reverted = await wailsBridge.propagateVariablePool(projId, poolId, prevPool.activeValue);
            activeProject.value = reverted.project;
            await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      }
      return res;
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
      return null;
    }
  }

  // autoBindVariablePool converts all matching JSON/schema fields across in-scope APIs to read from poolId.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function autoBindVariablePool(
    poolId: string,
    fieldNamesRaw: string,
    applyActiveValue: boolean,
    dryRun: boolean,
  ): Promise<PoolAutoBindResult | null> {
    if (!activeProject.value) return null;
    const projId = activeProject.value.id;
    try {
      const res = await wailsBridge.autoBindVariablePool(projId, poolId, fieldNamesRaw, applyActiveValue, dryRun);
      if (!dryRun) {
        activeProject.value = res.project;
        await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
        midiSound.play('success');
      }
      return res;
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
      return null;
    }
  }

  // reorderVariants persists drag-and-drop variant display order in SQLite and records an Undo entry.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function reorderVariants(orderedIds: string[]): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const prevOrder = (activeProject.value.variants ?? []).map((v) => v.id);
    try {
      activeProject.value = await wailsBridge.reorderProjectVariants(projId, orderedIds);
      midiSound.play('drop');
      pushChange(
        'variants',
        'move',
        'Reordenar Variantes',
        async () => {
          activeProject.value = await wailsBridge.reorderProjectVariants(projId, prevOrder);
        },
        projId,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // copyApisToVariant clones one or more APIs into targetVariantId (empty = General).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function copyApisToVariant(apiIds: string[], targetVariantId: string): Promise<void> {
    if (!activeProject.value || apiIds.length === 0) return;
    const projId = activeProject.value.id;
    const beforeIds = new Set(apiSummaries.value.map((a) => a.id));
    try {
      const next = await wailsBridge.copyAPIsToVariant(projId, apiIds, targetVariantId);
      apiSummaries.value = next;
      const createdIds = next.filter((a) => !beforeIds.has(a.id)).map((a) => a.id);
      if (createdIds.length > 0) {
        pushChange(
          'apis',
          'create',
          `Copiar ${createdIds.length} API(s) a variante`,
          async () => {
            for (const id of createdIds) {
              await wailsBridge.deleteAPI(projId, id);
            }
            await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      }
      midiSound.play('save');
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // moveApisToVariant reassigns one or more APIs to targetVariantId (empty = General).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function moveApisToVariant(apiIds: string[], targetVariantId: string): Promise<void> {
    if (!activeProject.value || apiIds.length === 0) return;
    const projId = activeProject.value.id;
    const prevById = apiIds.map((id) => ({
      id,
      variant: apiSummaries.value.find((a) => a.id === id)?.variant ?? '',
    }));
    try {
      apiSummaries.value = await wailsBridge.moveAPIsToVariant(projId, apiIds, targetVariantId);
      if (activeApi.value && apiIds.includes(activeApi.value.id)) {
        activeApi.value.variant = targetVariantId === '__general__' ? '' : targetVariantId;
      }
      pushChange(
        'apis',
        'move',
        `Mover ${apiIds.length} API(s) de variante`,
        async () => {
          const groups = new Map<string, string[]>();
          for (const item of prevById) {
            const list = groups.get(item.variant) ?? [];
            list.push(item.id);
            groups.set(item.variant, list);
          }
          for (const [prevVar, ids] of groups.entries()) {
            await wailsBridge.moveAPIsToVariant(projId, ids, prevVar || '__general__');
          }
          await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, activeStress.value?.id);
        },
        projId,
      );
      midiSound.play('drop');
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // copyApiDefinition copies a full API definition (excluding history) into the internal clipboard.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function copyApiDefinition(apiID?: string): Promise<APIDefinition | null> {
    if (!activeProject.value) return null;
    let source: APIDefinition | null = null;
    if (apiID && apiID !== activeApi.value?.id) {
      source = await wailsBridge.getAPI(activeProject.value.id, apiID);
    } else if (activeApi.value) {
      source = JSON.parse(JSON.stringify(activeApi.value));
    }
    if (!source) return null;
    copiedApiDraft.value = source;
    return source;
  }

  // pasteCopiedApi creates a new API inside activeProject from copiedApiDraft (with all config except history).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function pasteCopiedApi(customName = ''): Promise<APIDefinition | null> {
    if (!activeProject.value || !copiedApiDraft.value) return null;
    const pasted = await wailsBridge.pasteAPIDefinition(
      activeProject.value.id,
      copiedApiDraft.value,
      customName,
    );
    uiState.value.selectedApiByProject[activeProject.value.id] = pasted.id;
    await refreshActiveProjectEntities(pasted.id, activeFlow.value?.id);
    await persistUIState();
    return pasted;
  }

  // copySchemaFieldsToTarget sends selected schema field definitions (with advanced rules) to another API.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function copySchemaFieldsToTarget(
    targetApiId: string,
    fields: SchemaFieldDef[],
  ): Promise<APIDefinition | null> {
    if (!activeProject.value) return null;
    return wailsBridge.copySchemaFieldsToAPI(activeProject.value.id, targetApiId, fields);
  }

  const effectiveBaseUrl = computed(() => {
    const proj = activeProject.value;
    if (!proj) return '';
    if (proj.customBaseUrl.trim() !== '') return proj.customBaseUrl.trim();
    const env = proj.environments.find((e) => e.id === proj.activeEnvId) ?? proj.environments[0];
    return env?.baseUrl ?? '';
  });

  // persistUIState writes current tab, section, and selection preferences into SQLite app_settings.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function persistUIState(): Promise<void> {
    try {
      await wailsBridge.saveUIState(JSON.stringify(uiState.value));
    } catch {
      // Non-fatal if invoked before Wails binding is ready.
    }
  }

  // setActiveSection switches between APIs, Dashboard, QA Flows, Stress Testing, and DB Prompt views and persists the choice.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setActiveSection(section: WorkspaceSection): Promise<void> {
    midiSound.play('click');
    uiState.value.activeSection = section;
    if (section === 'dashboard') {
      void loadDashboardAnalytics('');
    }
    await persistUIState();
  }

  // setRequestTab persists the active RequestEditor tab choice.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setRequestTab(tab: RequestEditorTab): Promise<void> {
    midiSound.play('click');
    uiState.value.requestTab = tab;
    await persistUIState();
  }

  // setResponseTab persists the active ResponseViewer tab choice.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setResponseTab(tab: ResponseViewerTab): Promise<void> {
    midiSound.play('click');
    uiState.value.responseTab = tab;
    await persistUIState();
  }

  // setDBPromptPrefs persists the chosen SQL dialect and seed format in SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setDBPromptPrefs(dialect: string, seedFormat: string): Promise<void> {
    uiState.value.dbPromptDialect = dialect;
    uiState.value.dbPromptSeedFormat = seedFormat;
    await persistUIState();
  }

  // showError opens a blocking error/validation pop-up modal.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function showError(title: string, message: string): void {
    midiSound.play('error');
    errorMessage.value = message;
    dialog.value = {
      open: true,
      kind: 'error',
      title,
      message,
    };
  }

  // showInfo opens an informational pop-up modal.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function showInfo(title: string, message: string): void {
    midiSound.play('save');
    dialog.value = {
      open: true,
      kind: 'info',
      title,
      message,
    };
  }

  // askConfirm displays a confirmation pop-up and resolves true only when the user explicitly confirms.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function askConfirm(title: string, message: string, confirmLabel?: string): Promise<boolean> {
    return new Promise((resolve) => {
      dialogResolver = resolve;
      dialog.value = {
        open: true,
        kind: 'confirm',
        title,
        message,
        confirmLabel,
      };
    });
  }

  // resolveDialog closes the active alert/confirm modal and fulfills any pending confirmation promise.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function resolveDialog(accepted: boolean): void {
    dialog.value.open = false;
    if (dialogResolver) {
      const fn = dialogResolver;
      dialogResolver = null;
      fn(accepted);
    }
  }

  // flushStateBeforeClose saves any active API/flow draft plus UI state before closing or switching context.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function flushStateBeforeClose(): Promise<void> {
    if (apiAutoSaveTimer) {
      clearTimeout(apiAutoSaveTimer);
      apiAutoSaveTimer = null;
    }
    if (flowAutoSaveTimer) {
      clearTimeout(flowAutoSaveTimer);
      flowAutoSaveTimer = null;
    }
    if (stressAutoSaveTimer) {
      clearTimeout(stressAutoSaveTimer);
      stressAutoSaveTimer = null;
    }
    try {
      if (activeApi.value) {
        await wailsBridge.saveAPI(activeApi.value);
      }
      if (activeFlow.value) {
        await wailsBridge.saveFlow(activeFlow.value);
      }
      if (activeStress.value) {
        await wailsBridge.saveStressProfile(activeStress.value);
      }
      await persistUIState();
    } catch {
      // Never block application quit on persistence error.
    }
  }

  // refreshTabHeaders reloads only lightweight tab metadata from SQLite without hydrating inactive tabs.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function refreshTabHeaders(): Promise<void> {
    const [open, all] = await Promise.all([wailsBridge.listOpenTabs(), wailsBridge.listAllProjects()]);
    openTabs.value = open;
    allProjects.value = all;
  }

  // refreshActiveProjectEntities loads lightweight APIs, flows, stress profiles, and history strictly for activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function refreshActiveProjectEntities(
    keepApiId?: string,
    keepFlowId?: string,
    keepStressId?: string,
  ): Promise<void> {
    hydratingEntities = true;
    try {
      if (!activeProject.value) {
        apiSummaries.value = [];
        activeApi.value = null;
        flowSummaries.value = [];
        activeFlow.value = null;
        stressSummaries.value = [];
        activeStress.value = null;
        executionHistory.value = [];
        qaApiIssues.value = [];
        return;
      }
      const projId = activeProject.value.id;
      const [apis, flows, stresses, hist, qaIssues] = await Promise.all([
        wailsBridge.listAPIs(projId),
        wailsBridge.listFlows(projId),
        wailsBridge.listStressProfiles(projId),
        wailsBridge.listExecutionHistory(projId, '', 60),
        wailsBridge.getLatestQAAPIIssues(projId).catch(() => [] as QAAPIIssue[]),
      ]);
      apiSummaries.value = apis;
      flowSummaries.value = flows;
      stressSummaries.value = stresses;
      executionHistory.value = hist;
      qaApiIssues.value = qaIssues;

      const rememberedApi = uiState.value.selectedApiByProject[projId];
      const targetApiId = keepApiId ?? activeApi.value?.id ?? rememberedApi;
      if (targetApiId && apis.some((a) => a.id === targetApiId)) {
        activeApi.value = await wailsBridge.getAPI(projId, targetApiId);
      } else if (apis.length > 0) {
        activeApi.value = await wailsBridge.getAPI(projId, apis[0].id);
      } else {
        activeApi.value = null;
      }
      if (activeApi.value) {
        await syncActivePoolsIntoApi(activeApi.value, 'open');
      }

      const rememberedFlow = uiState.value.selectedFlowByProject[projId];
      const targetFlowId = keepFlowId ?? activeFlow.value?.id ?? rememberedFlow;
      if (targetFlowId && flows.some((f) => f.id === targetFlowId)) {
        activeFlow.value = await wailsBridge.getFlow(projId, targetFlowId);
      } else if (flows.length > 0) {
        activeFlow.value = await wailsBridge.getFlow(projId, flows[0].id);
      } else {
        activeFlow.value = null;
      }

      const rememberedStress = uiState.value.selectedStressByProject[projId];
      const targetStressId = keepStressId ?? activeStress.value?.id ?? rememberedStress;
      if (targetStressId && stresses.some((s) => s.id === targetStressId)) {
        activeStress.value = await wailsBridge.getStressProfile(projId, targetStressId);
      } else if (stresses.length > 0) {
        activeStress.value = await wailsBridge.getStressProfile(projId, stresses[0].id);
      } else {
        activeStress.value = null;
      }
      syncApiBaseline(activeApi.value);
      syncFlowBaseline(activeFlow.value);
      syncStressBaseline(activeStress.value);
    } finally {
      hydratingEntities = false;
    }
  }

  // initialize restores persisted UI state, OS locale, bootstrap status, and lazily hydrates the remembered active tab.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function initialize(): Promise<void> {
    loading.value = true;
    errorMessage.value = '';
    try {
      const [info, loc, boot, driveSt, rawState] = await Promise.all([
        wailsBridge.getAppInfo(),
        wailsBridge.getLocaleInfo(),
        wailsBridge.getBootstrapStatus(),
        wailsBridge.getCloudDriveStatus(),
        wailsBridge.getUIState(),
      ]);
      appInfo.value = info;
      localeInfo.value = loc;
      bootstrapStatus.value = boot;
      cloudDriveStatus.value = driveSt;
      setActiveLocale(loc.effective);

      if (unsubSyncStatus) unsubSyncStatus();
      unsubSyncStatus = wailsBridge.onSyncStatus((st) => {
        cloudDriveStatus.value = st;
      });
      if (unsubHttpLog) unsubHttpLog();
      unsubHttpLog = wailsBridge.onHttpLog((entry) => {
        httpLogs.value = [entry, ...httpLogs.value].slice(0, 100);
        if (!entry.fromFlow || !selectedHttpLogId.value) selectedHttpLogId.value = entry.id;
        if (!entry.fromFlow && !executingStress.value && (entry.error || entry.statusCode === 0 || entry.statusCode >= 400)) {
          httpLogOpen.value = true;
        }
      });

      try {
        const parsed = JSON.parse(rawState || '{}');
        uiState.value = {
          ...defaultUIState(),
          ...parsed,
          selectedApiByProject: parsed.selectedApiByProject ?? {},
          selectedVariantByProject: parsed.selectedVariantByProject ?? {},
          selectedFlowByProject: parsed.selectedFlowByProject ?? {},
          selectedStressByProject: parsed.selectedStressByProject ?? {},
          collapsedFoldersByProject: parsed.collapsedFoldersByProject ?? {},
          folderOrderByProject: parsed.folderOrderByProject ?? {},
          themeMode: parsed.themeMode === 'dark' ? 'dark' : 'light',
          midiSoundEnabled: parsed.midiSoundEnabled !== undefined ? Boolean(parsed.midiSoundEnabled) : true,
          cloudBackupPromptShown: Boolean(parsed.cloudBackupPromptShown),
        };
      } catch {
        uiState.value = defaultUIState();
      }
      applyThemeMode(uiState.value.themeMode);
      midiSound.setEnabled(uiState.value.midiSoundEnabled);

      await refreshTabHeaders();
      const rememberedProj = uiState.value.activeProjectId;
      if (rememberedProj && openTabs.value.some((tab) => tab.id === rememberedProj)) {
        await selectTab(rememberedProj);
      } else if (openTabs.value.length > 0) {
        await selectTab(openTabs.value[0].id);
      } else {
        activeProject.value = null;
      }
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      errorMessage.value = msg;
    } finally {
      loading.value = false;
    }
  }

  // openSettingsTab switches the main canvas to the pinned Settings, Cloud Backup & License tab.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function openSettingsTab(): Promise<void> {
    midiSound.play('click');
    await flushStateBeforeClose();
    showSettingsTab.value = true;
  }

  // selectTab flushes pending drafts, discards previous project data, and lazily hydrates projectID.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectTab(projectID: string): Promise<void> {
    showSettingsTab.value = false;
    if (activeProject.value && activeProject.value.id !== projectID) {
      await flushStateBeforeClose();
    }
    loading.value = true;
    errorMessage.value = '';
    hydratingEntities = true;
    apiSummaries.value = [];
    activeApi.value = null;
    flowSummaries.value = [];
    activeFlow.value = null;
    lastRun.value = null;
    lastFlowRun.value = null;
    lastFlowBatch.value = null;
    executionHistory.value = [];
    try {
      activeProject.value = await wailsBridge.loadProject(projectID);
      uiState.value.activeProjectId = activeProject.value.id;
      await refreshTabHeaders();
      await refreshActiveProjectEntities();
      await persistUIState();
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      hydratingEntities = false;
      loading.value = false;
    }
  }

  // createProject creates a new name-keyed project tab and switches directly to it.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function createProject(name: string, description = '', initialBaseURL = ''): Promise<void> {
    loading.value = true;
    errorMessage.value = '';
    try {
      const created = await wailsBridge.createProject(name, description, initialBaseURL);
      activeProject.value = created;
      uiState.value.activeProjectId = created.id;
      lastRun.value = null;
      lastFlowRun.value = null;
      lastFlowBatch.value = null;
      await refreshTabHeaders();
      await refreshActiveProjectEntities();
      await persistUIState();
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    } finally {
      loading.value = false;
    }
  }

  // renameProject safely updates the canonical name-ID and refreshes tab headers and scoped entities.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function renameProject(oldID: string, newName: string): Promise<void> {
    loading.value = true;
    errorMessage.value = '';
    try {
      const renamed = await wailsBridge.renameProject(oldID, newName);
      if (activeProject.value?.id === oldID) {
        activeProject.value = renamed;
        uiState.value.activeProjectId = renamed.id;
        await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id);
        await persistUIState();
      }
      await refreshTabHeaders();
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    } finally {
      loading.value = false;
    }
  }

  // closeTab hides a project tab from the top bar and lazily loads the adjacent open tab if needed.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function closeTab(projectID: string): Promise<void> {
    loading.value = true;
    errorMessage.value = '';
    try {
      await wailsBridge.closeProjectTab(projectID);
      await refreshTabHeaders();
      if (activeProject.value?.id === projectID) {
        if (openTabs.value.length > 0) {
          await selectTab(openTabs.value[0].id);
        } else {
          activeProject.value = null;
          uiState.value.activeProjectId = '';
          apiSummaries.value = [];
          activeApi.value = null;
          flowSummaries.value = [];
          activeFlow.value = null;
          lastRun.value = null;
          executionHistory.value = [];
          await persistUIState();
        }
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      loading.value = false;
    }
  }

  // selectBaseUrl persists either a saved environment selection or an inline custom Base URL override.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectBaseUrl(envID: string, customBaseURL: string): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      activeProject.value = await wailsBridge.selectActiveBaseURL(
        activeProject.value.id,
        envID,
        customBaseURL,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // saveEnvironment creates or updates a user-defined Environment Name + Base URL in SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveEnvironment(name: string, baseURL: string, activate = true): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      activeProject.value = await wailsBridge.upsertEnvironment(
        activeProject.value.id,
        name,
        baseURL,
        activate,
      );
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    }
  }

  // renameEnvironment updates an existing user-defined Environment Name and Base URL in SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function renameEnvironment(oldEnvID: string, newName: string, newBaseURL: string): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      activeProject.value = await wailsBridge.renameEnvironment(
        activeProject.value.id,
        oldEnvID,
        newName,
        newBaseURL,
      );
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    }
  }

  // removeEnvironment soft-deletes an environment profile from SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function removeEnvironment(envID: string): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      activeProject.value = await wailsBridge.deleteEnvironment(activeProject.value.id, envID);
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // Floating pool/flow sync alert banner (e.g. when opening/sending an API updates pool values or syncing a folder to QA Flow).
  const poolSyncNotice = ref<{ kind: 'open' | 'send' | 'flow'; message: string } | null>(null);
  let poolSyncTimer: ReturnType<typeof setTimeout> | null = null;

  function showPoolSyncNotice(kind: 'open' | 'send' | 'flow', message: string): void {
    poolSyncNotice.value = { kind, message };
    if (poolSyncTimer) clearTimeout(poolSyncTimer);
    poolSyncTimer = setTimeout(() => {
      poolSyncNotice.value = null;
      poolSyncTimer = null;
    }, 4200);
  }

  function dismissPoolSyncNotice(): void {
    poolSyncNotice.value = null;
    if (poolSyncTimer) {
      clearTimeout(poolSyncTimer);
      poolSyncTimer = null;
    }
  }

  function getDotPathVal(obj: Record<string, unknown>, dotPath: string): unknown {
    const parts = dotPath.split('.').filter(Boolean);
    let cur: unknown = obj;
    for (const seg of parts) {
      if (!cur || typeof cur !== 'object' || Array.isArray(cur)) return undefined;
      cur = (cur as Record<string, unknown>)[seg];
    }
    return cur;
  }

  function setDotPathVal(obj: Record<string, unknown>, dotPath: string, value: unknown): void {
    const parts = dotPath.split('.').filter(Boolean);
    if (parts.length === 0) return;
    let cur: Record<string, unknown> = obj;
    for (let i = 0; i < parts.length - 1; i++) {
      const seg = parts[i];
      if (!cur[seg] || typeof cur[seg] !== 'object' || Array.isArray(cur[seg])) {
        cur[seg] = {};
      }
      cur = cur[seg] as Record<string, unknown>;
    }
    cur[parts[parts.length - 1]] = value;
  }

  function coercePoolVal(fieldType: string, raw: string): unknown {
    const ft = (fieldType || 'string').toLowerCase();
    if (ft === 'integer' || ft === 'number') {
      const num = Number(raw);
      if (raw.trim() !== '' && !Number.isNaN(num)) return num;
    }
    if (ft === 'boolean') {
      if (raw.toLowerCase() === 'true') return true;
      if (raw.toLowerCase() === 'false') return false;
    }
    return raw;
  }

  // syncActivePoolsIntoApi applies active list values and freshly generated pool values into an API's rawBody & schema defaults.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function syncActivePoolsIntoApi(
    api: APIDefinition | null,
    mode: 'open' | 'send',
    sentRequestBody?: string,
  ): Promise<void> {
    if (!api || !api.schema?.length) return;
    const apiVariant = (api.variant ?? '').trim();

    let bodyObj: Record<string, unknown> | null = null;
    try {
      const trimmed = (api.rawBody ?? '').trim();
      const parsed = trimmed ? JSON.parse(trimmed) : {};
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        bodyObj = parsed as Record<string, unknown>;
      }
    } catch {
      bodyObj = null;
    }

    let sentObj: Record<string, unknown> | null = null;
    if (sentRequestBody) {
      try {
        const parsed = JSON.parse(sentRequestBody);
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
          sentObj = parsed as Record<string, unknown>;
        }
      } catch {
        sentObj = null;
      }
    }

    const updatedSummary: string[] = [];
    let bodyChanged = false;

    for (const field of api.schema) {
      if (field.advanced?.mode !== 'pool' || !field.path?.trim()) continue;
      const pool = getPoolById(field.advanced.poolId);
      if (!pool || pool.deletedAt) continue;
      if ((pool.scope || 'global') === 'variant' && pool.variantId?.trim()) {
        if (apiVariant !== pool.variantId.trim()) continue;
      }

      let nextStr = '';
      if (mode === 'send' && sentObj) {
        const sentVal = getDotPathVal(sentObj, field.path);
        if (sentVal !== undefined && sentVal !== null) {
          nextStr = String(sentVal);
        }
      }
      if (!nextStr) {
        if (pool.poolType === 'generator' && pool.generator?.mode && pool.generator.mode !== 'none') {
          try {
            nextStr = await wailsBridge.previewAdvancedFieldValue({
              path: field.path,
              label: field.label || field.path,
              type: field.type || 'string',
              required: Boolean(field.required),
              defaultValue: field.defaultValue ?? '',
              advanced: { ...pool.generator },
            });
          } catch {
            nextStr = pool.activeValue || '';
          }
        } else {
          nextStr = pool.activeValue || pool.values?.[0] || '';
        }
      }

      if (!nextStr) continue;
      const prevVal = bodyObj ? getDotPathVal(bodyObj, field.path) : undefined;
      const nextTyped = coercePoolVal(field.type, nextStr);
      if (bodyObj && String(prevVal ?? '') !== String(nextTyped)) {
        setDotPathVal(bodyObj, field.path, nextTyped);
        bodyChanged = true;
      }
      field.defaultValue = nextStr;
      updatedSummary.push(`${field.path}=${nextStr}`);
    }

    if (bodyChanged && bodyObj) {
      api.rawBody = JSON.stringify(bodyObj, null, 2);
    }

    if (updatedSummary.length > 0) {
      const preview =
        updatedSummary.slice(0, 3).join(' · ') +
        (updatedSummary.length > 3 ? ` (+${updatedSummary.length - 3})` : '');
      const prefix = mode === 'send' ? '⚡ Pools actualizados al enviar: ' : '🎱 Pools sincronizados al abrir: ';
      showPoolSyncNotice(mode, prefix + preview);
    }
  }

  // pruneDeletedApisFromFlows removes any API blocks referencing deletedApiIds across all QA Flows in projId,
  // clears dangling condition jump targets, and returns pre-edit snapshots for Undo restoration.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function pruneDeletedApisFromFlows(projId: string, deletedApiIds: Set<string>): Promise<FlowDefinition[]> {
    if (deletedApiIds.size === 0) return [];
    const preEditSnapshots: FlowDefinition[] = [];
    const summaries = await wailsBridge.listFlows(projId);
    for (const summary of summaries) {
      let flow: FlowDefinition;
      try {
        flow = await wailsBridge.getFlow(projId, summary.id);
      } catch {
        continue;
      }
      const blocks = flow.blocks ?? [];
      const removedBlockIds = new Set<string>();
      for (const blk of blocks) {
        if (blk.type === 'api' && blk.apiId && deletedApiIds.has(blk.apiId)) {
          removedBlockIds.add(blk.id);
        }
      }
      if (removedBlockIds.size === 0) continue;

      preEditSnapshots.push(JSON.parse(JSON.stringify(flow)) as FlowDefinition);
      flow.blocks = blocks.filter((blk) => !removedBlockIds.has(blk.id));
      for (const blk of flow.blocks) {
        if (blk.condition) {
          if (blk.condition.onTrue?.startsWith('jump:') && removedBlockIds.has(blk.condition.onTrue.slice(5))) {
            blk.condition.onTrue = 'continue';
          }
          if (blk.condition.onFalse?.startsWith('jump:') && removedBlockIds.has(blk.condition.onFalse.slice(5))) {
            blk.condition.onFalse = 'continue';
          }
        }
      }
      const saved = await wailsBridge.saveFlow(flow);
      if (activeFlow.value?.id === saved.id) {
        activeFlow.value = saved;
      }
    }
    if (preEditSnapshots.length > 0) {
      flowSummaries.value = await wailsBridge.listFlows(projId);
    }
    return preEditSnapshots;
  }

  // sendFolderToQaFlow creates or updates a QA Flow containing every API in folderName plus a top global Pool block with all active pools.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function sendFolderToQaFlow(folderName: string, folderApis: APISummary[]): Promise<void> {
    if (!activeProject.value || !folderName.trim()) return;
    const projId = activeProject.value.id;
    const cleanFolder = folderName.trim();

    // Always resolve the full live APIs of this folder in the current variant so a sidebar search filter never drops APIs.
    const liveFolderApis = filteredApiSummaries.value.filter((a) => a.folder.trim() === cleanFolder);
    const liveById = new Map(liveFolderApis.map((a) => [a.id, a]));
    const orderedFolderApis: APISummary[] = [];
    const seenIds = new Set<string>();
    for (const api of folderApis) {
      const live = liveById.get(api.id);
      if (live && !seenIds.has(live.id)) {
        orderedFolderApis.push(live);
        seenIds.add(live.id);
      }
    }
    for (const live of liveFolderApis) {
      if (!seenIds.has(live.id)) {
        orderedFolderApis.push(live);
        seenIds.add(live.id);
      }
    }
    if (orderedFolderApis.length === 0) return;

    const effectiveVariant =
      activeVariantId.value && activeVariantId.value !== '__general__'
        ? activeVariantId.value
        : (orderedFolderApis[0]?.variant ?? '').trim();

    const activePools = availablePoolsForVariant(effectiveVariant);
    const buildPoolEntry = (pool: VariablePool): PoolUpdateEntry => {
      const isGen = pool.poolType === 'generator';
      return {
        id: 'pu-' + crypto.randomUUID(),
        targetType: 'pool',
        poolId: pool.id,
        mode: isGen ? 'pool_generate' : 'fixed',
        value: isGen ? '' : pool.activeValue || pool.values[0] || '',
        seqPrefix: '',
        seqStart: 1,
        seqCurrent: 0,
        seqDigits: 0,
      };
    };

    try {
      // Refresh flow summaries and find an existing QA Flow for this folder name inside the same variant.
      flowSummaries.value = await wailsBridge.listFlows(projId);
      const lowerFolder = cleanFolder.toLowerCase();
      const lowerPrefixed = `qa · ${lowerFolder}`;
      const matchesName = (f: FlowSummary): boolean => {
        const n = f.name.trim().toLowerCase();
        return n === lowerFolder || n === lowerPrefixed;
      };
      const existingSummary =
        flowSummaries.value.find((f) => matchesName(f) && (f.variant ?? '').trim() === effectiveVariant) ??
        (!activeVariantId.value
          ? flowSummaries.value.find((f) => matchesName(f) && !(f.variant ?? '').trim())
          : undefined);

      let flow: FlowDefinition;
      let addedApiCount = 0;
      let removedApiCount = 0;
      let addedPoolCount = 0;
      let createdNew = false;

      if (existingSummary) {
        flow = await wailsBridge.getFlow(projId, existingSummary.id);
      } else {
        flow = await wailsBridge.createFlowInVariant(
          projId,
          cleanFolder,
          `Flujo QA generado desde la carpeta "${cleanFolder}" (${orderedFolderApis.length} APIs)`,
          effectiveVariant,
        );
        createdNew = true;
      }

      if (!flow.blocks) flow.blocks = [];

      // Ensure Block #1 at the very top is a pool_update block holding all active pools (and pruning deleted pools).
      const activePoolIdSet = new Set(activePools.map((p) => p.id));
      const firstBlk = flow.blocks[0];
      if (firstBlk && firstBlk.type === 'pool_update') {
        firstBlk.poolUpdates = (firstBlk.poolUpdates ?? []).filter(
          (e) => (e.targetType || 'pool') !== 'pool' || !e.poolId || activePoolIdSet.has(e.poolId),
        );
        const existingPoolIds = new Set(
          firstBlk.poolUpdates
            .filter((e) => (e.targetType || 'pool') === 'pool' && e.poolId)
            .map((e) => e.poolId),
        );
        for (const pool of activePools) {
          if (!existingPoolIds.has(pool.id)) {
            firstBlk.poolUpdates.push(buildPoolEntry(pool));
            addedPoolCount++;
          }
        }
      } else if (activePools.length > 0) {
        const topPoolBlock: FlowBlock = {
          id: 'pool-' + crypto.randomUUID(),
          type: 'pool_update',
          label: 'Pools globales / iniciales',
          enabled: true,
          poolUpdates: activePools.map(buildPoolEntry),
        };
        flow.blocks.unshift(topPoolBlock);
        addedPoolCount = activePools.length;
      }

      // Sync API blocks with the folder's current APIs:
      // 1. Remove any API blocks whose apiId was deleted or removed from this folder.
      // 2. Keep existing matching API blocks (preserving overrides/extractors/conditions) and refresh labels.
      // 3. Append any newly added folder APIs.
      const folderApiById = new Map(orderedFolderApis.map((a) => [a.id, a]));
      const removedBlockIds = new Set<string>();
      flow.blocks = flow.blocks.filter((blk) => {
        if (blk.type !== 'api') return true;
        const matched = blk.apiId ? folderApiById.get(blk.apiId) : undefined;
        if (!matched) {
          removedBlockIds.add(blk.id);
          removedApiCount++;
          return false;
        }
        blk.label = matched.name;
        return true;
      });
      if (removedBlockIds.size > 0) {
        for (const blk of flow.blocks) {
          if (blk.condition) {
            if (blk.condition.onTrue?.startsWith('jump:') && removedBlockIds.has(blk.condition.onTrue.slice(5))) {
              blk.condition.onTrue = 'continue';
            }
            if (blk.condition.onFalse?.startsWith('jump:') && removedBlockIds.has(blk.condition.onFalse.slice(5))) {
              blk.condition.onFalse = 'continue';
            }
          }
        }
      }

      const existingApiIds = new Set(
        flow.blocks.filter((b) => b.type === 'api' && b.apiId).map((b) => b.apiId),
      );
      for (const api of orderedFolderApis) {
        if (existingApiIds.has(api.id)) continue;
        flow.blocks.push({
          id: 'blk-' + crypto.randomUUID(),
          type: 'api',
          label: api.name,
          enabled: true,
          apiId: api.id,
          bodyOverrides: {},
          headerOverrides: {},
          queryOverrides: {},
          extractors: [],
        });
        addedApiCount++;
      }

      const saved = await wailsBridge.saveFlow(flow);
      flowSummaries.value = await wailsBridge.listFlows(projId);
      activeFlow.value = saved;
      uiState.value.selectedFlowByProject[projId] = saved.id;
      await setActiveSection('flows');
      midiSound.play('success');
      const deltaParts: string[] = [];
      if (addedApiCount > 0) deltaParts.push(`+${addedApiCount} API(s)`);
      if (removedApiCount > 0) deltaParts.push(`-${removedApiCount} eliminada(s)`);
      if (addedPoolCount > 0) deltaParts.push(`+${addedPoolCount} pool(s)`);
      const deltaText = deltaParts.length > 0 ? deltaParts.join(', ') : 'sin cambios';
      showPoolSyncNotice(
        'flow',
        createdNew
          ? `🔀 Flujo QA '${saved.name}' creado con ${addedPoolCount} pool(s) arriba y ${addedApiCount} API(s).`
          : `🔀 Flujo QA '${saved.name}' actualizado (${deltaText}).`,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // selectApi saves any pending edits on the current API before lazily loading apiID.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectApi(apiID: string): Promise<void> {
    if (!activeProject.value) return;
    if (activeApi.value && activeApi.value.id !== apiID) {
      await flushStateBeforeClose();
    }
    errorMessage.value = '';
    hydratingEntities = true;
    try {
      const loaded = await wailsBridge.getAPI(activeProject.value.id, apiID);
      await syncActivePoolsIntoApi(loaded, 'open');
      activeApi.value = loaded;
      syncApiBaseline(activeApi.value);
      uiState.value.selectedApiByProject[activeProject.value.id] = apiID;
      await persistUIState();
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      hydratingEntities = false;
    }
  }

  // createApi creates a new name-keyed API inside activeProject (scoped to the active variant if selected).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function createApi(
    name: string,
    folder: string,
    method: string,
    path: string,
    variantOverride?: string,
  ): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      const effectiveVariant =
        variantOverride !== undefined
          ? variantOverride === '__general__'
            ? ''
            : variantOverride
          : activeVariantId.value && activeVariantId.value !== '__general__'
            ? activeVariantId.value
            : '';
      const created = await wailsBridge.createAPIInVariant(
        activeProject.value.id,
        name,
        folder,
        effectiveVariant,
        method,
        path,
      );
      const projId = activeProject.value.id;
      activeApi.value = created;
      uiState.value.selectedApiByProject[projId] = created.id;
      await refreshActiveProjectEntities(created.id, activeFlow.value?.id);
      await persistUIState();
      pushChange(
        'apis',
        'create',
        `Alta API '${created.name}'`,
        async () => {
          await wailsBridge.deleteAPI(projId, created.id);
          await refreshActiveProjectEntities(undefined, activeFlow.value?.id, activeStress.value?.id);
        },
        projId,
      );
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    }
  }

  // saveActiveApi persists the currently edited APIDefinition to SQLite and clears its pending-save flag.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveActiveApi(): Promise<void> {
    if (!activeApi.value) return;
    savingApi.value = true;
    errorMessage.value = '';
    try {
      const saved = await wailsBridge.saveAPI(activeApi.value);
      hydratingEntities = true;
      try {
        activeApi.value = saved;
      } finally {
        hydratingEntities = false;
      }
      delete dirtyApiDrafts.value[dirtyApiKey(saved.projectId, saved.id)];
      apiSummaries.value = await wailsBridge.listAPIs(saved.projectId);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    } finally {
      savingApi.value = false;
    }
  }

  // saveAllPendingChanges commits every dirty API draft, active flow, active stress profile, and UI state.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveAllPendingChanges(): Promise<number> {
    savingApi.value = true;
    let savedCount = 0;
    try {
      if (activeApi.value) {
        dirtyApiDrafts.value[dirtyApiKey(activeApi.value.projectId, activeApi.value.id)] = JSON.parse(
          JSON.stringify(activeApi.value),
        );
      }
      const entries = Object.entries(dirtyApiDrafts.value);
      for (const [key, draft] of entries) {
        const saved = await wailsBridge.saveAPI(draft);
        delete dirtyApiDrafts.value[key];
        savedCount++;
        if (activeApi.value && activeApi.value.id === saved.id && activeApi.value.projectId === saved.projectId) {
          hydratingEntities = true;
          try {
            activeApi.value = saved;
          } finally {
            hydratingEntities = false;
          }
        }
      }
      if (activeProject.value) {
        apiSummaries.value = await wailsBridge.listAPIs(activeProject.value.id);
      }
      if (activeFlow.value) {
        await wailsBridge.saveFlow(activeFlow.value);
      }
      if (activeStress.value) {
        await wailsBridge.saveStressProfile(activeStress.value);
      }
      await persistUIState();
      return savedCount;
    } finally {
      savingApi.value = false;
    }
  }

  // handleSaveShortcut processes Ctrl+S globally, prompting when >1 API has pending edits before saving all vs current.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function handleSaveShortcut(
    title: string,
    multiPromptFn: (count: number, names: string) => string,
    saveAllLabel: string,
    savedSingleLabel: string,
    savedAllLabel: (count: number) => string,
  ): Promise<void> {
    if (activeApi.value && isApiDirty(activeApi.value.id)) {
      dirtyApiDrafts.value[dirtyApiKey(activeApi.value.projectId, activeApi.value.id)] = JSON.parse(
        JSON.stringify(activeApi.value),
      );
    }
    const dirtyList = Object.values(dirtyApiDrafts.value);
    if (dirtyList.length > 1) {
      const names = dirtyList.map((d) => d.name || d.id).join(', ');
      const saveAll = await askConfirm(title, multiPromptFn(dirtyList.length, names), saveAllLabel);
      if (saveAll) {
        const n = await saveAllPendingChanges();
        midiSound.play('save');
        lastSaveFlash.value = savedAllLabel(n);
      } else {
        if (activeApi.value) await saveActiveApi();
        if (activeFlow.value) await wailsBridge.saveFlow(activeFlow.value);
        if (activeStress.value) await wailsBridge.saveStressProfile(activeStress.value);
        await persistUIState();
        midiSound.play('save');
        lastSaveFlash.value = savedSingleLabel;
      }
    } else {
      await saveAllPendingChanges();
      midiSound.play('save');
      lastSaveFlash.value = savedSingleLabel;
    }
    setTimeout(() => {
      lastSaveFlash.value = '';
    }, 2000);
  }

  // duplicateApi clones an API inside activeProject with a -copy suffix.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function duplicateApi(apiID: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    errorMessage.value = '';
    try {
      const clone = await wailsBridge.duplicateAPI(projId, apiID);
      uiState.value.selectedApiByProject[projId] = clone.id;
      await refreshActiveProjectEntities(clone.id, activeFlow.value?.id);
      await persistUIState();
      pushChange(
        'apis',
        'create',
        `Duplicar API '${clone.name}'`,
        async () => {
          await wailsBridge.deleteAPI(projId, clone.id);
          await refreshActiveProjectEntities(undefined, activeFlow.value?.id, activeStress.value?.id);
        },
        projId,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // renameApi updates an API's display name and canonical name-ID safely.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function renameApi(oldID: string, newName: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const oldName = apiSummaries.value.find((a) => a.id === oldID)?.name ?? oldID;
    errorMessage.value = '';
    try {
      const renamed = await wailsBridge.renameAPI(projId, oldID, newName);
      uiState.value.selectedApiByProject[projId] = renamed.id;
      await refreshActiveProjectEntities(renamed.id, activeFlow.value?.id);
      await persistUIState();
      pushChange(
        'apis',
        'rename',
        `Renombrar API '${oldName}' → '${renamed.name}'`,
        async () => {
          const reverted = await wailsBridge.renameAPI(projId, renamed.id, oldName);
          uiState.value.selectedApiByProject[projId] = reverted.id;
          await refreshActiveProjectEntities(reverted.id, activeFlow.value?.id, activeStress.value?.id);
          await persistUIState();
        },
        projId,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // deleteApi soft-deletes an API from activeProject (capturing a full Undo snapshot).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteApi(apiID: string): Promise<void> {
    await deleteApis([apiID]);
  }

  // deleteApis soft-deletes multiple APIs from activeProject in a single batch refresh (capturing full Undo snapshots).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteApis(apiIDs: string[]): Promise<void> {
    if (!activeProject.value) return;
    const uniqueIds = Array.from(new Set(apiIDs.map((id) => id.trim()).filter(Boolean)));
    if (uniqueIds.length === 0) return;
    const projId = activeProject.value.id;
    errorMessage.value = '';
    try {
      const snapshots: APIDefinition[] = [];
      for (const id of uniqueIds) {
        try {
          snapshots.push(await wailsBridge.getAPI(projId, id));
        } catch {
          // Ignore unreadable snapshot.
        }
      }
      for (const id of uniqueIds) {
        await wailsBridge.deleteAPI(projId, id);
        delete dirtyApiDrafts.value[dirtyApiKey(projId, id)];
      }
      const affectedFlowSnapshots = await pruneDeletedApisFromFlows(projId, new Set(uniqueIds));
      const deletedActive = !!activeApi.value && uniqueIds.includes(activeApi.value.id);
      const nextKeep = deletedActive ? undefined : activeApi.value?.id;
      await refreshActiveProjectEntities(nextKeep, activeFlow.value?.id);

      if (snapshots.length > 0) {
        const label =
          snapshots.length === 1
            ? `Borrado API '${snapshots[0].name}'`
            : `Borrado ${snapshots.length} APIs`;
        pushChange(
          'apis',
          'delete',
          label,
          async () => {
            for (const snap of snapshots) {
              await wailsBridge.saveAPI(snap);
            }
            for (const flowSnap of affectedFlowSnapshots) {
              await wailsBridge.saveFlow(flowSnap);
            }
            await refreshActiveProjectEntities(snapshots[0].id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // renameFolder updates the folder name for every API inside oldFolderName while preserving order and collapsed state.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function renameFolder(oldFolderName: string, newFolderName: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const fromName = oldFolderName.trim();
    const toName = newFolderName.trim();
    if (!fromName || !toName || fromName === toName) return;

    const payload: APIOrderItem[] = apiSummaries.value.map((a) => ({
      id: a.id,
      folder: a.folder.trim() === fromName ? toName : a.folder.trim(),
      sortOrder: a.sortOrder,
    }));
    await reorderProjectApis(payload);

    const collapsed = uiState.value.collapsedFoldersByProject[projId];
    if (collapsed && collapsed.includes(fromName)) {
      uiState.value.collapsedFoldersByProject[projId] = collapsed.map((f) => (f === fromName ? toName : f));
    }
    const order = uiState.value.folderOrderByProject[projId];
    if (order && order.includes(fromName)) {
      uiState.value.folderOrderByProject[projId] = order.map((f) => (f === fromName ? toName : f));
    }
    await persistUIState();
  }

  // deleteFolder soft-deletes every API inside folderName for activeProject and cleans folder UI metadata.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteFolder(folderName: string): Promise<void> {
    await deleteFolders([folderName]);
  }

  // deleteFolders soft-deletes all APIs across multiple named folders and cleans folder UI metadata (with full Undo snapshots).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteFolders(folderNames: string[]): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const targetFolders = new Set(folderNames.map((f) => f.trim()).filter(Boolean));
    if (targetFolders.size === 0) return;
    errorMessage.value = '';
    try {
      const targets = apiSummaries.value.filter((a) => targetFolders.has(a.folder.trim()));
      const snapshots: APIDefinition[] = [];
      for (const api of targets) {
        try {
          snapshots.push(await wailsBridge.getAPI(projId, api.id));
        } catch {
          // Ignore unreadable item.
        }
      }
      for (const api of targets) {
        await wailsBridge.deleteAPI(projId, api.id);
        delete dirtyApiDrafts.value[dirtyApiKey(projId, api.id)];
      }
      const affectedFlowSnapshots = await pruneDeletedApisFromFlows(
        projId,
        new Set(targets.map((a) => a.id)),
      );

      const collapsed = uiState.value.collapsedFoldersByProject[projId];
      if (collapsed) {
        uiState.value.collapsedFoldersByProject[projId] = collapsed.filter((f) => !targetFolders.has(f));
      }
      const order = uiState.value.folderOrderByProject[projId];
      if (order) {
        uiState.value.folderOrderByProject[projId] = order.filter((f) => !targetFolders.has(f));
      }

      const deletedActive = targets.some((a) => a.id === activeApi.value?.id);
      const nextKeep = deletedActive ? undefined : activeApi.value?.id;
      await refreshActiveProjectEntities(nextKeep, activeFlow.value?.id);
      await persistUIState();

      if (snapshots.length > 0) {
        const folderList = Array.from(targetFolders).join(', ');
        pushChange(
          'apis',
          'delete',
          `Borrado carpeta(s) '${folderList}' (${snapshots.length} APIs)`,
          async () => {
            for (const snap of snapshots) {
              await wailsBridge.saveAPI(snap);
            }
            for (const flowSnap of affectedFlowSnapshots) {
              await wailsBridge.saveFlow(flowSnap);
            }
            await refreshActiveProjectEntities(snapshots[0].id, activeFlow.value?.id, activeStress.value?.id);
          },
          projId,
        );
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // executeActiveApi saves and runs activeApi against activeProject's resolved Base URL and refreshes history.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function executeActiveApi(): Promise<void> {
    if (!activeApi.value || !activeProject.value) return;
    executing.value = true;
    errorMessage.value = '';
    midiSound.play('send');
    try {
      const wasDirty = isApiDirty(activeApi.value.id);
      const rec = await wailsBridge.executeAPI(activeApi.value, '', '');
      lastRun.value = rec;
      // Reflect freshly generated / active Pool values that were actually sent over HTTP back into the editor + toast alert.
      await syncActivePoolsIntoApi(activeApi.value, 'send', rec.requestBody);
      if (!wasDirty) {
        syncApiBaseline(activeApi.value);
      }
      executionHistory.value = await wailsBridge.listExecutionHistory(activeProject.value.id, '', 60);
      apiSummaries.value = await wailsBridge.listAPIs(activeProject.value.id);
      if (rec.error) {
        showError('LPOST // REQUEST ERROR', rec.error);
      } else if (rec.statusCode >= 200 && rec.statusCode < 400 && rec.assertionsPass) {
        midiSound.play('success');
      } else {
        midiSound.play('error');
      }
    } catch (err) {
      showError('LPOST // REQUEST ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      executing.value = false;
    }
  }

  // restoreHistoryRun loads a past request & response snapshot back into the active editor and response viewer.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function restoreHistoryRun(rec: ExecutionRecord): Promise<void> {
    lastRun.value = rec;
    if (rec.apiId && activeProject.value && apiSummaries.value.some((a) => a.id === rec.apiId)) {
      const api = await wailsBridge.getAPI(activeProject.value.id, rec.apiId);
      api.method = rec.method;
      if (rec.requestBody) {
        api.rawBody = rec.requestBody;
      }
      activeApi.value = api;
    } else if (activeApi.value) {
      activeApi.value.method = rec.method;
      activeApi.value.rawBody = rec.requestBody;
    }
  }

  // clearHistory deletes one history record or clears all history for activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function clearHistory(recordID = ''): Promise<void> {
    if (!activeProject.value) return;
    await wailsBridge.deleteExecutionHistory(activeProject.value.id, recordID);
    executionHistory.value = await wailsBridge.listExecutionHistory(activeProject.value.id, '', 60);
  }

  // clearHistoryByScope deletes execution history strictly for one API or one Variant without affecting other variants.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function clearHistoryByScope(apiID = '', variantID = ''): Promise<void> {
    if (!activeProject.value) return;
    await wailsBridge.deleteExecutionHistoryByScope(activeProject.value.id, apiID, variantID);
    executionHistory.value = await wailsBridge.listExecutionHistory(activeProject.value.id, '', 60);
    if (apiID && lastRun.value?.apiId === apiID) {
      lastRun.value = null;
    }
  }

  // selectFlow saves pending edits on the current flow before lazily loading flowID.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectFlow(flowID: string): Promise<void> {
    if (!activeProject.value) return;
    if (activeFlow.value && activeFlow.value.id !== flowID) {
      await flushStateBeforeClose();
    }
    errorMessage.value = '';
    hydratingEntities = true;
    try {
      activeFlow.value = await wailsBridge.getFlow(activeProject.value.id, flowID);
      syncFlowBaseline(activeFlow.value);
      uiState.value.selectedFlowByProject[activeProject.value.id] = flowID;
      lastFlowRun.value = null;
      lastFlowBatch.value = null;
      await persistUIState();
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      hydratingEntities = false;
    }
  }

  // createFlow creates a new visual workflow inside activeProject (scoped to the active variant if selected).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function createFlow(name: string, description = '', variantOverride?: string): Promise<void> {
    if (!activeProject.value) return;
    errorMessage.value = '';
    try {
      const effectiveVariant =
        variantOverride !== undefined
          ? variantOverride === '__general__'
            ? ''
            : variantOverride
          : activeVariantId.value && activeVariantId.value !== '__general__'
            ? activeVariantId.value
            : '';
      const projId = activeProject.value.id;
      const created = await wailsBridge.createFlowInVariant(
        projId,
        name,
        description,
        effectiveVariant,
      );
      activeFlow.value = created;
      uiState.value.selectedFlowByProject[projId] = created.id;
      await refreshActiveProjectEntities(activeApi.value?.id, created.id);
      await persistUIState();
      pushChange(
        'flows',
        'create',
        `Alta Flujo QA '${created.name}'`,
        async () => {
          await wailsBridge.deleteFlow(projId, created.id);
          await refreshActiveProjectEntities(activeApi.value?.id, undefined, activeStress.value?.id);
        },
        projId,
      );
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    }
  }

  // saveActiveFlow persists workflow blocks, input params, and batch scenarios to SQLite.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveActiveFlow(): Promise<void> {
    if (!activeFlow.value) return;
    savingFlow.value = true;
    errorMessage.value = '';
    try {
      const saved = await wailsBridge.saveFlow(activeFlow.value);
      activeFlow.value = saved;
      flowSummaries.value = await wailsBridge.listFlows(saved.projectId);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      showError('LPOST // ERROR', msg);
      throw err;
    } finally {
      savingFlow.value = false;
    }
  }

  // renameFlow updates a workflow's display name and canonical name-ID safely.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function renameFlow(oldID: string, newName: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    const oldName = flowSummaries.value.find((f) => f.id === oldID)?.name ?? oldID;
    errorMessage.value = '';
    try {
      const renamed = await wailsBridge.renameFlow(projId, oldID, newName);
      uiState.value.selectedFlowByProject[projId] = renamed.id;
      await refreshActiveProjectEntities(activeApi.value?.id, renamed.id);
      await persistUIState();
      pushChange(
        'flows',
        'rename',
        `Renombrar Flujo '${oldName}' → '${renamed.name}'`,
        async () => {
          const reverted = await wailsBridge.renameFlow(projId, renamed.id, oldName);
          uiState.value.selectedFlowByProject[projId] = reverted.id;
          await refreshActiveProjectEntities(activeApi.value?.id, reverted.id, activeStress.value?.id);
          await persistUIState();
        },
        projId,
      );
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  // deleteFlow soft-deletes a workflow from SQLite (capturing a full Undo snapshot).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteFlow(flowID: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    errorMessage.value = '';
    try {
      let snapshot: FlowDefinition | null = null;
      try {
        snapshot = await wailsBridge.getFlow(projId, flowID);
      } catch {
        // Ignore if unreadable.
      }
      await wailsBridge.deleteFlow(projId, flowID);
      const nextKeep = activeFlow.value?.id === flowID ? undefined : activeFlow.value?.id;
      await refreshActiveProjectEntities(activeApi.value?.id, nextKeep);
      if (snapshot) {
        const snap = snapshot;
        pushChange(
          'flows',
          'delete',
          `Borrado Flujo QA '${snap.name}'`,
          async () => {
            await wailsBridge.saveFlow(snap);
            await refreshActiveProjectEntities(activeApi.value?.id, snap.id, activeStress.value?.id);
          },
          projId,
        );
      }
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    }
  }

  function observeFlow(requestId: string): () => void {
    return wailsBridge.onFlowProgress(({ step, ...progress }) => {
      if (progress.requestId !== requestId) return;
      if (liveFlow.value?.runId !== progress.runId) liveFlow.value = { ...progress, steps: {} };
      if (step.skipReason !== 'once' || !liveFlow.value.steps[step.blockId]) {
        liveFlow.value.steps[step.blockId] = step;
      }
    });
  }

  // executeActiveFlow saves and executes activeFlow with optional runtime variable and environment/Base URL overrides.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function executeActiveFlow(
    envOverride = '',
    baseURLOverride = '',
    varOverrides: Record<string, string> = {},
  ): Promise<void> {
    const flow = activeFlow.value;
    if (!flow || !activeProject.value || executingFlow.value) return;
    const requestId = crypto.randomUUID();
    const unsubscribe = observeFlow(requestId);
    executingFlow.value = true;
    lastFlowRun.value = null;
    lastFlowBatch.value = null;
    liveFlow.value = null;
    errorMessage.value = '';
    try {
      const res = await wailsBridge.executeFlowLive(flow, envOverride, baseURLOverride, varOverrides, requestId);
      if (activeProject.value?.id !== flow.projectId) return;
      lastFlowRun.value = res;
      flowSummaries.value = await wailsBridge.listFlows(flow.projectId);
      qaApiIssues.value = await wailsBridge.getLatestQAAPIIssues(flow.projectId).catch(() => []);
      executionHistory.value = await wailsBridge.listExecutionHistory(flow.projectId, '', 60);
    } catch (err) {
      showError('LPOST // FLOW ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      unsubscribe();
      executingFlow.value = false;
    }
  }

  // executeActiveFlowBatch saves and runs activeFlow sequentially across all enabled batch scenarios.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function executeActiveFlowBatch(envOverride = '', baseURLOverride = ''): Promise<void> {
    const flow = activeFlow.value;
    if (!flow || !activeProject.value || executingFlow.value) return;
    const requestId = crypto.randomUUID();
    const unsubscribe = observeFlow(requestId);
    executingFlow.value = true;
    lastFlowRun.value = null;
    lastFlowBatch.value = null;
    liveFlow.value = null;
    errorMessage.value = '';
    try {
      const res = await wailsBridge.executeFlowBatchLive(flow, envOverride, baseURLOverride, requestId);
      if (activeProject.value?.id !== flow.projectId) return;
      lastFlowBatch.value = res;
      flowSummaries.value = await wailsBridge.listFlows(flow.projectId);
      qaApiIssues.value = await wailsBridge.getLatestQAAPIIssues(flow.projectId).catch(() => []);
      executionHistory.value = await wailsBridge.listExecutionHistory(flow.projectId, '', 60);
    } catch (err) {
      showError('LPOST // BATCH ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      unsubscribe();
      executingFlow.value = false;
    }
  }

  // generateDBPrompt invokes the Phase 3 AI database & seed prompt generator.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function generateDBPrompt(req: DBPromptRequest): Promise<DBPromptResult> {
    const res = await wailsBridge.generateDBPrompt(req);
    lastDBPrompt.value = res;
    return res;
  }

  // selectStressProfile saves pending edits before lazily loading profileID.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectStressProfile(profileID: string): Promise<void> {
    if (!activeProject.value) return;
    if (activeStress.value && activeStress.value.id !== profileID) {
      await flushStateBeforeClose();
    }
    hydratingEntities = true;
    try {
      activeStress.value = await wailsBridge.getStressProfile(activeProject.value.id, profileID);
      syncStressBaseline(activeStress.value);
      uiState.value.selectedStressByProject[activeProject.value.id] = profileID;
      await persistUIState();
    } catch (err) {
      showError('LPOST // ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      hydratingEntities = false;
    }
  }

  // createStressProfile creates a new stress profile inside activeProject (scoped to active variant if selected).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function createStressProfile(
    name: string,
    targetType = 'api',
    targetID = '',
    variantOverride?: string,
  ): Promise<void> {
    if (!activeProject.value) return;
    const effectiveVariant =
      variantOverride !== undefined
        ? variantOverride === '__general__'
          ? ''
          : variantOverride
        : activeVariantId.value && activeVariantId.value !== '__general__'
          ? activeVariantId.value
          : '';
    const defaultTarget =
      targetID ||
      (targetType === 'flow'
        ? filteredFlowSummaries.value[0]?.id ?? flowSummaries.value[0]?.id ?? ''
        : filteredApiSummaries.value[0]?.id ?? apiSummaries.value[0]?.id ?? '');
    const projId = activeProject.value.id;
    const created = await wailsBridge.createStressProfileInVariant(
      projId,
      name,
      targetType,
      defaultTarget,
      effectiveVariant,
    );
    uiState.value.selectedStressByProject[projId] = created.id;
    await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, created.id);
    await persistUIState();
    pushChange(
      'stress',
      'create',
      `Alta Perfil Estrés '${created.name}'`,
      async () => {
        await wailsBridge.deleteStressProfile(projId, created.id);
        await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, undefined);
      },
      projId,
    );
  }

  // deleteStressProfile soft-deletes a stress profile from activeProject (capturing a full Undo snapshot).
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function deleteStressProfile(profileID: string): Promise<void> {
    if (!activeProject.value) return;
    const projId = activeProject.value.id;
    let snapshot: StressProfile | null = null;
    try {
      snapshot = await wailsBridge.getStressProfile(projId, profileID);
    } catch {
      // Ignore if unreadable.
    }
    await wailsBridge.deleteStressProfile(projId, profileID);
    const keepStress = activeStress.value?.id === profileID ? undefined : activeStress.value?.id;
    await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, keepStress);
    if (snapshot) {
      const snap = snapshot;
      pushChange(
        'stress',
        'delete',
        `Borrado Perfil Estrés '${snap.name}'`,
        async () => {
          await wailsBridge.saveStressProfile(snap);
          await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, snap.id);
        },
        projId,
      );
    }
  }

  // executeActiveStress runs the active stress profile in Go goroutines while streaming live metrics.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function executeActiveStress(): Promise<void> {
    if (!activeStress.value || !activeProject.value) return;
    executingStress.value = true;
    liveStressTick.value = null;
    liveStressTimeline.value = [];
    lastStressResult.value = null;
    const unsubscribe = wailsBridge.onStressMetrics((tick) => {
      liveStressTick.value = tick;
      liveStressTimeline.value = [...liveStressTimeline.value, tick].slice(-60);
    });
    try {
      const res = await wailsBridge.executeStress(activeStress.value);
      lastStressResult.value = res;
      if (res.timeline && res.timeline.length > 0) {
        liveStressTimeline.value = res.timeline.slice(-60);
        liveStressTick.value = res.timeline[res.timeline.length - 1];
      }
      stressSummaries.value = await wailsBridge.listStressProfiles(activeProject.value.id);
      executionHistory.value = await wailsBridge.listExecutionHistory(activeProject.value.id, '', 60);
    } catch (err) {
      showError('LPOST // STRESS ERROR', err instanceof Error ? err.message : String(err));
    } finally {
      unsubscribe();
      executingStress.value = false;
    }
  }

  // stopActiveStress cancels the currently running Go load engine.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function stopActiveStress(): Promise<void> {
    await wailsBridge.stopStressRun();
  }

  // exportActiveStress returns formatted lpost.stress v1 JSON for activeStress.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportActiveStress(): Promise<string> {
    if (!activeProject.value || !activeStress.value) return '';
    return wailsBridge.exportStressJSON(activeProject.value.id, activeStress.value.id);
  }

  // importStress imports an lpost.stress v1 JSON bundle into activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function importStress(rawJSON: string, mode: ImportMode): Promise<StressImportResult> {
    if (!activeProject.value) {
      throw new Error('Select or create a project before importing lpost.stress');
    }
    const res = await wailsBridge.importStressJSON(activeProject.value.id, rawJSON, mode);
    await refreshActiveProjectEntities(activeApi.value?.id, activeFlow.value?.id, res.profileId);
    return res;
  }

  // exportActiveProject returns formatted lpost.project v1 JSON containing all configured project entities.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportActiveProject(scrubSecrets = false): Promise<string> {
    if (!activeProject.value) return '';
    return wailsBridge.exportProjectJSONWithOptions(activeProject.value.id, scrubSecrets);
  }

  // exportActiveApi returns formatted lpost.api v1 JSON with optional secret scrubbing.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportActiveApi(scrubSecrets = false): Promise<string> {
    if (!activeProject.value || !activeApi.value) return '';
    return wailsBridge.exportAPIJSON(activeProject.value.id, activeApi.value.id, scrubSecrets);
  }

  // exportActiveSchema returns standalone lpost.schema v1 JSON for activeApi.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportActiveSchema(): Promise<string> {
    if (!activeProject.value || !activeApi.value) return '';
    return wailsBridge.exportSchemaJSON(activeProject.value.id, activeApi.value.id);
  }

  // exportActiveFlow returns formatted lpost.flow v1 JSON with optional embedded APIs.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportActiveFlow(includeAPIs = true): Promise<string> {
    if (!activeProject.value || !activeFlow.value) return '';
    return wailsBridge.exportFlowJSON(activeProject.value.id, activeFlow.value.id, includeAPIs);
  }

  // exportRunSnapshot returns lpost.run v1 JSON for an execution history record.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function exportRunSnapshot(recordID: string): Promise<string> {
    return wailsBridge.exportRunJSON(recordID);
  }

  // importProject applies name-based upsert or copy import and activates the resulting tab.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function importProject(rawJSON: string, mode: ImportMode): Promise<ImportResult> {
    errorMessage.value = '';
    const res = await wailsBridge.importProjectJSON(rawJSON, mode);
    activeProject.value = res.project;
    uiState.value.activeProjectId = res.projectId;
    await refreshTabHeaders();
    await refreshActiveProjectEntities();
    await persistUIState();
    return res;
  }

  // injectProjectIntoActive smart-merges a full solution JSON into the active project without deleting existing items.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function injectProjectIntoActive(rawJSON: string): Promise<ProjectMergeResult> {
    if (!activeProject.value) {
      throw new Error('Select or create a project before injecting a solution bundle');
    }
    errorMessage.value = '';
    const keepApi = activeApi.value?.id;
    const keepFlow = activeFlow.value?.id;
    const keepStress = activeStress.value?.id;
    const res = await wailsBridge.injectProjectJSON(activeProject.value.id, rawJSON);
    activeProject.value = res.project;
    await refreshTabHeaders();
    await refreshActiveProjectEntities(keepApi, keepFlow, keepStress);
    await persistUIState();
    return res;
  }

  // importApi imports an lpost.api v1 bundle into activeProject using upsert or copy mode.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function importApi(rawJSON: string, mode: ImportMode): Promise<APIImportResult> {
    if (!activeProject.value) {
      throw new Error('Select or create a project before importing lpost.api');
    }
    const res = await wailsBridge.importAPIJSON(activeProject.value.id, rawJSON, mode);
    await refreshActiveProjectEntities(res.apiId, activeFlow.value?.id);
    return res;
  }

  // importFlow imports an lpost.flow v1 bundle (auto-upserting embedded APIs) into activeProject.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function importFlow(rawJSON: string, mode: ImportMode): Promise<FlowImportResult> {
    if (!activeProject.value) {
      throw new Error('Select or create a project before importing lpost.flow');
    }
    const res = await wailsBridge.importFlowJSON(activeProject.value.id, rawJSON, mode);
    await refreshActiveProjectEntities(activeApi.value?.id, res.flowId);
    return res;
  }

  // importPostman converts a Postman Collection v2.1 JSON into LPost APIs.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function importPostman(rawJSON: string): Promise<PostmanImportResult> {
    const targetProj = activeProject.value?.id ?? '';
    const res = await wailsBridge.importPostmanCollection(targetProj, rawJSON);
    await selectTab(res.projectId);
    return res;
  }

  // setLanguage updates the persisted language preference ("auto" | "en" | "es").
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function setLanguage(pref: string): Promise<void> {
    const updated = await wailsBridge.setLanguagePreference(pref);
    localeInfo.value = updated;
    setActiveLocale(updated.effective);
  }

  // saveBootstrap encrypts and stores first-run credentials, base URL, and local server port.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveBootstrap(input: BootstrapInput): Promise<BootstrapStatus> {
    const status = await wailsBridge.initializeBootstrap(input);
    bootstrapStatus.value = status;
    await refreshTabHeaders();
    if (!activeProject.value && openTabs.value.length > 0) {
      await selectTab(openTabs.value[0].id);
    }
    return status;
  }

  // refreshCloudDriveStatus fetches the latest redacted Cloud Drive backup status from Go.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function refreshCloudDriveStatus(): Promise<CloudDriveStatus> {
    const st = await wailsBridge.getCloudDriveStatus();
    cloudDriveStatus.value = st;
    return st;
  }

  // saveDriveConfig persists Cloud Drive provider, OAuth Client ID/secret, and sync options encrypted locally.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function saveDriveConfig(input: CloudDriveConfigInput): Promise<CloudDriveStatus> {
    const st = await wailsBridge.saveCloudDriveConfig(input);
    cloudDriveStatus.value = st;
    return st;
  }

  // loginDrive launches the OAuth 2.0 PKCE browser sign-in flow for Google Drive.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function loginDrive(): Promise<CloudDriveStatus> {
    loggingInDrive.value = true;
    try {
      const st = await wailsBridge.loginCloudDrive();
      cloudDriveStatus.value = st;
      return st;
    } finally {
      loggingInDrive.value = false;
    }
  }

  // disconnectDrive clears stored Cloud Drive OAuth tokens while keeping local projects intact.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function disconnectDrive(): Promise<CloudDriveStatus> {
    const st = await wailsBridge.disconnectCloudDrive();
    cloudDriveStatus.value = st;
    return st;
  }

  // listDriveFolders queries browsable subfolders on the connected Cloud Drive.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function listDriveFolders(parentID = 'root', search = ''): Promise<CloudDriveFolder[]> {
    return wailsBridge.listCloudDriveFolders(parentID, search);
  }

  // createDriveFolder creates a new folder inside parentID on the connected Cloud Drive.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function createDriveFolder(parentID: string, name: string): Promise<CloudDriveFolder> {
    return wailsBridge.createCloudDriveFolder(parentID, name);
  }

  // selectDriveFolder sets the user-chosen Drive folder as the active backup destination.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectDriveFolder(folderID: string, folderName: string, folderPath: string): Promise<CloudDriveStatus> {
    const st = await wailsBridge.selectCloudDriveFolder(folderID, folderName, folderPath);
    cloudDriveStatus.value = st;
    return st;
  }

  // detectDesktopCloudFolders scans mounted Google Drive (e.g. G:\Mi unidad), OneDrive, and Dropbox desktop folders.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function detectDesktopCloudFolders(): Promise<DetectedCloudFolder[]> {
    return wailsBridge.detectDesktopCloudFolders();
  }

  // browseLocalBackupFolder opens the native OS directory picker for selecting a desktop cloud folder.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function browseLocalBackupFolder(defaultDir = ''): Promise<string> {
    return wailsBridge.browseLocalBackupFolder(defaultDir);
  }

  // selectLocalBackupFolder binds a desktop cloud folder (such as G:\Mi unidad\lpost) for zero-OAuth backup.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function selectLocalBackupFolder(dirPath: string, autoSync: boolean, scrubSecrets: boolean): Promise<CloudDriveStatus> {
    const st = await wailsBridge.selectLocalBackupFolder(dirPath, autoSync, scrubSecrets);
    cloudDriveStatus.value = st;
    return st;
  }

  // syncDriveNow flushes active drafts and runs a Drive backup/sync cycle, opening conflict resolution only when both sides diverged.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function syncDriveNow(direction: 'sync' | 'push' | 'pull' = 'sync'): Promise<SyncRunResult> {
    await flushStateBeforeClose();
    syncingDrive.value = true;
    try {
      const res = await wailsBridge.syncCloudDriveNow(direction);
      lastSyncResult.value = res;
      pendingSyncConflicts.value = res.conflicts ?? [];
      cloudDriveStatus.value = await wailsBridge.getCloudDriveStatus();
      if (res.downloaded.length > 0 || res.deletedLocal.length > 0) {
        await refreshTabHeaders();
        if (activeProject.value && openTabs.value.some((t) => t.id === activeProject.value?.id)) {
          await selectTab(activeProject.value.id);
        } else if (openTabs.value.length > 0) {
          await selectTab(openTabs.value[0].id);
        }
      }
      return res;
    } finally {
      syncingDrive.value = false;
    }
  }

  // resolveSyncConflicts applies the user's per-project local/remote resolution choices and reloads updated projects.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  async function resolveSyncConflicts(resolutions: Record<string, 'local' | 'remote' | 'skip'>): Promise<SyncRunResult> {
    await flushStateBeforeClose();
    syncingDrive.value = true;
    try {
      const res = await wailsBridge.syncCloudDriveWithResolutions('sync', resolutions);
      lastSyncResult.value = res;
      pendingSyncConflicts.value = res.conflicts ?? [];
      cloudDriveStatus.value = await wailsBridge.getCloudDriveStatus();
      if (res.downloaded.length > 0 || res.deletedLocal.length > 0) {
        await refreshTabHeaders();
        if (activeProject.value && openTabs.value.some((t) => t.id === activeProject.value?.id)) {
          await selectTab(activeProject.value.id);
        } else if (openTabs.value.length > 0) {
          await selectTab(openTabs.value[0].id);
        }
      }
      return res;
    } finally {
      syncingDrive.value = false;
    }
  }

  // clearHttpLogs resets the live bottom HTTP debug console entries.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function logExtractorError(details: Omit<ExtractorDiagnostic, 'kind' | 'id' | 'timestamp'>): void {
    const entry: ExtractorDiagnostic = {
      ...details, kind: 'extractor', id: 'extractor-' + crypto.randomUUID(), timestamp: new Date().toISOString(),
    };
    httpLogs.value = [entry, ...httpLogs.value].slice(0, 100);
    selectedHttpLogId.value = entry.id;
    httpLogOpen.value = true;
  }

  function clearHttpLogs(): void {
    httpLogs.value = [];
    selectedHttpLogId.value = '';
  }

  // dismissSyncConflicts closes the conflict resolution modal without modifying either side.
  // Owner: Liliana Roksanne Diaz Maldonado
  // Modified: 2026-12-01
  function dismissSyncConflicts(): void {
    pendingSyncConflicts.value = [];
  }

  return {
    appInfo,
    localeInfo,
    bootstrapStatus,
    cloudDriveStatus,
    syncingDrive,
    loggingInDrive,
    lastSyncResult,
    pendingSyncConflicts,
    httpLogs,
    httpLogOpen,
    selectedHttpLogId,
    httpLogFocusRequest,
    focusHttpLog,
    clearHttpLogs,
    logExtractorError,
    dashboardAnalytics,
    loadingAnalytics,
    uiState,
    dialog,
    openTabs,
    allProjects,
    closedProjects,
    activeProject,
    apiSummaries,
    existingFolders,
    activeApi,
    copiedApiDraft,
    lastRun,
    executionHistory,
    executing,
    savingApi,
    dirtyApiCount,
    isApiDirty,
    lastSaveFlash,
    saveAllPendingChanges,
    handleSaveShortcut,
    flowSummaries,
    qaApiIssues,
    qaApiIssuesById,
    activeFlow,
    lastFlowRun,
    liveFlow,
    lastFlowBatch,
    executingFlow,
    savingFlow,
    stressSummaries,
    activeStress,
    liveStressTick,
    liveStressTimeline,
    lastStressResult,
    executingStress,
    savingStress,
    lastDBPrompt,
    effectiveBaseUrl,
    loading,
    errorMessage,
    showImportExportModal,
    showAboutModal,
    showBootstrapModal,
    showDriveBackupModal,
    showChangeHistoryModal,
    showVariablePoolsModal,
    showSettingsTab,
    changeHistory,
    activeProjectChangeHistory,
    undoableChangeCount,
    undoChangeById,
    undoLastChangeForSection,
    clearChangeHistory,
    sidebarCollapsed,
    editorExpanded,
    openSettingsTab,
    refreshCloudDriveStatus,
    saveDriveConfig,
    loginDrive,
    disconnectDrive,
    listDriveFolders,
    createDriveFolder,
    selectDriveFolder,
    detectDesktopCloudFolders,
    browseLocalBackupFolder,
    selectLocalBackupFolder,
    syncDriveNow,
    resolveSyncConflicts,
    dismissSyncConflicts,
    persistUIState,
    setActiveSection,
    setRequestTab,
    setResponseTab,
    setDBPromptPrefs,
    showError,
    showInfo,
    askConfirm,
    resolveDialog,
    flushStateBeforeClose,
    isFolderCollapsed,
    toggleFolderCollapsed,
    getFolderOrder,
    saveFolderOrder,
    reorderProjectApis,
    setThemeMode,
    toggleThemeMode,
    toggleMidiSound,
    loadDashboardAnalytics,
    saveProjectGlobalAuth,
    projectVariants,
    activeVariantId,
    activeVariant,
    filteredApiSummaries,
    filteredFlowSummaries,
    filteredStressSummaries,
    getVariantById,
    selectVariant,
    saveVariant,
    saveVariantNotes,
    deleteVariant,
    reorderVariants,
    projectPools,
    deletedProjectPools,
    availablePoolsForVariant,
    getPoolById,
    saveVariablePool,
    deleteVariablePool,
    restoreVariablePool,
    propagateVariablePool,
    autoBindVariablePool,
    copiedFlowBlock,
    copyFlowBlock,
    reorderFlows,
    poolSyncNotice,
    dismissPoolSyncNotice,
    sendFolderToQaFlow,
    copyApisToVariant,
    moveApisToVariant,
    copyApiDefinition,
    pasteCopiedApi,
    copySchemaFieldsToTarget,
    initialize,
    selectTab,
    createProject,
    renameProject,
    closeTab,
    selectBaseUrl,
    saveEnvironment,
    renameEnvironment,
    removeEnvironment,
    selectApi,
    createApi,
    saveActiveApi,
    duplicateApi,
    renameApi,
    deleteApi,
    deleteApis,
    renameFolder,
    deleteFolder,
    deleteFolders,
    executeActiveApi,
    restoreHistoryRun,
    clearHistory,
    clearHistoryByScope,
    selectFlow,
    createFlow,
    saveActiveFlow,
    renameFlow,
    deleteFlow,
    executeActiveFlow,
    executeActiveFlowBatch,
    selectStressProfile,
    createStressProfile,
    deleteStressProfile,
    executeActiveStress,
    stopActiveStress,
    exportActiveStress,
    importStress,
    generateDBPrompt,
    exportActiveProject,
    exportActiveApi,
    exportActiveSchema,
    exportActiveFlow,
    exportRunSnapshot,
    importProject,
    injectProjectIntoActive,
    importApi,
    importFlow,
    importPostman,
    setLanguage,
    saveBootstrap,
  };
});
