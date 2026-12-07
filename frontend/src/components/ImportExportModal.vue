<!--
  Phase 2 Modular JSON Portability Modal supporting lpost.project, lpost.api, lpost.schema, name-based upsert/copy import, and Postman v2.1 import.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type { ImportMode, ProjectMergeResult } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const store = useWorkspaceStore();
const { t } = useI18n();

type ModalTab =
  | 'export-project'
  | 'export-api'
  | 'export-schema'
  | 'export-flow'
  | 'export-stress'
  | 'import-lpost'
  | 'import-postman';
const activeTab = ref<ModalTab>('export-project');
const exportedJson = ref('');
const scrubSecrets = ref(true);
const scrubSolutionSecrets = ref(false);
const bundleFlowApis = ref(true);
const copiedNotice = ref(false);

const importMode = ref<ImportMode>(store.activeProject ? 'merge' : 'upsert');
const importDraft = ref('');
const postmanDraft = ref('');
const feedback = ref('');
const errText = ref('');

// solutionSummary extracts live entity counts from the generated single-JSON solution bundle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const solutionSummary = computed(() => {
  if (activeTab.value !== 'export-project' || !exportedJson.value) return null;
  try {
    const parsed = JSON.parse(exportedJson.value);
    const p = parsed?.project;
    if (!p) return null;
    return {
      apis: Array.isArray(p.apis) ? p.apis.length : 0,
      flows: Array.isArray(p.flows) ? p.flows.length : 0,
      stress: Array.isArray(p.stressProfiles) ? p.stressProfiles.length : 0,
      envs: Array.isArray(p.environments) ? p.environments.length : 0,
      variants: Array.isArray(p.variants) ? p.variants.length : 0,
      pools: Array.isArray(p.pools) ? p.pools.length : 0,
      vars: p.variables && typeof p.variables === 'object' ? Object.keys(p.variables).length : 0,
    };
  } catch {
    return null;
  }
});

// loadExport populates the preview textarea for the chosen export artifact kind.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function loadExport(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  try {
    if (activeTab.value === 'export-project') {
      exportedJson.value = await store.exportActiveProject(scrubSolutionSecrets.value);
    } else if (activeTab.value === 'export-api') {
      exportedJson.value = store.activeApi ? await store.exportActiveApi(scrubSecrets.value) : '';
    } else if (activeTab.value === 'export-schema') {
      exportedJson.value = store.activeApi ? await store.exportActiveSchema() : '';
    } else if (activeTab.value === 'export-flow') {
      exportedJson.value = store.activeFlow ? await store.exportActiveFlow(bundleFlowApis.value) : '';
    } else if (activeTab.value === 'export-stress') {
      exportedJson.value = store.activeStress ? await store.exportActiveStress() : '';
    }
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

watch([activeTab, scrubSecrets, scrubSolutionSecrets, bundleFlowApis], () => {
  if (activeTab.value.startsWith('export-')) {
    loadExport();
  }
});

// copyExport copies the currently rendered JSON bundle to clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyExport(): Promise<void> {
  if (!exportedJson.value) return;
  await navigator.clipboard.writeText(exportedJson.value);
  copiedNotice.value = true;
  setTimeout(() => {
    copiedNotice.value = false;
  }, 1600);
}

// downloadExport triggers a file download with the canonical .lpost.<kind>.json filename.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function downloadExport(): void {
  if (!exportedJson.value) return;
  let filename = 'export.lpost.json';
  if (activeTab.value === 'export-project' && store.activeProject) {
    filename = `${store.activeProject.id}.lpost.project.json`;
  } else if (activeTab.value === 'export-api' && store.activeApi) {
    filename = `${store.activeApi.id}.lpost.api.json`;
  } else if (activeTab.value === 'export-schema' && store.activeApi) {
    filename = `${store.activeApi.id}.lpost.schema.json`;
  } else if (activeTab.value === 'export-flow' && store.activeFlow) {
    filename = `${store.activeFlow.id}.lpost.flow.json`;
  } else if (activeTab.value === 'export-stress' && store.activeStress) {
    filename = `${store.activeStress.id}.lpost.stress.json`;
  }
  const blob = new Blob([exportedJson.value], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  link.click();
  URL.revokeObjectURL(url);
}

// onFileSelected reads an uploaded JSON file into the active import textarea.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onFileSelected(event: Event, target: 'lpost' | 'postman'): Promise<void> {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  const text = await file.text();
  if (target === 'postman') {
    postmanDraft.value = text;
  } else {
    importDraft.value = text;
  }
}

