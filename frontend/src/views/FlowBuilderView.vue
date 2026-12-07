<!--
  Phase 3 Visual Block-Based Workflow Builder with API template blocks, variable extraction, If/Else branching, quick overrides, batch scenarios, and execution trace.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { FlowDependencyError, planFlowDependencies, precedingApiBlocks } from '@/services/flowDependencies';
import ApiCombobox from '@/components/ApiCombobox.vue';
import { computed, nextTick, reactive, ref, watch } from 'vue';
import type { FlowBlock, FlowStepTrace, FlowSummary } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import FlowStepConsole from '@/components/FlowStepConsole.vue';
import HelpTipButton from '@/components/HelpTipButton.vue';
import FlowJsonImportModal from '@/components/FlowJsonImportModal.vue';
import FlowAiPromptModal from '@/components/FlowAiPromptModal.vue';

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
const editorRef = ref<HTMLElement | null>(null);
const inspector = ref<FlowStepTrace | null>(null);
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
const stepTraceByBlockId = computed(() => live.value?.steps ??
  Object.fromEntries((visibleRun.value?.steps ?? []).map((step) => [step.blockId, step])));

watch(() => [store.activeFlow?.id, store.activeFlow?.projectId], () => {
  editorOpen.value = false;
  inspector.value = null;
  selectedScenario.value = -1;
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

function branchActions(block: FlowBlock): { label: string; action: string }[] {
  if (!block.condition || !block.enabled) return [];
  return [
    { label: t('flows.trueBranch'), action: block.condition.onTrue || 'continue' },
    { label: t('flows.falseBranch'), action: block.condition.onFalse || 'continue' },
  ];
}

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

function addApiBlock(): void {
  if (!store.activeFlow || dependenciesBusy.value) return;
  store.activeFlow.blocks.push(apiBlock('', 'API Step'));
}

// addConditionBlock appends a visual If / Else conditional branching block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addConditionBlock(): void {
  if (!store.activeFlow) return;
  store.activeFlow.blocks.push({
    id: `cond-${Date.now()}`,
    type: 'condition',
    label: 'If / Else Check',
    enabled: true,
    condition: {
      leftOperand: 'status',
      operator: 'eq',
      rightValue: '200',
      onTrue: 'continue',
      onFalse: 'stop_fail',
    },
  });
}

// moveBlock reorders a visual block up or down in the flow sequence.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function moveBlock(index: number, delta: number): void {
  const blocks = store.activeFlow?.blocks;
  if (!blocks || dependenciesBusy.value) return;
  const target = index + delta;
  if (target < 0 || target >= blocks.length) return;
  const [item] = blocks.splice(index, 1);
  blocks.splice(target, 0, item);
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
  if (dependenciesBusy.value) return;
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
  if (dependenciesBusy.value) return;
  if (!store.activeFlow) return;
  if (store.activeFlow.blocks.length === 0) {
    store.showError(t('dialog.validationTitle'), t('dialog.flowEmptyBlocks'));
    return;
  }
  editorOpen.value = false;
  await store.executeActiveFlowBatch(overrideEnvId.value, overrideBaseUrl.value.trim());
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
</script>

<template>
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
          :class="{ active: store.activeFlow?.id === fl.id }"
          @click="store.selectFlow(fl.id)"
        >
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
              <div class="flow-sub lp-mono">{{ fl.id }} · {{ fl.blockCount }} blk</div>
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

    <section class="flow-canvas lp-card">
      <template v-if="store.activeFlow">
        <header class="bar-top">
          <div class="title-row">
            <span class="lp-section-header">{{ t('flows.graphTitle') }}</span>
            <strong class="lp-mono">{{ store.activeFlow.name }}</strong>
          </div>
          <div class="btn-row">
            <button type="button" class="lp-btn tiny-btn" :disabled="store.executingFlow" @click="editFlow()">
              {{ t('flows.editBlocks') }}
            </button>
            <button v-if="visibleRun" type="button" class="lp-btn tiny-btn" @click="copyTraceJSON">
              {{ copiedTrace ? t('portability.copied') : t('flows.copyTrace') }}
            </button>
            <button type="button" class="lp-btn lp-btn-primary tiny-btn" :disabled="store.executingFlow || dependenciesBusy" @click="handleRunFlow">
              {{ store.executingFlow ? t('flows.running') : t('flows.run') }}
            </button>
          </div>
        </header>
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
          <button class="lp-btn tiny-btn" @click="editFlow()">{{ t('flows.editBlocks') }}</button>
        </div>
        <ol v-else ref="graphRef" class="connected-flow">
          <li v-for="(block, index) in store.activeFlow.blocks" :key="block.id" class="connected-step"
            :data-flow-node="block.id"
            :class="['node-' + stepStatus(block), { 'has-next': index < store.activeFlow.blocks.length - 1 &&
              (!block.condition || !block.enabled || branchActions(block).some((branch) => branch.action === 'continue')) }]">
            <article class="flow-node lp-card-muted">
              <div class="node-top">
                <span class="node-index lp-mono">{{ index + 1 }}</span>
                <div class="node-name">
                  <strong class="lp-mono">{{ block.label }}</strong>
                  <span class="node-id lp-mono">{{ block.apiId || (block.type === 'condition' ? 'IF / ELSE' : block.type) }}</span>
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
                  class="lp-btn tiny-btn" @click="inspector = stepTraceByBlockId[block.id]">
                  {{ t('flows.stepConsole') }}
                </button>
                <button type="button" class="lp-btn tiny-btn" :disabled="store.executingFlow" @click="editFlow(block.id)">
                  {{ t('variants.editBtn') }}
                </button>
              </div>
              <div v-if="block.condition && block.enabled" class="branch-links">
                <template v-for="branch in branchActions(block)" :key="branch.label">
                  <button v-if="branch.action.startsWith('jump:')" type="button" class="lp-btn tiny-btn"
                    :class="{ 'lp-btn-selected': stepTraceByBlockId[block.id]?.branchAction === branch.action }"
                    @click="graphNode(branch.action.slice(5))?.scrollIntoView({ block: 'nearest' })">
                    {{ branch.label }} · {{ branchLabel(branch.action) }}
                  </button>
                  <span v-else class="lp-badge"
                    :class="{ 'lp-badge-success': stepTraceByBlockId[block.id]?.branchAction === branch.action }">
                    {{ branch.label }} · {{ branchLabel(branch.action) }}
                  </span>
                </template>
              </div>
              <p v-if="stepTraceByBlockId[block.id]?.error" class="err-line lp-mono">{{ stepTraceByBlockId[block.id].error }}</p>
            </article>
          </li>
        </ol>
      </template>
      <div v-else class="empty-hint lp-mono center-empty">{{ t('flows.selectPrompt') }}</div>
    </section>

    <Teleport to="body">
      <div v-if="editorOpen && store.activeFlow" class="lp-modal-backdrop" @click.self="editorOpen = false"
        @keydown.esc.stop="editorOpen = false">
        <section ref="editorRef" class="lp-modal flow-editor" role="dialog" aria-modal="true"
          :aria-label="t('flows.editBlocks')">
      <template v-if="store.activeFlow">
        <div class="bar-top">
          <div class="title-row">
            <span class="lp-section-header">{{ t('flows.canvasTitle') }}</span>
            <span class="lp-badge">{{ store.activeFlow.id }}</span>
            <select
              v-if="store.projectVariants.length > 0"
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
            <button class="lp-btn tiny-btn" @click="addApiBlock">{{ t('flows.addApiBlock') }}</button>
            <button class="lp-btn tiny-btn" @click="addConditionBlock">{{ t('flows.addCondBlock') }}</button>
            <button class="lp-btn tiny-btn" :disabled="store.savingFlow" @click="handleSaveAndClose">
              {{ savedFlash ? t('flows.saved') : t('flows.save') }}
            </button>
            <button
              class="lp-btn lp-btn-primary tiny-btn"
              :disabled="store.executingFlow"
              @click="handleRunFlow"
            >
              {{ store.executingFlow ? t('flows.running') : t('flows.run') }}
            </button>
          </div>
        </div>

        <div class="canvas-scroll">
          <!-- Input Parameters & Single-Run Overrides -->
          <div class="sub-card lp-card-muted">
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
          <div class="blocks-stack">
            <div v-for="(blk, idx) in store.activeFlow.blocks" :key="blk.id" class="block-wrapper" :data-edit-block="blk.id">
              <div
                class="block-card lp-card"
                :class="stepTraceByBlockId[blk.id] ? 'trace-' + stepTraceByBlockId[blk.id].status : ''"
              >
                <div class="block-head">
                  <div class="block-head-left">
                    <input v-model="blk.enabled" type="checkbox" :disabled="dependenciesBusy"
                      @change="blk.type === 'api' && blk.enabled && prepareDependencies(blk)" />
                    <span class="lp-badge">{{ idx + 1 }} · {{ blk.type.toUpperCase() }}</span>
                    <input v-model="blk.label" class="lp-input block-label-in" />
                  </div>
                  <div class="btn-row">
                    <button class="lp-btn tiny-btn" @click="moveBlock(idx, -1)">↑</button>
                    <button class="lp-btn tiny-btn" @click="moveBlock(idx, 1)">↓</button>
                    <button class="lp-btn tiny-btn" :disabled="dependenciesBusy" @click="store.activeFlow.blocks.splice(idx, 1)">
                      ×
                    </button>
                  </div>
                </div>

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
              <div v-if="idx < store.activeFlow.blocks.length - 1" class="connector lp-mono">↓</div>
            </div>
          </div>

          <!-- Batch Scenario Table -->
          <div class="sub-card lp-card-muted">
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
</template>

<style scoped>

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
</style>
