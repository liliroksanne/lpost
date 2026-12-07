<!--
  Phase 3 Visual Block-Based Workflow Builder with API template blocks, variable extraction, If/Else branching, quick overrides, batch scenarios, and execution trace.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { FlowDependencyError, planFlowDependencies, precedingApiBlocks } from '@/services/flowDependencies';
import DeviceFixtureControls from '@/components/DeviceFixtureControls.vue';
import { qaResponseFields, type QAResponseField } from '@/services/qaResponseFields';
import { validDeviceVariable, type syntheticDevice } from '@/services/syntheticDevices';
import ApiCombobox from '@/components/ApiCombobox.vue';
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue';
import type {
  ExecutionRecord,
  FlowBlock,
  FlowHistoryAnalytics,
  FlowStepTrace,
  FlowSummary,
  PoolUpdateEntry,
} from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import FlowStepConsole from '@/components/FlowStepConsole.vue';
import PoolUpdatesEditor from '@/components/PoolUpdatesEditor.vue';
import HelpTipButton from '@/components/HelpTipButton.vue';
import FlowJsonImportModal from '@/components/FlowJsonImportModal.vue';
import FlowAiPromptModal from '@/components/FlowAiPromptModal.vue';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

const creating = ref(false);
const showImportFlowModal = ref(false);
const showAiPromptModal = ref(false);
const newFlowName = ref('');
const renamingId = ref<string | null>(null);
const renameDraft = ref('');
const savedFlash = ref(false);
const copiedTrace = ref(false);
const editorOpen = ref(false);
const editBlockId = ref<string | null>(null);
const editorBlock = computed(() => store.activeFlow?.blocks.find((block) => block.id === editBlockId.value));
const graphLayout = ref<HTMLElement | null>(null);
const activeNodeId = ref('');
const addMenu = ref<{ x: number; y: number; after: string | null } | null>(null);
const addMenuRef = ref<HTMLElement | null>(null);
const dragBlockId = ref('');
const dropPosition = ref<{ id: string; after: boolean } | null>(null);
type BranchKey = 'onTrue' | 'onFalse';
const linkDraft = ref<{ id: string; key: BranchKey } | null>(null);
const jumpLines = ref<{ id: string; key: BranchKey; path: string }[]>([]);
let resizeObserver: ResizeObserver | undefined;
const editorRef = ref<HTMLElement | null>(null);
const inspector = ref<FlowStepTrace | null>(null);
const blockTesting = ref(false);
const sampledTraces = ref<Record<string, FlowStepTrace>>({});
const sample = ref<{
  blockId: string;
  fields: QAResponseField[];
  trace: FlowStepTrace;
} | null>(null);
const sampleSearch = ref('');
const samplePath = ref('');
const sampleVariable = ref('');
const sampleExpected = ref('');
const sampleMode = ref<'extract' | 'saved'>('extract');
const sampleOperator = ref<'eq' | 'neq' | 'not_empty'>('eq');
const skipSampleSource = ref(false);
const fixtureNotice = ref('');
const filteredSampleFields = computed(() => {
  const query = sampleSearch.value.trim().toLowerCase();
  return sample.value?.fields.filter((field) => !query || field.path === samplePath.value ||
    (field.path + ' ' + field.value).toLowerCase().includes(query)) ?? [];
});
const currentSampleField = computed(() => sample.value?.fields.find((field) => field.path === samplePath.value));
const selectedScenario = ref(-1);
const graphRef = ref<HTMLElement | null>(null);
const dependenciesBusy = ref(false);
const dependencyNotice = ref('');
watch(() => [store.activeFlow?.projectId, store.activeFlow?.id], () => { dependencyNotice.value = ''; });

// Temporary single-run overrides (never mutate saved workflow defaults).
const runtimeOverrides = reactive<Record<string, string>>({});
const overrideEnvId = ref('');
const overrideBaseUrl = ref('');

// Batch CSV/JSON import draft.
const batchDraft = ref('');

// Temporary key/value inputs per API block for adding overrides.
const overrideDrafts = reactive<Record<string, { key: string; value: string }>>({});

const belongsToFlow = (entry: { flowId: string; projectId: string } | null) =>
  entry?.flowId === store.activeFlow?.id && entry?.projectId === store.activeFlow?.projectId;
const live = computed(() => store.executingFlow && belongsToFlow(store.liveFlow) ? store.liveFlow : null);
const batch = computed(() => belongsToFlow(store.lastFlowBatch) ? store.lastFlowBatch : null);
const visibleRun = computed(() => batch.value
  ? batch.value.results[selectedScenario.value] ??
    batch.value.results.find((item) => !item.success) ?? batch.value.results[0]
  : belongsToFlow(store.lastFlowRun) ? store.lastFlowRun : null);
const stepTraceByBlockId = computed<Record<string, FlowStepTrace>>(() => {
  if (live.value) return live.value.steps;
  const steps: Record<string, FlowStepTrace> = {};
  for (const step of visibleRun.value?.steps ?? []) {
    if (step.skipReason !== 'once' || !steps[step.blockId]) steps[step.blockId] = step;
  }
  return steps;
});

watch(() => [store.activeFlow?.id, store.activeFlow?.projectId], () => {
  editorOpen.value = false;
  inspector.value = null;
  sample.value = null;
  sampledTraces.value = {};
  selectedScenario.value = -1;
  editBlockId.value = null;
  activeNodeId.value = '';
  addMenu.value = null;
  linkDraft.value = null;
  dragBlockId.value = '';
  dropPosition.value = null;
});
watch(batch, () => { selectedScenario.value = -1; });
watch(() => Object.values(live.value?.steps ?? {}).find((step) => step.status === 'running')?.blockId, async (id) => {
  if (!id) return;
  await nextTick();
  graphNode(id)?.scrollIntoView({ block: 'nearest' });
});

function graphNode(id: string): HTMLElement | undefined {
  return Array.from(graphRef.value?.querySelectorAll<HTMLElement>('[data-flow-node]') ?? [])
    .find((element) => element.dataset.flowNode === id);
}

async function editFlow(id?: string): Promise<void> {
  if (store.executingFlow) return;
  editBlockId.value = id ?? null;
  if (sample.value?.blockId !== id) sample.value = null;
  fixtureNotice.value = '';
  if (id) activeNodeId.value = id;
  editorOpen.value = true;
  await nextTick();
  if (!id) {
    editorRef.value?.querySelector<HTMLButtonElement>('button')?.focus();
    return;
  }
  const row = Array.from(editorRef.value?.querySelectorAll<HTMLElement>('[data-edit-block]') ?? [])
    .find((element) => element.dataset.editBlock === id);
  row?.scrollIntoView({ block: 'nearest' });
  row?.querySelector<HTMLInputElement>('.block-label-in')?.focus({ preventScroll: true });
}

function branchLabel(action: string): string {
  if (action.startsWith('jump:')) {
    const target = store.activeFlow?.blocks.find((block) => block.id === action.slice(5));
    return '→ ' + (target?.label ?? action.slice(5));
  }
  if (action === 'stop_fail') return t('flows.actionStopFail');
  if (action === 'stop_success') return t('flows.actionStopOk');
  return t('flows.actionContinue');
}

function branchActions(block: FlowBlock): { key: BranchKey; label: string; action: string }[] {
  if (!block.condition || !block.enabled) return [];
  return [
    { key: 'onTrue', label: t('flows.trueBranch'), action: block.condition.onTrue || 'continue' },
    { key: 'onFalse', label: t('flows.falseBranch'), action: block.condition.onFalse || 'continue' },
  ];
}

function openAddMenu(event: MouseEvent, after: string | null = null): void {
  if (!store.activeFlow || store.executingFlow || dependenciesBusy.value) return;
  const anchor = event.currentTarget instanceof Element ? event.currentTarget.getBoundingClientRect() : null;
  addMenu.value = {
    x: Math.max(8, Math.min(event.clientX || (anchor ? anchor.left : 8), window.innerWidth - 230)),
    y: Math.max(8, Math.min(event.clientY || (anchor ? anchor.bottom : 8), window.innerHeight - (after ? 245 : 175))),
    after,
  };
  void nextTick(() => addMenuRef.value?.querySelector('button')?.focus());
}

// flowAvailablePools returns global pools plus pools belonging to the active flow's variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const flowAvailablePools = computed(() => store.availablePoolsForVariant(effectiveFlowVariant.value));

// getBlockPoolUpdates returns the multi-entry PoolUpdateEntry list for a pool_update block, migrating legacy single fields smoothly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function getBlockPoolUpdates(block: FlowBlock): PoolUpdateEntry[] {
  if (block.poolUpdates && block.poolUpdates.length > 0) {
    return block.poolUpdates;
  }
  if (block.poolId) {
    const migrated: PoolUpdateEntry[] = [
      {
        id: 'pu-' + block.id,
        targetType: 'pool',
        poolId: block.poolId,
        mode: block.poolMode || 'fixed',
        value: block.poolValue || '',
        seqPrefix: block.poolSeqPrefix || '',
        seqStart: block.poolSeqStart ?? 1,
        seqCurrent: block.poolSeqCurrent ?? 0,
        seqDigits: block.poolSeqDigits ?? 0,
      },
    ];
    block.poolUpdates = migrated;
    return migrated;
  }
  return block.poolUpdates ?? [];
}

function setBlockPoolUpdates(block: FlowBlock, next: PoolUpdateEntry[]): void {
  block.poolUpdates = next;
  // Keep legacy single-field summary mirrored to first pool entry for older export consumers.
  const firstPool = next.find((e) => (e.targetType || 'pool') === 'pool');
  block.poolId = firstPool?.poolId ?? '';
  block.poolMode = firstPool?.mode ?? 'fixed';
  block.poolValue = firstPool?.value ?? '';
}

// poolCaption summarizes one or more Pool/Variable propagations for the visual flow graph card.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function poolCaption(block: FlowBlock): string {
  const entries = block.poolUpdates?.length
    ? block.poolUpdates
    : block.poolId
      ? [{ targetType: 'pool', poolId: block.poolId, mode: block.poolMode, value: block.poolValue, seqPrefix: block.poolSeqPrefix, seqStart: block.poolSeqStart, seqCurrent: block.poolSeqCurrent, seqDigits: block.poolSeqDigits }]
      : [];
  if (entries.length === 0) return t('flows.poolUnselected');
  return entries
    .slice(0, 3)
    .map((entry) => {
      const targetName =
        (entry.targetType || 'pool') === 'variable'
          ? `{{${entry.variableName || '?'}}}`
          : store.getPoolById(entry.poolId)?.name || entry.poolId || '?';
      const mode = entry.mode || 'fixed';
      if (mode === 'pool_sequential') return `${targetName} ↻`;
      if (mode === 'counter') return `${targetName} ↻#`;
      if (mode === 'pool_generate' || ['timestamp_rrn', 'random_numeric', 'random_alphanumeric', 'device_serial', 'device_model'].includes(mode)) {
        return `${targetName} ⚡`;
      }
      return `${targetName}=${entry.value || '—'}`;
    })
    .join(' · ') + (entries.length > 3 ? ` (+${entries.length - 3})` : '');
}

