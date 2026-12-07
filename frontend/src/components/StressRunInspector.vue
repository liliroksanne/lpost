<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { FlowStepTrace, StressExchange, StressRunResult, StressRunSummary } from '@/models/workspace';
import { renderPayload } from '@/services/httpPayload';
import { analyzeStress, rateStress, ratingBadgeClass } from '@/services/stressAnalysis';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import FlowStepConsole from '@/components/FlowStepConsole.vue';

const props = defineProps<{ projectId: string; profileId: string; latest: StressRunResult | null;
  view: 'charts' | 'history' | 'results'; goalMs: number }>();
const emit = defineEmits<{ report: [result: StressRunResult | null]; showCharts: []; goal: [value: number] }>();
const { t } = useI18n();
const history = ref<StressRunSummary[]>([]);
const historyPage = ref(0);
const selectedId = ref('');
const report = ref<StressRunResult | null>(null);
const exchanges = ref<StressExchange[]>([]);
const page = ref(0);
const inspector = ref<FlowStepTrace | null>(null);
const failed = ref('');
const dataLoading = ref(false);

watch(() => [props.projectId, props.profileId, props.latest?.runId], () => {
  selectedId.value = props.latest?.profileId === props.profileId && props.latest.projectId === props.projectId ? props.latest.runId : '';
  historyPage.value = 0;
});

watch([() => props.projectId, () => props.profileId, () => props.latest?.runId, historyPage],
  async ([projectId, profileId, _, pg], __, onCleanup) => {
    history.value = [];
    let current = true;
    onCleanup(() => { current = false; });
    if (!projectId || !profileId) return;
    try {
      const result = await wailsBridge.listStressRuns(projectId, profileId, pg * 30);
      if (!current) return;
      history.value = result ?? [];
      if (!selectedId.value) selectedId.value = history.value[0]?.runId ?? '';
    } catch (error) {
      if (current) failed.value = error instanceof Error ? error.message : String(error);
    }
  }, { immediate: true });

watch([() => props.projectId, selectedId], async ([projectId, id], _, onCleanup) => {
  let current = true;
  onCleanup(() => { current = false; });
  failed.value = '';
  report.value = null;
  page.value = 0;
  emit('report', null);
  if (!id || !projectId) return;
  try {
    const result = props.latest?.runId === id ? props.latest : await wailsBridge.getStressRun(projectId, id);
    if (!current) return;
    report.value = result;
    emit('report', result);
  } catch (error) {
    if (current) failed.value = error instanceof Error ? error.message : String(error);
  }
});

watch([() => props.projectId, () => report.value?.runId, page, () => props.view],
  async ([projectId, id, pg, view], _, onCleanup) => {
  let current = true;
  onCleanup(() => { current = false; });
  exchanges.value = [];
  dataLoading.value = Boolean(id) && view === 'results';
  if (!id || view !== 'results') return;
  try {
    const result = await wailsBridge.listStressExchanges(projectId, id, pg * 25);
    if (current) exchanges.value = result ?? [];
  } catch (error) {
    if (current) failed.value = error instanceof Error ? error.message : String(error);
  } finally {
    if (current) dataLoading.value = false;
  }
});

const analysis = computed(() => report.value ? analyzeStress(report.value) : null);
const rating = computed(() => report.value ? rateStress(report.value, props.goalMs) : null);
const when = (time: string) => new Date(time).toLocaleString();

function openHistoryRun(id: string): void {
  selectedId.value = id;
  emit('showCharts');
}
const bytes = (n?: number | null) => n == null ? '—' :
  n >= 1024 ** 3 ? (n / 1024 ** 3).toFixed(2) + ' GiB' : (n / 1024 ** 2).toFixed(2) + ' MiB';

function inspectExchange(row: StressExchange): void {
  inspector.value = { blockId: row.executionId, executionId: row.executionId, blockType: 'api',
    status: row.status >= 200 && row.status < 400 ? 'passed' : 'failed',
    label: row.method + ' ' + row.url, httpStatus: row.status, latencyMs: row.latencyMs };
}
</script>

