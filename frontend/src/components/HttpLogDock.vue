<!--
  Bottom Collapsible & Resizable HTTP Wire & Error Log Console showing exact outbound HTTP headers/body, diagnostics, raw server response, and 1-click Copy cURL.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { ExtractorDiagnostic, WorkspaceLog } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const onlyErrors = ref(false);
watch(() => store.httpLogFocusRequest, () => { onlyErrors.value = false; });
const copiedKind = ref<'curl' | 'log' | ''>('');
const dockHeight = ref(240);
const draggingHeight = ref(false);
let dragStartY = 0;
let dragStartH = 240;

function isExtractorLog(entry: WorkspaceLog): entry is ExtractorDiagnostic {
  return 'kind' in entry && entry.kind === 'extractor';
}

const isErrorEntry = (entry: WorkspaceLog): boolean =>
  isExtractorLog(entry) || Boolean(entry.error) || entry.statusCode === 0 || entry.statusCode >= 400 || !entry.assertionsPass;

const errorCount = computed(() => store.httpLogs.filter(isErrorEntry).length);

const visibleLogs = computed(() =>
  onlyErrors.value ? store.httpLogs.filter(isErrorEntry) : store.httpLogs,
);

const selectedLog = computed<WorkspaceLog | null>(() => {
  if (visibleLogs.value.length === 0) return null;
  const found = visibleLogs.value.find((l) => l.id === store.selectedHttpLogId);
  return found ?? visibleLogs.value[0];
});

const latestLog = computed<WorkspaceLog | null>(() => store.httpLogs[0] ?? null);

// formatClock extracts HH:MM:SS from an ISO timestamp cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatClock(iso: string): string {
  if (!iso) return '--:--:--';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso.slice(11, 19) || iso;
  return d.toTimeString().slice(0, 8);
}

// formatBytes renders compact byte/KB sizes for request and response payloads.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatBytes(n: number): string {
  if (!n || n <= 0) return '0 B';
  if (n < 1024) return `${n} B`;
  return `${(n / 1024).toFixed(1)} KB`;
}

// statusBadgeClass maps HTTP status/errors to semantic badge colors.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function statusBadgeClass(entry: WorkspaceLog): string {
  if (isExtractorLog(entry) || entry.error || entry.statusCode === 0 || entry.statusCode >= 500) return 'lp-badge-error';
  if (entry.statusCode >= 400 || !entry.assertionsPass) return 'lp-badge-warning';
  return 'lp-badge-success';
}

// toggleDock opens or collapses the bottom HTTP Wire Log drawer.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleDock(): void {
  midiSound.play('click');
  store.httpLogOpen = !store.httpLogOpen;
}

// buildCurlCommand formats the selected wire entry as a reproducible curl command for side-by-side comparison with Postman.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function buildCurlCommand(entry: Exclude<WorkspaceLog, ExtractorDiagnostic>): string {
  const parts: string[] = [`curl -i -X ${entry.method} '${entry.resolvedUrl}'`];
  for (const [k, v] of Object.entries(entry.requestHeaders ?? {})) {
    if (k.toLowerCase() === 'content-length') continue;
    parts.push(`  -H '${k}: ${v.replaceAll("'", "'\\''")}'`);
  }
  if (entry.requestBody) {
    parts.push(`  --data-raw '${entry.requestBody.replaceAll("'", "'\\''")}'`);
  }
  return parts.join(' \\\n');
}

// copyCurl copies the selected request's cURL representation to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyCurl(): Promise<void> {
  if (!selectedLog.value || isExtractorLog(selectedLog.value)) return;
  await navigator.clipboard.writeText(buildCurlCommand(selectedLog.value));
  midiSound.play('save');
  copiedKind.value = 'curl';
  setTimeout(() => {
    copiedKind.value = '';
  }, 1500);
}

// copyFullLog copies the full raw HTTP request + response diagnostic dump to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function extractorDetails(entry: ExtractorDiagnostic): string {
  return [
    t('httpLog.extractorDiagnostic'),
    entry.timestamp,
    entry.code + ' · ' + entry.message,
    t('httpLog.extractorSource') + ': ' + entry.sourceApi + ' · ' + entry.sourcePath,
    t('httpLog.extractorTarget') + ': ' + entry.targetApi + ' · ' + entry.targetField,
    entry.location ? t('httpLog.extractorSelection') + ': ' + entry.location : '',
  ].filter(Boolean).join('\n');
}