function addGraphBlock(type: 'api' | 'condition' | 'pool_update', useError = false): void {
  const blocks = store.activeFlow?.blocks;
  if (!blocks || store.executingFlow || dependenciesBusy.value) return;
  const after = addMenu.value?.after;
  addMenu.value = null;
  let block: FlowBlock;
  if (type === 'api') {
    block = apiBlock('', 'API Step');
  } else if (type === 'pool_update') {
    const firstPool = flowAvailablePools.value[0];
    const isGen = firstPool?.poolType === 'generator';
    block = {
      id: 'pool-' + crypto.randomUUID(),
      type: 'pool_update',
      label: firstPool ? `Pool: ${firstPool.name}` : t('flows.poolDefaultLabel'),
      enabled: true,
      poolUpdates: firstPool
        ? [
            {
              id: 'pu-' + crypto.randomUUID(),
              targetType: 'pool',
              poolId: firstPool.id,
              mode: isGen ? 'pool_generate' : 'fixed',
              value: firstPool.activeValue || firstPool.values[0] || '',
              seqPrefix: '',
              seqStart: 1,
              seqCurrent: 0,
              seqDigits: 0,
            },
          ]
        : [],
    };
  } else {
    block = {
      id: 'cond-' + crypto.randomUUID(),
      type: 'condition',
      label: useError ? t('flows.errorCondition') : 'If / Else',
      enabled: true,
      condition: {
        leftOperand: useError ? 'lastError' : 'status',
        operator: useError ? 'not_empty' : 'eq',
        rightValue: useError ? '' : '200',
        onTrue: 'continue',
        onFalse: useError ? 'continue' : 'stop_fail',
      },
    };
  }
  const afterIndex = blocks.findIndex((item) => item.id === after);
  blocks.splice(afterIndex < 0 ? blocks.length : afterIndex + 1, 0, block);
  void editFlow(block.id);
}

function chooseGraphNode(id: string): void {
  if (linkDraft.value) connectBranch(id);
  else activeNodeId.value = id;
}

function startBlockDrag(event: DragEvent, id: string): void {
  if (store.executingFlow || dependenciesBusy.value) { event.preventDefault(); return; }
  dragBlockId.value = id;
  linkDraft.value = null;
  activeNodeId.value = id;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', id);
  }
}

function startBranchDrag(event: DragEvent, id: string, key: BranchKey): void {
  if (store.executingFlow || dependenciesBusy.value) { event.preventDefault(); return; }
  dragBlockId.value = '';
  linkDraft.value = { id, key };
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'link';
    event.dataTransfer.setData('text/plain', id + ':' + key);
  }
}

function dragOverNode(event: DragEvent, id: string): void {
  if ((!dragBlockId.value && !linkDraft.value) || store.executingFlow || id === dragBlockId.value || id === linkDraft.value?.id) return;
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = linkDraft.value ? 'link' : 'move';
  if (!(event.currentTarget instanceof HTMLElement) || linkDraft.value) return;
  const bounds = event.currentTarget.getBoundingClientRect();
  dropPosition.value = { id, after: event.clientY >= bounds.top + bounds.height / 2 };
}

function connectBranch(target: string): void {
  const draft = linkDraft.value;
  const blocks = store.activeFlow?.blocks;
  if (!draft || !blocks || store.executingFlow || dependenciesBusy.value || draft.id === target) return;
  const source = blocks.find((block) => block.id === draft.id);
  if (source?.condition && blocks.some((block) => block.id === target)) {
    source.condition[draft.key] = 'jump:' + target;
  }
  linkDraft.value = null;
}

function finishGraphDrag(): void {
  dragBlockId.value = '';
  dropPosition.value = null;
  linkDraft.value = null;
}

function dropOnNode(event: DragEvent, id: string): void {
  if (linkDraft.value) {
    event.preventDefault();
    connectBranch(id);
  } else if (dragBlockId.value && dropPosition.value?.id === id && !store.executingFlow && !dependenciesBusy.value) {
    event.preventDefault();
    const blocks = store.activeFlow?.blocks;
    const from = blocks?.findIndex((block) => block.id === dragBlockId.value) ?? -1;
    if (blocks && from >= 0) {
      const [block] = blocks.splice(from, 1);
      const target = blocks.findIndex((item) => item.id === id);
      blocks.splice(target + (dropPosition.value.after ? 1 : 0), 0, block);
    }
  }
  finishGraphDrag();
}

async function removeGraphBlock(id: string): Promise<void> {
  addMenu.value = null;
  const selected = store.activeFlow;
  const toDelete = selected?.blocks.find((item) => item.id === id);
  if (!selected || !toDelete || store.executingFlow || dependenciesBusy.value || blockTesting.value) return;
  const confirmed = await store.askConfirm(t('flows.deleteBlock'), t('flows.deleteBlockConfirm', { name: toDelete.label }), t('sidebar.delete'));
  if (!confirmed || store.activeFlow !== selected) return;
  const blocks = store.activeFlow?.blocks;
  const index = blocks?.findIndex((block) => block.id === id) ?? -1;
  if (!blocks || index < 0 || store.executingFlow || dependenciesBusy.value) return;
  blocks.splice(index, 1);
  for (const block of blocks) {
    if (!block.condition) continue;
    if (block.condition.onTrue === 'jump:' + id) block.condition.onTrue = 'continue';
    if (block.condition.onFalse === 'jump:' + id) block.condition.onFalse = 'continue';
  }
  activeNodeId.value = '';
  editorOpen.value = false;
}

function chooseSampleField(path: string): void {
  samplePath.value = path;
  const field = currentSampleField.value;
  if (!field) return;
  sampleExpected.value = field.value;
  const key = field.key.replace(/[^A-Za-z0-9_]/g, '_');
  sampleVariable.value = validDeviceVariable(key) ? key : validDeviceVariable('qa_' + key) ? 'qa_' + key : 'qa_valor';
}

async function showBlockSample(block: FlowBlock, runNow: boolean): Promise<void> {
  const flow = store.activeFlow;
  if (!flow || !block.apiId || blockTesting.value || store.executingFlow || dependenciesBusy.value) return;
  blockTesting.value = true;
  sample.value = null;
  sampleSearch.value = '';
  samplePath.value = '';
  sampleMode.value = 'extract';
  sampleOperator.value = 'eq';
  skipSampleSource.value = false;
  try {
    let trace = sampledTraces.value[block.id] ?? stepTraceByBlockId.value[block.id];
    if (runNow) {
      const overrides = Object.fromEntries(Object.entries(runtimeOverrides).filter(([, value]) => value?.trim()));
      const result = await wailsBridge.testFlowBlock(flow, block.id, overrideEnvId.value, overrideBaseUrl.value.trim(), overrides);
      trace = result.steps[0];
      if (trace?.executionId && store.activeFlow === flow) sampledTraces.value[block.id] = trace;
    }
    let execution: ExecutionRecord | undefined;
    if (!trace?.executionId && !runNow && store.activeProject?.id === flow.projectId) {
      const project = store.activeProject;
      const env = project.environments.find((item) => item.id === (overrideEnvId.value || project.activeEnvId)) ??
        project.environments[0];
      const base = overrideBaseUrl.value.trim() || (!overrideEnvId.value ? project.customBaseUrl?.trim() : '') || env?.baseUrl || '';
      const history = await wailsBridge.listExecutionHistory(flow.projectId, block.apiId, 200);
      execution = (history ?? []).find((record) => record.envId === (env?.id ?? project.activeEnvId) && record.baseUrl === base);
      if (execution) {
        trace = {
          blockId: block.id, blockType: 'api', label: block.label, apiId: block.apiId,
          executionId: execution.id, httpStatus: execution.statusCode,
          status: execution.error || !execution.assertionsPass ? 'failed' : 'passed',
          error: execution.error,
        };
      }
    }
    if (!trace?.executionId) {
      store.showError(t('flows.testBlock'), trace?.error || t('flows.noBlockSample'));
      return;
    }
    const payload = execution ?? (JSON.parse(await wailsBridge.exportRunJSON(trace.executionId)) as { run: ExecutionRecord }).run;
    if (store.activeFlow !== flow || editorBlock.value?.id !== block.id) return;
    const fields = qaResponseFields(payload.responseBody);
    sample.value = { blockId: block.id, fields, trace };
    if (fields.length) chooseSampleField(fields[0].path);
  } catch (error) {
    store.showError(t('flows.testBlock'), error instanceof Error ? error.message : String(error));
  } finally {
    blockTesting.value = false;
  }
}

function saveInputValue(name: string, value: string): void {
  const inputs = store.activeFlow?.inputParams;
  if (!inputs) return;
  const current = inputs.find((item) => item.name === name);
  if (current) current.defaultValue = value;
  else inputs.push({ name, defaultValue: value });
  delete runtimeOverrides[name];
}

async function addConditionFromSample(block: FlowBlock): Promise<void> {
  const flow = store.activeFlow;
  const field = currentSampleField.value;
  const name = sampleVariable.value.trim();
  if (!flow || !field || sample.value?.blockId !== block.id) return;
  if (!validDeviceVariable(name)) {
    store.showError(t('dialog.validationTitle'), t('fixtures.invalidMapping'));
    return;
  }
  if (sampleMode.value === 'saved') {
    saveInputValue(name, field.value);
    if (skipSampleSource.value) block.enabled = false;
  } else {
    const extractors = block.extractors ?? (block.extractors = []);
    const existing = extractors.find((item) => item.variableName === name);
    if (existing) existing.jsonPath = field.path;
    else extractors.push({ variableName: name, jsonPath: field.path });
  }

  const condition: FlowBlock = {
    id: 'cond-' + crypto.randomUUID(),
    type: 'condition',
    label: 'IF ' + name,
    enabled: true,
    condition: { leftOperand: '{{' + name + '}}', operator: sampleOperator.value, rightValue: sampleExpected.value,
      onTrue: 'continue', onFalse: 'continue' },
  };
  flow.blocks.splice(flow.blocks.findIndex((item) => item.id === block.id) + 1, 0, condition);
  await editFlow(condition.id);
}

function useSyntheticSerial(block: FlowBlock, variable: string, path: string, rows: ReturnType<typeof syntheticDevice>[]): void {
  const device = rows[0];
  if (!device) return;
  saveInputValue(variable, device.serial);
  if (path) (block.bodyOverrides ??= {})[path] = '{{' + variable + '}}';
  fixtureNotice.value = variable + ' = ' + device.serial + (path ? ' → ' + path : '');
}

function conditionCaption(block: FlowBlock): string {
  const condition = block.condition;
  if (!condition) return '';
  return [condition.leftOperand, condition.operator, condition.rightValue].filter(Boolean).join(' ');
}

function measureJumpLines(): void {
  const surface = graphLayout.value;
  if (!surface) return;
  const bounds = surface.getBoundingClientRect();
  const next: typeof jumpLines.value = [];
  for (const block of store.activeFlow?.blocks ?? []) {
    for (const branch of branchActions(block)) {
      if (!branch.action.startsWith('jump:')) continue;
      const origin = graphNode(block.id)?.querySelector<HTMLElement>(`[data-branch-port="${branch.key}"]`);
      const target = graphNode(branch.action.slice(5))?.querySelector<HTMLElement>('.flow-node');
      if (!origin || !target) continue;
      const from = origin.getBoundingClientRect();
      const to = target.getBoundingClientRect();
      const sx = from.right - bounds.left;
      const sy = (from.top + from.bottom) / 2 - bounds.top;
      const tx = to.right - bounds.left;
      const ty = (to.top + to.bottom) / 2 - bounds.top;
      const lane = bounds.width - 9 - (next.length % 4) * 8;
      next.push({ id: block.id, key: branch.key, path: `M ${sx} ${sy} H ${lane} V ${ty} H ${tx + 2}` });
    }
  }
  jumpLines.value = next;
}