// formatMergeSummary formats granular add/update counters after injecting a solution bundle into the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatMergeSummary(res: ProjectMergeResult): string {
  const parts: string[] = [];
  if (res.apisAdded + res.apisUpdated > 0) parts.push(`APIs: +${res.apisAdded}/↻${res.apisUpdated}`);
  if (res.flowsAdded + res.flowsUpdated > 0) parts.push(`QA: +${res.flowsAdded}/↻${res.flowsUpdated}`);
  if (res.stressAdded + res.stressUpdated > 0) parts.push(`Stress: +${res.stressAdded}/↻${res.stressUpdated}`);
  if (res.poolsAdded + res.poolsUpdated > 0) parts.push(`Pools: +${res.poolsAdded}/↻${res.poolsUpdated}`);
  if (res.variantsAdded + res.variantsUpdated > 0) parts.push(`Var: +${res.variantsAdded}/↻${res.variantsUpdated}`);
  if (res.environmentsAdded + res.environmentsUpdated > 0) parts.push(`Env: +${res.environmentsAdded}/↻${res.environmentsUpdated}`);
  if (res.variablesAdded + res.variablesUpdated > 0) parts.push(`Vars: +${res.variablesAdded}/↻${res.variablesUpdated}`);
  return t('portability.mergeSuccess', {
    project: res.projectName || res.projectId,
    summary: parts.length > 0 ? parts.join(' · ') : t('portability.mergeNoChanges'),
  });
}

