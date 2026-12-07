<!--
  Phase 4 Concurrent Load & Stress Testing View with Dynamic Device Variable Pools and Real-Time SVG Metrics Charts.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import StressTimeChart from '@/components/StressTimeChart.vue';
import { rateStress } from '@/services/stressAnalysis';
import StressRunInspector from '@/components/StressRunInspector.vue';
import DeviceFixtureControls from '@/components/DeviceFixtureControls.vue';
import ApiCombobox from '@/components/ApiCombobox.vue';
import { computed, ref, watch } from 'vue';
import type { StressProfileSummary, StressRunResult } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';

const store = useWorkspaceStore();
const { t } = useI18n();

const creating = ref(false);
const newName = ref('');
const poolDraft = ref('');
const copiedReport = ref(false);
const stressTabs = ['charts', 'history', 'results'] as const;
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
const currentReport = computed(() => store.lastStressResult?.profileId === store.activeStress?.id &&
  store.lastStressResult?.projectId === store.activeProject?.id ? store.lastStressResult : null);
const displayedReport = computed(() => historyReport.value ?? currentReport.value);
const activeMetrics = computed(() => store.executingStress ? store.liveStressTick : displayedReport.value);
const timeline = computed(() => store.executingStress ? store.liveStressTimeline : displayedReport.value?.timeline ?? []);
const rating = computed(() => displayedReport.value && !store.executingStress ? rateStress(displayedReport.value, goalMs.value) : null);

// effectiveStressVariant resolves the active variant context for Target API / Flow selection.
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

// submitCreate validates name and creates a new stress profile.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitCreate(): Promise<void> {
  const name = newName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingStressName'));
    return;
  }
  try {
    await store.createStressProfile(name, 'api', '');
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

// loadDevicePool parses CSV, JSON, or newline device lists into activeStress.devicePool.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function loadDevicePool(): Promise<void> {
  if (!store.activeStress || !poolDraft.value.trim()) return;
  try {
    const parsed = await wailsBridge.parseDevicePool(poolDraft.value);
    store.activeStress.devicePool = parsed;
    poolDraft.value = '';
  } catch (err) {
    store.showError(t('dialog.validationTitle'), err instanceof Error ? err.message : String(err));
  }
}

const presets = {
  quick: { concurrency: 1, mode: 'iterations', totalIterations: 5 },
  parallel: { concurrency: 5, mode: 'iterations', totalIterations: 25 },
  steady: { concurrency: 10, mode: 'duration', durationSeconds: 30 },
};
type Preset = keyof typeof presets;

function applyPreset(event: Event): void {
  const input = event.target as HTMLSelectElement;
  const preset = presets[input.value as Preset];
  if (preset && store.activeStress) Object.assign(store.activeStress, preset);
  input.value = '';
}

function addSyntheticDevices(variable: string, path: string, rows: { serial: string; devicePlatform: string; deviceModel: string }[]): void {
  const profile = store.activeStress;
  if (!profile) return;
  for (const device of rows) {
    const row: Record<string, string> = { ...device, [variable]: device.serial };
    if (profile.targetType === 'api' && path) row['body:' + path] = device.serial;
    profile.devicePool.push(row);
  }
}

// handleRun validates target selection and launches the Go concurrent goroutine load engine.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRun(): Promise<void> {
  if (!store.activeStress) return;
  if (!store.activeStress.targetId.trim()) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingStressTarget'));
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
</script>

