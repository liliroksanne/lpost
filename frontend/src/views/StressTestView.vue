<!--
  Phase 4 Concurrent Load & Stress Testing View focused on QA Flows with Isolated Per-VU Pool Propagation Blocks and Real-Time SVG Metrics Charts.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import StressTimeChart from '@/components/StressTimeChart.vue';
import { rateStress } from '@/services/stressAnalysis';
import StressRunInspector from '@/components/StressRunInspector.vue';
import PoolUpdatesEditor from '@/components/PoolUpdatesEditor.vue';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { PoolUpdateEntry, StressProfileSummary, StressRunResult } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';

const store = useWorkspaceStore();
const { t } = useI18n();

const creating = ref(false);
const newName = ref('');
const copiedReport = ref(false);
const exportingExcel = ref(false);
const expandMetrics = ref(false);

// Live elapsed stopwatch ("relojito") tracking how long the current stress test has been running.
const liveElapsedMs = ref(0);
let stopwatchTimer: ReturnType<typeof setInterval> | null = null;
let stopwatchStartedAt = 0;

function stopStopwatch(): void {
  if (stopwatchTimer) {
    clearInterval(stopwatchTimer);
    stopwatchTimer = null;
  }
}

watch(
  () => store.executingStress,
  (running) => {
    if (running) {
      stopwatchStartedAt = Date.now();
      liveElapsedMs.value = 0;
      stopStopwatch();
      stopwatchTimer = setInterval(() => {
        liveElapsedMs.value = Date.now() - stopwatchStartedAt;
      }, 100);
    } else {
      stopStopwatch();
      if (store.lastStressResult?.elapsedMs) {
        liveElapsedMs.value = store.lastStressResult.elapsedMs;
      }
    }
  },
  { immediate: true },
);

onBeforeUnmount(stopStopwatch);

function formatElapsedClock(ms: number): string {
  const safe = Math.max(0, Math.floor(ms || 0));
  const totalSec = Math.floor(safe / 1000);
  const tenths = Math.floor((safe % 1000) / 100);
  const hrs = Math.floor(totalSec / 3600);
  const mins = Math.floor((totalSec % 3600) / 60);
  const secs = totalSec % 60;
  const mm = String(mins).padStart(2, '0');
  const ss = String(secs).padStart(2, '0');
  if (hrs > 0) {
    return `${String(hrs).padStart(2, '0')}:${mm}:${ss}`;
  }
  return `${mm}:${ss}.${tenths}`;
}

const clockDisplay = computed<string>(() => {
  if (store.executingStress) {
    return formatElapsedClock(Math.max(liveElapsedMs.value, store.liveStressTick?.elapsedMs ?? 0));
  }
  if (displayedReport.value?.elapsedMs) {
    return formatElapsedClock(displayedReport.value.elapsedMs);
  }
  return '00:00.0';
});
const stressTabs = ['charts', 'results', 'history'] as const;
type StressTab = typeof stressTabs[number];
const stressTab = ref<StressTab>('charts');
const goalMs = ref(500);
function updateGoal(value: number): void {
  goalMs.value = Number.isFinite(value) && value > 0 ? Math.min(600000, value) : 500;
}
function moveStressTab(event: KeyboardEvent, current: StressTab): void {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
  event.preventDefault();
  const index = stressTabs.indexOf(current);
  const next = event.key === 'Home' ? 0 : event.key === 'End' ? stressTabs.length - 1 :
    (index + (event.key === 'ArrowRight' ? 1 : -1) + stressTabs.length) % stressTabs.length;
  stressTab.value = stressTabs[next];
  document.getElementById('stress-tab-' + stressTab.value)?.focus();
}

const historyReport = ref<StressRunResult | null>(null);
watch(() => [store.activeProject?.id, store.activeStress?.id, store.executingStress], () => {
  historyReport.value = null;
});
// Keep active stress profiles aligned to QA Flow targets cleanly.
watch(
  () => store.activeStress,
  (profile) => {
    if (!profile) return;
    if (!profile.poolUpdates) profile.poolUpdates = [];
    if (profile.targetType !== 'flow') {
      profile.targetType = 'flow';
      if (!store.flowSummaries.some((f) => f.id === profile.targetId)) {
        profile.targetId = '';
      }
    }
  },
  { immediate: true },
);

