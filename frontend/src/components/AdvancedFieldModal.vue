<!--
  Advanced JSON Field Pop-Up Modal configuring random numeric/alphanumeric, timestamp RRN, sequential counters, and user-defined enums.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import type { SchemaFieldAdvanced, SchemaFieldDef } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';

const props = defineProps<{
  field: SchemaFieldDef;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'save', advanced: SchemaFieldAdvanced): void;
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

const availablePools = computed(() => store.availablePoolsForVariant(store.activeApi?.variant ?? ''));

const dateFormatPresets = [
  'YYYY-MM-DD',
  'YYYYMMDD',
  'YYYY-MM-DDTHH:mm:ssZ',
  'YYYY-MM-DD HH:mm:ss',
  'YYMMDDHHmmss',
  'DD/MM/YYYY',
  'HHmmss',
  'UNIX',
  'UNIX_MS',
];

const draft = reactive<SchemaFieldAdvanced>({
  mode: props.field.advanced?.mode || 'none',
  poolId: props.field.advanced?.poolId ?? '',
  length: props.field.advanced?.length ?? 12,
  minLength: props.field.advanced?.minLength ?? props.field.advanced?.length ?? 12,
  maxLength: props.field.advanced?.maxLength ?? props.field.advanced?.maxDigits ?? props.field.advanced?.length ?? 12,
  maxDigits: props.field.advanced?.maxDigits ?? 12,
  prefix: props.field.advanced?.prefix ?? '',
  dateFormat: props.field.advanced?.dateFormat ?? 'YYYY-MM-DDTHH:mm:ssZ',
  useUtc: props.field.advanced?.useUtc ?? false,
  seqStart: props.field.advanced?.seqStart ?? 1,
  seqCurrent: props.field.advanced?.seqCurrent ?? 0,
  autoGenerate: props.field.advanced?.autoGenerate ?? true,
  enumValues: [...(props.field.advanced?.enumValues ?? [])],
  devicePlatform: props.field.advanced?.devicePlatform ?? 'any',
  includeHyphens: props.field.advanced?.includeHyphens ?? false,
  groupSize: props.field.advanced?.groupSize ?? 4,
  charset: props.field.advanced?.charset ?? 'alphanumeric',
});

const newEnumVal = ref('');
const previewVal = ref('');

// addEnumOption appends a unique user-defined option to the field's enum list.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addEnumOption(): void {
  const val = newEnumVal.value.trim();
  if (!val) return;
  if (!draft.enumValues) draft.enumValues = [];
  if (!draft.enumValues.includes(val)) {
    draft.enumValues.push(val);
  }
  newEnumVal.value = '';
}

// removeEnumOption deletes an option from the enum list.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function removeEnumOption(index: number): void {
  draft.enumValues?.splice(index, 1);
}

// runPreview invokes Go PreviewAdvancedFieldValue to show a live generated sample.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function runPreview(): Promise<void> {
  if (draft.mode === 'pool') {
    const p = store.getPoolById(draft.poolId);
    previewVal.value = p ? p.activeValue || p.values[0] || '' : '';
    return;
  }
  const sampleField: SchemaFieldDef = {
    ...props.field,
    advanced: {
      ...draft,
      enumValues: [...(draft.enumValues ?? [])],
    },
  };
  previewVal.value = await wailsBridge.previewAdvancedFieldValue(sampleField);
}

// handleSave emits the configured SchemaFieldAdvanced object back to RequestEditor.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function handleSave(): void {
  const minL = Number(draft.minLength) || 0;
  const maxL = Number(draft.maxLength) || 0;
  emit('save', {
    mode: draft.mode || 'none',
    poolId: draft.mode === 'pool' ? draft.poolId || '' : '',
    length: maxL || Number(draft.length) || 12,
    minLength: minL,
    maxLength: maxL,
    maxDigits: maxL || Number(draft.maxDigits) || 12,
    prefix: draft.prefix ?? '',
    dateFormat: draft.dateFormat ?? 'YYYY-MM-DDTHH:mm:ssZ',
    useUtc: Boolean(draft.useUtc),
    seqStart: Number(draft.seqStart) || 1,
    seqCurrent: Number(draft.seqCurrent) || 0,
    autoGenerate: Boolean(draft.autoGenerate),
    enumValues: [...(draft.enumValues ?? [])],
    devicePlatform: draft.devicePlatform || 'any',
    includeHyphens: Boolean(draft.includeHyphens),
    groupSize: Number(draft.groupSize) || 4,
    charset: draft.charset || 'alphanumeric',
  });
}
</script>