watch(graphLayout, (surface) => {
  resizeObserver?.disconnect();
  if (!surface) { jumpLines.value = []; return; }
  resizeObserver = new ResizeObserver(measureJumpLines);
  resizeObserver.observe(surface);
  measureJumpLines();
}, { flush: 'post' });
watch(() => (store.activeFlow?.blocks ?? []).map((block) =>
  [block.id, block.label, block.enabled, block.condition?.onTrue, block.condition?.onFalse]), measureJumpLines, { flush: 'post' });
onBeforeUnmount(() => resizeObserver?.disconnect());

function stepStatus(block: FlowBlock): string {
  return stepTraceByBlockId.value[block.id]?.status ?? (!block.enabled ? 'skipped' : visibleRun.value ? 'notRun' : 'pending');
}

// getOverrideDraft initializes the inline override input state for a block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function getOverrideDraft(blockId: string): { key: string; value: string } {
  if (!overrideDrafts[blockId]) {
    overrideDrafts[blockId] = { key: '', value: '' };
  }
  return overrideDrafts[blockId];
}

// submitCreateFlow validates required name and creates a new SQLite workflow.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitCreateFlow(): Promise<void> {
  const name = newFlowName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingFlowName'));
    return;
  }
  try {
    await store.createFlow(name);
    newFlowName.value = '';
    creating.value = false;
  } catch {
    // Error pop-up surfaced through store.
  }
}

// startRename opens inline workflow renaming.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function startRename(flow: FlowSummary): void {
  renamingId.value = flow.id;
  renameDraft.value = flow.name;
}

// commitRename saves canonical workflow rename.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitRename(oldId: string): Promise<void> {
  const next = renameDraft.value.trim();
  renamingId.value = null;
  if (!next) return;
  await store.renameFlow(oldId, next);
}

// confirmDeleteFlow prompts before deleting a workflow from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteFlow(flow: FlowSummary): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteFlow', { name: flow.name }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteFlow(flow.id);
  }
}

// addInputParam appends a workflow input variable row.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addInputParam(): void {
  store.activeFlow?.inputParams.push({ name: '', defaultValue: '' });
}

// effectiveFlowVariant resolves the active variant context for API block selection (flow's variant or top strip variant).
const effectiveFlowVariant = computed<string>(() => {
  const fv = (store.activeFlow?.variant ?? '').trim();
  if (fv) return fv;
  if (store.activeVariantId && store.activeVariantId !== '__general__') return store.activeVariantId;
  return '';
});

function apiBlock(apiId: string, label: string): FlowBlock {
  return {
    id: 'blk-' + crypto.randomUUID(),
    type: 'api',
    label,
    enabled: true,
    apiId,
    bodyOverrides: {},
    headerOverrides: {},
    queryOverrides: {},
    extractors: [],
  };
}

async function prepareDependencies(block: FlowBlock, chosen = block.apiId, review = false): Promise<void> {
  const flow = store.activeFlow;
  if (!flow || dependenciesBusy.value) return;
  const label = (id: string) => store.apiSummaries.find((api) => api.id === id)?.name ?? id;
  if (!block.label || block.label === (block.apiId ? label(block.apiId) : 'API Step')) {
    block.label = chosen ? label(chosen) : 'API Step';
  }
  block.apiId = chosen;
  dependencyNotice.value = '';
  if (!chosen || !block.enabled) return;

  dependenciesBusy.value = true;
  try {
    const before = precedingApiBlocks(flow.blocks, block.id);
    const found = await planFlowDependencies(block, before, (id) => wailsBridge.getAPI(flow.projectId, id));
    if (store.activeFlow !== flow || block.apiId !== chosen || !block.enabled) return;
    const index = flow.blocks.findIndex((item) => item.id === block.id);
    if (index < 0) return;
    if (!found.length) {
      if (review) dependencyNotice.value = t('flows.dependenciesReady', { target: label(chosen) });
      return;
    }

    const additions = found.map((api) => apiBlock(api.id, api.name));
    const first = additions[0].id;
    for (const item of flow.blocks) {
      if (!item.condition) continue;
      if (item.condition.onTrue === 'jump:' + block.id) item.condition.onTrue = 'jump:' + first;
      if (item.condition.onFalse === 'jump:' + block.id) item.condition.onFalse = 'jump:' + first;
    }
    flow.blocks.splice(index, 0, ...additions);
    dependencyNotice.value = t('flows.dependenciesAdded', {
      target: label(chosen),
      sources: additions.map((item) => item.label).join(' → '),
    });
  } catch (error) {
    if (store.activeFlow !== flow || block.apiId !== chosen) return;
    if (error instanceof FlowDependencyError) {
      store.showError(t('flows.dependenciesTitle'),
        t('flows.dependency.' + error.kind, { path: error.path.map(label).join(' → ') }));
    } else {
      store.showError(t('flows.dependenciesTitle'), error instanceof Error ? error.message : String(error));
    }
  } finally {
    dependenciesBusy.value = false;
  }
}

// addBodyOverride attaches a key=value JSON field override to an API block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addBodyOverride(blk: FlowBlock): void {
  const draft = getOverrideDraft(blk.id);
  const k = draft.key.trim();
  if (!k) return;
  if (!blk.bodyOverrides) blk.bodyOverrides = {};
  blk.bodyOverrides[k] = draft.value;
  draft.key = '';
  draft.value = '';
}

// removeBodyOverride removes a field override key from an API block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function removeBodyOverride(blk: FlowBlock, key: string): void {
  if (blk.bodyOverrides) {
    delete blk.bodyOverrides[key];
  }
}

// addExtractor appends a response JSONPath variable extractor to an API block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addExtractor(blk: FlowBlock): void {
  if (!blk.extractors) blk.extractors = [];
  blk.extractors.push({ variableName: '', jsonPath: '$.data.' });
}

// addBatchRow appends an empty data-driven scenario row using defined input param keys.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addBatchRow(): void {
  if (!store.activeFlow) return;
  const vars: Record<string, string> = {};
  for (const p of store.activeFlow.inputParams) {
    if (p.name.trim()) vars[p.name.trim()] = p.defaultValue;
  }
  store.activeFlow.batchScenarios.push({
    name: `Case ${store.activeFlow.batchScenarios.length + 1}`,
    variables: vars,
    enabled: true,
  });
}

// parseBatchText converts pasted CSV or JSON scenario rows into the workflow's batch table.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function parseBatchText(): Promise<void> {
  if (!store.activeFlow || !batchDraft.value.trim()) return;
  try {
    const parsed = await wailsBridge.parseBatchScenarios(batchDraft.value);
    store.activeFlow.batchScenarios = parsed;
    batchDraft.value = '';
  } catch (err) {
    store.showError(t('dialog.validationTitle'), err instanceof Error ? err.message : String(err));
  }
}

// handleSave persists workflow edits to SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSaveAndClose(): Promise<void> {
  if (dependenciesBusy.value) return;
  await handleSave();
  editorOpen.value = false;
}

async function handleSave(): Promise<void> {
  if (dependenciesBusy.value) return;
  await store.saveActiveFlow();
  savedFlash.value = true;
  setTimeout(() => {
    savedFlash.value = false;
  }, 1400);
}

// handleRunFlow validates block presence and runs the workflow with temporary overrides.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRunFlow(): Promise<void> {
  if (dependenciesBusy.value || blockTesting.value) return;
  if (!store.activeFlow) return;
  if (store.activeFlow.blocks.length === 0) {
    store.showError(t('dialog.validationTitle'), t('dialog.flowEmptyBlocks'));
    return;
  }
  const overrides: Record<string, string> = {};
  for (const [k, v] of Object.entries(runtimeOverrides)) {
    if (v !== undefined && v.trim() !== '') {
      overrides[k] = v;
    }
  }
  editorOpen.value = false;
  await store.executeActiveFlow(overrideEnvId.value, overrideBaseUrl.value.trim(), overrides);
}

// handleRunBatch executes the workflow across all enabled batch scenarios.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRunBatch(): Promise<void> {
  if (dependenciesBusy.value || blockTesting.value) return;
  if (!store.activeFlow) return;
  if (store.activeFlow.blocks.length === 0) {
    store.showError(t('dialog.validationTitle'), t('dialog.flowEmptyBlocks'));
    return;
  }
  editorOpen.value = false;
  await store.executeActiveFlowBatch(overrideEnvId.value, overrideBaseUrl.value.trim());
}

// Sidebar drag-and-drop QA Flow reordering state.
const draggingFlowId = ref('');
const flowDropPos = ref<{ id: string; after: boolean } | null>(null);
const copiedBlockFlash = ref(false);

function startFlowItemDrag(event: DragEvent, id: string): void {
  if (store.executingFlow) {
    event.preventDefault();
    return;
  }
  draggingFlowId.value = id;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', id);
  }
}

function dragOverFlowItem(event: DragEvent, id: string): void {
  if (!draggingFlowId.value || draggingFlowId.value === id) return;
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
  const el = event.currentTarget as HTMLElement | null;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  flowDropPos.value = { id, after: event.clientY >= rect.top + rect.height / 2 };
}

async function dropOnFlowItem(event: DragEvent, targetId: string): Promise<void> {
  event.preventDefault();
  const srcId = draggingFlowId.value;
  const pos = flowDropPos.value;
  draggingFlowId.value = '';
  flowDropPos.value = null;
  if (!srcId || srcId === targetId) return;

  const allIds = store.flowSummaries.map((f) => f.id);
  const fromIdx = allIds.indexOf(srcId);
  if (fromIdx < 0) return;
  allIds.splice(fromIdx, 1);
  const toIdx = allIds.indexOf(targetId);
  if (toIdx < 0) return;
  allIds.splice(toIdx + (pos?.after ? 1 : 0), 0, srcId);
  await store.reorderFlows(allIds);
}

function finishFlowItemDrag(): void {
  draggingFlowId.value = '';
  flowDropPos.value = null;
}

// copyBlockToClipboard copies a QA block into the store clipboard so it can be pasted into any other QA flow.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function copyBlockToClipboard(blockId: string): void {
  addMenu.value = null;
  const blk = store.activeFlow?.blocks.find((b) => b.id === blockId);
  if (!blk) return;
  store.copyFlowBlock(blk);
  copiedBlockFlash.value = true;
  setTimeout(() => {
    copiedBlockFlash.value = false;
  }, 1500);
}

