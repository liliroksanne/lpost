<!--
  API Analytics Dashboard View displaying latency KPIs, pass/error breakdown, SVG response time trend, and per-API reliability table.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import ApiCombobox from '@/components/ApiCombobox.vue';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';
import { computed, onMounted, ref, watch } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const filterApiId = ref('');

const stats = computed(() => store.dashboardAnalytics);

// refresh reloads project analytics from SQLite execution_history.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function refresh(): Promise<void> {
  midiSound.play('click');
  await store.loadDashboardAnalytics(filterApiId.value);
}

// openEndpoint jumps straight to the APIS workspace with apiId selected.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function openEndpoint(apiId: string): Promise<void> {
  if (!apiId) return;
  await store.selectApi(apiId);
  await store.setActiveSection('apis');
}

const latencyPolyline = computed(() => {
  const pts = stats.value?.recentPoints ?? [];
  if (pts.length === 0) return '';
  const maxLat = Math.max(10, ...pts.map((p) => p.latencyMs));
  const w = 520;
  const h = 130;
  const pad = 12;
  if (pts.length === 1) {
    const y = h - pad - (pts[0].latencyMs / maxLat) * (h - pad * 2);
    return `${pad},${y.toFixed(1)} ${w - pad},${y.toFixed(1)}`;
  }
  return pts
    .map((p, idx) => {
      const x = pad + (idx / (pts.length - 1)) * (w - pad * 2);
      const y = h - pad - (p.latencyMs / maxLat) * (h - pad * 2);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');
});

const latencyDots = computed(() => {
  const pts = stats.value?.recentPoints ?? [];
  if (pts.length === 0) return [];
  const maxLat = Math.max(10, ...pts.map((p) => p.latencyMs));
  const w = 520;
  const h = 130;
  const pad = 12;
  return pts.map((p, idx) => {
    const x = pts.length === 1 ? w / 2 : pad + (idx / (pts.length - 1)) * (w - pad * 2);
    const y = h - pad - (p.latencyMs / maxLat) * (h - pad * 2);
    return {
      x: x.toFixed(1),
      y: y.toFixed(1),
      approved: p.approved,
      label: `${p.method} ${p.apiName}: ${p.latencyMs}ms (HTTP ${p.statusCode || 'ERR'})`,
    };
  });
});

const statusBars = computed(() => {
  const groups = stats.value?.statusGroups ?? {};
  const total = Math.max(1, stats.value?.totalRuns ?? 0);
  const defs = [
    { key: '2xx', label: '2xx OK', cls: 'bar-ok' },
    { key: '3xx', label: '3xx Redirect', cls: 'bar-info' },
    { key: '4xx', label: '4xx Client Err', cls: 'bar-warn' },
    { key: '5xx', label: '5xx Server Err', cls: 'bar-err' },
    { key: 'network', label: 'Network / Timeout', cls: 'bar-err' },
  ];
  return defs.map((d) => {
    const count = groups[d.key] ?? 0;
    const pct = Math.round((count / total) * 100);
    return { ...d, count, pct };
  });
});

watch(
  () => store.activeProject?.id,
  () => {
    filterApiId.value = '';
    void store.loadDashboardAnalytics('');
  },
);

onMounted(() => {
  void store.loadDashboardAnalytics(filterApiId.value);
});
</script>

<template>
  <section class="dash-wrap">
    <SectionGuideBanner section-key="dashboard" />
    <div class="dash-header lp-card">
      <span class="lp-section-header">{{ t('dash.title') }}</span>
      <div class="dash-controls">
        <label class="lp-label filter-lbl">{{ t('dash.filterLabel') }}</label>
        <ApiCombobox
          v-model="filterApiId"
          :apis="store.apiSummaries"
          :label="t('dash.filterLabel')"
          :empty-label="t('dash.allApis')"
          class="api-filter"
          @update:model-value="refresh"
        />
        <button class="lp-btn lp-btn-primary" :disabled="store.loadingAnalytics" @click="refresh">
          {{ t('dash.refresh') }}
        </button>
      </div>
    </div>

    <div v-if="!stats || stats.totalRuns === 0" class="lp-card empty-dash lp-mono">
      {{ t('dash.empty') }}
    </div>

    <div v-else class="dash-scroll">
      <!-- KPI Row -->
      <div class="kpi-grid">
        <div class="lp-card kpi-card">
          <span class="lp-label">{{ t('dash.totalRuns') }}</span>
          <strong class="kpi-val lp-mono">{{ stats.totalRuns }}</strong>
        </div>
        <div class="lp-card kpi-card kpi-ok">
          <span class="lp-label">{{ t('dash.approved') }}</span>
          <strong class="kpi-val lp-mono">{{ stats.approvedRuns }}</strong>
        </div>
        <div class="lp-card kpi-card kpi-err">
          <span class="lp-label">{{ t('dash.errors') }}</span>
          <strong class="kpi-val lp-mono">{{ stats.errorRuns }}</strong>
        </div>
        <div class="lp-card kpi-card">
          <span class="lp-label">{{ t('dash.successRate') }}</span>
          <strong class="kpi-val lp-mono" :class="stats.successRatePct >= 90 ? 'txt-ok' : 'txt-warn'">
            {{ stats.successRatePct }}%
          </strong>
        </div>
        <div class="lp-card kpi-card">
          <span class="lp-label">{{ t('dash.avgLatency') }}</span>
          <strong class="kpi-val lp-mono">{{ stats.avgLatencyMs }} ms</strong>
        </div>
        <div class="lp-card kpi-card">
          <span class="lp-label">{{ t('dash.p95Latency') }}</span>
          <strong class="kpi-val lp-mono">{{ stats.p95LatencyMs }} ms</strong>
          <span class="kpi-sub lp-mono">{{ t('dash.minMaxLatency') }}: {{ stats.minLatencyMs }} / {{ stats.maxLatencyMs }} ms</span>
        </div>
      </div>

      <!-- Charts Row -->
      <div class="charts-grid">
        <div class="lp-card chart-card">
          <span class="lp-label">{{ t('dash.trendTitle', { count: stats.recentPoints.length }) }}</span>
          <svg class="trend-svg" viewBox="0 0 520 130" preserveAspectRatio="none">
            <line x1="12" y1="118" x2="508" y2="118" stroke="var(--lp-border)" stroke-width="1" />
            <line x1="12" y1="65" x2="508" y2="65" stroke="var(--lp-border)" stroke-dasharray="3 3" stroke-width="1" />
            <polyline
              fill="none"
              stroke="var(--lp-accent)"
              stroke-width="2.2"
              :points="latencyPolyline"
            />
            <circle
              v-for="(pt, idx) in latencyDots"
              :key="idx"
              :cx="pt.x"
              :cy="pt.y"
              r="3.2"
              :fill="pt.approved ? 'var(--lp-success)' : 'var(--lp-error)'"
            >
              <title>{{ pt.label }}</title>
            </circle>
          </svg>
        </div>

        <div class="lp-card chart-card">
          <span class="lp-label">{{ t('dash.statusDistTitle') }}</span>
          <div class="status-bars">
            <div v-for="b in statusBars" :key="b.key" class="bar-row">
              <span class="bar-lbl lp-mono">{{ b.label }}</span>
              <div class="bar-track">
                <div class="bar-fill" :class="b.cls" :style="{ width: b.pct + '%' }" />
              </div>
              <span class="bar-val lp-mono">{{ b.count }} ({{ b.pct }}%)</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Per-API Breakdown Table -->
      <div class="lp-card table-card">
        <span class="lp-label">{{ t('dash.tableTitle') }}</span>
        <table class="stat-table lp-mono">
          <thead>
            <tr>
              <th>{{ t('dash.colApi') }}</th>
              <th>{{ t('dash.colRuns') }}</th>
              <th>{{ t('dash.colOk') }}</th>
              <th>{{ t('dash.colErr') }}</th>
              <th>{{ t('dash.colRate') }}</th>
              <th>{{ t('dash.colAvg') }}</th>
              <th>{{ t('dash.colMax') }}</th>
              <th>{{ t('dash.colLast') }}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ep in stats.perApi" :key="ep.apiId || ep.apiName">
              <td class="ep-name">
                <span class="m-pill">{{ ep.method }}</span>
                <span>{{ ep.apiName || ep.apiId }}</span>
              </td>
              <td>{{ ep.totalRuns }}</td>
              <td class="txt-ok">{{ ep.approvedRuns }}</td>
              <td :class="ep.errorRuns > 0 ? 'txt-err' : ''">{{ ep.errorRuns }}</td>
              <td>
                <div class="rate-cell">
                  <div class="mini-track">
                    <div class="mini-fill" :style="{ width: ep.successRatePct + '%' }" />
                  </div>
                  <span>{{ ep.successRatePct }}%</span>
                </div>
              </td>
              <td>{{ ep.avgLatencyMs }}</td>
              <td>{{ ep.maxLatencyMs }}</td>
              <td>{{ ep.lastStatusCode || 'ERR' }}</td>
              <td>
                <button
                  v-if="ep.apiId"
                  type="button"
                  class="lp-btn mini-btn"
                  @click="openEndpoint(ep.apiId)"
                >
                  {{ t('dash.openApi') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<style scoped>
.dash-wrap {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.dash-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
  flex-wrap: wrap;
}

.dash-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-lbl {
  margin: 0;
}

.api-filter {
  width: 240px;
  padding: 5px 8px;
  font-size: 12px;
}

.empty-dash {
  padding: 36px 20px;
  text-align: center;
  color: var(--lp-text-muted);
  font-size: 13px;
}

.dash-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-right: 2px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 8px;
}

@media (max-width: 1100px) {
  .kpi-grid {
    grid-template-columns: repeat(3, 1fr);
  }
}

@media (max-width: 640px) {
  .kpi-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .api-filter {
    width: 100%;
  }
  .table-card {
    overflow-x: auto;
  }
}

.kpi-card {
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.kpi-ok {
  border-color: rgba(31, 138, 91, 0.45);
}

.kpi-err {
  border-color: rgba(214, 54, 92, 0.45);
}

.kpi-val {
  font-size: 20px;
  color: var(--lp-text);
}

.kpi-sub {
  font-size: 10px;
  color: var(--lp-text-muted);
}

.charts-grid {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 10px;
}

@media (max-width: 980px) {
  .charts-grid {
    grid-template-columns: 1fr;
  }
}

.chart-card {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.trend-svg {
  width: 100%;
  height: 140px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: 4px;
}

.status-bars {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.bar-row {
  display: grid;
  grid-template-columns: 126px 1fr 78px;
  align-items: center;
  gap: 8px;
  font-size: 11px;
}

.bar-track {
  height: 10px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: 999px;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  transition: width 0.2s ease;
}

.bar-ok {
  background: var(--lp-success);
}

.bar-info {
  background: var(--lp-accent);
}

.bar-warn {
  background: var(--lp-warning);
}

.bar-err {
  background: var(--lp-error);
}

.bar-val {
  text-align: right;
  color: var(--lp-text-muted);
}

.table-card {
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.stat-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11.5px;
}

.stat-table th,
.stat-table td {
  text-align: left;
  padding: 7px 8px;
  border-bottom: 1px solid var(--lp-border);
}

.stat-table th {
  font-size: 10px;
  color: var(--lp-text-muted);
  letter-spacing: 0.06em;
}

.ep-name {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 700;
}

.m-pill {
  font-size: 9.5px;
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--lp-accent-soft);
  color: var(--lp-accent-muted);
}

.rate-cell {
  display: flex;
  align-items: center;
  gap: 6px;
}

.mini-track {
  width: 54px;
  height: 7px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: 999px;
  overflow: hidden;
}

.mini-fill {
  height: 100%;
  background: var(--lp-success);
}

.txt-ok {
  color: var(--lp-success);
  font-weight: 700;
}

.txt-warn {
  color: var(--lp-warning);
  font-weight: 700;
}

.txt-err {
  color: var(--lp-error);
  font-weight: 700;
}

.mini-btn {
  padding: 3px 8px;
  font-size: 10px;
}
</style>
