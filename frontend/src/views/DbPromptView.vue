<!--
  Phase 3 AI Database Schema & Seed Data Prompt Assistant View.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { filterApis } from '@/services/apiSearch';
import { computed, ref, watch } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';

const store = useWorkspaceStore();
const { t } = useI18n();
const apiSearch = ref('');
const matchingApis = computed(() => filterApis(store.apiSummaries, apiSearch.value,
  (id) => store.getVariantById(id)?.name ?? id));

const selectedApiIds = ref<string[]>([]);
const dialect = ref(store.uiState.dbPromptDialect || 'sqlite');
const seedFormat = ref(store.uiState.dbPromptSeedFormat || 'sql');
const rawInput = ref('');
const additionalNotes = ref('');
const generating = ref(false);
const copiedNotice = ref(false);

watch([dialect, seedFormat], ([d, f]) => {
  void store.setDBPromptPrefs(d, f);
});

watch(
  () => store.apiSummaries,
  (apis) => {
    if (selectedApiIds.value.length === 0 && apis.length > 0) {
      selectedApiIds.value = apis.map((a) => a.id);
    }
  },
  { immediate: true },
);

// selectAllApis toggles selection across every API in the active project.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function selectAllApis(): void {
  selectedApiIds.value = store.apiSummaries.map((a) => a.id);
}

// toggleApi checks or unchecks a project API for inclusion in the generated DB prompt.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleApi(apiId: string): void {
  const idx = selectedApiIds.value.indexOf(apiId);
  if (idx >= 0) {
    selectedApiIds.value.splice(idx, 1);
  } else {
    selectedApiIds.value.push(apiId);
  }
}

// handleGenerate validates inputs, showing a pop-up if empty, then builds the structured AI DB prompt.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleGenerate(): Promise<void> {
  if (selectedApiIds.value.length === 0 && !rawInput.value.trim()) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingDbPromptInput'));
    return;
  }
  generating.value = true;
  try {
    await store.generateDBPrompt({
      projectId: store.activeProject?.id ?? '',
      selectedApiIds: selectedApiIds.value,
      rawInput: rawInput.value,
      dialect: dialect.value,
      seedFormat: seedFormat.value,
      additionalNotes: additionalNotes.value,
    });
  } catch (err) {
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  } finally {
    generating.value = false;
  }
}

// copyPrompt copies the generated AI database prompt to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyPrompt(): Promise<void> {
  if (!store.lastDBPrompt?.prompt) return;
  await navigator.clipboard.writeText(store.lastDBPrompt.prompt);
  copiedNotice.value = true;
  setTimeout(() => {
    copiedNotice.value = false;
  }, 1600);
}

// downloadPrompt exports the generated AI database prompt as a Markdown file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function downloadPrompt(): void {
  if (!store.lastDBPrompt?.prompt) return;
  const blob = new Blob([store.lastDBPrompt.prompt], { type: 'text/markdown' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `${store.activeProject?.id || 'lpost'}-${dialect.value}-db-prompt.md`;
  a.click();
  URL.revokeObjectURL(url);
}
</script>

<template>
  <div class="db-grid">
    <section class="db-left lp-card">
      <span class="lp-section-header">{{ t('dbPrompt.title') }}</span>
      <SectionGuideBanner section-key="dbPrompt" compact />
      <p class="subtitle">{{ t('dbPrompt.subtitle') }}</p>

      <div class="controls-grid">
        <div>
          <label class="lp-label">{{ t('dbPrompt.dialectLabel') }}</label>
          <select v-model="dialect" class="lp-select">
            <option value="sqlite">SQLite</option>
            <option value="postgres">PostgreSQL</option>
            <option value="sqlserver">SQL Server (T-SQL)</option>
            <option value="mysql">MySQL / MariaDB</option>
          </select>
        </div>
        <div>
          <label class="lp-label">{{ t('dbPrompt.seedFormatLabel') }}</label>
          <select v-model="seedFormat" class="lp-select">
            <option value="sql">{{ t('dbPrompt.formatSql') }}</option>
            <option value="json_csv">{{ t('dbPrompt.formatJsonCsv') }}</option>
            <option value="steps">{{ t('dbPrompt.formatSteps') }}</option>
          </select>
        </div>
      </div>

      <div class="apis-picker lp-card-muted">
        <div class="picker-top">
          <label class="lp-label">{{ t('dbPrompt.selectApis') }}</label>
          <button class="lp-btn tiny-btn" @click="selectAllApis">{{ t('dbPrompt.selectAll') }}</button>
        </div>
        <input v-model="apiSearch" type="search" class="lp-input api-search"
          :aria-label="t('apiSearch.placeholder')" :placeholder="t('apiSearch.placeholder')" />
        <div class="api-chips">
          <span v-if="apiSearch.trim() && !matchingApis.length" class="lp-mono" role="status">{{ t('apiSearch.empty') }}</span>
          <label v-for="api in matchingApis" :key="api.id" class="api-chip lp-mono">
            <input
              type="checkbox"
              :checked="selectedApiIds.includes(api.id)"
              @change="toggleApi(api.id)"
            />
            <span>[{{ api.method }}] {{ api.name }}</span>
          </label>
        </div>
      </div>

      <div>
        <label class="lp-label">{{ t('dbPrompt.rawInputLabel') }}</label>
        <textarea
          v-model="rawInput"
          class="lp-textarea"
          rows="6"
          :placeholder="t('dbPrompt.rawInputPlaceholder')"
        />
      </div>

      <div>
        <label class="lp-label">{{ t('dbPrompt.notesLabel') }}</label>
        <input
          v-model="additionalNotes"
          class="lp-input"
          :placeholder="t('dbPrompt.notesPlaceholder')"
        />
      </div>

      <div>
        <button class="lp-btn lp-btn-primary" :disabled="generating" @click="handleGenerate">
          {{ generating ? t('dbPrompt.generating') : t('dbPrompt.generate') }}
        </button>
      </div>
    </section>

    <section class="db-right lp-card">
      <div class="picker-top">
        <span class="lp-section-header">{{ t('dbPrompt.outputLabel') }}</span>
        <div class="btn-row">
          <button
            class="lp-btn lp-btn-primary tiny-btn"
            :disabled="!store.lastDBPrompt"
            @click="copyPrompt"
          >
            {{ copiedNotice ? t('portability.copied') : t('dbPrompt.copy') }}
          </button>
          <button
            class="lp-btn tiny-btn"
            :disabled="!store.lastDBPrompt"
            @click="downloadPrompt"
          >
            {{ t('dbPrompt.download') }}
          </button>
        </div>
      </div>

      <textarea
        :value="store.lastDBPrompt?.prompt ?? ''"
        class="lp-textarea prompt-out"
        readonly
      />
    </section>
  </div>
</template>

<style scoped>
.db-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 1fr 1.15fr;
  gap: 10px;
  overflow: hidden;
}

@media (max-width: 980px) {
  .db-grid {
    grid-template-columns: 1fr;
    overflow-y: auto;
  }
}

.db-left,
.db-right {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  min-height: 0;
  overflow-y: auto;
}

.subtitle {
  margin: 0;
  color: var(--lp-text-muted);
  font-size: 12.5px;
}

.controls-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.apis-picker {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.picker-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.api-search {
  margin: 6px 0;
}

.api-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.api-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  font-size: 11px;
}

.btn-row {
  display: flex;
  gap: 6px;
}

.tiny-btn {
  padding: 4px 9px;
  font-size: 11px;
}

.prompt-out {
  flex: 1;
  min-height: 360px;
  resize: none;
  font-size: 12px;
}
</style>