const currentReport = computed(() => store.lastStressResult?.profileId === store.activeStress?.id &&
  store.lastStressResult?.projectId === store.activeProject?.id ? store.lastStressResult : null);
const displayedReport = computed(() => historyReport.value ?? currentReport.value);
const activeMetrics = computed(() => store.executingStress ? store.liveStressTick : displayedReport.value);
const timeline = computed(() => store.executingStress ? store.liveStressTimeline : displayedReport.value?.timeline ?? []);
const rating = computed(() => displayedReport.value && !store.executingStress ? rateStress(displayedReport.value, goalMs.value) : null);

// activeConcurrencyDisplay shows live in-flight count while running or peak concurrent operations on a finished report.
const activeConcurrencyDisplay = computed<string>(() => {
  const configured = store.activeStress?.concurrency ?? displayedReport.value?.concurrency ?? 0;
  if (store.executingStress && store.liveStressTick) {
    return `${store.liveStressTick.inFlight ?? 0} / ${configured}`;
  }
  if (displayedReport.value) {
    const peak = displayedReport.value.peakInFlight ?? 0;
    return `${peak} / ${displayedReport.value.concurrency || configured}`;
  }
  return `0 / ${configured}`;
});

// effectiveStressVariant resolves the active variant context for Target QA Flow selection.
const effectiveStressVariant = computed<string>(() => {
  const sv = (store.activeStress?.variant ?? '').trim();
  if (sv) return sv;
  if (store.activeVariantId && store.activeVariantId !== '__general__') return store.activeVariantId;
  return '';
});

const variantScopedFlows = computed(() => {
  const v = effectiveStressVariant.value;
  if (!v) return store.flowSummaries;
  return store.flowSummaries.filter((f) => (f.variant ?? '').trim() === v);
});

const otherVariantFlows = computed(() => {
  const v = effectiveStressVariant.value;
  if (!v) return [];
  return store.flowSummaries.filter((f) => (f.variant ?? '').trim() !== v);
});

const chartDuration = computed(() => timeline.value.at(-1)?.elapsedMs ?? 0);
const chartStart = computed(() => {
  const first = timeline.value[0]?.elapsedMs ?? 0;
  return store.executingStress && first > 2000 ? first : 0;
});
const completedPoints = computed(() =>
  timeline.value.map((tick) => ({ time: tick.elapsedMs, value: tick.completed })),
);
const inFlightPoints = computed(() =>
  timeline.value.map((tick) => ({ time: tick.elapsedMs, value: tick.inFlight ?? 0 })),
);
const inFlightCeiling = computed(() =>
  Math.max(1, store.activeStress?.concurrency ?? 1, ...timeline.value.map((tick) => tick.inFlight ?? 0)),
);
const cpuPoints = computed(() => timeline.value.flatMap((tick) =>
  tick.local?.cpuPercent === undefined ? [] : [{ time: tick.elapsedMs, value: tick.local.cpuPercent }]));
const ramPoints = computed(() => timeline.value.flatMap((tick) =>
  tick.local?.ramUsedBytes === undefined ? [] : [{ time: tick.elapsedMs, value: tick.local.ramUsedBytes / 1024 ** 3 }]));
const ramCapacity = computed(() => Math.max(1, ...timeline.value.map((tick) => (tick.local?.ramTotalBytes ?? 0) / 1024 ** 3)));
const latencyPoints = computed(() => timeline.value.filter((tick) => tick.completed > 0)
  .map((tick) => ({ time: tick.elapsedMs, value: tick.p95LatencyMs })));
const rpsPoints = computed(() => timeline.value.flatMap((tick, index, ticks) => {
  const prev = ticks[index - 1];
  if (!prev && chartStart.value > 0) return [];
  const elapsed = tick.elapsedMs - (prev?.elapsedMs ?? 0);
  return elapsed > 0 ? [{ time: tick.elapsedMs, value: (tick.completed - (prev?.completed ?? 0)) * 1000 / elapsed }] : [];
}));

