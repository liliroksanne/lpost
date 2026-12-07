<!--
  Reusable Multi-Entry Variable Pool & Flow Variable Propagation Editor (shared by QA Flow pool_update blocks and Stress Test profiles).
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed } from 'vue';
import type { PoolUpdateEntry, SchemaFieldAdvanced, VariablePool } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{
  entries: PoolUpdateEntry[];
  variantId?: string;
  compact?: boolean;
}>();

const emit = defineEmits<{
  'update:entries': [next: PoolUpdateEntry[]];
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

const availablePools = computed<VariablePool[]>(() => store.availablePoolsForVariant(props.variantId));

function ensureGenerator(entry: PoolUpdateEntry): SchemaFieldAdvanced {
  if (!entry.generator) {
    entry.generator = {
      mode: entry.mode || 'timestamp_rrn',
      length: 12,
      minLength: 12,
      maxLength: 12,
      maxDigits: 0,
      prefix: entry.seqPrefix || '',
      dateFormat: 'YYYY-MM-DDTHH:mm:ssZ',
      useUtc: false,
      seqStart: 1,
      seqCurrent: 0,
      autoGenerate: true,
      devicePlatform: 'any',
      charset: 'alphanumeric',
      includeHyphens: true,
      groupSize: 4,
    };
  }
  return entry.generator!;
}

function addEntry(targetType: 'pool' | 'variable' = 'pool'): void {
  const firstPool = availablePools.value[0];
  const isGen = firstPool?.poolType === 'generator';
  const entry: PoolUpdateEntry =
    targetType === 'pool'
      ? {
          id: 'pu-' + crypto.randomUUID(),
          targetType: 'pool',
          poolId: firstPool?.id ?? '',
          mode: isGen ? 'pool_generate' : 'fixed',
          value: firstPool ? firstPool.activeValue || firstPool.values[0] || '' : '',
          seqPrefix: '',
          seqStart: 1,
          seqCurrent: 0,
          seqDigits: 0,
        }
      : {
          id: 'pu-' + crypto.randomUUID(),
          targetType: 'variable',
          variableName: '',
          mode: 'fixed',
          value: '',
          seqPrefix: '',
          seqStart: 1,
          seqCurrent: 0,
          seqDigits: 0,
        };
  emit('update:entries', [...props.entries, entry]);
}

// addAllPools appends every active available pool not already present in entries for 1-click setup.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addAllPools(): void {
  const existingPoolIds = new Set(
    props.entries.filter((e) => (e.targetType || 'pool') === 'pool' && e.poolId).map((e) => e.poolId),
  );
  const additions: PoolUpdateEntry[] = [];
  for (const pool of availablePools.value) {
    if (existingPoolIds.has(pool.id)) continue;
    const isGen = pool.poolType === 'generator';
    additions.push({
      id: 'pu-' + crypto.randomUUID(),
      targetType: 'pool',
      poolId: pool.id,
      mode: isGen ? 'pool_generate' : 'fixed',
      value: isGen ? '' : pool.activeValue || pool.values[0] || '',
      seqPrefix: '',
      seqStart: 1,
      seqCurrent: 0,
      seqDigits: 0,
    });
  }
  if (additions.length > 0) {
    emit('update:entries', [...props.entries, ...additions]);
  }
}

function removeEntry(idx: number): void {
  const next = [...props.entries];
  next.splice(idx, 1);
  emit('update:entries', next);
}

function onChangePool(entry: PoolUpdateEntry, poolId: string): void {
  entry.poolId = poolId;
  const pool = store.getPoolById(poolId);
  if (!pool) return;
  if (pool.poolType === 'generator' && (!entry.mode || entry.mode === 'fixed')) {
    entry.mode = 'pool_generate';
  } else if (!entry.value) {
    entry.value = pool.activeValue || pool.values[0] || '';
  }
}

function onChangeMode(entry: PoolUpdateEntry, mode: string): void {
  entry.mode = mode;
  if (
    [
      'random_numeric',
      'random_alphanumeric',
      'timestamp_rrn',
      'date_formatted',
      'device_serial',
      'device_model',
      'emv_tlv',
      'js_script',
    ].includes(mode)
  ) {
    const gen = ensureGenerator(entry);
    gen.mode = mode;
    if (mode === 'emv_tlv') {
      gen.emvAmount = gen.emvAmount || '100.00';
      gen.emvCurrency = gen.emvCurrency || '0484';
      gen.emvCountry = gen.emvCountry || '0484';
      gen.emvAid = gen.emvAid || 'A0000000031010';
      gen.emvCvm = gen.emvCvm || '420300';
    } else if (mode === 'js_script' && !gen.script) {
      gen.script = "return lpost.emv({ amount: '100.00' });";
    }
  }
}