<template>
  <div class="stress-grid">
    <!-- Left Sidebar: Stress Profiles -->
    <aside class="stress-sidebar lp-card">
      <div class="bar-top">
        <span class="lp-section-header">{{ t('stress.sidebarTitle') }}</span>
        <button class="lp-btn lp-btn-primary tiny-btn" @click="creating = !creating">
          {{ t('stress.newProfile') }}
        </button>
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
    <section class="stress-config lp-card">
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
          <div class="btn-row">
            <button
              v-if="store.executingStress"
              class="lp-btn lp-btn-danger tiny-btn"
              @click="store.stopActiveStress()"
            >
              ■ {{ t('stress.stop') }}
            </button>
            <button
              class="lp-btn lp-btn-primary tiny-btn"
              :disabled="store.executingStress"
              @click="handleRun"
            >
              {{ store.executingStress ? t('stress.running') : t('stress.run') }}
            </button>
          </div>
        </div>

        <div class="scroll-list">
          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('stress.targetTypeLabel') }}</label>
              <select v-model="store.activeStress.targetType" class="lp-select">
                <option value="api">{{ t('stress.targetApi') }}</option>
                <option value="flow">{{ t('stress.targetFlow') }}</option>
              </select>
            </div>
            <div>
              <label class="lp-label">{{ t('stress.targetSelectLabel') }}</label>
              <select v-if="store.activeStress.targetType === 'flow'" v-model="store.activeStress.targetId" class="lp-select">
                <option value="">--</option>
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
              <ApiCombobox
                v-else
                v-model="store.activeStress.targetId"
                :apis="store.apiSummaries"
                :label="t('stress.targetSelectLabel')"
                :empty-label="t('apiSearch.none')"
                :primary-variant="effectiveStressVariant"
              />
            </div>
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

          <label class="sub-card lp-card-muted">
            <span class="lp-label">{{ t('stress.presets') }}</span>
            <select class="lp-select" @change="applyPreset">
              <option value="">{{ t('stress.pickPreset') }}</option>
              <option value="quick">{{ t('stress.presetQuick') }}</option>
              <option value="parallel">{{ t('stress.presetParallel') }}</option>
              <option value="steady">{{ t('stress.presetSteady') }}</option>
            </select>
          </label>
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

          <!-- Dynamic Device / Dataset Variable Pool -->
          <div class="sub-card lp-card-muted">
            <div class="bar-top">
              <span class="lp-label">{{ t('stress.devicePoolTitle') }}</span>
              <span class="lp-badge">
                {{ t('stress.poolCount', { count: store.activeStress.devicePool.length }) }}
              </span>
            </div>

            <div>
              <label class="lp-label">{{ t('stress.strategyLabel') }}</label>
              <select v-model="store.activeStress.allocationStrategy" class="lp-select">
                <option value="round_robin">{{ t('stress.strategyRoundRobin') }}</option>
                <option value="random">{{ t('stress.strategyRandom') }}</option>
                <option value="unique">{{ t('stress.strategyUnique') }}</option>
              </select>
            </div>

            <DeviceFixtureControls multiple :allow-body-path="store.activeStress.targetType === 'api'"
              @generate="addSyntheticDevices" />
            <textarea
              v-model="poolDraft"
              class="lp-textarea"
              rows="3"
              :placeholder="t('stress.poolPlaceholder')"
            />

            <div class="btn-row">
              <button class="lp-btn lp-btn-primary tiny-btn" @click="loadDevicePool">
                {{ t('stress.parsePool') }}
              </button>
                            <button
                v-if="store.activeStress.devicePool.length > 0"
                class="lp-btn tiny-btn"
                @click="store.activeStress.devicePool = []"
              >
                {{ t('stress.clearPool') }}
              </button>
            </div>

            <div v-if="store.activeStress.devicePool.length > 0" class="pool-preview lp-mono">
              <div
                v-for="(row, idx) in store.activeStress.devicePool.slice(0, 12)"
                :key="idx"
                class="pool-row"
              >
                <span class="pool-idx">#{{ idx + 1 }}</span>
                <span class="pool-json">{{ JSON.stringify(row) }}</span>
              </div>
            </div>
          </div>
        </div>
      </template>

      <div v-else class="empty-hint lp-mono center-empty">
        {{ t('stress.selectPrompt') }}
      </div>
    </section>

    <!-- Right Panel: Live Metrics & SVG Charts -->
    <section class="stress-metrics lp-card">
      <div class="bar-top">
        <span class="lp-section-header">{{ t('stress.metricsTitle') }}</span>
        <span v-if="rating" class="lp-badge" :class="rating.grade === 'excellent' || rating.grade === 'good'
          ? 'lp-badge-success' : rating.grade === 'poor' ? 'lp-badge-warning' : 'lp-badge-error'">
          {{ t('stress.ratingTitle') }} · {{ t('stress.rating.' + rating.grade) }} · {{ rating.score }}/100
        </span>
        <button v-if="activeMetrics" class="lp-btn tiny-btn" @click="copyReportJSON">
          {{ copiedReport ? t('portability.copied') : t('stress.copyReport') }}
        </button>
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
        <StressRunInspector v-if="store.activeProject && store.activeStress && !store.executingStress"
          :key="store.activeProject.id + ':' + store.activeStress.id"
          :project-id="store.activeProject.id" :profile-id="store.activeStress.id" :latest="currentReport"
          :view="stressTab" :goal-ms="goalMs"
          @report="historyReport = $event" @show-charts="stressTab = 'charts'" @goal="updateGoal" />
        <template v-if="stressTab !== 'history' && activeMetrics">
          <div v-if="stressTab === 'results'" class="kpi-grid">
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.rps') }}</span>
              <div class="kpi-val accent-pink lp-mono">{{ activeMetrics.rps }}</div>
            </div>
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.completed') }}</span>
              <div class="kpi-val lp-mono">{{ activeMetrics.completed }}</div>
            </div>
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.successRate') }}</span>
              <div class="kpi-val lp-mono">
                <span class="ok-txt">{{ activeMetrics.successCount }}</span> /
                <span class="err-txt">{{ activeMetrics.errorCount }}</span>
              </div>
            </div>
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.avgLat') }}</span>
              <div class="kpi-val lp-mono">{{ activeMetrics.avgLatencyMs }}ms</div>
            </div>
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.p95Lat') }}</span>
              <div class="kpi-val lp-mono">{{ activeMetrics.p95LatencyMs }}ms</div>
            </div>
            <div class="kpi-card lp-card-muted">
              <span class="lp-label">{{ t('stress.p99Lat') }}</span>
              <div class="kpi-val lp-mono">{{ activeMetrics.p99LatencyMs }}ms</div>
            </div>
          </div>

          <div v-if="stressTab === 'charts'" class="stress-chart-grid">
            <StressTimeChart :title="t('stress.localCPU')" unit="%" :points="cpuPoints" :duration="chartDuration" :start="chartStart" :ceiling="100" />
            <StressTimeChart :title="t('stress.localRAM')" unit="GiB" :points="ramPoints" :duration="chartDuration" :start="chartStart" :ceiling="ramCapacity" tone="secondary" />
            <StressTimeChart :title="t('stress.p95Accumulated')" unit="ms" :points="latencyPoints" :duration="chartDuration" :start="chartStart" tone="secondary" />
            <StressTimeChart :title="t('stress.intervalRPS')" :unit="t('stress.operationsUnit')" :points="rpsPoints" :duration="chartDuration" :start="chartStart" />
          </div>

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
</template>

<style scoped>
.stress-tabs { display: flex; flex-wrap: wrap; gap: 5px; }
.selected-run { font-size: 10.5px; color: var(--lp-text-muted); }
.stress-chart-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 205px), 1fr)); gap: 7px; }

.stress-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 240px 1.3fr 1.05fr;
  gap: 10px;
  overflow: hidden;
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