// executeLPostImport dispatches lpost.project, lpost.api, lpost.flow, or lpost.stress JSON import using merge, upsert, or copy mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function executeLPostImport(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  if (!importDraft.value.trim()) return;
  try {
    const parsed = JSON.parse(importDraft.value);
    const entityMode: ImportMode = importMode.value === 'merge' ? 'upsert' : importMode.value;
    if (parsed.kind === 'lpost.api') {
      const res = await store.importApi(importDraft.value, entityMode);
      feedback.value = t('portability.importSuccess', { id: res.apiId, action: res.action });
    } else if (parsed.kind === 'lpost.flow') {
      const res = await store.importFlow(importDraft.value, entityMode);
      feedback.value = t('portability.importSuccess', { id: res.flowId, action: res.action });
    } else if (parsed.kind === 'lpost.stress') {
      const res = await store.importStress(importDraft.value, entityMode);
      feedback.value = t('portability.importSuccess', { id: res.profileId, action: res.action });
    } else if (importMode.value === 'merge' && store.activeProject) {
      const res = await store.injectProjectIntoActive(importDraft.value);
      feedback.value = formatMergeSummary(res);
    } else {
      const res = await store.importProject(importDraft.value, entityMode);
      feedback.value = t('portability.importSuccess', { id: res.projectId, action: res.action });
    }
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

// executePostmanImport converts a Postman Collection v2.1 JSON into name-keyed LPost APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function executePostmanImport(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  if (!postmanDraft.value.trim()) return;
  try {
    const res = await store.importPostman(postmanDraft.value);
    feedback.value = t('portability.postmanSuccess', {
      count: res.importedApis,
      project: res.projectName,
    });
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

onMounted(loadExport);
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="store.showImportExportModal = false">
    <div class="lp-modal wide-modal">
      <div class="modal-top">
        <span class="lp-section-header">{{ t('portability.title') }}</span>
        <button class="lp-btn" @click="store.showImportExportModal = false">
          {{ t('portability.close') }}
        </button>
      </div>

      <div class="modal-tabs">
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'export-project' }"
          @click="activeTab = 'export-project'"
        >
          {{ t('portability.exportProjectTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'export-api' }"
          @click="activeTab = 'export-api'"
        >
          {{ t('portability.exportApiTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'export-schema' }"
          @click="activeTab = 'export-schema'"
        >
          {{ t('portability.exportSchemaTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'export-flow' }"
          @click="activeTab = 'export-flow'"
        >
          {{ t('flows.exportTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'export-stress' }"
          @click="activeTab = 'export-stress'"
        >
          {{ t('stress.exportTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'import-lpost' }"
          @click="activeTab = 'import-lpost'"
        >
          {{ t('portability.importTab') }}
        </button>
        <button
          class="lp-btn tab-btn"
          :class="{ 'lp-btn-primary': activeTab === 'import-postman' }"
          @click="activeTab = 'import-postman'"
        >
          {{ t('portability.postmanTab') }}
        </button>
      </div>

      <div v-if="activeTab.startsWith('export-')" class="pane">
        <div v-if="activeTab === 'export-project'" class="solution-banner lp-card-muted">
          <p class="hint-text lp-mono">{{ t('portability.solutionBundleHint') }}</p>
          <div v-if="solutionSummary" class="summary-pills lp-mono">
            <span class="lp-badge">{{ solutionSummary.apis }} APIs</span>
            <span class="lp-badge">{{ solutionSummary.flows }} QA</span>
            <span class="lp-badge">{{ solutionSummary.stress }} Stress</span>
            <span class="lp-badge">{{ solutionSummary.envs }} Env</span>
            <span class="lp-badge">{{ solutionSummary.variants }} Var</span>
            <span class="lp-badge">{{ solutionSummary.pools }} Pools</span>
            <span class="lp-badge">{{ solutionSummary.vars }} Vars</span>
          </div>
          <label class="chk-row lp-mono">
            <input v-model="scrubSolutionSecrets" type="checkbox" />
            <span>{{ t('portability.scrubSecrets') }}</span>
          </label>
        </div>

        <label v-if="activeTab === 'export-api'" class="chk-row lp-mono">
          <input v-model="scrubSecrets" type="checkbox" />
          <span>{{ t('portability.scrubSecrets') }}</span>
        </label>

        <label v-if="activeTab === 'export-flow'" class="chk-row lp-mono">
          <input v-model="bundleFlowApis" type="checkbox" />
          <span>{{ t('flows.bundleApis') }}</span>
        </label>

        <p v-if="activeTab === 'export-flow' && !store.activeFlow" class="hint-text lp-mono">
          {{ t('flows.noActiveFlow') }}
        </p>

        <p v-else-if="activeTab === 'export-stress' && !store.activeStress" class="hint-text lp-mono">
          {{ t('stress.noActiveStress') }}
        </p>

        <p
          v-else-if="(activeTab === 'export-api' || activeTab === 'export-schema') && !store.activeApi"
          class="hint-text lp-mono"
        >
          {{ t('portability.noActiveApi') }}
        </p>

        <textarea v-else :value="exportedJson" class="lp-textarea code-area" readonly rows="14" />

        <div class="pane-actions">
          <button class="lp-btn lp-btn-primary" :disabled="!exportedJson" @click="copyExport">
            {{ copiedNotice ? t('portability.copied') : t('portability.copyJson') }}
          </button>
          <button class="lp-btn" :disabled="!exportedJson" @click="downloadExport">
            {{ t('portability.downloadJson') }}
          </button>
        </div>
      </div>

      <div v-else-if="activeTab === 'import-lpost'" class="pane">
        <label class="lp-label">{{ t('portability.importModeLabel') }}</label>
        <div class="mode-row">
          <label v-if="store.activeProject" class="radio-option radio-highlight lp-mono">
            <input v-model="importMode" type="radio" value="merge" />
            <span>
              {{ t('portability.modeMerge', { project: store.activeProject.name }) }}
            </span>
          </label>
          <label class="radio-option lp-mono">
            <input v-model="importMode" type="radio" value="upsert" />
            <span>{{ t('portability.modeUpsert') }}</span>
          </label>
          <label class="radio-option lp-mono">
            <input v-model="importMode" type="radio" value="copy" />
            <span>{{ t('portability.modeCopy') }}</span>
          </label>
        </div>

        <label class="lp-btn file-btn">
          {{ t('portability.uploadFile') }}
          <input type="file" accept=".json,application/json" hidden @change="onFileSelected($event, 'lpost')" />
        </label>

        <label class="lp-label">{{ t('portability.pasteLabel') }}</label>
        <textarea
          v-model="importDraft"
          class="lp-textarea code-area"
          :placeholder="t('portability.pastePlaceholder')"
          rows="12"
        />

        <p v-if="feedback" class="msg-ok lp-mono">{{ feedback }}</p>
        <p v-if="errText" class="msg-err lp-mono">{{ t('status.errorPrefix') }}{{ errText }}</p>

        <div class="pane-actions">
          <button class="lp-btn lp-btn-primary" @click="executeLPostImport">
            {{ t('portability.importAction') }}
          </button>
        </div>
      </div>

      <div v-else class="pane">
        <p class="hint-text lp-mono">
          {{
            t('portability.postmanTargetHint', {
              project: store.activeProject?.name ?? 'New Project',
            })
          }}
        </p>

        <label class="lp-btn file-btn">
          {{ t('portability.uploadFile') }}
          <input type="file" accept=".json,application/json" hidden @change="onFileSelected($event, 'postman')" />
        </label>

        <label class="lp-label">{{ t('portability.postmanPasteLabel') }}</label>
        <textarea v-model="postmanDraft" class="lp-textarea code-area" rows="12" />

        <p v-if="feedback" class="msg-ok lp-mono">{{ feedback }}</p>
        <p v-if="errText" class="msg-err lp-mono">{{ t('status.errorPrefix') }}{{ errText }}</p>

        <div class="pane-actions">
          <button class="lp-btn lp-btn-primary" @click="executePostmanImport">
            {{ t('portability.importPostmanAction') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.wide-modal {
  max-width: 760px;
}

.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.modal-tabs {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.tab-btn {
  padding: 6px 10px;
  font-size: 11px;
}

.pane {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.chk-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.hint-text {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.code-area {
  resize: vertical;
  font-size: 12px;
}

.pane-actions {
  display: flex;
  gap: 8px;
}

.mode-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.radio-option {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.radio-highlight {
  padding: 6px 8px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-accent);
  background: var(--lp-accent-soft);
  font-weight: 700;
}

.solution-banner {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
}

.summary-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.file-btn {
  align-self: flex-start;
}

.msg-ok {
  margin: 0;
  color: var(--lp-success);
  font-size: 12px;
  font-weight: 700;
}

.msg-err {
  margin: 0;
  color: var(--lp-error);
  font-size: 12px;
  font-weight: 700;
}
</style>