function resetEntrySequence(entry: PoolUpdateEntry): void {
  if (entry.mode === 'counter') {
    entry.seqCurrent = Number(entry.seqStart ?? 1) || 1;
  } else {
    entry.seqCurrent = 0;
  }
}

function previewEntryValue(entry: PoolUpdateEntry): string {
  const mode = entry.mode || 'fixed';
  const pool = store.getPoolById(entry.poolId);
  if (mode === 'pool_sequential') {
    const vals = pool?.values ?? [];
    if (!vals.length) return '—';
    const cur = Math.max(0, Number(entry.seqCurrent ?? 0));
    return vals[cur % vals.length] ?? '—';
  }
  if (mode === 'counter') {
    const start = Number(entry.seqStart ?? 1) || 1;
    const curRaw = Number(entry.seqCurrent ?? 0);
    const cur = curRaw >= start ? curRaw : start;
    const digits = Math.max(0, Number(entry.seqDigits ?? 0));
    const numStr = digits > 0 ? String(cur).padStart(digits, '0') : String(cur);
    return `${entry.seqPrefix ?? ''}${numStr}`;
  }
  if (mode === 'pool_generate') {
    return pool?.generator?.mode ? `⚡ ${pool.generator.mode}` : '⚡ auto';
  }
  if (['random_numeric', 'random_alphanumeric', 'timestamp_rrn', 'device_serial', 'device_model'].includes(mode)) {
    return `⚡ ${mode}`;
  }
  return entry.value || '—';
}

function isDirectGeneratorMode(mode?: string): boolean {
  return [
    'random_numeric',
    'random_alphanumeric',
    'timestamp_rrn',
    'date_formatted',
    'device_serial',
    'device_model',
    'emv_tlv',
    'js_script',
  ].includes(mode || '');
}
</script>