<template>
  <section v-if="view !== 'charts' || failed" class="sub-card lp-card-muted stress-run-detail">
    <div v-if="view === 'history'" class="bar-top">
      <span class="lp-label">{{ t('stress.savedRuns') }}</span>
      <div class="pager">
        <button type="button" class="lp-btn tiny-btn" :disabled="historyPage === 0" @click="historyPage--">‹</button>
        <button type="button" class="lp-btn tiny-btn" :disabled="history.length < 30" @click="historyPage++">›</button>
      </div>
    </div>
    <div v-if="view === 'history'" class="saved-list">
      <button v-for="item in history" :key="item.runId" type="button" class="lp-btn saved-row"
        :class="{ 'lp-btn-selected': selectedId === item.runId }" @click="openHistoryRun(item.runId)">
        <strong>{{ when(item.executedAt) }}</strong>
        <span class="lp-mono">{{ t('stress.historyCounts', { done: item.completed, errors: item.errors }) }}</span>
      </button>
      <span v-if="!history.length && !failed" class="muted lp-mono">{{ t('stress.noSavedRuns') }}</span>
    </div>
    <p v-if="failed" class="lp-badge lp-badge-error" role="alert">{{ failed }}</p>

    <template v-if="view === 'results' && report && analysis">
      <div class="rating-card">
        <div class="bar-top">
          <span class="lp-label">{{ t('stress.ratingTitle') }}</span>
          <span v-if="rating" class="lp-badge" :class="ratingBadgeClass(rating.grade)">
            {{ t('stress.rating.' + rating.grade) }} · {{ rating.score }}/100
          </span>
        </div>
        <label class="rating-goal">
          <span>{{ t('stress.goalP95') }}</span>
          <input type="number" min="1" step="50" :value="goalMs" class="lp-input"
            @change="emit('goal', Number(($event.target as HTMLInputElement).value))" />
        </label>
        <template v-if="rating">
          <p><strong>{{ t('stress.ratingDetail.' + rating.detailKey, rating.detailParams) }}</strong></p>
          <p v-if="rating.localSaturated" class="lp-badge lp-badge-warning">{{ t('stress.ratingLocalSat') }}</p>
          <small>{{ t('stress.ratingEvidence', { errors: rating.errorRate.toFixed(1), latency: report.p95LatencyMs }) }}</small>
          <small v-if="rating.provisional">{{ t('stress.ratingProvisional') }}</small>
        </template>
        <p v-else class="muted">{{ t('stress.ratingUnavailable') }}</p>
      </div>
      <div class="stress-analysis">
        <span class="lp-label">{{ t('stress.localResources') }}</span>
        <div class="stress-resource-grid lp-mono">
          <span>{{ t('stress.cpuPeak') }} · {{ analysis.peakCPU == null ? '—' : analysis.peakCPU.toFixed(1) + '%' }}</span>
          <span>{{ t('stress.ramPeak') }} · {{ bytes(analysis.peakRam) }} / {{ bytes(analysis.ramTotal) }}</span>
          <span>{{ t('stress.networkReceived') }} · {{ bytes(analysis.received) }}</span>
          <span>{{ t('stress.networkSent') }} · {{ bytes(analysis.sent) }}</span>
        </div>
        <small class="muted">{{ t('stress.localScope') }}</small>
        <p v-if="analysis.localPressure" class="lp-badge lp-badge-warning">{{ t('stress.localPressure') }}</p>
        <p v-if="analysis.remoteHTTP" class="lp-badge lp-badge-warning">{{ t('stress.remoteEvidence', { count: analysis.remoteHTTP }) }}</p>
        <p v-if="report.errorCount && !analysis.remoteHTTP && !analysis.localPressure" class="muted">{{ t('stress.unattributed') }}</p>

        <div class="capacity">
          <span class="lp-label">{{ t('stress.capacity') }}</span>
          <span>{{ t('stress.observedLoad', { peak: report.peakInFlight ?? '—', average: report.rps }) }}</span>
          <strong v-if="analysis.sustainedRPS !== null">
            {{ t('stress.sustainedLoad', { rps: analysis.sustainedRPS, concurrent: analysis.sustainedConcurrency ?? 0 }) }}
          </strong>
          <small v-else class="muted">{{ t('stress.insufficientStable') }}</small>
          <small class="muted">{{ t('stress.capacityScope') }}</small>
        </div>
      </div>

      <div class="bar-top">
        <span class="lp-label">{{ t('stress.exchanges') }}</span>
        <div class="pager">
          <button type="button" class="lp-btn tiny-btn" :disabled="page === 0" @click="page--">‹</button>
          <span class="lp-mono">{{ page + 1 }}</span>
          <button type="button" class="lp-btn tiny-btn" :disabled="exchanges.length < 25" @click="page++">›</button>
        </div>
      </div>
      <div v-if="exchanges.length" class="exchange-overflow">
        <table class="exchange-table">
          <thead><tr><th>HTTP</th><th>Request</th><th>Response</th></tr></thead>
          <tbody>
            <tr v-for="row in exchanges" :key="row.executionId" tabindex="0" role="row"
              @click="inspectExchange(row)" @keydown.enter.prevent="inspectExchange(row)">
              <td class="lp-mono">
                <strong>{{ row.status || 'ERR' }}</strong><br />
                {{ row.method }} · {{ row.latencyMs }} ms
                <div>#{{ row.iteration }}.{{ row.step }}</div>
              </td>
              <td><pre v-html="renderPayload(row.requestPreview)" /></td>
              <td><pre v-html="renderPayload(row.responsePreview)" /></td>
            </tr>
          </tbody>
        </table>
      </div>
      <span v-else class="muted lp-mono">{{ t(dataLoading ? 'status.loading' : 'flows.stepNoHttp') }}</span>
    </template>
    <p v-if="view === 'results' && !report && !failed" class="muted lp-mono">{{ t('stress.metricsEmpty') }}</p>
    <FlowStepConsole v-if="inspector" :step="inspector" @close="inspector = null" />
  </section>