// pasteBlockFromClipboard inserts a cloned block from the store clipboard into the active QA flow.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function pasteBlockFromClipboard(afterId: string | null = null): Promise<void> {
  addMenu.value = null;
  const src = store.copiedFlowBlock;
  const blocks = store.activeFlow?.blocks;
  if (!src || !blocks || store.executingFlow || dependenciesBusy.value) return;

  const cloned: FlowBlock = JSON.parse(JSON.stringify(src)) as FlowBlock;
  const prefix = cloned.type === 'condition' ? 'cond-' : cloned.type === 'pool_update' ? 'pool-' : 'blk-';
  cloned.id = prefix + crypto.randomUUID();
  if (cloned.poolUpdates) {
    for (const pu of cloned.poolUpdates) {
      pu.id = 'pu-' + crypto.randomUUID();
    }
  }
  // Reset cross-flow jump targets that do not exist in the destination flow.
  const existingIds = new Set(blocks.map((b) => b.id));
  if (cloned.condition) {
    if (cloned.condition.onTrue?.startsWith('jump:') && !existingIds.has(cloned.condition.onTrue.slice(5))) {
      cloned.condition.onTrue = 'continue';
    }
    if (cloned.condition.onFalse?.startsWith('jump:') && !existingIds.has(cloned.condition.onFalse.slice(5))) {
      cloned.condition.onFalse = 'continue';
    }
  }

  const afterIndex = afterId ? blocks.findIndex((b) => b.id === afterId) : -1;
  blocks.splice(afterIndex < 0 ? blocks.length : afterIndex + 1, 0, cloned);
  activeNodeId.value = cloned.id;
  await store.saveActiveFlow();
}

// saveFlowDescription persists inline description edits cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function saveFlowDescription(): Promise<void> {
  if (!store.activeFlow || store.savingFlow) return;
  await store.saveActiveFlow();
}

// copyTraceJSON copies the full structured execution trace JSON for AI agent debugging.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyTraceJSON(): Promise<void> {
  const payload = store.lastFlowRun ?? store.lastFlowBatch;
  if (!payload) return;
  await navigator.clipboard.writeText(JSON.stringify(payload, null, 2));
  copiedTrace.value = true;
  setTimeout(() => {
    copiedTrace.value = false;
  }, 1500);
}

// QA Flow Summary & Run History tab state (persisted in SQLite flow_runs).
const flowViewTab = ref<'builder' | 'summary'>('builder');
const analyticsScope = ref<'flow' | 'project'>('flow');
const flowAnalytics = ref<FlowHistoryAnalytics | null>(null);
const loadingAnalytics = ref(false);

const activeFlowSummary = computed<FlowSummary | undefined>(() =>
  store.flowSummaries.find((f) => f.id === store.activeFlow?.id),
);

const topLastRunBadge = computed(() => {
  if (visibleRun.value) {
    const passed = visibleRun.value.steps.filter((s) => s.status === 'passed').length;
    const failed = visibleRun.value.steps.filter((s) => s.status === 'failed').length;
    return {
      success: visibleRun.value.success,
      executedAt: visibleRun.value.executedAt,
      latencyMs: visibleRun.value.totalLatencyMs,
      passed,
      failed,
    };
  }
  const sm = activeFlowSummary.value;
  if (sm && sm.lastRunAt && sm.lastRunSuccess !== undefined) {
    return {
      success: sm.lastRunSuccess,
      executedAt: sm.lastRunAt,
      latencyMs: sm.lastRunLatencyMs ?? 0,
      passed: sm.lastRunPassed ?? 0,
      failed: sm.lastRunFailed ?? 0,
    };
  }
  return null;
});

function formatRunDateTime(iso?: string): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString();
}

// refreshFlowAnalytics loads persisted QA run history and most-failing API rankings from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function refreshFlowAnalytics(): Promise<void> {
  const projId = store.activeProject?.id;
  if (!projId) {
    flowAnalytics.value = null;
    return;
  }
  const targetFlow = analyticsScope.value === 'flow' ? (store.activeFlow?.id ?? '') : '';
  loadingAnalytics.value = true;
  try {
    flowAnalytics.value = await wailsBridge.getFlowAnalytics(projId, targetFlow);
  } catch {
    flowAnalytics.value = null;
  } finally {
    loadingAnalytics.value = false;
  }
}

// openHistoricalFlowRun loads a saved QA run from SQLite into the visual trace graph.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function openHistoricalFlowRun(runId: string, flowId: string): Promise<void> {
  const projId = store.activeProject?.id;
  if (!projId || !runId) return;
  try {
    if (flowId && store.activeFlow?.id !== flowId) {
      await store.selectFlow(flowId);
    }
    const run = await wailsBridge.getFlowRun(projId, runId);
    store.lastFlowBatch = null;
    store.lastFlowRun = run;
    flowViewTab.value = 'builder';
  } catch (err) {
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  }
}

watch(
  () => [
    store.activeProject?.id,
    store.activeFlow?.id,
    analyticsScope.value,
    store.lastFlowRun?.runId,
    store.lastFlowBatch?.executedAt,
  ],
  () => {
    void refreshFlowAnalytics();
  },
  { immediate: true },
);
</script>