<template>
  <div class="pu-editor" :class="{ 'pu-compact': compact }">
    <div class="pu-head">
      <div class="pu-head-acts">
        <button type="button" class="lp-btn tiny-btn lp-btn-primary" @click="addEntry('pool')">
          + {{ t('flows.poolAddEntryPool') }}
        </button>
        <button
          v-if="availablePools.length > 0"
          type="button"
          class="lp-btn tiny-btn"
          :title="t('flows.poolAddAllTooltip')"
          @click="addAllPools"
        >
          + 🎱 {{ t('flows.poolAddAllBtn') }}
        </button>
        <button type="button" class="lp-btn tiny-btn" @click="addEntry('variable')">
          + {{ t('flows.poolAddEntryVar') }}
        </button>
      </div>
      <button type="button" class="lp-btn tiny-btn" @click="store.showVariablePoolsModal = true">
        🎱 {{ t('pools.manageBtn') }}
      </button>
    </div>

    <div v-if="entries.length === 0" class="pu-empty lp-mono">
      {{ t('flows.poolEntriesEmpty') }}
    </div>

    <div v-for="(entry, idx) in entries" :key="entry.id || idx" class="pu-row lp-card-muted">
      <div class="pu-row-top">
        <span class="lp-badge lp-mono">#{{ idx + 1 }}</span>
        <select
          class="lp-select pu-type-sel"
          :value="entry.targetType || 'pool'"
          @change="entry.targetType = ($event.target as HTMLSelectElement).value"
        >
          <option value="pool">🎱 {{ t('flows.poolTargetPool') }}</option>
          <option value="variable">{{ t('flows.poolTargetVar') }}</option>
        </select>

        <select
          v-if="(entry.targetType || 'pool') === 'pool'"
          class="lp-select pu-target-sel"
          :value="entry.poolId ?? ''"
          @change="onChangePool(entry, ($event.target as HTMLSelectElement).value)"
        >
          <option value="">-- {{ t('pools.pickPoolOption') }} --</option>
          <option v-for="pool in availablePools" :key="pool.id" :value="pool.id">
            {{ pool.poolType === 'generator' ? '⚡ ' : '' }}{{ pool.name }} ({{
              pool.scope === 'variant'
                ? store.getVariantById(pool.variantId)?.name || pool.variantId
                : t('pools.scopeGlobalShort')
            }})
          </option>
        </select>
        <input
          v-else
          v-model="entry.variableName"
          class="lp-input lp-mono pu-target-sel"
          :placeholder="t('flows.poolVarNamePlaceholder')"
        />

        <button type="button" class="lp-btn lp-btn-danger tiny-btn" @click="removeEntry(idx)">×</button>
      </div>

      <div class="pu-mode-row">
        <select
          class="lp-select"
          :value="entry.mode || 'fixed'"
          @change="onChangeMode(entry, ($event.target as HTMLSelectElement).value)"
        >
          <option value="fixed">{{ t('flows.poolModeFixed') }}</option>
          <option v-if="(entry.targetType || 'pool') === 'pool'" value="pool_sequential">
            {{ t('flows.poolModeListSequential') }}
          </option>
          <option v-if="(entry.targetType || 'pool') === 'pool'" value="pool_generate">
            {{ t('flows.poolModePoolGenerator') }}
          </option>
          <option value="counter">{{ t('flows.poolModeCounter') }}</option>
          <option value="emv_tlv">💳 {{ t('adv.modeEmvTlv') }}</option>
          <option value="js_script">⚡ {{ t('adv.modeJsScript') }}</option>
          <option value="timestamp_rrn">⚡ {{ t('adv.modeTimestampRrn') }}</option>
          <option value="date_formatted">⚡ {{ t('adv.modeDateFormatted') }}</option>
          <option value="random_numeric">⚡ {{ t('adv.modeRandomNumeric') }}</option>
          <option value="random_alphanumeric">⚡ {{ t('adv.modeRandomAlpha') }}</option>
          <option value="device_serial">⚡ {{ t('adv.modeDeviceSerial') }}</option>
          <option value="device_model">⚡ {{ t('adv.modeDeviceModel') }}</option>
        </select>
      </div>

      <!-- Fixed / {{var}} value -->
      <div v-if="(entry.mode || 'fixed') === 'fixed'" class="pu-sub">
        <input
          v-model="entry.value"
          class="lp-input lp-mono"
          :placeholder="t('flows.poolValuePlaceholder')"
        />
        <div
          v-if="(entry.targetType || 'pool') === 'pool' && store.getPoolById(entry.poolId)?.values?.length"
          class="chip-wrap"
        >
          <button
            v-for="val in store.getPoolById(entry.poolId)!.values"
            :key="val"
            type="button"
            class="lp-btn tiny-btn lp-mono"
            :class="{ 'lp-btn-selected': entry.value === val }"
            @click="entry.value = val"
          >
            {{ val }}
          </button>
        </div>
      </div>

      <!-- Sequential from Pool list -->
      <div v-else-if="entry.mode === 'pool_sequential'" class="pu-sub">
        <div class="pu-inline-bar">
          <span class="lp-mono pu-preview">
            {{ t('flows.poolSeqPreviewLabel') }}: <strong>{{ previewEntryValue(entry) }}</strong>
          </span>
          <button type="button" class="lp-btn tiny-btn" @click="resetEntrySequence(entry)">
            ↺ {{ t('flows.poolSeqResetBtn') }}
          </button>
        </div>
      </div>

      <!-- Pool's own generative rule -->
      <div v-else-if="entry.mode === 'pool_generate'" class="pu-sub">
        <small class="pu-hint lp-mono">
          {{
            store.getPoolById(entry.poolId)?.poolType === 'generator'
              ? t('flows.poolModePoolGenActive', {
                  mode: store.getPoolById(entry.poolId)?.generator?.mode || 'auto',
                })
              : t('flows.poolModePoolGenFallback')
          }}
        </small>
      </div>

      <!-- Numeric Counter -->
      <div v-else-if="entry.mode === 'counter'" class="pu-sub">
        <div class="pu-grid-3">
          <div>
            <label class="lp-label">{{ t('flows.poolSeqPrefixLabel') }}</label>
            <input v-model="entry.seqPrefix" class="lp-input lp-mono" placeholder="TERM-" />
          </div>
          <div>
            <label class="lp-label">{{ t('flows.poolSeqStartLabel') }}</label>
            <input v-model.number="entry.seqStart" type="number" class="lp-input lp-mono" min="0" />
          </div>
          <div>
            <label class="lp-label">{{ t('flows.poolSeqDigitsLabel') }}</label>
            <input v-model.number="entry.seqDigits" type="number" class="lp-input lp-mono" min="0" max="16" />
          </div>
        </div>
        <div class="pu-inline-bar">
          <span class="lp-mono pu-preview">
            {{ t('flows.poolSeqPreviewLabel') }}: <strong>{{ previewEntryValue(entry) }}</strong>
          </span>
          <button type="button" class="lp-btn tiny-btn" @click="resetEntrySequence(entry)">
            ↺ {{ t('flows.poolSeqResetBtn') }}
          </button>
        </div>
      </div>

      <!-- Direct Generative Modes -->
      <div v-else-if="isDirectGeneratorMode(entry.mode)" class="pu-sub">
        <div v-if="entry.mode === 'emv_tlv'" class="pu-grid-3">
          <div>
            <label class="lp-label">{{ t('adv.emvAmountLabel') }}</label>
            <input
              :value="ensureGenerator(entry).emvAmount || '100.00'"
              class="lp-input lp-mono"
              placeholder="100.00"
              @input="ensureGenerator(entry).emvAmount = ($event.target as HTMLInputElement).value"
            />
          </div>
          <div>
            <label class="lp-label">{{ t('adv.emvCurrencyLabel') }}</label>
            <input
              :value="ensureGenerator(entry).emvCurrency || '0484'"
              class="lp-input lp-mono"
              placeholder="0484"
              @input="ensureGenerator(entry).emvCurrency = ($event.target as HTMLInputElement).value"
            />
          </div>
          <div>
            <label class="lp-label">{{ t('adv.emvAidLabel') }}</label>
            <input
              :value="ensureGenerator(entry).emvAid || 'A0000000031010'"
              class="lp-input lp-mono"
              placeholder="A0000000031010"
              @input="ensureGenerator(entry).emvAid = ($event.target as HTMLInputElement).value"
            />
          </div>
        </div>
        <div v-else-if="entry.mode === 'js_script'" class="pu-sub">
          <label class="lp-label">{{ t('adv.jsScriptLabel') }}</label>
          <textarea
            :value="ensureGenerator(entry).script || ''"
            class="lp-textarea lp-mono"
            rows="4"
            :placeholder="t('adv.jsScriptPlaceholder')"
            @input="ensureGenerator(entry).script = ($event.target as HTMLTextAreaElement).value"
          />
        </div>
        <div v-else-if="entry.mode === 'date_formatted'" class="pu-grid-2">
          <div>
            <label class="lp-label">{{ t('adv.dateFormatLabel') }}</label>
            <input
              :value="ensureGenerator(entry).dateFormat || 'YYYY-MM-DDTHH:mm:ssZ'"
              class="lp-input lp-mono"
              placeholder="YYYY-MM-DD"
              @input="ensureGenerator(entry).dateFormat = ($event.target as HTMLInputElement).value"
            />
          </div>
          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input
              :value="ensureGenerator(entry).prefix"
              class="lp-input lp-mono"
              placeholder="Opcional"
              @input="ensureGenerator(entry).prefix = ($event.target as HTMLInputElement).value"
            />
          </div>
        </div>
        <div v-else-if="entry.mode === 'device_model'" class="pu-grid-2">
          <div>
            <label class="lp-label">{{ t('adv.devicePlatformLabel') }}</label>
            <select
              :value="ensureGenerator(entry).devicePlatform || 'any'"
              class="lp-select"
              @change="ensureGenerator(entry).devicePlatform = ($event.target as HTMLSelectElement).value"
            >
              <option value="any">{{ t('adv.platformAny') }}</option>
              <option value="android">{{ t('adv.platformAndroid') }}</option>
              <option value="ios">{{ t('adv.platformIos') }}</option>
              <option value="pc">{{ t('adv.platformPc') }}</option>
            </select>
          </div>
          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input
              :value="ensureGenerator(entry).prefix"
              class="lp-input lp-mono"
              placeholder="POS-"
              @input="ensureGenerator(entry).prefix = ($event.target as HTMLInputElement).value"
            />
          </div>
        </div>
        <div v-else class="pu-grid-3">
          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input
              :value="ensureGenerator(entry).prefix"
              class="lp-input lp-mono"
              placeholder="Ej. RRN-"
              @input="ensureGenerator(entry).prefix = ($event.target as HTMLInputElement).value"
            />
          </div>
          <div>
            <label class="lp-label">{{ t('adv.minLengthLabel') }}</label>
            <input
              type="number"
              min="1"
              max="64"
              :value="ensureGenerator(entry).minLength ?? ensureGenerator(entry).length ?? 12"
              class="lp-input lp-mono"
              @input="ensureGenerator(entry).minLength = Number(($event.target as HTMLInputElement).value) || 1"
            />
          </div>
          <div>
            <label class="lp-label">{{ t('adv.maxLengthLabel') }}</label>
            <input
              type="number"
              min="1"
              max="64"
              :value="ensureGenerator(entry).maxLength ?? ensureGenerator(entry).length ?? 12"
              class="lp-input lp-mono"
              @input="ensureGenerator(entry).maxLength = Number(($event.target as HTMLInputElement).value) || 12"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.pu-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pu-head,
.pu-head-acts,
.pu-row-top,
.pu-inline-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.pu-empty {
  font-size: 11px;
  color: var(--lp-text-muted);
  padding: 6px 4px;
}

.pu-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 9px;
  border-left: 3px solid var(--lp-accent-muted);
}

.pu-type-sel {
  width: 130px;
  flex-shrink: 0;
}

.pu-target-sel {
  flex: 1;
  min-width: 120px;
}

.pu-sub {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.pu-grid-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.pu-grid-3 {
  display: grid;
  grid-template-columns: 1.3fr 1fr 1fr;
  gap: 6px;
}

.pu-preview,
.pu-hint {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.tiny-btn {
  padding: 4px 8px;
  font-size: 10.5px;
}
</style>