// submitCreate validates name and creates a new QA-flow stress profile.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitCreate(): Promise<void> {
  const name = newName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingStressName'));
    return;
  }
  try {
    const firstFlowId = variantScopedFlows.value[0]?.id ?? store.flowSummaries[0]?.id ?? '';
    await store.createStressProfile(name, 'flow', firstFlowId);
    newName.value = '';
    creating.value = false;
  } catch (err) {
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  }
}

// confirmDelete prompts for confirmation before deleting a stress profile.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDelete(prof: StressProfileSummary): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteStress', { name: prof.name }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteStressProfile(prof.id);
  }
}

function updateProfilePoolUpdates(next: PoolUpdateEntry[]): void {
  if (!store.activeStress) return;
  store.activeStress.poolUpdates = next;
}

const presets = {
  minimum: { concurrency: 2, mode: 'iterations', totalIterations: 10, durationSeconds: 10 },
  medium: { concurrency: 10, mode: 'iterations', totalIterations: 50, durationSeconds: 30 },
  maximum: { concurrency: 30, mode: 'duration', totalIterations: 300, durationSeconds: 60 },
  ultra: { concurrency: 100, mode: 'duration', totalIterations: 1000, durationSeconds: 120 },
} as const;
type PresetKey = keyof typeof presets;
const presetOrder: PresetKey[] = ['minimum', 'medium', 'maximum', 'ultra'];

function selectPreset(key: PresetKey): void {
  if (!store.activeStress) return;
  Object.assign(store.activeStress, presets[key]);
}

function isPresetActive(key: PresetKey): boolean {
  const s = store.activeStress;
  if (!s) return false;
  const p = presets[key];
  if (s.concurrency !== p.concurrency || s.mode !== p.mode) return false;
  return p.mode === 'duration' ? s.durationSeconds === p.durationSeconds : s.totalIterations === p.totalIterations;
}

// handleRun validates QA flow selection and launches the Go concurrent goroutine load engine.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRun(): Promise<void> {
  if (!store.activeStress) return;
  store.activeStress.targetType = 'flow';
  if (!store.activeStress.targetId.trim()) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingStressFlowTarget'));
    return;
  }
  await store.executeActiveStress();
}

// copyReportJSON copies the final structured stress metrics report to clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyReportJSON(): Promise<void> {
  const payload = displayedReport.value ?? store.liveStressTick;
  if (!payload) return;
  await navigator.clipboard.writeText(JSON.stringify(payload, null, 2));
  copiedReport.value = true;
  setTimeout(() => {
    copiedReport.value = false;
  }, 1500);
}