<template>
  <div class="flows-page">
    <SectionGuideBanner section-key="flows" compact />
    <div class="flows-grid">
    <!-- Left Sidebar: Workflows List + Dedicated JSON Import & AI Prompt Generator -->
    <aside class="flow-sidebar lp-card">
      <div class="bar-top">
        <div class="label-help">
          <span class="lp-section-header">{{ t('flows.sidebarTitle') }}</span>
          <HelpTipButton title-key="flows.help.overviewTitle" body-key="flows.help.overviewBody" />
        </div>
        <button class="lp-btn lp-btn-primary tiny-btn" @click="creating = !creating">
          {{ t('flows.newFlow') }}
        </button>
      </div>

      <!-- Dedicated QA Flow JSON Import & AI Agent Prompt Tools -->
      <div class="qa-tools-bar">
        <button
          type="button"
          class="lp-btn tiny-btn qa-tool-btn"
          @click="showImportFlowModal = true"
        >
          📥 {{ t('flows.importFlowBtn') }}
        </button>
        <button
          type="button"
          class="lp-btn tiny-btn qa-tool-btn"
          @click="showAiPromptModal = true"
        >
          🤖 {{ t('flows.aiPromptBtn') }}
        </button>
      </div>

      <div v-if="creating" class="create-box lp-card-muted">
        <label class="lp-label">{{ t('flows.flowNameLabel') }}</label>
        <input
          v-model="newFlowName"
          class="lp-input"
          :placeholder="t('flows.flowNamePlaceholder')"
          @keyup.enter="submitCreateFlow"
        />
        <div class="btn-row">
          <button class="lp-btn lp-btn-primary tiny-btn" @click="submitCreateFlow">
            {{ t('tabs.create') }}
          </button>
          <button class="lp-btn tiny-btn" @click="creating = false">{{ t('tabs.cancel') }}</button>
        </div>
      </div>

      <div class="flow-list">
        <div v-if="store.filteredFlowSummaries.length === 0" class="empty-hint lp-mono">
          {{ t('flows.empty') }}
        </div>
        <div
          v-for="fl in store.filteredFlowSummaries"
          :key="fl.id"
          class="flow-item"
          :class="{
            active: store.activeFlow?.id === fl.id,
            'flow-drop-before': flowDropPos?.id === fl.id && !flowDropPos.after,
            'flow-drop-after': flowDropPos?.id === fl.id && flowDropPos.after,
          }"
          :draggable="renamingId !== fl.id && !store.executingFlow"
          @dragstart="startFlowItemDrag($event, fl.id)"
          @dragover="dragOverFlowItem($event, fl.id)"
          @drop="dropOnFlowItem($event, fl.id)"
          @dragend="finishFlowItemDrag"
          @click="store.selectFlow(fl.id)"
        >
          <span class="flow-drag-grip" :title="t('flows.dragFlowHint')">⠿</span>
          <div class="flow-meta">
            <input
              v-if="renamingId === fl.id"
              v-model="renameDraft"
              class="lp-input"
              @click.stop
              @keyup.enter="commitRename(fl.id)"
              @keyup.esc="renamingId = null"
              @blur="commitRename(fl.id)"
            />
            <template v-else>
              <div class="flow-name lp-mono">
                <span>{{ fl.name }}</span>
                <span
                  v-if="!store.activeVariantId && fl.variant && store.getVariantById(fl.variant)"
                  class="item-var-tag"
                  :style="{
                    borderColor: store.getVariantById(fl.variant)?.color || 'var(--lp-accent)',
                    color: store.getVariantById(fl.variant)?.color || 'var(--lp-accent-muted)',
                  }"
                >
                  {{ store.getVariantById(fl.variant)?.name }}
                </span>
              </div>
              <div v-if="fl.description" class="flow-desc-mini">{{ fl.description }}</div>
              <div class="flow-sub lp-mono">
                <span>{{ fl.id }} · {{ fl.blockCount }} blk</span>
                <span
                  v-if="fl.lastRunAt && fl.lastRunSuccess !== undefined"
                  class="flow-last-dot"
                  :class="fl.lastRunSuccess ? 'ok' : 'fail'"
                  :title="formatRunDateTime(fl.lastRunAt)"
                >
                  {{ fl.lastRunSuccess ? '✓' : '✗' }}
                </span>
              </div>
            </template>
          </div>
          <div class="item-acts" @click.stop>
            <button class="icon-act" :title="t('sidebar.rename')" @click="startRename(fl)">✎</button>
            <button class="icon-act icon-del" :title="t('sidebar.delete')" @click="confirmDeleteFlow(fl)">
              ×
            </button>
          </div>
        </div>
      </div>
    </aside>

    <section class="flow-canvas lp-card" @contextmenu.prevent="openAddMenu($event)">
      <template v-if="store.activeFlow">
        <header class="bar-top" @contextmenu.stop>
          <div class="title-row">
            <span class="lp-section-header">{{ t('flows.graphTitle') }}</span>
            <strong class="lp-mono">{{ store.activeFlow.name }}</strong>
          </div>
          <div class="btn-row">
            <span v-if="copiedBlockFlash" class="lp-badge lp-badge-success">{{ t('flows.blockCopied') }}</span>
            <button
              v-if="store.copiedFlowBlock"
              type="button"
              class="lp-btn tiny-btn"
              :disabled="store.executingFlow || dependenciesBusy"
              :title="t('flows.pasteBlockHint', { name: store.copiedFlowBlock.label })"
              @click="pasteBlockFromClipboard(activeNodeId || null)"
            >
              📥 {{ t('flows.pasteBlockBtn') }}
            </button>
            <button type="button" class="lp-btn tiny-btn" :disabled="store.executingFlow" @click="editFlow()">
              {{ t('flows.graphSettings') }}
            </button>
            <button type="button" class="lp-btn tiny-btn" :disabled="store.executingFlow || dependenciesBusy"
              @click="openAddMenu($event)">{{ t('flows.addGraphBlock') }}</button>
            <button v-if="visibleRun" type="button" class="lp-btn tiny-btn" @click="copyTraceJSON">
              {{ copiedTrace ? t('portability.copied') : t('flows.copyTrace') }}
            </button>
            <button type="button" class="lp-btn lp-btn-primary tiny-btn" :disabled="store.executingFlow || dependenciesBusy || blockTesting" @click="handleRunFlow">
              {{ store.executingFlow ? t('flows.running') : t('flows.run') }}
            </button>
          </div>
        </header>

        <!-- Persistent Last Run Status + Timestamp + Builder / Summary Tabs -->
        <div class="flow-top-status-row" @contextmenu.stop>
          <div class="flow-view-tabs" role="tablist">
            <button
              type="button"
              role="tab"
              class="lp-btn tiny-btn"
              :class="{ 'lp-btn-selected': flowViewTab === 'builder' }"
              :aria-selected="flowViewTab === 'builder'"
              @click="flowViewTab = 'builder'"
            >
              🧩 {{ t('flows.tabBuilder') }}
            </button>
            <button
              type="button"
              role="tab"
              class="lp-btn tiny-btn"
              :class="{ 'lp-btn-selected': flowViewTab === 'summary' }"
              :aria-selected="flowViewTab === 'summary'"
              @click="flowViewTab = 'summary'; refreshFlowAnalytics()"
            >
              📊 {{ t('flows.tabSummaryHistory') }}
              <span v-if="flowAnalytics && flowAnalytics.totalRuns > 0" class="lp-mono">
                ({{ flowAnalytics.totalRuns }})
              </span>
            </button>
          </div>

          <div v-if="topLastRunBadge" class="last-run-pill lp-mono" :class="topLastRunBadge.success ? 'ok' : 'fail'">
            <span>{{ t('flows.lastRunLabel') }}:</span>
            <strong>{{ topLastRunBadge.success ? '✓ ' + t('assert.passBadge') : '✗ ' + t('assert.failBadge') }}</strong>
            <span>· {{ formatRunDateTime(topLastRunBadge.executedAt) }}</span>
            <span>· {{ topLastRunBadge.passed }}✓ / {{ topLastRunBadge.failed }}✗</span>
            <span>· {{ topLastRunBadge.latencyMs }} ms</span>
          </div>
          <div v-else class="last-run-pill lp-mono empty">
            {{ t('flows.noRunsYet') }}
          </div>
        </div>

        <div class="flow-desc-bar" @contextmenu.stop>
          <input
            v-model="store.activeFlow.description"
            class="lp-input flow-desc-input"
            :placeholder="t('flows.descriptionPlaceholder')"
            @blur="saveFlowDescription"
            @keyup.enter="saveFlowDescription"
          />
        </div>

        <!-- Summary & History Tab: KPIs + Most-Failing APIs + Clickable Run History -->
        <div v-if="flowViewTab === 'summary'" class="flow-summary-pane" @contextmenu.stop>
          <div class="bar-top">
            <div class="btn-row">
              <button
                type="button"
                class="lp-btn tiny-btn"
                :class="{ 'lp-btn-selected': analyticsScope === 'flow' }"
                @click="analyticsScope = 'flow'"
              >
                {{ t('flows.scopeThisFlow') }}
              </button>
              <button
                type="button"
                class="lp-btn tiny-btn"
                :class="{ 'lp-btn-selected': analyticsScope === 'project' }"
                @click="analyticsScope = 'project'"
              >
                {{ t('flows.scopeAllFlows') }}
              </button>
            </div>
            <button type="button" class="lp-btn tiny-btn" :disabled="loadingAnalytics" @click="refreshFlowAnalytics">
              ↻ {{ t('dash.refresh') }}
            </button>
          </div>

          <div v-if="!flowAnalytics || flowAnalytics.totalRuns === 0" class="empty-hint lp-mono center-empty">
            {{ t('flows.summaryEmpty') }}
          </div>

          <template v-else>
            <div class="qa-kpi-grid">
              <div class="lp-card-muted qa-kpi-card">
                <span class="lp-label">{{ t('flows.kpiTotalRuns') }}</span>
                <strong class="lp-mono qa-kpi-val">{{ flowAnalytics.totalRuns }}</strong>
              </div>
              <div class="lp-card-muted qa-kpi-card">
                <span class="lp-label">{{ t('flows.kpiPassRate') }}</span>
                <strong
                  class="lp-mono qa-kpi-val"
                  :class="flowAnalytics.passRatePct >= 80 ? 'ok-txt' : 'err-txt'"
                >
                  {{ flowAnalytics.passRatePct }}%
                </strong>
              </div>
              <div class="lp-card-muted qa-kpi-card">
                <span class="lp-label">{{ t('flows.kpiPassFail') }}</span>
                <strong class="lp-mono qa-kpi-val">
                  <span class="ok-txt">{{ flowAnalytics.passedRuns }}✓</span> /
                  <span class="err-txt">{{ flowAnalytics.failedRuns }}✗</span>
                </strong>
              </div>
              <div class="lp-card-muted qa-kpi-card">
                <span class="lp-label">{{ t('flows.kpiAvgLatency') }}</span>
                <strong class="lp-mono qa-kpi-val">{{ flowAnalytics.avgLatencyMs }} ms</strong>
              </div>
            </div>

            <!-- Most-Failing APIs Ranking -->
            <div class="lp-card-muted qa-panel-box">
              <div class="bar-top">
                <span class="lp-section-header">{{ t('flows.failingApisTitle') }}</span>
                <span class="lp-badge lp-mono">{{ flowAnalytics.failingApis.length }} APIs</span>
              </div>
              <div v-if="flowAnalytics.failingApis.length === 0" class="empty-hint lp-mono">
                {{ t('flows.failingApisEmpty') }}
              </div>
              <div v-else class="failing-api-list">
                <div v-for="(apiStat, idx) in flowAnalytics.failingApis" :key="apiStat.apiId || apiStat.label" class="failing-api-row">
                  <div class="failing-api-head lp-mono">
                    <span class="rank-pill">#{{ idx + 1 }}</span>
                    <strong>{{ apiStat.label }}</strong>
                    <span v-if="apiStat.apiId && apiStat.apiId !== apiStat.label" class="muted-id">({{ apiStat.apiId }})</span>
                    <span
                      class="lp-badge"
                      :class="apiStat.failedCalls > 0 ? 'lp-badge-error' : 'lp-badge-success'"
                    >
                      {{ apiStat.failedCalls }} / {{ apiStat.totalCalls }} {{ t('flows.failsWord') }} ({{ apiStat.failRatePct }}%)
                    </span>
                    <span class="muted-id">~{{ apiStat.avgLatencyMs }} ms</span>
                  </div>
                  <div class="fail-bar-track">
                    <div class="fail-bar-fill" :style="{ width: Math.min(100, apiStat.failRatePct) + '%' }" />
                  </div>
                  <div v-if="apiStat.lastError" class="err-line lp-mono">
                    {{ t('flows.lastErrorLabel') }}: {{ apiStat.lastError }}
                  </div>
                </div>
              </div>
            </div>

            <!-- Saved Runs History -->
            <div class="lp-card-muted qa-panel-box">
              <div class="bar-top">
                <span class="lp-section-header">{{ t('flows.historyTitle') }}</span>
                <span class="lp-badge lp-mono">{{ flowAnalytics.recentRuns.length }}</span>
              </div>
              <div class="qa-history-list">
                <button
                  v-for="run in flowAnalytics.recentRuns"
                  :key="run.runId"
                  type="button"
                  class="qa-history-row lp-mono"
                  @click="openHistoricalFlowRun(run.runId, run.flowId)"
                >
                  <span class="lp-badge" :class="run.success ? 'lp-badge-success' : 'lp-badge-error'">
                    {{ run.success ? '✓ OK' : '✗ FAIL' }}
                  </span>
                  <strong>{{ run.flowName }}</strong>
                  <span v-if="run.scenarioName" class="lp-badge">{{ run.scenarioName }}</span>
                  <span class="muted-id">{{ formatRunDateTime(run.executedAt) }}</span>
                  <span class="muted-id">{{ run.passedSteps }}✓ / {{ run.failedSteps }}✗</span>
                  <span class="muted-id">{{ run.totalLatencyMs }} ms</span>
                  <span class="open-run-cta">{{ t('flows.viewRunTrace') }} →</span>
                </button>
              </div>
            </div>
          </template>
        </div>

        <template v-else>
        <div v-if="batch || visibleRun || live" class="run-summary">
          <label v-if="batch" class="scenario-select lp-mono">
            {{ t('flows.scenarioView') }}
            <select class="lp-select" :value="visibleRun ? batch.results.indexOf(visibleRun) : -1"
              @change="selectedScenario = Number(($event.target as HTMLSelectElement).value)">
              <option v-for="(result, index) in batch.results" :key="index" :value="index">
                {{ result.scenarioName }} · {{ result.success ? t('assert.passBadge') : t('assert.failBadge') }}
              </option>
            </select>
          </label>
          <span v-if="live?.scenarioName" class="lp-badge">{{ live.scenarioName }}</span>
          <span v-if="visibleRun" class="lp-badge" :class="visibleRun.success ? 'lp-badge-success' : 'lp-badge-error'">
            {{ visibleRun.success ? t('assert.passBadge') : t('assert.failBadge') }} · {{ visibleRun.totalLatencyMs }} ms
          </span>
          <span v-if="visibleRun?.error" class="err-line lp-mono">{{ visibleRun.error }}</span>
        </div>

        <div v-if="store.activeFlow.blocks.length === 0" class="empty-hint lp-mono center-empty">
          <p>{{ t('flows.emptyGraph') }}</p>
          <button class="lp-btn tiny-btn" @click="openAddMenu($event)">{{ t('flows.addGraphBlock') }}</button>
        </div>
        <div v-else class="graph-scroll">
          <p v-if="linkDraft" class="graph-hint lp-mono" role="status">
            {{ t('flows.chooseLinkTarget') }}
            <button type="button" class="lp-btn tiny-btn" @click="finishGraphDrag">{{ t('tabs.cancel') }}</button>
          </p>
          <div ref="graphLayout" class="graph-layout">
            <svg class="jump-lines" aria-hidden="true">
              <defs><marker id="flow-jump-arrow" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
                <path d="M0 0L7 3.5L0 7Z" />
              </marker></defs>
              <path v-for="line in jumpLines" :key="line.id + line.key" :d="line.path" marker-end="url(#flow-jump-arrow)"
                :class="{ taken: stepTraceByBlockId[line.id]?.conditionResult === (line.key === 'onTrue') }" />
            </svg>
            <ol ref="graphRef" class="connected-flow">
          <li v-for="(block, index) in store.activeFlow.blocks" :key="block.id" class="connected-step"
            :data-flow-node="block.id"
            @contextmenu.prevent.stop="openAddMenu($event, block.id)"
            @dragover="dragOverNode($event, block.id)" @drop="dropOnNode($event, block.id)"
            :class="['node-' + stepStatus(block), { 'node-selected': activeNodeId === block.id,
              'drop-before-node': dropPosition?.id === block.id && !dropPosition.after,
              'drop-after-node': dropPosition?.id === block.id && dropPosition.after,
              'has-next': index < store.activeFlow.blocks.length - 1 &&
              (!block.condition || !block.enabled || branchActions(block).some((branch) => branch.action === 'continue')) }]">
            <article class="flow-node lp-card-muted" :class="{ 'condition-node': block.type === 'condition', 'pool-node': block.type === 'pool_update' }"
              tabindex="0" @click="chooseGraphNode(block.id)" @dblclick="!linkDraft && editFlow(block.id)"
              @keydown.enter.self.prevent="linkDraft ? connectBranch(block.id) : editFlow(block.id)">
              <div class="node-top">
                <span class="drag-handle" :draggable="!store.executingFlow && !dependenciesBusy"
                  :title="t('flows.dragNode')" @dragstart="startBlockDrag($event, block.id)" @dragend="finishGraphDrag">⠿</span>
                <span class="node-index lp-mono" :class="{ 'diamond-node': block.type === 'condition', 'pool-badge-node': block.type === 'pool_update' }">
                  <span>{{ block.type === 'condition' ? '?' : block.type === 'pool_update' ? 'P' : index + 1 }}</span>
                </span>
                <div class="node-name">
                  <strong class="lp-mono">{{ block.label }}</strong>
                  <span class="node-id lp-mono">
                    {{ block.type === 'condition' ? conditionCaption(block) : block.type === 'pool_update' ? poolCaption(block) : block.apiId || block.type }}
                  </span>
                </div>
                <span class="lp-badge" :class="{
                  'lp-badge-success': stepStatus(block) === 'passed',
                  'lp-badge-error': stepStatus(block) === 'failed',
                  'lp-badge-warning': stepStatus(block) === 'running'
                }">
                  {{ t('flows.step.' + stepStatus(block)) }}<template v-if="stepTraceByBlockId[block.id]?.httpStatus">
                    · {{ stepTraceByBlockId[block.id].httpStatus }}
                  </template>
                </span>
                <button v-if="stepTraceByBlockId[block.id] && stepStatus(block) !== 'running'" type="button"
                  class="lp-btn tiny-btn" @click.stop="inspector = stepTraceByBlockId[block.id]">
                  {{ t('flows.stepConsole') }}
                </button>
                <button
                  type="button"
                  class="lp-btn tiny-btn"
                  :title="t('flows.copyBlockBtn')"
                  @click.stop="copyBlockToClipboard(block.id)"
                >
                  📋
                </button>
                <button type="button" class="lp-btn tiny-btn" :disabled="store.executingFlow" @click.stop="editFlow(block.id)">
                  {{ t('variants.editBtn') }}
                </button>
              </div>
              <div v-if="block.condition && block.enabled" class="branch-links">
                <button v-for="branch in branchActions(block)" :key="branch.key" type="button" class="lp-btn tiny-btn branch-port"
                  :data-branch-port="branch.key" :draggable="!store.executingFlow && !dependenciesBusy"
                  :disabled="store.executingFlow" :title="t('flows.connectBranch')"
                  :class="{ 'lp-btn-selected': linkDraft?.id === block.id && linkDraft.key === branch.key,
                    'branch-taken': stepTraceByBlockId[block.id]?.conditionResult === (branch.key === 'onTrue') }"
                  @dragstart.stop="startBranchDrag($event, block.id, branch.key)" @dragend="finishGraphDrag"
                  @click.stop="linkDraft = { id: block.id, key: branch.key }">
                  {{ branch.label }} · {{ branchLabel(branch.action) }}
                </button>
              </div>
              <p v-if="stepTraceByBlockId[block.id]?.error" class="err-line lp-mono">{{ stepTraceByBlockId[block.id].error }}</p>
            </article>
          </li>
            </ol>
          </div>
        </div>
        </template>
      </template>
      <div v-else class="empty-hint lp-mono center-empty">{{ t('flows.selectPrompt') }}</div>
    </section>

    <Teleport to="body">
      <div v-if="addMenu" class="graph-menu-cover" @mousedown.self="addMenu = null"
        @contextmenu.self.prevent="addMenu = null" @keydown.esc.stop="addMenu = null">
        <div ref="addMenuRef" class="graph-menu lp-card" :style="{ left: addMenu.x + 'px', top: addMenu.y + 'px' }">
          <button type="button" class="lp-btn" @click="addGraphBlock('api')">{{ t('flows.addApiBlock') }}</button>
          <button type="button" class="lp-btn" @click="addGraphBlock('pool_update')">{{ t('flows.addPoolBlock') }}</button>
          <button type="button" class="lp-btn" @click="addGraphBlock('condition')">{{ t('flows.addCondBlock') }}</button>
          <button type="button" class="lp-btn" @click="addGraphBlock('condition', true)">{{ t('flows.errorCondition') }}</button>
          <button v-if="addMenu.after" type="button" class="lp-btn" @click="copyBlockToClipboard(addMenu.after)">
            📋 {{ t('flows.copyBlockBtn') }}
          </button>
          <button
            v-if="store.copiedFlowBlock"
            type="button"
            class="lp-btn lp-btn-primary"
            @click="pasteBlockFromClipboard(addMenu.after)"
          >
            📥 {{ t('flows.pasteBlockBtn') }} ({{ store.copiedFlowBlock.label }})
          </button>
          <button v-if="addMenu.after" type="button" class="lp-btn lp-btn-danger" @click="removeGraphBlock(addMenu.after)">
            {{ t('flows.deleteBlock') }}
          </button>
        </div>
      </div>
      <div v-if="editorOpen && store.activeFlow" class="lp-modal-backdrop" @click.self="editorOpen = false"
        @keydown.esc.stop="editorOpen = false">
        <section ref="editorRef" class="lp-modal flow-editor" :class="{ 'single-block-editor': editorBlock }" role="dialog" aria-modal="true"
          :aria-label="editorBlock?.label || t('flows.graphSettings')">
      <template v-if="store.activeFlow">
        <div class="bar-top">
          <div class="title-row">
            <span class="lp-section-header">{{ editorBlock?.label || t('flows.graphSettings') }}</span>
            <select
              v-if="!editorBlock && store.projectVariants.length > 0"
              v-model="store.activeFlow.variant"
              class="lp-select flow-variant-select"
              :title="t('variants.reqVariantLabel')"
            >
              <option value="">{{ t('variants.general') }}</option>
              <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
                {{ v.name }}
              </option>
            </select>
          </div>
          <div class="btn-row">
            <button type="button" class="lp-btn tiny-btn" @click="editorOpen = false">{{ t('tabs.close') }}</button>
            <button class="lp-btn tiny-btn" :disabled="store.savingFlow" @click="handleSaveAndClose">
              {{ savedFlash ? t('flows.saved') : t('flows.save') }}
            </button>
            <button v-if="!editorBlock"
              class="lp-btn lp-btn-primary tiny-btn"
              :disabled="store.executingFlow"
              @click="handleRunFlow"
            >
              {{ store.executingFlow ? t('flows.running') : t('flows.run') }}
            </button>
          </div>
        </div>

        <div class="canvas-scroll">
          <!-- Flow Description (Settings Modal) -->
          <div v-if="!editorBlock" class="sub-card lp-card-muted">
            <label class="lp-label">{{ t('flows.descriptionLabel') }}</label>
            <textarea
              v-model="store.activeFlow.description"
              class="lp-textarea"
              rows="2"
              :placeholder="t('flows.descriptionPlaceholder')"
            />
          </div>

          <!-- Input Parameters & Single-Run Overrides -->
          <div v-if="!editorBlock" class="sub-card lp-card-muted">
            <div class="bar-top">
              <div class="label-help">
                <span class="lp-label">{{ t('flows.inputParamsTitle') }}</span>
                <HelpTipButton title-key="flows.help.inputParamsTitle" body-key="flows.help.inputParamsBody" />
              </div>
              <button class="lp-btn tiny-btn" @click="addInputParam">{{ t('flows.addParam') }}</button>
            </div>

            <div class="label-help">
              <span class="lp-label">{{ t('flows.overrideEnvLabel') }}</span>
              <HelpTipButton title-key="flows.help.envOverrideTitle" body-key="flows.help.envOverrideBody" />
            </div>
            <div class="override-env-row">
              <select v-model="overrideEnvId" class="lp-select">
                <option value="">{{ t('flows.useActiveEnv') }}</option>
                <option
                  v-for="env in store.activeProject?.environments ?? []"
                  :key="env.id"
                  :value="env.id"
                >
                  {{ env.name }} ({{ env.baseUrl }})
                </option>
              </select>
              <input
                v-model="overrideBaseUrl"
                class="lp-input"
                :placeholder="t('flows.overrideBaseUrlPlaceholder')"
              />
            </div>

            <div v-for="(param, idx) in store.activeFlow.inputParams" :key="idx" class="param-row">
              <input v-model="param.name" class="lp-input" :placeholder="t('flows.paramName')" />
              <input
                v-model="param.defaultValue"
                class="lp-input"
                :placeholder="t('flows.paramDefault')"
              />
              <input
                v-model="runtimeOverrides[param.name]"
                class="lp-input override-input"
                :placeholder="t('flows.paramOverride')"
              />
              <button class="lp-btn tiny-btn" @click="store.activeFlow.inputParams.splice(idx, 1)">
                ×
              </button>
            </div>
          </div>

          <!-- Visual Block Sequence -->
          <p v-if="dependencyNotice" class="lp-badge lp-badge-success" role="status">{{ dependencyNotice }}</p>
          <div v-if="editorBlock" class="blocks-stack">
            <div v-for="blk in [editorBlock]" :key="blk.id" class="block-wrapper" :data-edit-block="blk.id">
              <div
                class="block-card lp-card"
                :class="stepTraceByBlockId[blk.id] ? 'trace-' + stepTraceByBlockId[blk.id].status : ''"
              >
                <div class="block-head">
                  <div class="block-head-left">
                    <input v-model="blk.enabled" type="checkbox" :disabled="dependenciesBusy"
                      @change="blk.type === 'api' && blk.enabled && prepareDependencies(blk)" />
                    <span class="lp-badge">{{ blk.type.toUpperCase() }}</span>
                    <input v-model="blk.label" class="lp-input block-label-in" />
                  </div>
                  <div class="btn-row">
                    <button type="button" class="lp-btn lp-btn-danger tiny-btn" :disabled="dependenciesBusy"
                      @click="removeGraphBlock(blk.id)">{{ t('sidebar.delete') }}</button>
                  </div>
                </div>
                <label class="once-option lp-mono">
                  <input v-model="blk.oncePerRun" type="checkbox" /> {{ t('flows.oncePerRun') }}
                </label>

                <!-- API Template Block Body -->
                <template v-if="blk.type === 'api'">
                  <div class="block-section">
                    <div class="label-help">
                      <label class="lp-label">{{ t('flows.blockApiSelect') }}</label>
                      <HelpTipButton title-key="flows.help.apiBlockTitle" body-key="flows.help.apiBlockBody" />
                    </div>
                    <ApiCombobox
                      :model-value="blk.apiId"
                      :disabled="dependenciesBusy"
                      @update:model-value="prepareDependencies(blk, $event ?? '')"
                      :apis="store.apiSummaries"
                      :label="t('flows.blockApiSelect')"
                      :empty-label="t('apiSearch.none')"
                      :primary-variant="effectiveFlowVariant"
                    />
                    <button type="button" class="lp-btn tiny-btn" :disabled="dependenciesBusy || !blk.apiId || !blk.enabled"
                      @click="prepareDependencies(blk, blk.apiId, true)">{{ t('flows.dependenciesTitle') }}</button>
                  </div>

                  <section class="block-section sample-tools">
                    <div class="btn-row">
                      <button type="button" class="lp-btn lp-btn-primary tiny-btn" :disabled="!blk.apiId || blockTesting || dependenciesBusy"
                        @click="showBlockSample(blk, true)">{{ t(blockTesting ? 'flows.running' : 'flows.testBlock') }}</button>
                      <button v-if="blk.apiId" type="button" class="lp-btn tiny-btn"
                        :disabled="blockTesting" @click="showBlockSample(blk, false)">{{ t('flows.usePreviousSample') }}</button>
                    </div>
                    <div v-if="sample?.blockId === blk.id" class="sample-config">
                      <button type="button" class="lp-btn tiny-btn" @click="inspector = sample.trace">{{ t('flows.stepConsole') }}</button>
                      <strong class="lp-label">{{ t('flows.conditionFromResponse') }}</strong>
                      <template v-if="sample.fields.length">
                        <input v-model="sampleSearch" class="lp-input" :placeholder="t('find.panel')" :aria-label="t('find.panel')" />
                        <select class="lp-select" :value="samplePath" :aria-label="t('extract.field')"
                          @change="chooseSampleField(($event.target as HTMLSelectElement).value)">
                          <option v-for="field in filteredSampleFields" :key="field.path" :value="field.path">
                            {{ field.path }} = {{ field.value.slice(0, 80) }}
                          </option>
                        </select>
                        <label>
                          <span class="lp-label">{{ t('flows.extractorVar') }}</span>
                          <input v-model="sampleVariable" class="lp-input" />
                        </label>
                        <select v-model="sampleMode" class="lp-select" :aria-label="t('flows.sampleMode')">
                          <option value="extract">{{ t('flows.sampleExtract') }}</option>
                          <option value="saved">{{ t('flows.sampleSaved') }}</option>
                        </select>
                        <label v-if="sampleMode === 'saved'" class="once-option">
                          <input v-model="skipSampleSource" type="checkbox" /> {{ t('flows.skipSampleSource') }}
                        </label>
                        <div class="sample-comparison">
                          <select v-model="sampleOperator" class="lp-select" :aria-label="t('flows.sampleComparison')">
                            <option value="eq">{{ t('flows.sampleEquals') }}</option>
                            <option value="neq">{{ t('flows.sampleNotEquals') }}</option>
                            <option value="not_empty">{{ t('flows.sampleNotEmpty') }}</option>
                          </select>
                          <input v-if="sampleOperator !== 'not_empty'" v-model="sampleExpected" class="lp-input"
                            :aria-label="t('flows.sampleExpected')" />
                        </div>
                        <button type="button" class="lp-btn tiny-btn" @click="addConditionFromSample(blk)">{{ t('flows.addSampleIf') }}</button>
                      </template>
                      <p v-else class="lp-mono">{{ t('flows.noScalarSample') }}</p>
                    </div>
                  </section>
                  <details class="block-section">
                    <summary class="lp-label">{{ t('fixtures.serialTools') }}</summary>
                    <DeviceFixtureControls allow-body-path @generate="(name, path, rows) => useSyntheticSerial(blk, name, path, rows)" />
                    <small v-if="fixtureNotice" class="lp-mono" role="status">{{ fixtureNotice }}</small>
                  </details>

                  <div class="block-section">
                    <div class="label-help">
                      <label class="lp-label">{{ t('flows.blockOverrides') }}</label>
                      <HelpTipButton title-key="flows.help.bodyOverridesTitle" body-key="flows.help.bodyOverridesBody" />
                    </div>
                    <div
                      v-for="(val, key) in blk.bodyOverrides ?? {}"
                      :key="key"
                      class="mini-kv lp-mono"
                    >
                      <span class="kv-k">{{ key }}</span>
                      <span>=</span>
                      <span class="kv-v">{{ val }}</span>
                      <button class="icon-act icon-del" @click="removeBodyOverride(blk, String(key))">
                        ×
                      </button>
                    </div>
                    <div class="add-kv-row">
                      <input
                        v-model="getOverrideDraft(blk.id).key"
                        class="lp-input"
                        placeholder="cianctel"
                      />
                      <input
                        v-model="getOverrideDraft(blk.id).value"
                        class="lp-input"
                        placeholder="{{cianctel}}"
                        @keyup.enter="addBodyOverride(blk)"
                      />
                      <button class="lp-btn tiny-btn" @click="addBodyOverride(blk)">
                        {{ t('flows.blockAddOverride') }}
                      </button>
                    </div>
                  </div>

                  <div class="block-section">
                    <div class="bar-top">
                      <div class="label-help">
                        <label class="lp-label">{{ t('flows.blockExtractors') }}</label>
                        <HelpTipButton title-key="flows.help.extractorsTitle" body-key="flows.help.extractorsBody" />
                      </div>
                      <button class="lp-btn tiny-btn" @click="addExtractor(blk)">
                        {{ t('flows.blockAddExtractor') }}
                      </button>
                    </div>
                    <div
                      v-for="(ext, eIdx) in blk.extractors ?? []"
                      :key="eIdx"
                      class="ext-row"
                    >
                      <input v-model="ext.variableName" class="lp-input" placeholder="cianctel" />
                      <input v-model="ext.jsonPath" class="lp-input" placeholder="$.data.cianctel" />
                      <button class="lp-btn tiny-btn" @click="blk.extractors?.splice(eIdx, 1)">
                        ×
                      </button>
                    </div>
                  </div>
                </template>

                <!-- Downstream Variable Pool & Flow Variable Propagation Block Body -->
                <template v-else-if="blk.type === 'pool_update'">
                  <div class="pool-block-info lp-card-muted">
                    <span class="lp-label">{{ t('flows.poolBlockTitle') }}</span>
                    <small class="pool-block-note">{{ t('flows.poolBlockDownstreamNote') }}</small>
                  </div>

                  <PoolUpdatesEditor
                    :entries="getBlockPoolUpdates(blk)"
                    :variant-id="effectiveFlowVariant"
                    @update:entries="setBlockPoolUpdates(blk, $event)"
                  />
                </template>

                <!-- Conditional If/Else Block Body -->
                <template v-else-if="blk.condition">
                  <div class="label-help">
                    <span class="lp-label">{{ t('flows.condTitle') }}</span>
                    <HelpTipButton title-key="flows.help.conditionTitle" body-key="flows.help.conditionBody" />
                  </div>
                  <div class="cond-grid">
                    <div>
                      <label class="lp-label">{{ t('flows.condLeft') }}</label>
                      <input v-model="blk.condition.leftOperand" class="lp-input" placeholder="status" />
                    </div>
                    <div>
                      <label class="lp-label">{{ t('flows.condOp') }}</label>
                      <select v-model="blk.condition.operator" class="lp-select">
                        <option value="eq">==</option>
                        <option value="neq">!=</option>
                        <option value="contains">contains</option>
                        <option value="not_empty">not_empty</option>
                        <option value="empty">empty</option>
                        <option value="gt">&gt;</option>
                        <option value="lt">&lt;</option>
                      </select>
                    </div>
                    <div>
                      <label class="lp-label">{{ t('flows.condRight') }}</label>
                      <input v-model="blk.condition.rightValue" class="lp-input" placeholder="200" />
                    </div>
                  </div>
                  <div class="cond-branch-grid">
                    <div>
                      <label class="lp-label">{{ t('flows.condOnTrue') }}</label>
                      <select v-model="blk.condition.onTrue" class="lp-select">
                        <option value="continue">{{ t('flows.actionContinue') }}</option>
                        <option value="stop_success">{{ t('flows.actionStopOk') }}</option>
                        <option value="stop_fail">{{ t('flows.actionStopFail') }}</option>
                        <option
                          v-for="target in store.activeFlow.blocks"
                          :key="target.id"
                          :value="'jump:' + target.id"
                        >
                          Jump → {{ target.label }}
                        </option>
                      </select>
                    </div>
                    <div>
                      <label class="lp-label">{{ t('flows.condOnFalse') }}</label>
                      <select v-model="blk.condition.onFalse" class="lp-select">
                        <option value="continue">{{ t('flows.actionContinue') }}</option>
                        <option value="stop_success">{{ t('flows.actionStopOk') }}</option>
                        <option value="stop_fail">{{ t('flows.actionStopFail') }}</option>
                        <option
                          v-for="target in store.activeFlow.blocks"
                          :key="target.id"
                          :value="'jump:' + target.id"
                        >
                          Jump → {{ target.label }}
                        </option>
                      </select>
                    </div>
                  </div>
                </template>
              </div>
            </div>
          </div>

          <!-- Batch Scenario Table -->
          <div v-if="!editorBlock" class="sub-card lp-card-muted">
            <div class="bar-top">
              <div class="label-help">
                <span class="lp-label">{{ t('flows.batchTitle') }}</span>
                <HelpTipButton title-key="flows.help.batchTitle" body-key="flows.help.batchBody" />
              </div>
              <div class="btn-row">
                <button class="lp-btn tiny-btn" @click="addBatchRow">{{ t('flows.batchAddRow') }}</button>
                <button
                  class="lp-btn lp-btn-primary tiny-btn"
                  :disabled="store.executingFlow || store.activeFlow.batchScenarios.length === 0"
                  @click="handleRunBatch"
                >
                  {{ t('flows.runBatch') }}
                </button>
              </div>
            </div>

            <div class="batch-import">
              <textarea
                v-model="batchDraft"
                class="lp-textarea"
                rows="2"
                :placeholder="t('flows.batchImportPlaceholder')"
              />
              <button class="lp-btn tiny-btn" @click="parseBatchText">{{ t('flows.batchParse') }}</button>
            </div>

            <div
              v-for="(row, rIdx) in store.activeFlow.batchScenarios"
              :key="rIdx"
              class="batch-row"
            >
              <input v-model="row.enabled" type="checkbox" />
              <input v-model="row.name" class="lp-input batch-name" />
              <span class="lp-mono batch-vars">{{ JSON.stringify(row.variables) }}</span>
              <button class="lp-btn tiny-btn" @click="store.activeFlow.batchScenarios.splice(rIdx, 1)">
                ×
              </button>
            </div>
          </div>
        </div>
      </template>

        </section>
      </div>
    </Teleport>

    <FlowStepConsole v-if="inspector" :step="inspector" @close="inspector = null" />
    <FlowJsonImportModal v-if="showImportFlowModal" @close="showImportFlowModal = false" />
    <FlowAiPromptModal v-if="showAiPromptModal" @close="showAiPromptModal = false" />
    </div>
  </div>
