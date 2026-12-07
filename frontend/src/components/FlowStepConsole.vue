<script setup lang="ts">
import { renderPayload } from '@/services/httpPayload';
import { computed, onMounted, ref, watch } from 'vue';
import type { ExecutionRecord, FlowStepTrace, HTTPWireLog } from '@/models/workspace';
import { wailsBridge } from '@/services/wailsBridge';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{ step: FlowStepTrace }>();
const emit = defineEmits<{ close: [] }>();
const store = useWorkspaceStore();
const { t } = useI18n();
const record = ref<ExecutionRecord | null>(null);
const loadFailed = ref(false);
const loading = ref(false);
const closeButton = ref<HTMLButtonElement | null>(null);
onMounted(() => closeButton.value?.focus());
const wire = computed(() => store.httpLogs.find((entry): entry is HTTPWireLog =>
  !('kind' in entry) && entry.id === props.step.executionId));
const details = computed(() => wire.value ?? record.value);
const formatHeaders = (headers?: Record<string, string>) =>
  Object.entries(headers ?? {}).map(([key, value]) => `${key}: ${value}`).join('\n');

watch(() => props.step.executionId, async (id, _, onCleanup) => {
  record.value = null;
  loadFailed.value = false;
  loading.value = false;
  if (!id || wire.value) return;
  let current = true;
  onCleanup(() => { current = false; });
  loading.value = true;
  try {
    const result = JSON.parse(await wailsBridge.exportRunJSON(id)) as { run: ExecutionRecord };
    if (current && result.run?.id === id) record.value = result.run;
  } catch {
    if (current) loadFailed.value = true;
  } finally {
    if (current) loading.value = false;
  }
}, { immediate: true });

function openHttpConsole(): void {
  if (!wire.value) return;
  store.focusHttpLog(wire.value.id);
  emit('close');
}
</script>

<template>
  <Teleport to="body">
    <div class="lp-modal-backdrop" @click.self="emit('close')" @keydown.esc.stop="emit('close')">
      <section class="lp-modal step-console" role="dialog" aria-modal="true" aria-labelledby="step-console-title">
        <header class="console-head">
          <div>
            <div id="step-console-title" class="lp-section-header">{{ step.label }}</div>
            <span class="lp-mono console-muted">{{ step.apiId }}</span>
          </div>
          <div class="console-head">
            <button v-if="wire" type="button" class="lp-btn" @click="openHttpConsole">{{ t('flows.openHttpConsole') }}</button>
            <button ref="closeButton" type="button" class="lp-btn" @click="emit('close')">{{ t('tabs.close') }}</button>
          </div>
        </header>
        <p v-if="step.error" class="lp-badge lp-badge-error console-error" role="status">{{ step.error }}</p>
        <p v-if="step.branchAction" class="lp-mono">{{ t('flows.branchTaken', { action: step.branchAction }) }}</p>
        <div
          v-if="step.extractedVariables && Object.keys(step.extractedVariables).length > 0"
          class="console-vars lp-mono"
        >
          <span class="lp-label">
            {{ step.blockType === 'pool_update' ? t('flows.poolStepAppliedTitle') : t('flows.blockExtractors') }}
          </span>
          <div class="console-var-chips">
            <span
              v-for="(val, key) in step.extractedVariables"
              :key="key"
              class="lp-badge lp-badge-success"
            >
              {{ key }} = {{ val }}
            </span>
          </div>
        </div>
        <ul v-if="wire?.warnings?.length || wire?.failedAsserts?.length" class="console-diagnostics lp-mono">
          <li v-for="(warning, index) in [...(wire?.warnings ?? []), ...(wire?.failedAsserts ?? [])]" :key="index">{{ warning }}</li>
        </ul>
        <div v-if="details" class="console-panes">
          <article>
            <h3 class="lp-label">{{ t('httpLog.sentHeading') }}</h3>
            <p class="lp-mono console-url">{{ details.method }} {{ details.resolvedUrl }}</p>
            <pre v-if="formatHeaders(details.requestHeaders)" class="lp-mono console-pre">{{ formatHeaders(details.requestHeaders) }}</pre>
            <pre v-if="details.requestBody" class="lp-mono console-pre" v-html="renderPayload(details.requestBody)" />
            <pre v-else class="lp-mono console-pre">{{ t('httpLog.emptyBody') }}</pre>
          </article>
          <article>
            <h3 class="lp-label">{{ t('httpLog.receivedHeading') }} · {{ details.statusCode || 'ERR' }}</h3>
            <p v-if="details.error" class="console-error">{{ details.error }}</p>
            <pre v-if="formatHeaders(details.responseHeaders)" class="lp-mono console-pre">{{ formatHeaders(details.responseHeaders) }}</pre>
            <pre v-if="details.responseBody" class="lp-mono console-pre" v-html="renderPayload(details.responseBody)" />
            <pre v-else class="lp-mono console-pre">{{ t('httpLog.emptyBody') }}</pre>
          </article>
        </div>
        <p v-else class="lp-mono console-muted">
          {{ t(loading ? 'status.loading' : loadFailed ? 'flows.stepHistoryUnavailable' : 'flows.stepNoHttp') }}
        </p>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.step-console { max-width: 1080px; }
.console-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
.console-muted { color: var(--lp-text-muted); font-size: 11px; }
.console-error { white-space: normal; overflow-wrap: anywhere; }
.console-vars { display: flex; flex-direction: column; gap: 5px; padding: 8px; border: 1px solid var(--lp-border); border-radius: var(--lp-radius-sm); background: var(--lp-canvas); }
.console-var-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.console-diagnostics { padding-left: 20px; color: var(--lp-warning); }
.console-panes { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.console-panes article { min-width: 0; }
.console-pre { white-space: pre-wrap; overflow-wrap: anywhere; background: var(--lp-canvas); border: 1px solid var(--lp-border); padding: 8px; max-height: 38vh; overflow: auto; }
.console-url { overflow-wrap: anywhere; }
@media (max-width: 740px) { .console-panes { grid-template-columns: 1fr; } }
</style>