// exportReportExcel downloads a native .xlsx Excel workbook with formatted KPI tables and embedded charts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function exportReportExcel(): Promise<void> {
  const report = displayedReport.value;
  if (!report || exportingExcel.value) return;
  exportingExcel.value = true;
  try {
    const b64 = await wailsBridge.exportStressResultExcelBase64(report);
    const binStr = atob(b64);
    const bytes = new Uint8Array(binStr.length);
    for (let i = 0; i < binStr.length; i++) {
      bytes[i] = binStr.charCodeAt(i);
    }
    const blob = new Blob([bytes], {
      type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    const safeName = (report.profileId || report.profileName || 'stress').replace(/[^a-zA-Z0-9_-]+/g, '-');
    a.href = url;
    a.download = `${safeName}-stress-report.xlsx`;
    a.click();
    URL.revokeObjectURL(url);
  } catch (err) {
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  } finally {
    exportingExcel.value = false;
  }
}
</script>

<template>
  <div class="stress-page">
    <SectionGuideBanner section-key="stress" compact />
    <div class="stress-grid" :class="{ 'metrics-expanded': expandMetrics }">
    <!-- Left Sidebar: Stress Profiles -->
    <aside class="stress-sidebar lp-card">
      <div class="bar-top">
        <span class="lp-section-header">{{ t('stress.sidebarTitle') }}</span>
        <button class="lp-btn lp-btn-primary tiny-btn" @click="creating = !creating">
          {{ t('stress.newProfile') }}
        </button>
      </div>

      <div class="sidebar-run-wrap">
        <button
          v-if="store.executingStress"
          type="button"
          class="lp-btn lp-btn-danger run-stress-cta"
          @click="store.stopActiveStress()"
        >
          ■ {{ t('stress.stop') }}
        </button>
        <button
          v-else
          type="button"
          class="lp-btn lp-btn-primary run-stress-cta"
          :disabled="!store.activeStress"
          @click="handleRun"
        >
          ▶ {{ t('stress.run') }}
        </button>
        <div
          class="stress-clock lp-mono"
          :class="{ running: store.executingStress }"
          :title="t('stress.clockTitle')"
        >
          <span class="clock-ico">⏱</span>
          <span class="clock-val">{{ clockDisplay }}</span>
          <span v-if="store.executingStress" class="clock-live">{{ t('stress.clockRunning') }}</span>
        </div>
      </div>

      <div v-if="creating" class="create-box lp-card-muted">
        <label class="lp-label">{{ t('stress.profileNameLabel') }}</label>
        <input
          v-model="newName"
          class="lp-input"
          :placeholder="t('stress.profileNamePlaceholder')"
          @keyup.enter="submitCreate"
        />
        <div class="btn-row">
          <button class="lp-btn lp-btn-primary tiny-btn" @click="submitCreate">
            {{ t('tabs.create') }}
          </button>
          <button class="lp-btn tiny-btn" @click="creating = false">{{ t('tabs.cancel') }}</button>
        </div>
      </div>

      <div class="scroll-list">
        <div v-if="store.filteredStressSummaries.length === 0" class="empty-hint lp-mono">
          {{ t('stress.empty') }}
        </div>
        <div
          v-for="prof in store.filteredStressSummaries"
          :key="prof.id"
          class="prof-item"
          :class="{ active: store.activeStress?.id === prof.id }"
          @click="store.selectStressProfile(prof.id)"
        >
          <div class="prof-meta">
            <div class="prof-name lp-mono">
              <span>{{ prof.name }}</span>
              <span
                v-if="!store.activeVariantId && prof.variant && store.getVariantById(prof.variant)"
                class="item-var-tag"
                :style="{
                  borderColor: store.getVariantById(prof.variant)?.color || 'var(--lp-accent)',
                  color: store.getVariantById(prof.variant)?.color || 'var(--lp-accent-muted)',
                }"
              >
                {{ store.getVariantById(prof.variant)?.name }}
              </span>
            </div>
            <div class="prof-sub lp-mono">
              {{ prof.targetType.toUpperCase() }}: {{ prof.targetId || '—' }} · {{ prof.concurrency }} VUs
            </div>
          </div>
          <button class="icon-del" :title="t('sidebar.delete')" @click.stop="confirmDelete(prof)">
            ×
          </button>
        </div>
      </div>
    </aside>

    <!-- Center: Stress Configuration & Dynamic Device Pool -->
    <section v-show="!expandMetrics" class="stress-config lp-card">
      <template v-if="store.activeStress">
        <div class="bar-top">
          <div class="title-row">
            <span class="lp-section-header">{{ t('stress.configTitle') }}</span>
            <span class="lp-badge">{{ store.activeStress.id }}</span>
            <select
              v-if="store.projectVariants.length > 0"
              v-model="store.activeStress.variant"
              class="lp-select stress-variant-select"
              :title="t('variants.reqVariantLabel')"
            >
              <option value="">{{ t('variants.general') }}</option>
              <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
                {{ v.name }}
              </option>
            </select>
          </div>
        </div>

        <div class="scroll-list">
          <div class="sub-card lp-card-muted">
            <div class="bar-top">
              <label class="lp-label">{{ t('stress.flowTargetLabel') }}</label>
              <button
                v-if="store.flowSummaries.length === 0"
                type="button"
                class="lp-btn tiny-btn"
                @click="store.setActiveSection('flows')"
              >
                {{ t('stress.goToFlowsBtn') }}
              </button>
            </div>
            <select v-model="store.activeStress.targetId" class="lp-select">
              <option value="">-- {{ t('stress.pickFlowOption') }} --</option>
              <template v-if="effectiveStressVariant && otherVariantFlows.length > 0">
                <optgroup
                  :label="
                    t('variants.activeVariantGroup', {
                      name: store.getVariantById(effectiveStressVariant)?.name || effectiveStressVariant,
                    })
                  "
                >
                  <option v-for="fl in variantScopedFlows" :key="fl.id" :value="fl.id">
                    {{ fl.name }} ({{ fl.id }})
                  </option>
                </optgroup>
                <optgroup :label="t('variants.otherVariantsGroup')">
                  <option v-for="fl in otherVariantFlows" :key="fl.id" :value="fl.id">
                    {{ fl.name }}{{ fl.variant ? ` · ${store.getVariantById(fl.variant)?.name || fl.variant}` : '' }} ({{ fl.id }})
                  </option>
                </optgroup>
              </template>
              <template v-else>
                <option v-for="fl in variantScopedFlows" :key="fl.id" :value="fl.id">
                  {{ fl.name }} ({{ fl.id }})
                </option>
              </template>
            </select>
            <small class="stress-flow-hint">{{ t('stress.flowOnlyHint') }}</small>
          </div>

          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('flows.overrideEnvLabel') }}</label>
              <select v-model="store.activeStress.envOverride" class="lp-select">
                <option value="">{{ t('flows.useActiveEnv') }}</option>
                <option
                  v-for="env in store.activeProject?.environments ?? []"
                  :key="env.id"
                  :value="env.id"
                >
                  {{ env.name }} ({{ env.baseUrl }})
                </option>
              </select>
            </div>
            <div>
              <label class="lp-label">{{ t('baseUrl.envUrlLabel') }}</label>
              <input
                v-model="store.activeStress.baseUrlOverride"
                class="lp-input"
                :placeholder="t('flows.overrideBaseUrlPlaceholder')"
              />
            </div>
          </div>

          <div class="sub-card lp-card-muted">
            <span class="lp-label">{{ t('stress.presets') }}</span>
            <div class="preset-grid">
              <button
                v-for="key in presetOrder"
                :key="key"
                type="button"
                class="lp-btn preset-btn"
                :class="{ 'lp-btn-selected': isPresetActive(key) }"
                @click="selectPreset(key)"
              >
                <strong>{{ t('stress.preset.' + key + '.title') }}</strong>
                <span class="lp-mono preset-sub">{{ t('stress.preset.' + key + '.sub') }}</span>
              </button>
            </div>
          </div>
          <div class="three-col lp-card-muted">
            <div>
              <label class="lp-label">{{ t('stress.concurrencyLabel') }}</label>
              <input
                v-model.number="store.activeStress.concurrency"
                type="number"
                min="1"
                max="500"
                class="lp-input"
              />
            </div>
            <div>
              <label class="lp-label">{{ t('stress.modeLabel') }}</label>
              <select v-model="store.activeStress.mode" class="lp-select">
                <option value="iterations">{{ t('stress.modeIterations') }}</option>
                <option value="duration">{{ t('stress.modeDuration') }}</option>
              </select>
            </div>
            <div v-if="store.activeStress.mode === 'duration'">
              <label class="lp-label">{{ t('stress.durationLabel') }}</label>
              <input
                v-model.number="store.activeStress.durationSeconds"
                type="number"
                min="1"
                max="3600"
                class="lp-input"
              />
            </div>
            <div v-else>
              <label class="lp-label">{{ t('stress.iterationsLabel') }}</label>
              <input
                v-model.number="store.activeStress.totalIterations"
                type="number"
                min="1"
                max="100000"
                class="lp-input"
              />
            </div>
          </div>

          <!-- Per-VU Isolated Pool & Variable Propagation Blocks -->
          <div class="sub-card lp-card-muted">
            <div class="bar-top">
              <span class="lp-label">{{ t('stress.poolBlocksTitle') }}</span>
              <span class="lp-badge">
                {{ (store.activeStress.poolUpdates ?? []).length }}
              </span>
            </div>
            <small class="stress-flow-hint">{{ t('stress.poolBlocksHint') }}</small>
            <PoolUpdatesEditor
              :entries="store.activeStress.poolUpdates ?? []"
              :variant-id="effectiveStressVariant"
              compact
              @update:entries="updateProfilePoolUpdates"
            />
          </div>
        </div>
      </template>

      <div v-else class="empty-hint lp-mono center-empty">
        {{ t('stress.selectPrompt') }}
      </div>
    </section>

    <!-- Right Panel: Live Metrics & SVG Charts -->
    <section class="stress-metrics lp-card">
      <div class="bar-top metrics-header">
        <div class="title-row">
          <span class="lp-section-header">{{ t('stress.metricsTitle') }}</span>
          <span v-if="rating" class="lp-badge" :class="rating.grade === 'excellent' || rating.grade === 'good'
            ? 'lp-badge-success' : rating.grade === 'poor' ? 'lp-badge-warning' : 'lp-badge-error'">
            {{ t('stress.ratingTitle') }} · {{ t('stress.rating.' + rating.grade) }} · {{ rating.score }}/100
          </span>
        </div>
        <div class="btn-row metrics-header-acts">
          <span
            v-if="store.executingStress || displayedReport"
            class="lp-badge lp-mono"
            :class="store.executingStress ? 'lp-badge-warning' : ''"
          >
            ⏱ {{ clockDisplay }}
          </span>
          <button type="button" class="lp-btn tiny-btn" @click="expandMetrics = !expandMetrics">
            {{ expandMetrics ? t('stress.showConfigPanel') : t('stress.expandPanel') }}
          </button>
          <button
            v-if="displayedReport && !store.executingStress"
            type="button"
            class="lp-btn lp-btn-primary tiny-btn"
            :disabled="exportingExcel"
            @click="exportReportExcel"
          >
            📊 {{ exportingExcel ? t('stress.exportingExcel') : t('stress.exportExcelBtn') }}
          </button>
          <button v-if="activeMetrics" class="lp-btn tiny-btn" @click="copyReportJSON">
            {{ copiedReport ? t('portability.copied') : t('stress.copyReport') }}
          </button>
        </div>
      </div>

      <div class="stress-tabs" role="tablist" :aria-label="t('stress.metricsTitle')">
        <button v-for="tab in stressTabs" :id="'stress-tab-' + tab" :key="tab" type="button" role="tab"
          :aria-selected="stressTab === tab" aria-controls="stress-tab-content"
          :tabindex="stressTab === tab ? 0 : -1" class="lp-btn tiny-btn"
          :class="{ 'lp-btn-selected': stressTab === tab }" @click="stressTab = tab" @keydown="moveStressTab($event, tab)">
          {{ t('stress.tab.' + tab) }}
        </button>
      </div>
      <div v-if="displayedReport && !store.executingStress" class="selected-run lp-mono">
        {{ t('stress.viewingRun', { time: new Date(displayedReport.executedAt).toLocaleString() }) }}
      </div>
      <div id="stress-tab-content" class="scroll-list" role="tabpanel" :aria-labelledby="'stress-tab-' + stressTab">
        <!-- Compact KPI Strip inside Charts & Results tabs only (never overlapping tabs or cluttering History) -->
        <div v-if="(stressTab === 'charts' || stressTab === 'results') && activeMetrics" class="kpi-grid kpi-compact-strip">
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.sentCount') }}</span>
            <div class="kpi-val lp-mono">{{ activeMetrics.completed }}</div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.concurrentActive') }}</span>
            <div class="kpi-val accent-pink lp-mono">{{ activeConcurrencyDisplay }}</div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.rps') }}</span>
            <div class="kpi-val accent-pink lp-mono">{{ activeMetrics.rps }}</div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.successRate') }}</span>
            <div class="kpi-val lp-mono">
              <span class="ok-txt">{{ activeMetrics.successCount }}</span> /
              <span class="err-txt">{{ activeMetrics.errorCount }}</span>
            </div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.avgLat') }}</span>
            <div class="kpi-val lp-mono">{{ activeMetrics.avgLatencyMs }}ms</div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.p95Lat') }}</span>
            <div class="kpi-val lp-mono">{{ activeMetrics.p95LatencyMs }}ms</div>
          </div>
          <div class="kpi-card kpi-card-sm lp-card-muted">
            <span class="lp-label">{{ t('stress.p99Lat') }}</span>
            <div class="kpi-val lp-mono">{{ activeMetrics.p99LatencyMs }}ms</div>
          </div>
        </div>

        <StressRunInspector v-if="store.activeProject && store.activeStress && !store.executingStress"
          :key="store.activeProject.id + ':' + store.activeStress.id"
          :project-id="store.activeProject.id" :profile-id="store.activeStress.id" :latest="currentReport"
          :view="stressTab" :goal-ms="goalMs"
          @report="historyReport = $event" @show-charts="stressTab = 'charts'" @goal="updateGoal" />
        <template v-if="stressTab !== 'history' && activeMetrics">
          <template v-if="stressTab === 'charts'">
            <div class="stress-chart-grid">
              <StressTimeChart :title="t('stress.chartSentRequests')" :unit="t('stress.requestsUnit')" :points="completedPoints" :duration="chartDuration" :start="chartStart" />
              <StressTimeChart :title="t('stress.chartConcurrentRequests')" unit="VUs" :points="inFlightPoints" :duration="chartDuration" :start="chartStart" :ceiling="inFlightCeiling" tone="secondary" />
              <StressTimeChart :title="t('stress.localCPU')" unit="%" :points="cpuPoints" :duration="chartDuration" :start="chartStart" :ceiling="100" />
              <StressTimeChart :title="t('stress.localRAM')" unit="GiB" :points="ramPoints" :duration="chartDuration" :start="chartStart" :ceiling="ramCapacity" tone="secondary" />
              <StressTimeChart :title="t('stress.p95Accumulated')" unit="ms" :points="latencyPoints" :duration="chartDuration" :start="chartStart" tone="secondary" />
              <StressTimeChart :title="t('stress.intervalRPS')" :unit="t('stress.operationsUnit')" :points="rpsPoints" :duration="chartDuration" :start="chartStart" />
            </div>
          </template>

          <div v-if="stressTab === 'results'" class="sub-card lp-card-muted">
            <span class="lp-label">{{ t('stress.statusBreakdown') }}</span>
            <div class="status-pills">
              <span
                v-for="(cnt, code) in activeMetrics.statusCounts"
                :key="code"
                class="lp-badge"
                :class="String(code).startsWith('2') || code === 'FLOW_OK' ? 'lp-badge-success' : 'lp-badge-error'"
              >
                {{ code }}: {{ cnt }}
              </span>
            </div>
          </div>

          <div
            v-if="stressTab === 'results' && Object.keys(activeMetrics.errorBreakdown || {}).length > 0"
            class="sub-card lp-card-muted"
          >
            <span class="lp-label">{{ t('stress.errorBreakdown') }}</span>
            <div
              v-for="(cnt, msg) in activeMetrics.errorBreakdown"
              :key="msg"
              class="err-row lp-mono"
            >
              <span class="err-cnt">{{ cnt }}×</span>
              <span>{{ msg }}</span>
            </div>
          </div>
        </template>

        <div v-else-if="stressTab === 'charts'" class="empty-hint lp-mono center-empty">
          {{ t('stress.metricsEmpty') }}
        </div>
      </div>
    </section>
    </div>
  </div>