async function copyFullLog(): Promise<void> {
  if (!selectedLog.value) return;
  const e = selectedLog.value;
  if (isExtractorLog(e)) {
    await navigator.clipboard.writeText(extractorDetails(e));
    copiedKind.value = 'log';
    setTimeout(() => { copiedKind.value = ''; }, 1500);
    return;
  }
  const reqHdrs = Object.entries(e.requestHeaders ?? {})
    .map(([k, v]) => `${k}: ${v}`)
    .join('\n');
  const respHdrs = Object.entries(e.responseHeaders ?? {})
    .map(([k, v]) => `${k}: ${v}`)
    .join('\n');
  const dump = [
    `=== LPOST HTTP WIRE LOG (${e.timestamp}) ===`,
    `API: ${e.apiName} (${e.apiId}) | Auth: ${e.authType}`,
    `>>> REQUEST: ${e.method} ${e.resolvedUrl} (${e.requestBytes} B)`,
    reqHdrs || '(sin headers)',
    '',
    e.requestBody || '(sin body)',
    '',
    e.warnings?.length ? `WARNINGS:\n- ${e.warnings.join('\n- ')}\n` : '',
    `<<< RESPONSE: ${e.statusCode ? `${e.statusCode} ${e.statusText}` : 'ERROR'} (${e.latencyMs} ms | ${e.responseBytes} B)`,
    e.error ? `ERROR: ${e.error}` : '',
    respHdrs || '(sin response headers)',
    '',
    e.responseBody || '(sin response body)',
  ]
    .filter((line) => line !== undefined)
    .join('\n');
  await navigator.clipboard.writeText(dump);
  midiSound.play('save');
  copiedKind.value = 'log';
  setTimeout(() => {
    copiedKind.value = '';
  }, 1500);
}

// startVerticalResize allows dragging the top border of the bottom HTTP log dock to resize height smoothly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function startVerticalResize(event: MouseEvent): void {
  event.preventDefault();
  draggingHeight.value = true;
  dragStartY = event.clientY;
  dragStartH = dockHeight.value;
  window.addEventListener('mousemove', onVerticalMove);
  window.addEventListener('mouseup', stopVerticalResize);
  document.body.style.cursor = 'row-resize';
  document.body.style.userSelect = 'none';
}

function onVerticalMove(event: MouseEvent): void {
  if (!draggingHeight.value) return;
  const delta = dragStartY - event.clientY;
  dockHeight.value = Math.round(Math.min(480, Math.max(150, dragStartH + delta)));
}

function stopVerticalResize(): void {
  if (!draggingHeight.value) return;
  draggingHeight.value = false;
  window.removeEventListener('mousemove', onVerticalMove);
  window.removeEventListener('mouseup', stopVerticalResize);
  document.body.style.cursor = '';
  document.body.style.userSelect = '';
}

onBeforeUnmount(() => {
  window.removeEventListener('mousemove', onVerticalMove);
  window.removeEventListener('mouseup', stopVerticalResize);
});
</script>

