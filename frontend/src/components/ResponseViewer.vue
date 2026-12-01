<!--
  Phase 2 Right Panel Response Viewer, Expected Values Pass/Fail Inspector, and SQLite Execution History with 1-Click Restore.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { ExecutionRecord, ResponseViewerTab } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { highlightJsonHtml } from '@/services/jsonHighlight';

const store = useWorkspaceStore();
const { t } = useI18n();

const activeTab = computed<ResponseViewerTab>({
  get: () => store.uiState.responseTab,
  set: (tab) => {
    void store.setResponseTab(tab);
  },
});
const copiedNotice = ref(false);
const restoredNotice = ref(false);

const formattedBody = computed(() => {
  const raw = store.lastRun?.responseBody ?? '';
  if (!raw.trim()) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
});

const highlightedBodyHtml = computed(() => highlightJsonHtml(formattedBody.value));

const statusBadgeClass = computed(() => {
  const rec = store.lastRun;
  if (!rec) return '';
  if (rec.error || rec.statusCode >= 500 || rec.statusCode === 0) return 'lp-badge-error';
  if (rec.statusCode >= 400) return 'lp-badge-warning';
  return 'lp-badge-success';
});

// copyResponseBody copies formatted response text to clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyResponseBody(): Promise<void> {
  if (!formattedBody.value) return;
  await navigator.clipboard.writeText(formattedBody.value);
  copiedNotice.value = true;
  setTimeout(() => {
    copiedNotice.value = false;
  }, 1500);
}

// downloadRunSnapshot exports an execution history record as a shareable lpost.run v1 JSON file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function downloadRunSnapshot(recordId: string): Promise<void> {
  const raw = await store.exportRunSnapshot(recordId);
  const blob = new Blob([raw], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `${recordId}.lpost.run.json`;
  a.click();
  URL.revokeObjectURL(url);
}

// handleRestore loads a past execution snapshot back into the active Request & Response workspace.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRestore(rec: ExecutionRecord): Promise<void> {
  await store.restoreHistoryRun(rec);
  activeTab.value = 'body';
  restoredNotice.value = true;
  setTimeout(() => {
    restoredNotice.value = false;
  }, 1800);
}

// confirmClearHistory asks for explicit confirmation before deleting execution history from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmClearHistory(recordId = ''): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmClearHistory'),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.clearHistory(recordId);
  }
}

// formatBytes formats response byte size compactly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  return `${(n / 1024).toFixed(1)} KB`;
}
</script>