</template>

<style scoped>
.stress-tabs { display: flex; flex-wrap: wrap; gap: 5px; flex-shrink: 0; }
.selected-run { font-size: 10.5px; color: var(--lp-text-muted); flex-shrink: 0; }
.stress-flow-hint { font-size: 11px; color: var(--lp-text-muted); line-height: 1.35; }
.metrics-header { align-items: center; flex-shrink: 0; }
.metrics-header-acts { margin-left: auto; }
.stress-page {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  overflow: hidden;
}
.sidebar-run-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex-shrink: 0;
}
.stress-clock {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 5px 8px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  font-size: 12.5px;
  font-weight: 800;
  color: var(--lp-text);
}
.stress-clock.running {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
  color: var(--lp-accent-hover);
}
.clock-live {
  font-size: 9.5px;
  text-transform: uppercase;
  letter-spacing: 0.4px;
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--lp-accent);
  color: #fff;
}
.run-stress-cta {
  width: 100%;
  justify-content: center;
  padding: 9px 14px;
  font-size: 12.5px;
  font-weight: 800;
  letter-spacing: 0.4px;
  box-shadow: 0 2px 10px color-mix(in srgb, var(--lp-accent) 30%, transparent);
}
.preset-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 5px;
}
.preset-btn {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: 6px 8px;
  font-size: 11px;
  text-align: left;
}
.preset-sub {
  font-size: 9.5px;
  color: var(--lp-text-muted);
}
.kpi-compact-strip {
  grid-template-columns: repeat(auto-fit, minmax(84px, 1fr));
  gap: 5px;
  flex-shrink: 0;
}
.kpi-card-sm {
  padding: 5px 7px;
  gap: 2px;
}
.kpi-card-sm .lp-label {
  font-size: 9px;
}
.kpi-card-sm .kpi-val {
  font-size: 13px;
}
.stress-chart-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 205px), 1fr)); gap: 7px; }

