// Wails RPC bridge adapter for Go controllers.AppController covering Phase 1 & Phase 2 operations.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

import type {
  APIDefinition,
  APIImportResult,
  APIOrderItem,
  APISummary,
  AppInfo,
  AuthConfig,
  BatchScenarioRow,
  BootstrapInput,
  BootstrapStatus,
  CloudDriveConfigInput,
  CloudDriveFolder,
  CloudDriveStatus,
  DashboardAnalytics,
  DBPromptRequest,
  DBPromptResult,
  DetectedCloudFolder,
  ExecutionRecord,
  FlowBatchRunResult,
  FlowDefinition,
  FlowHistoryAnalytics,
  FlowImportResult,
  FlowRunResult,
  FlowRunSummary,
  FlowProgress,
  FlowSummary,
  HTTPWireLog,
  ImportMode,
  ImportResult,
  LocaleInfo,
  PoolAutoBindResult,
  PoolPropagationResult,
  PostmanImportResult,
  Project,
  ProjectMergeResult,
  ProjectTabSummary,
  ProjectVariant,
  QAAPIIssue,
  SchemaFieldDef,
  StressImportResult,
  StressMetricsTick,
  StressProfile,
  StressProfileSummary,
  StressRunResult,
  StressRunSummary,
  StressExchange,
  SyncRunResult,
  VariablePool,
} from '@/models/workspace';