<template>
  <section class="resp-panel lp-card">
    <div class="resp-header">
      <span class="lp-section-header">{{ t('resp.section') }}</span>

      <div v-if="store.lastRun" class="metrics-row">
        <span class="lp-badge" :class="statusBadgeClass">
          {{ store.lastRun.statusCode || 'ERR' }}
        </span>
        <span class="lp-badge">{{ store.lastRun.latencyMs }} ms</span>
        <span class="lp-badge">{{ formatBytes(store.lastRun.responseSize) }}</span>
        <span
          v-if="store.lastRun.assertions.length > 0"
          class="lp-badge"
          :class="store.lastRun.assertionsPass ? 'lp-badge-success' : 'lp-badge-error'"
        >
          {{ store.lastRun.assertionsPass ? t('assert.passBadge') : t('assert.failBadge') }}
        </span>
        <button class="lp-btn tiny-btn" @click="downloadRunSnapshot(store.lastRun.id)">
          {{ t('resp.exportRun') }}
        </button>
      </div>
    </div>

    <div v-if="restoredNotice" class="restored-bar lp-mono">
      {{ t('resp.restoredNotice') }}
    </div>

    <div class="resp-tabs">
      <button class="mode-tab lp-mono" :class="{ active: activeTab === 'body' }" @click="activeTab = 'body'">
        {{ t('resp.tabBody') }}
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'assertions' }"
        @click="activeTab = 'assertions'"
      >
        {{ t('resp.tabAssertions') }} ({{ store.lastRun?.assertions.length ?? 0 }})
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'headers' }"
        @click="activeTab = 'headers'"
      >
        {{ t('resp.tabHeaders') }}
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'history' }"
        @click="activeTab = 'history'"
      >
        {{ t('resp.tabHistory') }} ({{ store.executionHistory.length }})
      </button>
    </div>

    <div class="resp-body">
      <!-- BODY TAB -->
      <template v-if="activeTab === 'body'">
        <div v-if="!store.lastRun" class="empty-resp lp-mono">
          {{ t('resp.empty') }}
        </div>
        <div v-else class="body-wrap">
          <div v-if="store.lastRun.error" class="err-card lp-mono">
            {{ store.lastRun.error }}
          </div>
          <div class="body-toolbar">
            <span class="lp-mono resolved-mini">{{ store.lastRun.method }} {{ store.lastRun.resolvedUrl }}</span>
            <button class="lp-btn tiny-btn" @click="copyResponseBody">
              {{ copiedNotice ? t('portability.copied') : t('resp.copyBody') }}
            </button>
          </div>
          <pre class="code-out lp-mono" v-html="highlightedBodyHtml" />
        </div>
      </template>

      <!-- ASSERTIONS TAB -->
      <template v-else-if="activeTab === 'assertions'">
        <div v-if="!store.lastRun || store.lastRun.assertions.length === 0" class="empty-resp lp-mono">
          {{ t('assert.noneDefined') }}
        </div>
        <div v-else class="assert-list">
          <div
            v-for="(item, idx) in store.lastRun.assertions"
            :key="idx"
            class="assert-card lp-card-muted"
          >
            <div class="assert-card-top">
              <span class="lp-badge" :class="item.passed ? 'lp-badge-success' : 'lp-badge-error'">
                {{ item.passed ? t('assert.passBadge') : t('assert.failBadge') }}
              </span>
              <span class="lp-mono assert-type">{{ item.type }} {{ item.path }}</span>
            </div>
            <div class="lp-mono assert-msg">{{ item.message }}</div>
          </div>
        </div>
      </template>

      <!-- HEADERS TAB -->
      <template v-else-if="activeTab === 'headers'">
        <div v-if="!store.lastRun" class="empty-resp lp-mono">
          {{ t('resp.empty') }}
        </div>
        <div v-else class="headers-table lp-mono">
          <div v-for="(val, key) in store.lastRun.responseHeaders" :key="key" class="hdr-row">
            <span class="hdr-key">{{ key }}</span>
            <span class="hdr-val">{{ val }}</span>
          </div>
        </div>
      </template>

      <!-- HISTORY TAB -->
      <template v-else>
        <div class="hist-top">
          <button
            v-if="store.executionHistory.length > 0"
            class="lp-btn lp-btn-danger tiny-btn"
            @click="confirmClearHistory('')"
          >
            {{ t('resp.clearHistory') }}
          </button>
        </div>
        <div v-if="store.executionHistory.length === 0" class="empty-resp lp-mono">
          {{ t('resp.historyEmpty') }}
        </div>
        <div v-else class="hist-list">
          <div v-for="rec in store.executionHistory" :key="rec.id" class="hist-card lp-card-muted">
            <div class="hist-row-top">
              <div class="hist-left">
                <span class="lp-badge" :class="rec.statusCode >= 200 && rec.statusCode < 300 ? 'lp-badge-success' : 'lp-badge-error'">
                  {{ rec.statusCode || 'ERR' }}
                </span>
                <span class="lp-mono hist-method">{{ rec.method }}</span>
                <span class="lp-mono hist-name">{{ rec.apiName || rec.apiId }}</span>
              </div>
              <span class="lp-mono hist-lat">{{ rec.latencyMs }}ms</span>
            </div>
            <div class="lp-mono hist-url">{{ rec.resolvedUrl }}</div>
            <div class="hist-actions">
              <button class="lp-btn lp-btn-primary tiny-btn" @click="handleRestore(rec)">
                {{ t('resp.restore') }}
              </button>
              <button class="lp-btn tiny-btn" @click="downloadRunSnapshot(rec.id)">
                {{ t('resp.exportRun') }}
              </button>
              <button class="lp-btn tiny-btn" @click="store.clearHistory(rec.id)">×</button>
            </div>
          </div>
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.resp-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  min-height: 0;
  overflow: hidden;
}

.resp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.metrics-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.tiny-btn {
  padding: 4px 8px;
  font-size: 10.5px;
}

.restored-bar {
  font-size: 11px;
  color: var(--lp-success);
  font-weight: 700;
}

.resp-tabs {
  display: flex;
  gap: 4px;
  border-bottom: 1px solid var(--lp-border);
  padding-bottom: 6px;
  flex-wrap: wrap;
}

.mode-tab {
  border: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  color: var(--lp-text-muted);
  font-size: 11px;
  font-weight: 700;
  padding: 5px 9px;
  border-radius: var(--lp-radius-sm);
  cursor: pointer;
}

.mode-tab.active {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: var(--lp-text-contrast);
}

.resp-body {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.empty-resp {
  padding: 36px 12px;
  text-align: center;
  color: var(--lp-text-muted);
  font-size: 12px;
}

.body-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
}

.body-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.resolved-mini {
  font-size: 11px;
  color: var(--lp-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.err-card {
  padding: 8px 10px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-error);
  background: rgba(214, 54, 92, 0.1);
  color: var(--lp-error);
  font-size: 11.5px;
}

.code-out {
  margin: 0;
  flex: 1;
  padding: 10px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  font-size: 11.5px;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-y: auto;
}

.assert-list,
.hist-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.assert-card,
.hist-card {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 10px;
}

.assert-card-top,
.hist-row-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.assert-type {
  font-size: 11px;
  font-weight: 700;
  color: var(--lp-accent-muted);
}

.assert-msg {
  font-size: 11.5px;
}

.headers-table {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 11.5px;
}

.hdr-row {
  display: grid;
  grid-template-columns: 160px 1fr;
  gap: 8px;
  padding: 5px 8px;
  background: var(--lp-surface);
  border-radius: 3px;
}

.hdr-key {
  font-weight: 700;
  color: var(--lp-accent-muted);
  word-break: break-word;
}

.hdr-val {
  word-break: break-all;
}

.hist-top {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 8px;
}

.hist-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.hist-method {
  font-size: 11px;
  font-weight: 800;
  color: var(--lp-accent-muted);
}

.hist-name {
  font-size: 12px;
  font-weight: 700;
}

.hist-lat {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.hist-url {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  word-break: break-all;
}

.hist-actions {
  display: flex;
  gap: 6px;
}
</style>