</template>

<style scoped>
.sample-tools, .sample-config {
  display: grid;
  gap: 6px;
}
.sample-tools { border-bottom: 1px solid var(--lp-border); padding-bottom: 8px; }
.sample-comparison { display: grid; grid-template-columns: minmax(110px, 1fr) 2fr; gap: 5px; }

.graph-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
.graph-layout {
  position: relative;
  min-width: 0;
}
.graph-layout .connected-flow {
  overflow: visible;
  position: relative;
  padding-right: 64px;
}
.graph-menu-cover {
  position: fixed;
  inset: 0;
  z-index: 205;
}
.graph-menu {
  position: absolute;
  display: grid;
  gap: 4px;
  padding: 5px;
  width: min(221px, calc(100vw - 16px));
}
.graph-menu .lp-btn {
  text-align: left;
}
.graph-hint {
  margin: 0 0 6px;
  font-size: 11px;
  color: var(--lp-accent-muted);
}
.jump-lines {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}
.jump-lines > path {
  fill: none;
  stroke: var(--lp-accent-muted);
  stroke-width: 1.7;
  opacity: 0.65;
}
.jump-lines > path.taken {
  stroke: var(--lp-accent);
  stroke-width: 3;
  opacity: 1;
}
.jump-lines marker path { fill: var(--lp-accent-muted); }
.flow-node { position: relative; }
.node-selected .flow-node {
  border-color: var(--lp-accent);
}
.condition-node {
  background: color-mix(in srgb, var(--lp-accent) 8%, var(--lp-surface));
}
.pool-node {
  background: color-mix(in srgb, var(--lp-accent-muted) 10%, var(--lp-surface));
  border-left-color: var(--lp-accent-muted);
}
.pool-badge-node {
  background: var(--lp-accent-muted);
  color: var(--lp-surface-elevated);
  font-weight: 700;
}
.pool-block-info {
  display: grid;
  gap: 4px;
  padding: 8px 10px;
}
.pool-block-note {
  font-size: 11px;
  color: var(--lp-text-muted);
  line-height: 1.4;
}
.pool-quick-chips {
  display: grid;
  gap: 5px;
  margin-top: 4px;
}
.chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.pool-seq-box {
  display: grid;
  gap: 7px;
  padding: 8px 10px;
}
.pool-counter-grid {
  display: grid;
  grid-template-columns: 1.4fr 1fr 1fr;
  gap: 6px;
}
.diamond-node {
  min-width: 24px;
  min-height: 24px;
  margin: 4px;
  background: var(--lp-accent);
  color: var(--lp-surface-elevated);
  transform: rotate(45deg);
}
.diamond-node span { transform: rotate(-45deg); }
.drag-handle {
  cursor: grab;
  font-size: 14px;
  color: var(--lp-text-muted);
  user-select: none;
}
.drag-handle:active { cursor: grabbing; }
.drop-before-node .flow-node { box-shadow: 0 -3px 0 var(--lp-accent); }
.drop-after-node .flow-node { box-shadow: 0 3px 0 var(--lp-accent); }
.branch-port { color: var(--lp-accent-muted); }
.branch-taken { border-color: var(--lp-accent); background: var(--lp-accent-soft); }
.once-option {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--lp-text-muted);
}