interface WailsAppControllerBinding {
  GetAppInfo(): Promise<AppInfo>;
  GetLocaleInfo(): Promise<LocaleInfo>;
  SetLanguagePreference(pref: string): Promise<LocaleInfo>;
  GetBootstrapStatus(): Promise<BootstrapStatus>;
  InitializeBootstrap(input: BootstrapInput): Promise<BootstrapStatus>;
  ListOpenTabs(): Promise<ProjectTabSummary[]>;
  ListAllProjects(): Promise<ProjectTabSummary[]>;
  LoadProject(projectID: string): Promise<Project>;
  CreateProject(name: string, description: string, initialBaseURL: string): Promise<Project>;
  RenameProject(oldID: string, newName: string): Promise<Project>;
  CloseProjectTab(projectID: string): Promise<void>;
  DeleteProject(projectID: string): Promise<void>;
  SelectActiveBaseURL(projectID: string, envID: string, customBaseURL: string): Promise<Project>;
  UpsertEnvironment(projectID: string, name: string, baseURL: string, activate: boolean): Promise<Project>;
  RenameEnvironment(projectID: string, oldEnvID: string, newName: string, newBaseURL: string): Promise<Project>;
  DeleteEnvironment(projectID: string, envID: string): Promise<Project>;
  ExportProjectJSON(projectID: string): Promise<string>;
  ExportProjectJSONWithOptions(projectID: string, scrubSecrets: boolean): Promise<string>;
  ImportProjectJSON(rawJSON: string, mode: string): Promise<ImportResult>;
  InjectProjectJSON(targetProjectID: string, rawJSON: string): Promise<ProjectMergeResult>;
  ListAPIs(projectID: string): Promise<APISummary[]>;
  GetAPI(projectID: string, apiID: string): Promise<APIDefinition>;
  CreateAPI(projectID: string, name: string, folder: string, method: string, path: string): Promise<APIDefinition>;
  SaveAPI(api: APIDefinition): Promise<APIDefinition>;
  DuplicateAPI(projectID: string, apiID: string): Promise<APIDefinition>;
  RenameAPI(projectID: string, oldID: string, newName: string): Promise<APIDefinition>;
  DeleteAPI(projectID: string, apiID: string): Promise<void>;
  ExecuteAPI(api: APIDefinition, envOverride: string, baseURLOverride: string): Promise<ExecutionRecord>;
  PreviewResponseBody(projectID: string, apiID: string, rawBody: string): Promise<string>;
  ListExecutionHistory(projectID: string, apiID: string, limit: number): Promise<ExecutionRecord[]>;
  DeleteExecutionHistory(projectID: string, recordID: string): Promise<void>;
  ExportAPIJSON(projectID: string, apiID: string, scrubSecrets: boolean): Promise<string>;
  ImportAPIJSON(projectID: string, rawJSON: string, mode: string): Promise<APIImportResult>;
  ExportSchemaJSON(projectID: string, apiID: string): Promise<string>;
  ExportRunJSON(recordID: string): Promise<string>;
  InferSchemaFromJSON(rawJSON: string): Promise<SchemaFieldDef[]>;
  ImportPostmanCollection(projectID: string, rawJSON: string): Promise<PostmanImportResult>;
  GetUIState(): Promise<string>;
  SaveUIState(stateJSON: string): Promise<void>;
  ListFlows(projectID: string): Promise<FlowSummary[]>;
  GetFlow(projectID: string, flowID: string): Promise<FlowDefinition>;
  CreateFlow(projectID: string, name: string, description: string): Promise<FlowDefinition>;
  SaveFlow(flow: FlowDefinition): Promise<FlowDefinition>;
  RenameFlow(projectID: string, oldID: string, newName: string): Promise<FlowDefinition>;
  DeleteFlow(projectID: string, flowID: string): Promise<void>;
  ExecuteFlow(
    flow: FlowDefinition,
    envOverride: string,
    baseURLOverride: string,
    varOverrides: Record<string, string>,
  ): Promise<FlowRunResult>;
  ExecuteFlowBatch(
    flow: FlowDefinition,
    envOverride: string,
    baseURLOverride: string,
  ): Promise<FlowBatchRunResult>;
  TestFlowBlock(flow: FlowDefinition, blockId: string, env: string, base: string,
    vars: Record<string, string>): Promise<FlowRunResult>;
  ExecuteFlowLive(flow: FlowDefinition, envOverride: string, baseURLOverride: string,
    varOverrides: Record<string, string>, requestId: string): Promise<FlowRunResult>;
  ExecuteFlowBatchLive(flow: FlowDefinition, envOverride: string, baseURLOverride: string,
    requestId: string): Promise<FlowBatchRunResult>;
  ParseBatchScenarios(rawText: string): Promise<BatchScenarioRow[]>;
  ExportFlowJSON(projectID: string, flowID: string, includeAPIs: boolean): Promise<string>;
  ImportFlowJSON(projectID: string, rawJSON: string, mode: string): Promise<FlowImportResult>;
  ListFlowRuns(projectID: string, flowID: string, limit: number): Promise<FlowRunSummary[]>;
  GetFlowRun(projectID: string, runID: string): Promise<FlowRunResult>;
  GetFlowAnalytics(projectID: string, flowID: string): Promise<FlowHistoryAnalytics>;
  GetLatestQAAPIIssues(projectID: string): Promise<QAAPIIssue[]>;
  GenerateDBPrompt(req: DBPromptRequest): Promise<DBPromptResult>;
  PreviewAdvancedFieldValue(field: SchemaFieldDef): Promise<string>;
  CopySchemaFieldsToAPI(projectID: string, targetAPIID: string, fields: SchemaFieldDef[]): Promise<APIDefinition>;
  PasteAPIDefinition(projectID: string, source: APIDefinition, customName: string): Promise<APIDefinition>;
  ListStressProfiles(projectID: string): Promise<StressProfileSummary[]>;
  GetStressProfile(projectID: string, profileID: string): Promise<StressProfile>;
  CreateStressProfile(projectID: string, name: string, targetType: string, targetID: string): Promise<StressProfile>;
  SaveStressProfile(profile: StressProfile): Promise<StressProfile>;
  DeleteStressProfile(projectID: string, profileID: string): Promise<void>;
  ExecuteStress(profile: StressProfile): Promise<StressRunResult>;
  ListStressRuns(project: string, profile: string, offset: number): Promise<StressRunSummary[]>;
  GetStressRun(project: string, run: string): Promise<StressRunResult>;
  ListStressExchanges(project: string, run: string, offset: number): Promise<StressExchange[]>;
  ExportStressRunExcelBase64(projectID: string, runID: string): Promise<string>;
  ExportStressResultExcelBase64(result: StressRunResult): Promise<string>;
  StopStressRun(): Promise<boolean>;
  ParseDevicePool(rawText: string): Promise<Record<string, string>[]>;
  ExportStressJSON(projectID: string, profileID: string): Promise<string>;
  ImportStressJSON(projectID: string, rawJSON: string, mode: string): Promise<StressImportResult>;
  GetCloudDriveStatus(): Promise<CloudDriveStatus>;
  SaveCloudDriveConfig(input: CloudDriveConfigInput): Promise<CloudDriveStatus>;
  LoginCloudDrive(): Promise<CloudDriveStatus>;
  DisconnectCloudDrive(): Promise<CloudDriveStatus>;
  ListCloudDriveFolders(parentID: string, search: string): Promise<CloudDriveFolder[]>;
  CreateCloudDriveFolder(parentID: string, name: string): Promise<CloudDriveFolder>;
  SelectCloudDriveFolder(folderID: string, folderName: string, folderPath: string): Promise<CloudDriveStatus>;
  SyncCloudDriveNow(direction: string): Promise<SyncRunResult>;
  SyncCloudDriveWithResolutions(direction: string, resolutions: Record<string, string>): Promise<SyncRunResult>;
  ReorderAPIs(projectID: string, items: APIOrderItem[]): Promise<APISummary[]>;
  GetProjectAnalytics(projectID: string, apiID: string): Promise<DashboardAnalytics>;
  SaveProjectGlobalAuth(projectID: string, auth: AuthConfig): Promise<Project>;
  SaveProjectVariant(
    projectID: string,
    variant: ProjectVariant,
    copyFromVariantID: string,
    copyNotes: boolean,
  ): Promise<Project>;
  DeleteProjectVariant(projectID: string, variantID: string, deleteAPIs: boolean): Promise<Project>;
  CopyAPIsToVariant(projectID: string, apiIDs: string[], targetVariantID: string): Promise<APISummary[]>;
  MoveAPIsToVariant(projectID: string, apiIDs: string[], targetVariantID: string): Promise<APISummary[]>;
  ReorderProjectVariants(projectID: string, orderedIDs: string[]): Promise<Project>;
  SaveVariablePool(projectID: string, pool: VariablePool): Promise<Project>;
  DeleteVariablePool(projectID: string, poolID: string): Promise<Project>;
  RestoreVariablePool(projectID: string, poolID: string): Promise<Project>;
  ReorderFlows(projectID: string, orderedIDs: string[]): Promise<FlowSummary[]>;
  PropagateVariablePool(projectID: string, poolID: string, activeValue: string): Promise<PoolPropagationResult>;
  AutoBindVariablePool(
    projectID: string,
    poolID: string,
    fieldNamesRaw: string,
    applyActiveValue: boolean,
    dryRun: boolean,
  ): Promise<PoolAutoBindResult>;
  ClearAuthTokenCache(): Promise<boolean>;
  DeleteExecutionHistoryByScope(projectID: string, apiID: string, variantID: string): Promise<void>;
  CreateAPIInVariant(
    projectID: string,
    name: string,
    folder: string,
    variant: string,
    method: string,
    path: string,
  ): Promise<APIDefinition>;
  CreateFlowInVariant(projectID: string, name: string, description: string, variant: string): Promise<FlowDefinition>;
  CreateStressProfileInVariant(
    projectID: string,
    name: string,
    targetType: string,
    targetID: string,
    variant: string,
  ): Promise<StressProfile>;
  OpenExternalURL(targetURL: string): Promise<void>;
  DetectDesktopCloudFolders(): Promise<DetectedCloudFolder[]>;
  BrowseLocalBackupFolder(defaultDir: string): Promise<string>;
  SelectLocalBackupFolder(dirPath: string, autoSync: boolean, scrubSecrets: boolean): Promise<CloudDriveStatus>;
  WindowMinimize(): Promise<void>;
  WindowToggleMaximize(): Promise<boolean>;
  WindowIsMaximized(): Promise<boolean>;
  WindowClose(): Promise<void>;
}