<template>
  <section class="http-dock" :class="{ open: store.httpLogOpen }">
    <div
      v-if="store.httpLogOpen"
      class="dock-resizer"
      :title="t('workspace.resizeHint')"
      @mousedown="startVerticalResize"
    />

    <!-- Persistent Bottom Bar (always docked at the very bottom) -->
    <div class="dock-bar" @click="toggleDock">
      <div class="dock-bar-left lp-mono">
        <span class="dock-chevron">{{ store.httpLogOpen ? '▼' : '▲' }}</span>
        <span class="lp-section-header dock-title">{{ t('httpLog.title') }}</span>
        <span class="lp-badge">{{ store.httpLogs.length }}</span>
        <span v-if="errorCount > 0" class="lp-badge lp-badge-error">
          {{ t('httpLog.errorsBadge', { count: errorCount }) }}
        </span>
        <span v-if="latestLog && isExtractorLog(latestLog)" class="latest-summary">
          <span class="lp-badge lp-badge-error">{{ t('httpLog.extractorBadge') }}</span>
          <span class="latest-url">{{ latestLog.code }}</span>
        </span>
        <span v-else-if="latestLog" class="latest-summary">
          <span class="lp-badge" :class="statusBadgeClass(latestLog)">
            {{ latestLog.statusCode || 'ERR' }}
          </span>
          <span>{{ latestLog.method }}</span>
          <span class="latest-url">{{ latestLog.resolvedUrl }}</span>
          <span class="muted">· {{ latestLog.latencyMs }}ms</span>
        </span>
      </div>

      <div class="dock-bar-right" @click.stop>
        <button
          v-if="store.httpLogOpen"
          type="button"
          class="lp-btn dock-btn"
          :class="onlyErrors ? 'lp-btn-primary' : ''"
          @click="onlyErrors = !onlyErrors"
        >
          {{ onlyErrors ? t('httpLog.filterErrorsOn') : t('httpLog.filterAll') }}
        </button>
        <button
          v-if="selectedLog && !isExtractorLog(selectedLog)"
          type="button"
          class="lp-btn dock-btn"
          @click="copyCurl"
        >
          {{ copiedKind === 'curl' ? t('portability.copied') : t('httpLog.copyCurl') }}
        </button>
        <button
          v-if="selectedLog"
          type="button"
          class="lp-btn dock-btn"
          @click="copyFullLog"
        >
          {{ copiedKind === 'log' ? t('portability.copied') : t('httpLog.copyLog') }}
        </button>
        <button
          v-if="store.httpLogs.length > 0"
          type="button"
          class="lp-btn dock-btn"
          @click="store.clearHttpLogs()"
        >
          {{ t('httpLog.clear') }}
        </button>
        <button type="button" class="lp-btn dock-btn" @click="toggleDock">
          {{ store.httpLogOpen ? t('httpLog.collapse') : t('httpLog.expand') }}
        </button>
      </div>
    </div>

    <!-- Expandable HTTP Wire & Error Log Body -->
    <div v-if="store.httpLogOpen" class="dock-body" :style="{ height: dockHeight + 'px' }">
      <div v-if="visibleLogs.length === 0" class="dock-empty lp-mono">
        {{ t('httpLog.empty') }}
      </div>

      <div v-else class="dock-split">
        <!-- Left: Request Timeline List -->
        <aside class="log-list">
          <button
            v-for="entry in visibleLogs"
            :key="entry.id"
            type="button"
            class="log-row lp-mono"
            :class="{
              active: selectedLog?.id === entry.id,
              'is-err': isErrorEntry(entry),
            }"
            @click="store.selectedHttpLogId = entry.id"
          >
            <span class="log-time">{{ formatClock(entry.timestamp) }}</span>
            <template v-if="isExtractorLog(entry)">
              <span class="lp-badge lp-badge-error log-status">ERR</span>
              <span class="log-method">{{ t('httpLog.extractorBadge') }}</span>
              <span class="log-name" :title="entry.code">{{ entry.targetApi }}</span>
            </template>
            <template v-else>
              <span class="lp-badge log-status" :class="statusBadgeClass(entry)">{{ entry.statusCode || 'ERR' }}</span>
              <span class="log-method">{{ entry.method }}</span>
              <span class="log-name" :title="entry.resolvedUrl">{{ entry.apiName || entry.resolvedUrl }}</span>
              <span class="log-ms">{{ entry.latencyMs }}ms</span>
            </template>
          </button>
        </aside>

        <!-- Right: Side-by-Side Outbound Request & Real Server Response -->
        <div v-if="selectedLog && isExtractorLog(selectedLog)" class="wire-pane">
          <pre class="wire-pre lp-mono">{{ extractorDetails(selectedLog) }}</pre>
        </div>
        <div v-else-if="selectedLog" class="wire-inspector">
          <!-- Column 1: Exact Outbound HTTP Request -->
          <div class="wire-pane">
            <div class="wire-pane-head lp-mono">
              <span>📤 {{ t('httpLog.sentHeading') }}</span>
              <span class="muted">
                Auth: {{ selectedLog.authType.toUpperCase() }} · {{ formatBytes(selectedLog.requestBytes) }}
              </span>
            </div>

            <div class="wire-url lp-mono">
              <strong>{{ selectedLog.method }}</strong> {{ selectedLog.resolvedUrl }}
            </div>

            <div v-if="selectedLog.warnings && selectedLog.warnings.length > 0" class="warn-box lp-mono">
              <div v-for="(w, i) in selectedLog.warnings" :key="i">⚠ {{ w }}</div>
            </div>

            <div class="wire-sub-label lp-mono">{{ t('httpLog.headersSent') }}</div>
            <pre class="wire-pre lp-mono">{{
              Object.entries(selectedLog.requestHeaders ?? {})
                .map(([k, v]) => `${k}: ${v}`)
                .join('\n') || t('httpLog.noHeaders')
            }}</pre>

            <div class="wire-sub-label lp-mono">{{ t('httpLog.bodySent') }}</div>
            <pre class="wire-pre wire-body-pre lp-mono">{{
              selectedLog.requestBody || t('httpLog.emptyBody')
            }}</pre>
          </div>

          <!-- Column 2: Exact Real Server Response & Errors -->
          <div class="wire-pane">
            <div class="wire-pane-head lp-mono">
              <span>📥 {{ t('httpLog.receivedHeading') }}</span>
              <span class="lp-badge" :class="statusBadgeClass(selectedLog)">
                {{ selectedLog.statusCode ? `${selectedLog.statusCode} ${selectedLog.statusText}` : 'ERROR' }}
                · {{ selectedLog.latencyMs }}ms · {{ formatBytes(selectedLog.responseBytes) }}
              </span>
            </div>

            <div v-if="selectedLog.error" class="err-box lp-mono">
              ✕ {{ selectedLog.error }}
            </div>

            <div v-if="selectedLog.failedAsserts && selectedLog.failedAsserts.length > 0" class="warn-box lp-mono">
              <div v-for="(fa, i) in selectedLog.failedAsserts" :key="i">✕ {{ fa }}</div>
            </div>

            <div class="wire-sub-label lp-mono">{{ t('httpLog.headersReceived') }}</div>
            <pre class="wire-pre lp-mono">{{
              Object.entries(selectedLog.responseHeaders ?? {})
                .map(([k, v]) => `${k}: ${v}`)
                .join('\n') || t('httpLog.noHeaders')
            }}</pre>

            <div class="wire-sub-label lp-mono">{{ t('httpLog.bodyReceived') }}</div>
            <pre class="wire-pre wire-body-pre lp-mono">{{
              selectedLog.responseBody || t('httpLog.emptyBody')
            }}</pre>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.http-dock {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--lp-surface-elevated);
  border-top: 2px solid var(--lp-border);
}