.connected-flow {
  margin: 0;
  padding: 8px clamp(4px, 3vw, 32px) 12px;
  overflow: auto;
  min-height: 0;
  list-style: none;
}
.connected-step { position: relative; padding-bottom: 22px; }
.connected-step.has-next::after {
  position: absolute; content: ''; left: 29px; bottom: 0; height: 22px; width: 2px;
  background: var(--lp-accent-muted);
}
.connected-step.has-next::before {
  position: absolute; content: ''; left: 26px; bottom: 0; border: 4px solid transparent;
  border-top-color: var(--lp-accent-muted); transform: translateY(4px);
}
.flow-node { padding: 9px 11px; border-left: 3px solid var(--lp-border); }
.node-passed .flow-node { border-left-color: var(--lp-success); }
.node-failed .flow-node { border-left-color: var(--lp-error); }
.node-running .flow-node {
  border-color: var(--lp-accent);
  box-shadow: 0 0 0 2px var(--lp-accent-soft);
}
.node-skipped .flow-node, .node-notRun .flow-node { opacity: 0.78; }
.node-top, .branch-links, .run-summary {
  display: flex; flex-wrap: wrap; align-items: center; gap: 6px;
}
.node-index {
  display: grid; place-items: center; min-width: 31px; min-height: 29px;
  border-radius: var(--lp-radius-sm); background: var(--lp-accent-soft); color: var(--lp-accent-muted);
}
.node-name { display: grid; flex: 1 1 130px; min-width: 0; overflow-wrap: anywhere; }
.node-id { font-size: 11px; color: var(--lp-text-muted); }
.branch-links { margin-top: 7px; padding-left: 37px; }
.run-summary { border-bottom: 1px solid var(--lp-border); padding-bottom: 6px; }
.scenario-select { display: flex; align-items: center; gap: 5px; font-size: 11px; }
.flow-editor {
  display: flex; flex-direction: column; gap: 8px; width: min(880px, 100%);
  max-width: 880px; height: min(88vh, 920px); overflow: hidden;
}
.flow-editor .canvas-scroll { padding-right: 3px; }
.flow-editor.single-block-editor { height: auto; max-height: 88vh; max-width: 670px; }