</template>

<style scoped>
.saved-list { display: grid; gap: 5px; }
.saved-row { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 7px; text-align: left; }
.rating-card { display: grid; gap: 5px; border: 1px solid var(--lp-border); border-radius: var(--lp-radius-sm); padding: 8px; font-size: 11px; }
.rating-card p { margin: 0; }
.rating-goal { display: flex; align-items: center; gap: 6px; }
.rating-goal .lp-input { width: 90px; padding: 5px; }

.stress-run-detail { display: grid; gap: 8px; }
.bar-top, .pager { display: flex; align-items: center; justify-content: space-between; gap: 5px; }
.stress-analysis, .capacity { display: grid; gap: 5px; font-size: 11px; }
.capacity { border-top: 1px solid var(--lp-border); padding-top: 7px; }
.stress-resource-grid { display: flex; flex-wrap: wrap; gap: 4px 12px; }
.muted { color: var(--lp-text-muted); }
.exchange-overflow { overflow: auto; }
.exchange-table { width: 100%; border-collapse: collapse; table-layout: fixed; text-align: left; font-size: 10.5px; }
.exchange-table th:first-child { width: 93px; }
.exchange-table th, .exchange-table td { border-bottom: 1px solid var(--lp-border); padding: 5px; vertical-align: top; }
.exchange-table tbody tr { cursor: pointer; }
.exchange-table tbody tr:hover, .exchange-table tbody tr:focus-visible { background: var(--lp-accent-soft); }
.exchange-table pre { white-space: pre-wrap; overflow-wrap: anywhere; max-height: 56px; overflow: hidden; margin: 0; }
</style>