.http-dock.open {
  border-top-color: var(--lp-accent);
}

.dock-resizer {
  height: 5px;
  cursor: row-resize;
  background: transparent;
}

.dock-resizer:hover {
  background: var(--lp-accent-soft);
}

.dock-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 5px 12px;
  background: var(--lp-surface);
  cursor: pointer;
  user-select: none;
  flex-wrap: wrap;
}

.dock-bar-left {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  flex: 1;
  overflow: hidden;
  font-size: 11px;
}

.dock-chevron {
  color: var(--lp-accent);
  font-size: 10px;
}

.dock-title {
  font-size: 11px;
  white-space: nowrap;
}

.latest-summary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow: hidden;
  color: var(--lp-text);
}

.latest-url {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--lp-text-muted);
}

.dock-bar-right {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.dock-btn {
  padding: 3px 8px;
  font-size: 10px;
}

.dock-body {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  overflow: hidden;
}

.dock-empty {
  padding: 20px;
  text-align: center;
  font-size: 11.5px;
  color: var(--lp-text-muted);
}

.dock-split {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 270px 1fr;
  overflow: hidden;
}

@media (max-width: 900px) {
  .dock-split {
    grid-template-columns: 1fr;
    overflow-y: auto;
  }
}

.log-list {
  border-right: 1px solid var(--lp-border);
  background: var(--lp-surface);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 6px;
}

.log-row {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 100%;
  text-align: left;
  padding: 5px 6px;
  border: 1px solid transparent;
  border-radius: 4px;
  background: var(--lp-surface-elevated);
  color: var(--lp-text);
  font-size: 10.5px;
  cursor: pointer;
}

.log-row.is-err {
  border-left: 3px solid var(--lp-error);
}

.log-row.active {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
}

.log-time,
.log-ms,
.muted {
  color: var(--lp-text-muted);
  flex-shrink: 0;
}

.log-status {
  padding: 1px 5px;
  font-size: 9.5px;
  flex-shrink: 0;
}

.log-method {
  font-weight: 800;
  color: var(--lp-accent-muted);
  flex-shrink: 0;
}

.log-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.wire-inspector {
  display: grid;
  grid-template-columns: 1fr 1fr;
  min-height: 0;
  overflow: hidden;
}

@media (max-width: 900px) {
  .wire-inspector {
    grid-template-columns: 1fr;
  }
}

.wire-pane {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px 10px;
  min-height: 0;
  overflow-y: auto;
  border-right: 1px solid var(--lp-border);
}

.wire-pane:last-child {
  border-right: none;
}

.wire-pane-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11px;
  font-weight: 800;
  color: var(--lp-text);
}

.wire-url {
  font-size: 11px;
  padding: 4px 7px;
  border-radius: 3px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  word-break: break-all;
}

.wire-sub-label {
  font-size: 10px;
  font-weight: 700;
  color: var(--lp-accent-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.wire-pre {
  margin: 0;
  padding: 6px 8px;
  border-radius: 4px;
  background: var(--lp-surface-elevated);
  border: 1px solid var(--lp-border);
  color: var(--lp-text);
  font-size: 11px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 110px;
  overflow-y: auto;
}

.wire-body-pre {
  max-height: 180px;
}

.warn-box {
  padding: 6px 8px;
  border-radius: 4px;
  border: 1px solid var(--lp-warning);
  background: rgba(200, 125, 24, 0.12);
  color: var(--lp-warning);
  font-size: 11px;
  font-weight: 700;
}

.err-box {
  padding: 6px 8px;
  border-radius: 4px;
  border: 1px solid var(--lp-error);
  background: rgba(214, 54, 92, 0.12);
  color: var(--lp-error);
  font-size: 11px;
  font-weight: 700;
}
</style>