<template>
  <div class="lp-modal-backdrop adv-backdrop" @click.self="emit('close')">
    <div class="lp-modal adv-modal">
      <div class="modal-top">
        <div class="title-stack">
          <span class="lp-section-header">{{ t('adv.title') }}</span>
          <span class="lp-badge">{{ field.path || field.label || 'field' }}</span>
        </div>
        <button class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
      </div>

      <div class="form-stack">
        <div>
          <label class="lp-label">{{ t('adv.modeLabel') }}</label>
          <select v-model="draft.mode" class="lp-select">
            <option value="none">{{ t('adv.modeNone') }}</option>
            <option value="random_numeric">{{ t('adv.modeRandomNumeric') }}</option>
            <option value="random_alphanumeric">{{ t('adv.modeRandomAlpha') }}</option>
            <option value="timestamp_rrn">{{ t('adv.modeTimestampRrn') }}</option>
            <option value="date_formatted">{{ t('adv.modeDateFormatted') }}</option>
            <option value="sequential">{{ t('adv.modeSequential') }}</option>
            <option value="device_model">{{ t('adv.modeDeviceModel') }}</option>
            <option value="device_serial">{{ t('adv.modeDeviceSerial') }}</option>
            <option value="enum">{{ t('adv.modeEnum') }}</option>
            <option value="pool">🎱 {{ t('adv.modePool') }}</option>
          </select>
        </div>

        <!-- Variable Pool Binding -->
        <template v-if="draft.mode === 'pool'">
          <div class="enum-box lp-card-muted">
            <label class="lp-label">{{ t('pools.bindSelectLabel') }}</label>
            <div class="enum-add-row">
              <select v-model="draft.poolId" class="lp-select">
                <option value="">-- {{ t('pools.pickPoolOption') }} --</option>
                <option v-for="p in availablePools" :key="p.id" :value="p.id">
                  {{ p.scope === 'variant' ? `[${store.getVariantById(p.variantId)?.name || p.variantId}]` : '[GLOBAL]' }}
                  {{ p.name }} ({{ p.activeValue || '—' }})
                </option>
              </select>
              <button
                type="button"
                class="lp-btn lp-btn-primary"
                @click="store.showVariablePoolsModal = true"
              >
                🎱 {{ t('pools.manageBtn') }}
              </button>
            </div>
            <div v-if="draft.poolId && store.getPoolById(draft.poolId)" class="lp-mono" style="font-size: 11px; color: var(--lp-accent-muted); margin-top: 6px;">
              {{ t('pools.activeValLabel') }}: <strong>{{ store.getPoolById(draft.poolId)?.activeValue || '—' }}</strong>
            </div>
          </div>
        </template>

        <!-- Device Model Options (Android-Model / iOS-Model / PC-Model) -->
        <template v-if="draft.mode === 'device_model'">
          <div>
            <label class="lp-label">{{ t('adv.devicePlatformLabel') }}</label>
            <select v-model="draft.devicePlatform" class="lp-select">
              <option value="any">{{ t('adv.platformAny') }}</option>
              <option value="android">{{ t('adv.platformAndroid') }}</option>
              <option value="ios">{{ t('adv.platformIos') }}</option>
              <option value="pc">{{ t('adv.platformPc') }}</option>
            </select>
          </div>
          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input v-model="draft.prefix" class="lp-input" placeholder="e.g. POS-" />
          </div>
          <label class="chk-row lp-mono">
            <input v-model="draft.autoGenerate" type="checkbox" />
            <span>{{ t('adv.autoGenLabel') }}</span>
          </label>
        </template>

        <!-- Device Serial Options (Length, Charset, With/Without Hyphens) -->
        <template v-if="draft.mode === 'device_serial'">
          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('adv.lengthLabel') }}</label>
              <input v-model.number="draft.length" type="number" min="4" max="64" class="lp-input" />
            </div>
            <div>
              <label class="lp-label">{{ t('adv.maxDigitsLabel') }}</label>
              <input v-model.number="draft.maxDigits" type="number" min="4" max="64" class="lp-input" />
            </div>
          </div>

          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('adv.charsetLabel') }}</label>
              <select v-model="draft.charset" class="lp-select">
                <option value="alphanumeric">{{ t('adv.charsetAlpha') }}</option>
                <option value="hex">{{ t('adv.charsetHex') }}</option>
                <option value="numeric">{{ t('adv.charsetNum') }}</option>
              </select>
            </div>
            <div>
              <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
              <input v-model="draft.prefix" class="lp-input" placeholder="e.g. SN" />
            </div>
          </div>

          <label class="chk-row lp-mono">
            <input v-model="draft.includeHyphens" type="checkbox" />
            <span>{{ t('adv.includeHyphensLabel') }}</span>
          </label>

          <div v-if="draft.includeHyphens">
            <label class="lp-label">{{ t('adv.groupSizeLabel') }}</label>
            <input v-model.number="draft.groupSize" type="number" min="2" max="12" class="lp-input" />
          </div>

          <label class="chk-row lp-mono">
            <input v-model="draft.autoGenerate" type="checkbox" />
            <span>{{ t('adv.autoGenLabel') }}</span>
          </label>
        </template>

        <!-- Formatted Date / Time Options -->
        <template v-if="draft.mode === 'date_formatted'">
          <div>
            <label class="lp-label">{{ t('adv.dateFormatLabel') }}</label>
            <input v-model="draft.dateFormat" class="lp-input lp-mono" placeholder="YYYY-MM-DDTHH:mm:ssZ" />
          </div>
          <div class="enum-chips">
            <button
              v-for="fmt in dateFormatPresets"
              :key="fmt"
              type="button"
              class="lp-btn lp-mono"
              :class="{ 'lp-btn-selected': draft.dateFormat === fmt }"
              style="padding: 3px 7px; font-size: 10.5px;"
              @click="draft.dateFormat = fmt"
            >
              {{ fmt }}
            </button>
          </div>
          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input v-model="draft.prefix" class="lp-input" placeholder="Opcional" />
          </div>
          <label class="chk-row lp-mono">
            <input v-model="draft.useUtc" type="checkbox" />
            <span>{{ t('adv.useUtcLabel') }}</span>
          </label>
          <label class="chk-row lp-mono">
            <input v-model="draft.autoGenerate" type="checkbox" />
            <span>{{ t('adv.autoGenLabel') }}</span>
          </label>
        </template>

        <!-- Dynamic Generator Options -->
        <template
          v-if="
            draft.mode === 'random_numeric' ||
            draft.mode === 'random_alphanumeric' ||
            draft.mode === 'timestamp_rrn' ||
            draft.mode === 'sequential'
          "
        >
          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('adv.minLengthLabel') }}</label>
              <input v-model.number="draft.minLength" type="number" min="1" max="64" class="lp-input" />
            </div>
            <div>
              <label class="lp-label">{{ t('adv.maxLengthLabel') }}</label>
              <input v-model.number="draft.maxLength" type="number" min="1" max="64" class="lp-input" />
            </div>
          </div>

          <div>
            <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
            <input v-model="draft.prefix" class="lp-input" placeholder="e.g. TXN" />
          </div>

          <div v-if="draft.mode === 'sequential' || draft.mode === 'timestamp_rrn'" class="two-col">
            <div>
              <label class="lp-label">{{ t('adv.seqStartLabel') }}</label>
              <input v-model.number="draft.seqStart" type="number" min="1" class="lp-input" />
            </div>
            <div>
              <label class="lp-label">{{ t('adv.seqCurrentLabel') }}</label>
              <input v-model.number="draft.seqCurrent" type="number" min="0" class="lp-input" />
            </div>
          </div>

          <label class="chk-row lp-mono">
            <input v-model="draft.autoGenerate" type="checkbox" />
            <span>{{ t('adv.autoGenLabel') }}</span>
          </label>
        </template>

        <!-- Enum Options -->
        <template v-if="draft.mode === 'enum'">
          <div class="enum-box lp-card-muted">
            <label class="lp-label">{{ t('adv.enumLabel') }}</label>
            <div class="enum-add-row">
              <input
                v-model="newEnumVal"
                class="lp-input"
                :placeholder="t('adv.enumPlaceholder')"
                @keyup.enter="addEnumOption"
              />
              <button class="lp-btn lp-btn-primary" @click="addEnumOption">
                {{ t('adv.enumAdd') }}
              </button>
            </div>
            <div class="enum-chips">
              <span
                v-for="(opt, idx) in draft.enumValues ?? []"
                :key="opt"
                class="enum-chip lp-mono"
              >
                {{ opt }}
                <button class="chip-del" @click="removeEnumOption(idx)">×</button>
              </span>
            </div>
          </div>
        </template>

        <!-- Live Preview -->
        <div v-if="draft.mode && draft.mode !== 'none'" class="preview-box lp-card-muted">
          <div class="preview-top">
            <span class="lp-label">{{ t('adv.previewLabel') }}</span>
            <button class="lp-btn tiny-btn" @click="runPreview">⚡ {{ t('adv.previewBtn') }}</button>
          </div>
          <div class="preview-val lp-mono">{{ previewVal || '—' }}</div>
        </div>

        <div class="modal-actions">
          <button class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
          <button class="lp-btn lp-btn-primary" @click="handleSave">{{ t('adv.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.adv-backdrop {
  z-index: 220;
}

.adv-modal {
  max-width: 540px;
}

.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 14px;
}

.title-stack {
  display: flex;
  align-items: center;
  gap: 8px;
}

.form-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.chk-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.enum-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.enum-add-row {
  display: flex;
  gap: 6px;
}

.enum-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.enum-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-accent-muted);
  border-radius: var(--lp-radius-sm);
  font-size: 11.5px;
  font-weight: 700;
}

.chip-del {
  border: none;
  background: transparent;
  color: var(--lp-error);
  cursor: pointer;
  padding: 0 2px;
}

.preview-box {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.preview-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.preview-val {
  font-size: 14px;
  font-weight: 800;
  color: var(--lp-accent-muted);
}

.tiny-btn {
  padding: 4px 8px;
  font-size: 11px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}
</style>