.stress-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 230px minmax(290px, 1fr) minmax(360px, 1.35fr);
  gap: 10px;
  overflow: hidden;
}

.stress-grid.metrics-expanded {
  grid-template-columns: 230px 1fr;
}

@media (max-width: 1080px) {
  .stress-grid {
    grid-template-columns: 220px 1fr;
    overflow-y: auto;
  }
}

@media (max-width: 820px) {
  .stress-grid {
    grid-template-columns: 1fr;
    overflow-y: auto;
  }
  .two-col,
  .three-col {
    grid-template-columns: 1fr;
  }
  .kpi-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.stress-sidebar,
.stress-config,
.stress-metrics {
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
  padding: 4px 9px;
  font-size: 10.5px;
}

.create-box,
.sub-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.scroll-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
}

.prof-item {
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

.prof-item.active {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
}

.prof-meta {
  min-width: 0;
  flex: 1;
}

.prof-name {
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.prof-sub {
  font-size: 10px;
  color: var(--lp-text-muted);
}

.icon-del {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 2px 4px;
}

.icon-del:hover {
  color: var(--lp-error);
}

.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.three-col {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 8px;
  padding: 10px;
}

.pool-preview {
  display: flex;
  flex-direction: column;
  gap: 3px;
  max-height: 150px;
  overflow-y: auto;
  font-size: 10.5px;
}

.pool-row {
  display: flex;
  gap: 6px;
  padding: 3px 6px;
  background: var(--lp-canvas);
  border-radius: 3px;
}

.pool-idx {
  color: var(--lp-accent-muted);
  font-weight: 700;
}

.pool-json {
  color: var(--lp-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

.kpi-card {
  padding: 10px;
}

.kpi-val {
  font-size: 17px;
  font-weight: 800;
}

.accent-pink {
  color: var(--lp-accent-hover);
}

.ok-txt {
  color: var(--lp-success);
}

.err-txt {
  color: var(--lp-error);
}

.chart-card {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.legend {
  display: flex;
  gap: 10px;
  font-size: 10px;
  font-weight: 700;
}

.leg-rps {
  color: var(--lp-accent);
}

.leg-p95 {
  color: var(--lp-info);
}

.spark-svg {
  width: 100%;
  height: 100px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
}

.status-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.err-row {
  display: flex;
  gap: 6px;
  font-size: 11px;
  color: var(--lp-error);
}

.err-cnt {
  font-weight: 800;
}

.empty-hint {
  font-size: 12px;
  color: var(--lp-text-muted);
}

.center-empty {
  padding: 36px 12px;
  text-align: center;
}

.prof-name {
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

.stress-variant-select {
  width: 120px;
  padding: 3px 7px;
  font-size: 11px;
  font-weight: 700;
}
</style>