declare global {
  interface Window {
    go?: {
      controllers?: {
        AppController?: WailsAppControllerBinding;
      };
    };
    runtime?: {
      EventsOn?: (eventName: string, callback: (...data: unknown[]) => void) => () => void;
    };
  }
}

// requireBinding returns the active Wails Go controller binding or throws a descriptive error outside Wails.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function requireBinding(): WailsAppControllerBinding {
  const b = window.go?.controllers?.AppController;
  if (!b) {
    throw new Error('Wails desktop runtime binding not detected. Launch via run.bat / run.sh.');
  }
  return b;
}

// wailsBridge exposes strongly typed async methods routing directly to Go AppController.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export const wailsBridge = {
  getAppInfo: (): Promise<AppInfo> => requireBinding().GetAppInfo(),
  getLocaleInfo: (): Promise<LocaleInfo> => requireBinding().GetLocaleInfo(),
  setLanguagePreference: (pref: string): Promise<LocaleInfo> => requireBinding().SetLanguagePreference(pref),
  getBootstrapStatus: (): Promise<BootstrapStatus> => requireBinding().GetBootstrapStatus(),
  initializeBootstrap: (input: BootstrapInput): Promise<BootstrapStatus> => requireBinding().InitializeBootstrap(input),
  listOpenTabs: (): Promise<ProjectTabSummary[]> => requireBinding().ListOpenTabs(),
  listAllProjects: (): Promise<ProjectTabSummary[]> => requireBinding().ListAllProjects(),
  loadProject: (projectID: string): Promise<Project> => requireBinding().LoadProject(projectID),
  createProject: (name: string, description: string, initialBaseURL: string): Promise<Project> =>
    requireBinding().CreateProject(name, description, initialBaseURL),
  renameProject: (oldID: string, newName: string): Promise<Project> => requireBinding().RenameProject(oldID, newName),
  closeProjectTab: (projectID: string): Promise<void> => requireBinding().CloseProjectTab(projectID),
  deleteProject: (projectID: string): Promise<void> => requireBinding().DeleteProject(projectID),
  selectActiveBaseURL: (projectID: string, envID: string, customBaseURL: string): Promise<Project> =>
    requireBinding().SelectActiveBaseURL(projectID, envID, customBaseURL),
  upsertEnvironment: (projectID: string, name: string, baseURL: string, activate: boolean): Promise<Project> =>
    requireBinding().UpsertEnvironment(projectID, name, baseURL, activate),
  renameEnvironment: (projectID: string, oldEnvID: string, newName: string, newBaseURL: string): Promise<Project> =>
    requireBinding().RenameEnvironment(projectID, oldEnvID, newName, newBaseURL),
  deleteEnvironment: (projectID: string, envID: string): Promise<Project> =>
    requireBinding().DeleteEnvironment(projectID, envID),
  exportProjectJSON: (projectID: string): Promise<string> => requireBinding().ExportProjectJSON(projectID),
  exportProjectJSONWithOptions: (projectID: string, scrubSecrets: boolean): Promise<string> =>
    requireBinding().ExportProjectJSONWithOptions(projectID, scrubSecrets),
  importProjectJSON: (rawJSON: string, mode: ImportMode): Promise<ImportResult> =>
    requireBinding().ImportProjectJSON(rawJSON, mode),
  injectProjectJSON: (targetProjectID: string, rawJSON: string): Promise<ProjectMergeResult> =>
    requireBinding().InjectProjectJSON(targetProjectID, rawJSON),

  listAPIs: (projectID: string): Promise<APISummary[]> => requireBinding().ListAPIs(projectID),
  getAPI: (projectID: string, apiID: string): Promise<APIDefinition> => requireBinding().GetAPI(projectID, apiID),
  createAPI: (projectID: string, name: string, folder: string, method: string, path: string): Promise<APIDefinition> =>
    requireBinding().CreateAPI(projectID, name, folder, method, path),
  saveAPI: (api: APIDefinition): Promise<APIDefinition> => requireBinding().SaveAPI(api),
  duplicateAPI: (projectID: string, apiID: string): Promise<APIDefinition> =>
    requireBinding().DuplicateAPI(projectID, apiID),
  renameAPI: (projectID: string, oldID: string, newName: string): Promise<APIDefinition> =>
    requireBinding().RenameAPI(projectID, oldID, newName),
  deleteAPI: (projectID: string, apiID: string): Promise<void> => requireBinding().DeleteAPI(projectID, apiID),
  executeAPI: (api: APIDefinition, envOverride = '', baseURLOverride = ''): Promise<ExecutionRecord> =>
    requireBinding().ExecuteAPI(api, envOverride, baseURLOverride),
  previewResponseBody: (projectID: string, apiID: string, rawBody: string): Promise<string> =>
    requireBinding().PreviewResponseBody(projectID, apiID, rawBody),
  listExecutionHistory: (projectID: string, apiID = '', limit = 50): Promise<ExecutionRecord[]> =>
    requireBinding().ListExecutionHistory(projectID, apiID, limit),
  deleteExecutionHistory: (projectID: string, recordID = ''): Promise<void> =>
    requireBinding().DeleteExecutionHistory(projectID, recordID),
  exportAPIJSON: (projectID: string, apiID: string, scrubSecrets = false): Promise<string> =>
    requireBinding().ExportAPIJSON(projectID, apiID, scrubSecrets),
  importAPIJSON: (projectID: string, rawJSON: string, mode: ImportMode): Promise<APIImportResult> =>
    requireBinding().ImportAPIJSON(projectID, rawJSON, mode),
  exportSchemaJSON: (projectID: string, apiID: string): Promise<string> =>
    requireBinding().ExportSchemaJSON(projectID, apiID),
  exportRunJSON: (recordID: string): Promise<string> => requireBinding().ExportRunJSON(recordID),
  inferSchemaFromJSON: (rawJSON: string): Promise<SchemaFieldDef[]> => requireBinding().InferSchemaFromJSON(rawJSON),
  importPostmanCollection: (projectID: string, rawJSON: string): Promise<PostmanImportResult> =>
    requireBinding().ImportPostmanCollection(projectID, rawJSON),

  getUIState: (): Promise<string> => requireBinding().GetUIState(),
  saveUIState: (stateJSON: string): Promise<void> => requireBinding().SaveUIState(stateJSON),

  listFlows: (projectID: string): Promise<FlowSummary[]> => requireBinding().ListFlows(projectID),
  getFlow: (projectID: string, flowID: string): Promise<FlowDefinition> => requireBinding().GetFlow(projectID, flowID),
  createFlow: (projectID: string, name: string, description: string): Promise<FlowDefinition> =>
    requireBinding().CreateFlow(projectID, name, description),
  saveFlow: (flow: FlowDefinition): Promise<FlowDefinition> => requireBinding().SaveFlow(flow),
  renameFlow: (projectID: string, oldID: string, newName: string): Promise<FlowDefinition> =>
    requireBinding().RenameFlow(projectID, oldID, newName),
  deleteFlow: (projectID: string, flowID: string): Promise<void> => requireBinding().DeleteFlow(projectID, flowID),
  executeFlow: (
    flow: FlowDefinition,
    envOverride = '',
    baseURLOverride = '',
    varOverrides: Record<string, string> = {},
  ): Promise<FlowRunResult> => requireBinding().ExecuteFlow(flow, envOverride, baseURLOverride, varOverrides),
  executeFlowBatch: (
    flow: FlowDefinition,
    envOverride = '',
    baseURLOverride = '',
  ): Promise<FlowBatchRunResult> => requireBinding().ExecuteFlowBatch(flow, envOverride, baseURLOverride),
  testFlowBlock: (flow: FlowDefinition, blockId: string, env: string, base: string, vars: Record<string, string>) =>
    requireBinding().TestFlowBlock(flow, blockId, env, base, vars),
  executeFlowLive: (flow: FlowDefinition, env: string, base: string, vars: Record<string, string>, requestId: string) =>
    requireBinding().ExecuteFlowLive(flow, env, base, vars, requestId),
  executeFlowBatchLive: (flow: FlowDefinition, env: string, base: string, requestId: string) =>
    requireBinding().ExecuteFlowBatchLive(flow, env, base, requestId),
  onFlowProgress: (callback: (progress: FlowProgress) => void): (() => void) =>
    window.runtime?.EventsOn?.('flow:progress', (data) => callback(data as FlowProgress)) ?? (() => {}),
  parseBatchScenarios: (rawText: string): Promise<BatchScenarioRow[]> => requireBinding().ParseBatchScenarios(rawText),
  exportFlowJSON: (projectID: string, flowID: string, includeAPIs = true): Promise<string> =>
    requireBinding().ExportFlowJSON(projectID, flowID, includeAPIs),
  importFlowJSON: (projectID: string, rawJSON: string, mode: ImportMode): Promise<FlowImportResult> =>
    requireBinding().ImportFlowJSON(projectID, rawJSON, mode),
  generateDBPrompt: (req: DBPromptRequest): Promise<DBPromptResult> => requireBinding().GenerateDBPrompt(req),
  previewAdvancedFieldValue: (field: SchemaFieldDef): Promise<string> =>
    requireBinding().PreviewAdvancedFieldValue(field),
  copySchemaFieldsToAPI: (
    projectID: string,
    targetAPIID: string,
    fields: SchemaFieldDef[],
  ): Promise<APIDefinition> => requireBinding().CopySchemaFieldsToAPI(projectID, targetAPIID, fields),
  pasteAPIDefinition: (
    projectID: string,
    source: APIDefinition,
    customName = '',
  ): Promise<APIDefinition> => requireBinding().PasteAPIDefinition(projectID, source, customName),

  listStressProfiles: (projectID: string): Promise<StressProfileSummary[]> =>
    requireBinding().ListStressProfiles(projectID),
  getStressProfile: (projectID: string, profileID: string): Promise<StressProfile> =>
    requireBinding().GetStressProfile(projectID, profileID),
  createStressProfile: (
    projectID: string,
    name: string,
    targetType: string,
    targetID: string,
  ): Promise<StressProfile> => requireBinding().CreateStressProfile(projectID, name, targetType, targetID),
  saveStressProfile: (profile: StressProfile): Promise<StressProfile> =>
    requireBinding().SaveStressProfile(profile),
  deleteStressProfile: (projectID: string, profileID: string): Promise<void> =>
    requireBinding().DeleteStressProfile(projectID, profileID),
  listStressRuns: (project: string, profile: string, offset = 0) => requireBinding().ListStressRuns(project, profile, offset),
  getStressRun: (project: string, run: string) => requireBinding().GetStressRun(project, run),
  listStressExchanges: (project: string, run: string, offset = 0) => requireBinding().ListStressExchanges(project, run, offset),
  exportStressRunExcelBase64: (projectID: string, runID: string): Promise<string> =>
    requireBinding().ExportStressRunExcelBase64(projectID, runID),
  exportStressResultExcelBase64: (result: StressRunResult): Promise<string> =>
    requireBinding().ExportStressResultExcelBase64(result),
  listFlowRuns: (projectID: string, flowID = '', limit = 50): Promise<FlowRunSummary[]> =>
    requireBinding().ListFlowRuns(projectID, flowID, limit),
  getFlowRun: (projectID: string, runID: string): Promise<FlowRunResult> =>
    requireBinding().GetFlowRun(projectID, runID),
  getFlowAnalytics: (projectID: string, flowID = ''): Promise<FlowHistoryAnalytics> =>
    requireBinding().GetFlowAnalytics(projectID, flowID),
  getLatestQAAPIIssues: (projectID: string): Promise<QAAPIIssue[]> =>
    requireBinding().GetLatestQAAPIIssues(projectID),
  executeStress: (profile: StressProfile): Promise<StressRunResult> => requireBinding().ExecuteStress(profile),
  stopStressRun: (): Promise<boolean> => requireBinding().StopStressRun(),
  parseDevicePool: (rawText: string): Promise<Record<string, string>[]> =>
    requireBinding().ParseDevicePool(rawText),
  exportStressJSON: (projectID: string, profileID: string): Promise<string> =>
    requireBinding().ExportStressJSON(projectID, profileID),
  importStressJSON: (projectID: string, rawJSON: string, mode: ImportMode): Promise<StressImportResult> =>
    requireBinding().ImportStressJSON(projectID, rawJSON, mode),

  onStressMetrics: (callback: (tick: StressMetricsTick) => void): (() => void) => {
    const eventsOn = window.runtime?.EventsOn;
    if (!eventsOn) return () => {};
    return eventsOn('stress:metrics', (payload: unknown) => {
      callback(payload as StressMetricsTick);
    });
  },

  getCloudDriveStatus: (): Promise<CloudDriveStatus> => requireBinding().GetCloudDriveStatus(),
  saveCloudDriveConfig: (input: CloudDriveConfigInput): Promise<CloudDriveStatus> =>
    requireBinding().SaveCloudDriveConfig(input),
  loginCloudDrive: (): Promise<CloudDriveStatus> => requireBinding().LoginCloudDrive(),
  disconnectCloudDrive: (): Promise<CloudDriveStatus> => requireBinding().DisconnectCloudDrive(),
  listCloudDriveFolders: (parentID = 'root', search = ''): Promise<CloudDriveFolder[]> =>
    requireBinding().ListCloudDriveFolders(parentID, search),
  createCloudDriveFolder: (parentID: string, name: string): Promise<CloudDriveFolder> =>
    requireBinding().CreateCloudDriveFolder(parentID, name),
  selectCloudDriveFolder: (folderID: string, folderName: string, folderPath: string): Promise<CloudDriveStatus> =>
    requireBinding().SelectCloudDriveFolder(folderID, folderName, folderPath),
  syncCloudDriveNow: (direction = 'sync'): Promise<SyncRunResult> =>
    requireBinding().SyncCloudDriveNow(direction),
  syncCloudDriveWithResolutions: (
    direction: string,
    resolutions: Record<string, string>,
  ): Promise<SyncRunResult> => requireBinding().SyncCloudDriveWithResolutions(direction, resolutions),
  onSyncStatus: (callback: (st: CloudDriveStatus) => void): (() => void) => {
    const eventsOn = window.runtime?.EventsOn;
    if (!eventsOn) return () => {};
    return eventsOn('sync:status', (payload: unknown) => {
      callback(payload as CloudDriveStatus);
    });
  },
  onHttpLog: (callback: (entry: HTTPWireLog) => void): (() => void) => {
    const eventsOn = window.runtime?.EventsOn;
    if (!eventsOn) return () => {};
    return eventsOn('http:log', (payload: unknown) => {
      callback(payload as HTTPWireLog);
    });
  },

  reorderAPIs: (projectID: string, items: APIOrderItem[]): Promise<APISummary[]> =>
    requireBinding().ReorderAPIs(projectID, items),
  getProjectAnalytics: (projectID: string, apiID = ''): Promise<DashboardAnalytics> =>
    requireBinding().GetProjectAnalytics(projectID, apiID),
  saveProjectGlobalAuth: (projectID: string, auth: AuthConfig): Promise<Project> =>
    requireBinding().SaveProjectGlobalAuth(projectID, auth),
  saveProjectVariant: (
    projectID: string,
    variant: ProjectVariant,
    copyFromVariantID = '',
    copyNotes = true,
  ): Promise<Project> => requireBinding().SaveProjectVariant(projectID, variant, copyFromVariantID, copyNotes),
  deleteProjectVariant: (projectID: string, variantID: string, deleteAPIs = false): Promise<Project> =>
    requireBinding().DeleteProjectVariant(projectID, variantID, deleteAPIs),
  copyAPIsToVariant: (projectID: string, apiIDs: string[], targetVariantID: string): Promise<APISummary[]> =>
    requireBinding().CopyAPIsToVariant(projectID, apiIDs, targetVariantID),
  moveAPIsToVariant: (projectID: string, apiIDs: string[], targetVariantID: string): Promise<APISummary[]> =>
    requireBinding().MoveAPIsToVariant(projectID, apiIDs, targetVariantID),
  reorderProjectVariants: (projectID: string, orderedIDs: string[]): Promise<Project> =>
    requireBinding().ReorderProjectVariants(projectID, orderedIDs),
  saveVariablePool: (projectID: string, pool: VariablePool): Promise<Project> =>
    requireBinding().SaveVariablePool(projectID, pool),
  deleteVariablePool: (projectID: string, poolID: string): Promise<Project> =>
    requireBinding().DeleteVariablePool(projectID, poolID),
  restoreVariablePool: (projectID: string, poolID: string): Promise<Project> =>
    requireBinding().RestoreVariablePool(projectID, poolID),
  reorderFlows: (projectID: string, orderedIDs: string[]): Promise<FlowSummary[]> =>
    requireBinding().ReorderFlows(projectID, orderedIDs),
  propagateVariablePool: (projectID: string, poolID: string, activeValue: string): Promise<PoolPropagationResult> =>
    requireBinding().PropagateVariablePool(projectID, poolID, activeValue),
  autoBindVariablePool: (
    projectID: string,
    poolID: string,
    fieldNamesRaw: string,
    applyActiveValue: boolean,
    dryRun: boolean,
  ): Promise<PoolAutoBindResult> =>
    requireBinding().AutoBindVariablePool(projectID, poolID, fieldNamesRaw, applyActiveValue, dryRun),
  clearAuthTokenCache: (): Promise<boolean> => requireBinding().ClearAuthTokenCache(),
  deleteExecutionHistoryByScope: (projectID: string, apiID: string, variantID: string): Promise<void> =>
    requireBinding().DeleteExecutionHistoryByScope(projectID, apiID, variantID),
  createAPIInVariant: (
    projectID: string,
    name: string,
    folder: string,
    variant: string,
    method: string,
    path: string,
  ): Promise<APIDefinition> => requireBinding().CreateAPIInVariant(projectID, name, folder, variant, method, path),
  createFlowInVariant: (
    projectID: string,
    name: string,
    description: string,
    variant: string,
  ): Promise<FlowDefinition> => requireBinding().CreateFlowInVariant(projectID, name, description, variant),
  createStressProfileInVariant: (
    projectID: string,
    name: string,
    targetType: string,
    targetID: string,
    variant: string,
  ): Promise<StressProfile> =>
    requireBinding().CreateStressProfileInVariant(projectID, name, targetType, targetID, variant),
  openExternalURL: (targetURL: string): Promise<void> =>
    requireBinding().OpenExternalURL(targetURL),
  detectDesktopCloudFolders: (): Promise<DetectedCloudFolder[]> =>
    requireBinding().DetectDesktopCloudFolders(),
  browseLocalBackupFolder: (defaultDir = ''): Promise<string> =>
    requireBinding().BrowseLocalBackupFolder(defaultDir),
  selectLocalBackupFolder: (dirPath: string, autoSync: boolean, scrubSecrets: boolean): Promise<CloudDriveStatus> =>
    requireBinding().SelectLocalBackupFolder(dirPath, autoSync, scrubSecrets),

  windowMinimize: (): Promise<void> => requireBinding().WindowMinimize(),
  windowToggleMaximize: (): Promise<boolean> => requireBinding().WindowToggleMaximize(),
  windowIsMaximized: (): Promise<boolean> => requireBinding().WindowIsMaximized(),
  windowClose: (): Promise<void> => requireBinding().WindowClose(),
};
