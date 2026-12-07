<!--
  Phase 4 Concurrent Load & Stress Testing View with Dynamic Device Variable Pools and Real-Time SVG Metrics Charts.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { StressProfileSummary } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';

const store = useWorkspaceStore();
const { t } = useI18n();

const creating = ref(false);
const newName = ref('');
const poolDraft = ref('');
const copiedReport = ref(false);

const activeMetrics = computed(() => store.liveStressTick ?? store.lastStressResult);

// effectiveStressVariant resolves the active variant context for Target API / Flow selection.
const effectiveStressVariant = computed<string>(() => {
  const sv = (store.activeStress?.variant ?? '').trim();
  if (sv) return sv;
  if (store.activeVariantId && store.activeVariantId !== '__general__') return store.activeVariantId;
  return '';
});

const variantScopedApis = computed(() => {
  const v = effectiveStressVariant.value;
  if (!v) return store.apiSummaries;
  return store.apiSummaries.filter((a) => (a.variant ?? '').trim() === v);
});

const otherVariantApis = computed(() => {
  const v = effectiveStressVariant.value;
  if (!v) return [];
  return store.apiSummaries.filter((a) => (a.variant ?? '').trim() !== v);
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

// rpsPolyline computes normalized SVG coordinates for the live RPS trend curve.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const rpsPolyline = computed(() => {
  const pts = store.liveStressTimeline;
  if (pts.length === 0) return '';
  const maxRps = Math.max(1, ...pts.map((p) => p.rps));
  const stepX = pts.length > 1 ? 320 / (pts.length - 1) : 320;
  return pts
    .map((p, idx) => {
      const x = Math.round(idx * stepX);
      const y = Math.round(92 - (p.rps / maxRps) * 80);
      return `${x},${y}`;
    })
    .join(' ');
});

// p95Polyline computes normalized SVG coordinates for the live p95 latency trend curve.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const p95Polyline = computed(() => {
  const pts = store.liveStressTimeline;
  if (pts.length === 0) return '';
  const maxLat = Math.max(1, ...pts.map((p) => p.p95LatencyMs));
  const stepX = pts.length > 1 ? 320 / (pts.length - 1) : 320;
  return pts
    .map((p, idx) => {
      const x = Math.round(idx * stepX);
      const y = Math.round(92 - (p.p95LatencyMs / maxLat) * 80);
      return `${x},${y}`;
    })
    .join(' ');
});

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

// generateSampleDevices populates 10 realistic dynamic device records for quick testing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function generateSampleDevices(): void {
  if (!store.activeStress) return;
  const models = [
    'Android-GalaxyS24',
    'iOS-iPhone16Pro',
    'PC-Windows11-DellXPS',
    'Android-Pixel9Pro',
    'iOS-iPadProM4',
  ];
  const rows: Record<string, string>[] = [];
  for (let i = 1; i <= 10; i++) {
    const pad = String(i).padStart(3, '0');
    rows.push({
      deviceId: `DEV-${pad}`,
      terminalId: `TERM${pad}`,
      deviceModel: models[(i - 1) % models.length],
      serial: `SN2026A${pad}9F8E`,
    });
  }
  store.activeStress.devicePool = rows;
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
  const payload = store.lastStressResult ?? store.liveStressTick;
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
              <select v-model="store.activeStress.targetId" class="lp-select">
                <option value="">--</option>
                <template v-if="store.activeStress.targetType === 'flow'">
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
                </template>
                <template v-else>
                  <template v-if="effectiveStressVariant && otherVariantApis.length > 0">
                    <optgroup
                      :label="
                        t('variants.activeVariantGroup', {
                          name: store.getVariantById(effectiveStressVariant)?.name || effectiveStressVariant,
                        })
                      "
                    >
                      <option v-for="api in variantScopedApis" :key="api.id" :value="api.id">
                        [{{ api.method }}] {{ api.name }} ({{ api.path }})
                      </option>
                    </optgroup>
                    <optgroup :label="t('variants.otherVariantsGroup')">
                      <option v-for="api in otherVariantApis" :key="api.id" :value="api.id">
                        [{{ api.method }}] {{ api.name }}{{ api.variant ? ` · ${store.getVariantById(api.variant)?.name || api.variant}` : '' }} ({{ api.path }})
                      </option>
                    </optgroup>
                  </template>
                  <template v-else>
                    <option v-for="api in variantScopedApis" :key="api.id" :value="api.id">
                      [{{ api.method }}] {{ api.name }} ({{ api.path }})
                    </option>
                  </template>
                </template>
              </select>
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
              <button class="lp-btn tiny-btn" @click="generateSampleDevices">
                ⚡ {{ t('stress.seedDevices') }}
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
        <button v-if="activeMetrics" class="lp-btn tiny-btn" @click="copyReportJSON">
          {{ copiedReport ? t('portability.copied') : t('stress.copyReport') }}
        </button>
      </div>

      <div class="scroll-list">
        <template v-if="activeMetrics">
          <div class="kpi-grid">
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

          <!-- Live Cyberpunk SVG Sparkline Chart -->
          <div v-if="store.liveStressTimeline.length > 0" class="chart-card lp-card-muted">
            <div class="bar-top">
              <span class="lp-label">{{ t('stress.chartTitle') }}</span>
              <div class="legend lp-mono">
                <span class="leg-rps">● RPS</span>
                <span class="leg-p95">● P95 ms</span>
              </div>
            </div>
            <svg viewBox="0 0 320 100" class="spark-svg" preserveAspectRatio="none">
              <line x1="0" y1="92" x2="320" y2="92" stroke="var(--lp-border)" stroke-width="1" />
              <line x1="0" y1="50" x2="320" y2="50" stroke="var(--lp-border)" stroke-dasharray="3 3" stroke-width="1" />
              <polyline
                fill="none"
                stroke="var(--lp-accent)"
                stroke-width="2.4"
                :points="rpsPolyline"
              />
              <polyline
                fill="none"
                stroke="var(--lp-info)"
                stroke-width="2"
                stroke-dasharray="4 2"
                :points="p95Polyline"
              />
            </svg>
          </div>

          <div class="sub-card lp-card-muted">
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
            v-if="Object.keys(activeMetrics.errorBreakdown || {}).length > 0"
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

        <div v-else class="empty-hint lp-mono center-empty">
          {{ t('stress.metricsEmpty') }}
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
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