.flows-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(155px, 240px) minmax(0, 1fr);
  gap: 10px;
  overflow: hidden;
}

@media (max-width: 1080px) {
  .flows-grid {
    grid-template-columns: minmax(130px, 210px) minmax(0, 1fr);
    overflow-y: auto;
  }
}

.flow-sidebar,
.flow-canvas,
.flow-trace {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  min-height: 0;
  overflow: hidden;
}

.bar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.title-row,
.btn-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.tiny-btn {
  padding: 4px 8px;
  font-size: 10.5px;
}

.label-help {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.label-help .lp-label {
  margin-bottom: 0;
}

.qa-tools-bar {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.qa-tool-btn {
  width: 100%;
  justify-content: center;
  font-size: 10px;
  padding: 6px 6px;
  border-color: var(--lp-accent-muted);
}

.create-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.flow-list,
.canvas-scroll,
.trace-scroll {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 0;
}

.flow-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 7px 8px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid transparent;
  background: var(--lp-canvas);
  cursor: pointer;
}

.flow-item.active {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
}

.flow-item.flow-drop-before {
  box-shadow: 0 -2px 0 var(--lp-accent);
}

.flow-item.flow-drop-after {
  box-shadow: 0 2px 0 var(--lp-accent);
}

.flow-drag-grip {
  cursor: grab;
  font-size: 12px;
  color: var(--lp-text-muted);
  user-select: none;
  flex-shrink: 0;
}

.flow-desc-mini {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.flow-desc-bar {
  display: flex;
  flex-shrink: 0;
}

.flow-desc-input {
  font-size: 11.5px;
  padding: 5px 8px;
}

.flow-meta {
  min-width: 0;
  flex: 1;
}

.flow-name {
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.flow-sub {
  font-size: 10px;
  color: var(--lp-text-muted);
}

.item-acts {
  display: flex;
  gap: 2px;
}

.icon-act {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 2px 3px;
}

.icon-act:hover {
  color: var(--lp-accent-hover);
}

.icon-del:hover {
  color: var(--lp-error);
}

.sub-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.override-env-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.param-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr 28px;
  gap: 6px;
}

.override-input {
  border-color: var(--lp-accent-muted);
}

.blocks-stack {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.block-wrapper {
  display: flex;
  flex-direction: column;
  align-items: stretch;
}

.block-card {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  border-left: 4px solid var(--lp-accent);
}

.block-card.trace-passed {
  border-left-color: var(--lp-success);
}

.block-card.trace-failed {
  border-left-color: var(--lp-error);
}

.block-card.trace-skipped {
  border-left-color: var(--lp-text-muted);
  opacity: 0.7;
}

.block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.block-head-left {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
}

.block-label-in {
  padding: 4px 8px;
  font-size: 12px;
  font-weight: 700;
}

.block-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.mini-kv {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  padding: 3px 6px;
  background: var(--lp-surface);
  border-radius: 3px;
}

.kv-k {
  font-weight: 700;
  color: var(--lp-accent-muted);
}

.kv-v {
  flex: 1;
}

.add-kv-row,
.ext-row {
  display: grid;
  grid-template-columns: 1fr 1.2fr auto;
  gap: 6px;
}

.cond-grid {
  display: grid;
  grid-template-columns: 1.2fr 0.9fr 1fr;
  gap: 6px;
}

.cond-branch-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.connector {
  text-align: center;
  color: var(--lp-accent);
  font-weight: 800;
  font-size: 14px;
  line-height: 1.2;
}

.batch-import {
  display: flex;
  gap: 6px;
  align-items: flex-start;
}

.batch-row {
  display: grid;
  grid-template-columns: 20px 130px 1fr 28px;
  gap: 6px;
  align-items: center;
}

.batch-name {
  padding: 4px 6px;
  font-size: 11px;
}

.batch-vars {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.trace-card {
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.trace-title {
  font-size: 11.5px;
  font-weight: 700;
}

.trace-sub {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  word-break: break-all;
}

.ext-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.err-line {
  font-size: 11px;
  color: var(--lp-error);
  font-weight: 700;
}

.empty-hint {
  font-size: 12px;
  color: var(--lp-text-muted);
}

.center-empty {
  padding: 36px 12px;
  text-align: center;
}

.flow-name {
  display: flex;
  align-items: center;
  gap: 5px;
}

.item-var-tag {
  font-size: 9px;
  font-weight: 800;
  padding: 0 4px;
  border-radius: 3px;
  border: 1px solid var(--lp-accent);
  background: var(--lp-surface-elevated);
  flex-shrink: 0;
  margin-left: auto;
}

.flow-variant-select {
  width: 120px;
  padding: 3px 7px;
  font-size: 11px;
  font-weight: 700;
}

.flows-page {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  overflow: hidden;
}

.flow-top-status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  flex-shrink: 0;
}

.flow-view-tabs {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}

.last-run-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 10.5px;
  border: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  color: var(--lp-text-muted);
}

.last-run-pill.ok {
  border-color: color-mix(in srgb, var(--lp-success) 55%, var(--lp-border));
  color: var(--lp-success);
  background: color-mix(in srgb, var(--lp-success) 10%, var(--lp-canvas));
}

.last-run-pill.fail {
  border-color: color-mix(in srgb, var(--lp-error) 55%, var(--lp-border));
  color: var(--lp-error);
  background: color-mix(in srgb, var(--lp-error) 10%, var(--lp-canvas));
}

.flow-last-dot {
  margin-left: 6px;
  font-weight: 800;
}

.flow-last-dot.ok {
  color: var(--lp-success);
}

.flow-last-dot.fail {
  color: var(--lp-error);
}

.flow-summary-pane {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-right: 2px;
}

.qa-kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 8px;
}

.qa-kpi-card {
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.qa-kpi-val {
  font-size: 16px;
  font-weight: 800;
}

.ok-txt {
  color: var(--lp-success);
}

.err-txt {
  color: var(--lp-error);
}

.qa-panel-box {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.failing-api-list,
.qa-history-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.failing-api-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 7px 9px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
}

.failing-api-head {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: 11.5px;
}

.rank-pill {
  padding: 1px 6px;
  border-radius: 3px;
  background: var(--lp-accent-soft);
  color: var(--lp-accent-hover);
  font-weight: 800;
}

.muted-id {
  font-size: 10.5px;
  color: var(--lp-text-muted);
}

.fail-bar-track {
  width: 100%;
  height: 5px;
  border-radius: 999px;
  background: var(--lp-canvas);
  overflow: hidden;
}

.fail-bar-fill {
  height: 100%;
  background: var(--lp-error);
  border-radius: 999px;
}

.qa-history-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  width: 100%;
  padding: 6px 9px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
  color: var(--lp-text);
  font-size: 11px;
  text-align: left;
  cursor: pointer;
}

.qa-history-row:hover {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
}

.open-run-cta {
  margin-left: auto;
  color: var(--lp-accent-hover);
  font-weight: 700;
}
</style>
