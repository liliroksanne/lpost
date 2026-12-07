// Domain models mirroring Go internal/models and Phase 1/2 lpost.* JSON contracts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

export interface ProjectTabSummary {
  id: string;
  name: string;
  sortOrder: number;
  isOpen: boolean;
  updatedAt: string;
}

export interface ProjectEnvironment {
  id: string;
  projectId: string;
  name: string;
  baseUrl: string;
  variables: Record<string, string>;
  isDefault: boolean;
  sortOrder: number;
  createdAt: string;
  updatedAt: string;
}

export interface ProjectVariant {
  id: string;
  name: string;
  notes: string;
  color?: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface VariablePool {
  id: string;
  name: string;
  variableName?: string;
  poolType?: 'list' | 'generator' | string;
  generator?: SchemaFieldAdvanced;
  scope: 'global' | 'variant' | string;
  variantId?: string;
  values: string[];
  activeValue: string;
  description?: string;
  updatedAt?: string;
  deletedAt?: string | null;
}

export interface PoolUpdateEntry {
  id?: string;
  targetType?: 'pool' | 'variable' | string;
  poolId?: string;
  variableName?: string;
  mode?:
    | 'fixed'
    | 'pool_sequential'
    | 'counter'
    | 'pool_generate'
    | 'random_numeric'
    | 'random_alphanumeric'
    | 'timestamp_rrn'
    | 'date_formatted'
    | 'device_serial'
    | 'device_model'
    | 'emv_tlv'
    | 'js_script'
    | string;
  value?: string;
  seqPrefix?: string;
  seqStart?: number;
  seqCurrent?: number;
  seqDigits?: number;
  generator?: SchemaFieldAdvanced;
}

export interface PoolPropagationResult {
  poolId: string;
  activeValue: string;
  updatedApiCount: number;
  updatedApiIds: string[];
  project: Project;
}

export interface PoolAutoBindResult {
  poolId: string;
  fieldNames: string[];
  dryRun: boolean;
  matchedApiCount: number;
  matchedFieldCount: number;
  updatedApiIds: string[];
  updatedApiNames: string[];
  project: Project;
}

export interface Project {
  id: string;
  name: string;
  description: string;
  activeEnvId: string;
  customBaseUrl: string;
  variables: Record<string, string>;
  globalAuth: AuthConfig;
  variants?: ProjectVariant[];
  pools?: VariablePool[];
  sortOrder: number;
  isOpen: boolean;
  environments: ProjectEnvironment[];
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
  pendingSync: boolean;
}

export interface KeyValueItem {
  key: string;
  value: string;
  enabled: boolean;
}

export type AdvancedFieldMode =
  | 'none'
  | 'random_numeric'
  | 'random_alphanumeric'
  | 'timestamp_rrn'
  | 'date_formatted'
  | 'sequential'
  | 'enum'
  | 'device_model'
  | 'device_serial'
  | 'emv_tlv'
  | 'js_script'
  | 'pool';

export interface SchemaFieldAdvanced {
  mode?: AdvancedFieldMode | string;
  poolId?: string;
  length?: number;
  minLength?: number;
  maxLength?: number;
  maxDigits?: number;
  prefix?: string;
  dateFormat?: string;
  useUtc?: boolean;
  seqStart?: number;
  seqCurrent?: number;
  autoGenerate?: boolean;
  enumValues?: string[];
  devicePlatform?: 'any' | 'android' | 'ios' | 'pc' | string;
  includeHyphens?: boolean;
  groupSize?: number;
  charset?: 'alphanumeric' | 'hex' | 'numeric' | string;
  emvAmount?: string;
  emvCurrency?: string;
  emvCountry?: string;
  emvAid?: string;
  emvCvm?: string;
  script?: string;
}

export interface SchemaFieldDef {
  path: string;
  type: 'string' | 'number' | 'boolean' | 'object' | 'array' | string;
  label: string;
  labelColor?: string;
  required: boolean;
  defaultValue: string;
  description?: string;
  advanced?: SchemaFieldAdvanced;
}

export interface AuthConfig {
  type: 'none' | 'inherit' | 'no_auth' | 'jwt' | 'oauth2' | 'bearer' | 'basic' | 'apikey' | string;
  token?: string;
  jwtMode?: 'static' | 'hs256' | 'login' | string;
  jwtSecret?: string;
  jwtClaimsJson?: string;
  jwtLoginUrl?: string;
  jwtLoginMethod?: string;
  jwtLoginBody?: string;
  jwtTokenPath?: string;
  oauth2GrantType?: 'client_credentials' | 'password' | 'refresh_token' | string;
  oauth2TokenUrl?: string;
  oauth2ClientId?: string;
  oauth2ClientSecret?: string;
  oauth2Username?: string;
  oauth2Password?: string;
  oauth2RefreshToken?: string;
  oauth2Scope?: string;
  username?: string;
  password?: string;
  apiKeyName?: string;
  apiKeyValue?: string;
  apiKeyLocation?: 'header' | 'query' | string;
  tokenTtlSeconds?: number;
}

export interface AssertionRule {
  id: string;
  type: 'status' | 'json_exists' | 'json_not_empty' | 'json_equals' | 'json_contains' | string;
  path: string;
  expected: string;
  enabled: boolean;
}

export interface AssertionResult {
  ruleId: string;
  type: string;
  path?: string;
  expected?: string;
  actual?: string;
  passed: boolean;
  message: string;
}

export interface APISummary {
  id: string;
  projectId: string;
  folder: string;
  variant?: string;
  name: string;
  method: string;
  path: string;
  sortOrder: number;
  updatedAt: string;
}

export interface ResponseFieldDef {
  path: string;
  label: string;
  section?: string;
  labelColor?: string;
  format?: 'text' | 'currency' | 'badge' | 'mono' | 'date' | 'masked' | string;
  highlight?: boolean;
  collapsible?: boolean;
}

export interface ResponseViewDef {
  title?: string;
  subtitle?: string;
  fields: ResponseFieldDef[];
}

export interface APIDefinition {
  id: string;
  projectId: string;
  folder: string;
  variant?: string;
  name: string;
  description: string;
  method: string;
  path: string;
  queryParams: KeyValueItem[];
  headers: KeyValueItem[];
  rawBody: string;
  schema: SchemaFieldDef[];
  responseView?: ResponseViewDef;
  auth: AuthConfig;
  assertions: AssertionRule[];
  sortOrder: number;
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
  pendingSync: boolean;
}

export interface ExecutionRecord {
  id: string;
  projectId: string;
  apiId: string;
  apiName: string;
  envId: string;
  baseUrl: string;
  method: string;
  resolvedUrl: string;
  requestHeaders: Record<string, string>;
  requestBody: string;
  statusCode: number;
  statusText: string;
  latencyMs: number;
  responseSize: number;
  responseHeaders: Record<string, string>;
  responseBody: string;
  assertions: AssertionResult[];
  assertionsPass: boolean;
  error?: string;
  executedAt: string;
}

export interface ExtractorDiagnostic {
  kind: 'extractor';
  id: string;
  timestamp: string;
  sourceApi: string;
  sourcePath: string;
  targetApi: string;
  targetField: string;
  location: string;
  code: string;
  message: string;
}

export type WorkspaceLog = HTTPWireLog | ExtractorDiagnostic;

export interface HTTPWireLog {
  fromFlow?: boolean;
  id: string;
  timestamp: string;
  projectId: string;
  apiId: string;
  apiName: string;
  method: string;
  resolvedUrl: string;
  authType: string;
  requestHeaders: Record<string, string>;
  requestBody: string;
  requestBytes: number;
  statusCode: number;
  statusText: string;
  latencyMs: number;
  responseHeaders: Record<string, string>;
  responseBody: string;
  responseBytes: number;
  assertionsPass: boolean;
  failedAsserts?: string[];
  error?: string;
  warnings?: string[];
}

export type ImportMode = 'upsert' | 'copy' | 'merge';

export interface ImportResult {
  action: string;
  projectId: string;
  project: Project;
}

export interface ProjectMergeResult {
  action: string;
  projectId: string;
  projectName: string;
  environmentsAdded: number;
  environmentsUpdated: number;
  variantsAdded: number;
  variantsUpdated: number;
  poolsAdded: number;
  poolsUpdated: number;
  variablesAdded: number;
  variablesUpdated: number;
  globalAuthUpdated: boolean;
  apisAdded: number;
  apisUpdated: number;
  flowsAdded: number;
  flowsUpdated: number;
  stressAdded: number;
  stressUpdated: number;
  project: Project;
}

export interface APIImportResult {
  action: string;
  apiId: string;
  api: APIDefinition;
}

export interface PostmanImportResult {
  projectId: string;
  projectName: string;
  importedApis: number;
  apiIds: string[];
}

export interface BootstrapInput {
  username: string;
  password: string;
  defaultBaseUrl: string;
  serverPort: number;
  language: string;
}

export interface BootstrapStatus {
  initialized: boolean;
  username?: string;
  defaultBaseUrl?: string;
  serverPort?: number;
  language: string;
  configPath: string;
  keyPath: string;
}

export interface LocaleInfo {
  osLocale: string;
  preference: string;
  effective: 'en' | 'es';
  supported: string[];
}

export interface AppInfo {
  name: string;
  version: string;
  owner: string;
  licenseText: string;
  dataDir: string;
  phase: number;
}

export interface FlowInputParam {
  name: string;
  defaultValue: string;
  description?: string;
}

export interface VariableExtractor {
  variableName: string;
  jsonPath: string;
}

export interface ConditionSpec {
  leftOperand: string;
  operator: 'eq' | 'neq' | 'contains' | 'not_empty' | 'empty' | 'gt' | 'lt' | string;
  rightValue: string;
  onTrue: string;
  onFalse: string;
}

export interface FlowBlock {
  id: string;
  type: 'api' | 'condition' | 'pool_update' | string;
  label: string;
  enabled: boolean;
  apiId?: string;
  oncePerRun?: boolean;
  bodyOverrides?: Record<string, string>;
  headerOverrides?: Record<string, string>;
  queryOverrides?: Record<string, string>;
  extractors?: VariableExtractor[];
  condition?: ConditionSpec;
  poolId?: string;
  poolValue?: string;
  poolMode?: 'fixed' | 'pool_sequential' | 'counter' | string;
  poolSeqPrefix?: string;
  poolSeqStart?: number;
  poolSeqCurrent?: number;
  poolSeqDigits?: number;
  poolUpdates?: PoolUpdateEntry[];
}

export interface BatchScenarioRow {
  name: string;
  variables: Record<string, string>;
  enabled: boolean;
}

export interface FlowSummary {
  id: string;
  projectId: string;
  variant?: string;
  name: string;
  description?: string;
  blockCount: number;
  sortOrder?: number;
  updatedAt: string;
  lastRunSuccess?: boolean;
  lastRunAt?: string;
  lastRunLatencyMs?: number;
  lastRunPassed?: number;
  lastRunFailed?: number;
}

export interface FlowRunSummary {
  runId: string;
  projectId: string;
  flowId: string;
  flowName: string;
  scenarioName?: string;
  success: boolean;
  totalSteps: number;
  passedSteps: number;
  failedSteps: number;
  totalLatencyMs: number;
  error?: string;
  executedAt: string;
}

export interface FlowAPIFailureStat {
  apiId: string;
  label: string;
  totalCalls: number;
  failedCalls: number;
  passedCalls: number;
  failRatePct: number;
  avgLatencyMs: number;
  lastError?: string;
  lastFailedAt?: string;
}

export interface FlowHistoryAnalytics {
  projectId: string;
  flowId: string;
  totalRuns: number;
  passedRuns: number;
  failedRuns: number;
  passRatePct: number;
  avgLatencyMs: number;
  lastRun?: FlowRunSummary;
  failingApis: FlowAPIFailureStat[];
  recentRuns: FlowRunSummary[];
}

export interface QAAPIIssue {
  apiId: string;
  apiLabel: string;
  flowId: string;
  flowName: string;
  runId: string;
  executedAt: string;
  httpStatus?: number;
  error?: string;
  responseSnippet?: string;
  source: 'lpost' | 'provider' | 'network' | string;
  reasonCode: string;
}

export interface FlowDefinition {
  id: string;
  projectId: string;
  variant?: string;
  name: string;
  description: string;
  sortOrder?: number;
  inputParams: FlowInputParam[];
  blocks: FlowBlock[];
  batchScenarios: BatchScenarioRow[];
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
  pendingSync: boolean;
}

export interface FlowStepTrace {
  blockId: string;
  blockType: string;
  label: string;
  apiId?: string;
  status: 'passed' | 'failed' | 'skipped' | string;
  executionId?: string;
  skipReason?: 'once' | 'disabled';
  httpStatus?: number;
  latencyMs?: number;
  resolvedUrl?: string;
  conditionResult?: boolean;
  branchAction?: string;
  extractedVariables?: Record<string, string>;
  error?: string;
  responseSnippet?: string;
}

export interface FlowProgress {
  requestId: string;
  runId: string;
  projectId: string;
  flowId: string;
  scenarioName?: string;
  step: FlowStepTrace;
}

export interface FlowRunResult {
  runId: string;
  scenarioName?: string;
  projectId: string;
  flowId: string;
  flowName: string;
  baseUrl: string;
  success: boolean;
  totalLatencyMs: number;
  inputOverrides: Record<string, string>;
  finalVariables: Record<string, string>;
  steps: FlowStepTrace[];
  error?: string;
  executedAt: string;
}

export interface FlowBatchRunResult {
  projectId: string;
  flowId: string;
  flowName: string;
  totalCases: number;
  passedCases: number;
  failedCases: number;
  results: FlowRunResult[];
  executedAt: string;
}

export interface FlowImportResult {
  action: string;
  flowId: string;
  upsertedApiCount: number;
  flow: FlowDefinition;
}

export interface DBPromptRequest {
  projectId: string;
  selectedApiIds: string[];
  rawInput: string;
  dialect: 'sqlite' | 'postgres' | 'sqlserver' | 'mysql' | string;
  seedFormat: 'sql' | 'json_csv' | 'steps' | string;
  additionalNotes?: string;
}

export interface DBPromptResult {
  dialect: string;
  seedFormat: string;
  includedApis: string[];
  prompt: string;
  generatedAt: string;
}

export interface StressProfileSummary {
  id: string;
  projectId: string;
  variant?: string;
  name: string;
  targetType: 'api' | 'flow' | string;
  targetId: string;
  concurrency: number;
  updatedAt: string;
}

export interface StressProfile {
  id: string;
  projectId: string;
  variant?: string;
  name: string;
  description: string;
  targetType: 'api' | 'flow' | string;
  targetId: string;
  envOverride: string;
  baseUrlOverride: string;
  concurrency: number;
  mode: 'iterations' | 'duration' | string;
  totalIterations: number;
  durationSeconds: number;
  allocationStrategy: 'round_robin' | 'random' | 'unique' | string;
  devicePool: Record<string, string>[];
  poolUpdates?: PoolUpdateEntry[];
  createdAt: string;
  updatedAt: string;
  deletedAt?: string | null;
  pendingSync: boolean;
}

export interface StressLocalMetrics {
  cpuPercent?: number;
  ramUsedBytes?: number;
  ramTotalBytes?: number;
  networkReceivedBytes?: number;
  networkSentBytes?: number;
}

export interface StressRunSummary {
  runId: string;
  profileId: string;
  profileName: string;
  completed: number;
  errors: number;
  executedAt: string;
}

export interface StressExchange {
  iteration: number;
  step: number;
  executionId: string;
  method: string;
  url: string;
  status: number;
  latencyMs: number;
  requestPreview: string;
  responsePreview: string;
}

export interface StressMetricsTick {
  inFlight?: number;
  local?: StressLocalMetrics;
  runId: string;
  running: boolean;
  elapsedMs: number;
  completed: number;
  successCount: number;
  errorCount: number;
  rps: number;
  avgLatencyMs: number;
  p95LatencyMs: number;
  p99LatencyMs: number;
  statusCounts: Record<string, number>;
  errorBreakdown: Record<string, number>;
}

export interface StressRunResult {
  peakInFlight?: number;
  remoteHttpFailures?: number;
  runId: string;
  projectId: string;
  profileId?: string;
  profileName?: string;
  targetType: string;
  targetId: string;
  baseUrl: string;
  concurrency: number;
  allocationStrategy: string;
  cancelled: boolean;
  elapsedMs: number;
  completed: number;
  successCount: number;
  errorCount: number;
  rps: number;
  avgLatencyMs: number;
  minLatencyMs: number;
  maxLatencyMs: number;
  p95LatencyMs: number;
  p99LatencyMs: number;
  statusCounts: Record<string, number>;
  errorBreakdown: Record<string, number>;
  timeline: StressMetricsTick[];
  executedAt: string;
}

export interface StressImportResult {
  action: string;
  profileId: string;
  profile: StressProfile;
}

export type WorkspaceSection = 'apis' | 'dashboard' | 'flows' | 'stress' | 'db-prompt';
export type RequestEditorTab = 'form' | 'raw' | 'schema' | 'auth' | 'assertions';
export type ResponseViewerTab = 'body' | 'ticket' | 'assertions' | 'headers' | 'history';
export type ThemeMode = 'light' | 'dark';

export type ChangeSection = 'apis' | 'flows' | 'stress' | 'variants';
export type ChangeActionKind = 'create' | 'edit' | 'delete' | 'rename' | 'move';

export interface ChangeHistoryEntry {
  id: string;
  timestamp: string;
  projectId: string;
  section: ChangeSection;
  kind: ChangeActionKind;
  summary: string;
  undone: boolean;
  undo: () => Promise<void>;
}

export interface WorkspaceUIState {
  activeProjectId: string;
  activeSection: WorkspaceSection;
  requestTab: RequestEditorTab;
  responseTab: ResponseViewerTab;
  themeMode: ThemeMode;
  selectedApiByProject: Record<string, string>;
  selectedVariantByProject?: Record<string, string>;
  selectedFlowByProject: Record<string, string>;
  selectedStressByProject: Record<string, string>;
  collapsedFoldersByProject: Record<string, string[]>;
  folderOrderByProject: Record<string, string[]>;
  midiSoundEnabled: boolean;
  cloudBackupPromptShown: boolean;
  sidebarWidthPx?: number;
  responseWidthPx?: number;
  dbPromptDialect: string;
  dbPromptSeedFormat: string;
}

export interface APIOrderItem {
  id: string;
  folder: string;
  sortOrder: number;
}

export interface DashboardLatencyPoint {
  executedAt: string;
  apiId: string;
  apiName: string;
  method: string;
  statusCode: number;
  latencyMs: number;
  approved: boolean;
}

export interface EndpointStat {
  apiId: string;
  apiName: string;
  method: string;
  totalRuns: number;
  approvedRuns: number;
  errorRuns: number;
  successRatePct: number;
  avgLatencyMs: number;
  minLatencyMs: number;
  maxLatencyMs: number;
  lastStatusCode: number;
  lastExecutedAt: string;
}

export interface DashboardAnalytics {
  projectId: string;
  filterApiId?: string;
  totalRuns: number;
  approvedRuns: number;
  errorRuns: number;
  successRatePct: number;
  avgLatencyMs: number;
  minLatencyMs: number;
  maxLatencyMs: number;
  p95LatencyMs: number;
  statusGroups: Record<string, number>;
  recentPoints: DashboardLatencyPoint[];
  perApi: EndpointStat[];
}

export interface DialogState {
  open: boolean;
  kind: 'error' | 'info' | 'confirm';
  title: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
}

export interface CloudProviderOption {
  id: string;
  name: string;
  available: boolean;
  description: string;
}

export interface CloudDriveConfigInput {
  provider: string;
  clientId: string;
  clientSecret: string;
  autoSync: boolean;
  scrubSecrets: boolean;
}

export interface CloudDriveStatus {
  provider: string;
  providers: CloudProviderOption[];
  hasClientId: boolean;
  clientId?: string;
  hasClientSecret: boolean;
  connected: boolean;
  accountEmail?: string;
  accountName?: string;
  folderId?: string;
  folderName?: string;
  folderPath?: string;
  autoSync: boolean;
  scrubSecrets: boolean;
  pendingCount: number;
  state: 'synced' | 'syncing' | 'pending' | 'disconnected' | 'error' | string;
  lastSyncAt?: string;
  lastSyncMessage?: string;
}

export interface CloudDriveFolder {
  id: string;
  name: string;
  parentId?: string;
  modifiedTime?: string;
}

export interface DetectedCloudFolder {
  label: string;
  providerHint: string;
  basePath: string;
  suggestedPath: string;
}

export interface SyncConflict {
  projectId: string;
  projectName: string;
  localUpdatedAt: string;
  remoteUpdatedAt: string;
  localDeleted: boolean;
  remoteDeleted: boolean;
  reason: 'both_modified' | 'local_modified_remote_deleted' | 'remote_modified_local_deleted' | string;
}

export interface SyncRunResult {
  direction: string;
  status: string;
  uploaded: string[];
  downloaded: string[];
  deletedRemote: string[];
  deletedLocal: string[];
  unchanged: string[];
  conflicts?: SyncConflict[];
  timestamp: string;
  message: string;
}
