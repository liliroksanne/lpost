<!--
  Variable Pools Manager Modal: define Global or Variant-Local value pools (e.g. terminalSerialNumber, affiliation), pick the active value, and propagate it across all consuming APIs in 1 click.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import type { PoolAutoBindResult, SchemaFieldAdvanced, VariablePool } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

const scopeFilter = ref<'all' | 'global' | 'variant' | 'deleted'>('all');
const editing = ref(false);
const draftId = ref('');
const draftName = ref('');
const draftVariableName = ref('');
const draftPoolType = ref<'list' | 'generator'>('list');
const draftGenerator = ref<SchemaFieldAdvanced>({
  mode: 'timestamp_rrn',
  length: 12,
  maxDigits: 0,
  prefix: '',
  seqStart: 1,
  seqCurrent: 0,
  autoGenerate: true,
  devicePlatform: 'any',
  charset: 'alphanumeric',
  includeHyphens: true,
  groupSize: 4,
});
const generatorPreview = ref('');
const draftNameInput = ref<HTMLInputElement | null>(null);
const draftScope = ref<'global' | 'variant'>('global');
const draftVariantId = ref('');
const draftDesc = ref('');
const draftValues = ref<string[]>([]);
const draftActiveValue = ref('');
const newValueInput = ref('');
const propagationBanner = ref('');
const propagatingId = ref<string | null>(null);

// Auto-bind by variable name panel state.
const autoBindPoolId = ref<string | null>(null);
const autoBindFieldsInput = ref('');
const autoBindApplyValue = ref(true);
const autoBindBusy = ref(false);
const autoBindPreview = ref<PoolAutoBindResult | null>(null);

const filteredPools = computed<VariablePool[]>(() => {
  if (scopeFilter.value === 'deleted') {
    return store.deletedProjectPools;
  }
  const all = store.projectPools;
  if (scopeFilter.value === 'global') {
    return all.filter((p) => (p.scope || 'global') !== 'variant');
  }
  if (scopeFilter.value === 'variant') {
    return all.filter((p) => (p.scope || 'global') === 'variant');
  }
  return all;
});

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

const emvAidPresets = [
  { label: 'Visa', value: 'A0000000031010' },
  { label: 'Mastercard', value: 'A0000000041010' },
  { label: 'Amex', value: 'A000000025010801' },
  { label: 'Carnet', value: 'A0000007271000' },
];

const jsScriptTemplates = [
  {
    id: 'emv_custom',
    labelKey: 'adv.jsTplEmvCustom',
    code: `// Genera tags EMV completos para venta aprobada + tags extra
return lpost.emv({
  amount: ctx.amount || '150.00',
  currency: ctx.currency || '0484',
  country: ctx.country || '0484',
  aid: ctx.aid || 'A0000000031010',
  extraTags: { '9F1E': lpost.hexEncode('TERM0001') }
});`,
  },
  {
    id: 'emv_aes',
    labelKey: 'adv.jsTplEmvAes',
    code: `// Genera EMV TLV y lo cifra con AES-256-CBC (Base64)
const emvHex = lpost.emv({ amount: ctx.amount || '100.00' });
const key = '0123456789ABCDEF0123456789ABCDEF';
const iv  = '1234567890ABCDEF';
return lpost.aesEncrypt(emvHex, key, iv, 'aes-256-cbc', 'base64');`,
  },
  {
    id: 'hmac_token',
    labelKey: 'adv.jsTplHmac',
    code: `// Firma HMAC-SHA256 dinámica con timestamp y consecutivo
const payload = ctx.now + ':' + ctx.seq + ':' + lpost.randomDigits(6);
return lpost.hmacSha256('mi-secreto-pos', payload);`,
  },
  {
    id: 'des3_block',
    labelKey: 'adv.jsTplDes3',
    code: `// Cifrado 3DES-EDE (HEX) útil para bloques POS / DUKPT
const emvHex = lpost.emv({ amount: '50.00' });
const keyHex = '0123456789ABCDEFFEDCBA98765432100123456789ABCDEF';
return lpost.des3Encrypt(emvHex, keyHex, '0000000000000000', 'des-ede3-cbc');`,
  },
];

function applyJsTemplate(code: string): void {
  draftGenerator.value.script = code;
  void runGeneratorPreview();
}

function defaultPoolGenerator(): SchemaFieldAdvanced {
  return {
    mode: 'timestamp_rrn',
    length: 12,
    minLength: 12,
    maxLength: 12,
    maxDigits: 0,
    prefix: '',
    dateFormat: 'YYYY-MM-DDTHH:mm:ssZ',
    useUtc: false,
    seqStart: 1,
    seqCurrent: 0,
    autoGenerate: true,
    devicePlatform: 'any',
    charset: 'alphanumeric',
    includeHyphens: true,
    groupSize: 4,
    emvAmount: '100.00',
    emvCurrency: '0484',
    emvCountry: '0484',
    emvAid: 'A0000000031010',
    emvCvm: '420300',
    script: jsScriptTemplates[0].code,
  };
}

async function runGeneratorPreview(): Promise<void> {
  try {
    generatorPreview.value = await wailsBridge.previewAdvancedFieldValue({
      path: draftVariableName.value.trim() || 'preview',
      label: draftName.value.trim() || 'preview',
      type: 'string',
      required: false,
      defaultValue: '',
      advanced: { ...draftGenerator.value },
    });
  } catch (err) {
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  }
}

function openCreatePool(): void {
  editing.value = true;
  draftId.value = '';
  draftName.value = '';
  draftVariableName.value = '';
  draftPoolType.value = 'list';
  draftGenerator.value = defaultPoolGenerator();
  generatorPreview.value = '';
  draftScope.value = store.activeVariant ? 'variant' : 'global';
  draftVariantId.value = store.activeVariant?.id || store.projectVariants[0]?.id || '';
  draftDesc.value = '';
  draftValues.value = [];
  draftActiveValue.value = '';
  newValueInput.value = '';
}

function openEditPool(pool: VariablePool): void {
  editing.value = true;
  draftId.value = pool.id;
  draftName.value = pool.name;
  draftVariableName.value = pool.variableName || '';
  draftPoolType.value = pool.poolType === 'generator' ? 'generator' : 'list';
  draftGenerator.value = pool.generator ? { ...defaultPoolGenerator(), ...pool.generator } : defaultPoolGenerator();
  generatorPreview.value = '';
  draftScope.value = pool.scope === 'variant' ? 'variant' : 'global';
  draftVariantId.value = pool.variantId || store.projectVariants[0]?.id || '';
  draftDesc.value = pool.description || '';
  draftValues.value = [...(pool.values ?? [])];
  draftActiveValue.value = pool.activeValue || pool.values?.[0] || '';
  newValueInput.value = '';
}

async function duplicatePool(pool: VariablePool): Promise<void> {
  openEditPool(pool);
  draftId.value = '';
  const base = t('pools.copyName', { name: pool.name });
  const names = new Set(store.projectPools.map(({ name }) => name.trim().toLowerCase()));
  let name = base;
  for (let suffix = 2; names.has(name.toLowerCase()); suffix++) name = `${base} ${suffix}`;
  draftName.value = name;
  await nextTick();
  draftNameInput.value?.focus();
  draftNameInput.value?.select();
}

function addDraftValues(): void {
  const raw = newValueInput.value.trim();
  if (!raw) return;
  const parts = raw
    .split(/[\n,]+/)
    .map((s) => s.trim())
    .filter(Boolean);
  for (const part of parts) {
    if (!draftValues.value.includes(part)) {
      draftValues.value.push(part);
    }
  }
  if (!draftActiveValue.value && draftValues.value.length > 0) {
    draftActiveValue.value = draftValues.value[0];
  }
  newValueInput.value = '';
}

function removeDraftValue(idx: number): void {
  const removed = draftValues.value[idx];
  draftValues.value.splice(idx, 1);
  if (draftActiveValue.value === removed) {
    draftActiveValue.value = draftValues.value[0] || '';
  }
}

async function submitPool(): Promise<void> {
  const name = draftName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('pools.missingName'));
    return;
  }
  if (newValueInput.value.trim()) {
    addDraftValues();
  }
  await store.saveVariablePool({
    id: draftId.value,
    name,
    variableName: draftVariableName.value.trim(),
    poolType: draftPoolType.value,
    generator: draftPoolType.value === 'generator' ? { ...draftGenerator.value } : undefined,
    scope: draftScope.value,
    variantId: draftScope.value === 'variant' ? draftVariantId.value : '',
    values: [...draftValues.value],
    activeValue: draftActiveValue.value || draftValues.value[0] || '',
    description: draftDesc.value.trim(),
  });
  editing.value = false;
}

// openAutoBindPanel toggles the inline bulk-bind tool for a pool, pre-filling its defined variable name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openAutoBindPanel(pool: VariablePool): void {
  if (autoBindPoolId.value === pool.id) {
    autoBindPoolId.value = null;
    autoBindPreview.value = null;
    return;
  }
  autoBindPoolId.value = pool.id;
  autoBindFieldsInput.value = pool.variableName?.trim() || (/\s/.test(pool.name) ? '' : pool.name.trim());
  autoBindApplyValue.value = true;
  autoBindPreview.value = null;
}

// runAutoBind previews or applies bulk Pool conversion across all APIs matching the defined variable name(s).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function runAutoBind(pool: VariablePool, dryRun: boolean): Promise<void> {
  const fields = autoBindFieldsInput.value.trim();
  if (!fields) {
    store.showError(t('dialog.validationTitle'), t('pools.autoBindMissingField'));
    return;
  }
  autoBindBusy.value = true;
  try {
    const res = await store.autoBindVariablePool(pool.id, fields, autoBindApplyValue.value, dryRun);
    if (!res) return;
    if (dryRun) {
      autoBindPreview.value = res;
    } else {
      autoBindPreview.value = null;
      autoBindPoolId.value = null;
      propagationBanner.value = t('pools.autoBindDoneNotice', {
        name: pool.name,
        fields: res.matchedFieldCount,
        apis: res.matchedApiCount,
      });
      setTimeout(() => {
        propagationBanner.value = '';
      }, 4500);
    }
  } finally {
    autoBindBusy.value = false;
  }
}

async function handleDeletePool(pool: VariablePool): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('pools.confirmDelete', { name: pool.name }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteVariablePool(pool.id);
  }
}

async function handlePropagate(pool: VariablePool, val: string): Promise<void> {
  propagatingId.value = pool.id;
  try {
    const res = await store.propagateVariablePool(pool.id, val);
    if (res) {
      propagationBanner.value = t('pools.propagatedNotice', {
        name: pool.name,
        value: res.activeValue,
        count: res.updatedApiCount,
      });
      setTimeout(() => {
        propagationBanner.value = '';
      }, 3600);
    }
  } finally {
    propagatingId.value = null;
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="store.showVariablePoolsModal"
      class="lp-modal-backdrop"
      @click.self="store.showVariablePoolsModal = false"
    >
      <div class="lp-modal pools-modal">
        <div class="pools-head">
          <div class="pools-title-row">
            <span class="lp-section-header">🎱 {{ t('pools.title') }}</span>
            <span class="lp-badge">{{ store.projectPools.length }}</span>
          </div>
          <div class="pools-head-acts">
            <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="openCreatePool">
              {{ t('pools.newBtn') }}
            </button>
            <button type="button" class="lp-btn sm-btn" @click="store.showVariablePoolsModal = false">
              ✕
            </button>
          </div>
        </div>

        <SectionGuideBanner section-key="pools" compact />
        <p class="pools-desc">{{ t('pools.desc') }}</p>

        <div v-if="propagationBanner" class="prop-banner lp-mono">
          ✓ {{ propagationBanner }}
        </div>

        <!-- Inline Pool Create / Edit Form -->
        <div v-if="editing" class="pool-editor lp-card-muted">
          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('pools.nameLabel') }}</label>
              <input
                ref="draftNameInput"
                v-model="draftName"
                class="lp-input"
                :placeholder="t('pools.namePlaceholder')"
              />
            </div>
            <div>
              <label class="lp-label">{{ t('pools.scopeLabel') }}</label>
              <select v-model="draftScope" class="lp-select">
                <option value="global">🌐 {{ t('pools.scopeGlobal') }}</option>
                <option value="variant" :disabled="store.projectVariants.length === 0">
                  ● {{ t('pools.scopeVariant') }}
                </option>
              </select>
            </div>
          </div>

          <div v-if="draftScope === 'variant'" class="field-row">
            <label class="lp-label">{{ t('pools.variantLabel') }}</label>
            <select v-model="draftVariantId" class="lp-select">
              <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
                {{ v.name }}
              </option>
            </select>
          </div>

          <div class="two-col">
            <div>
              <label class="lp-label">{{ t('pools.variableNameLabel') }}</label>
              <input
                v-model="draftVariableName"
                class="lp-input lp-mono"
                :placeholder="t('pools.variableNamePlaceholder')"
              />
            </div>
            <div>
              <label class="lp-label">{{ t('pools.poolTypeLabel') }}</label>
              <select v-model="draftPoolType" class="lp-select">
                <option value="list">📋 {{ t('pools.poolTypeList') }}</option>
                <option value="generator">⚡ {{ t('pools.poolTypeGenerator') }}</option>
              </select>
            </div>
          </div>

          <div class="field-row">
            <label class="lp-label">{{ t('pools.descLabel') }}</label>
            <input v-model="draftDesc" class="lp-input" :placeholder="t('pools.descPlaceholder')" />
          </div>

          <!-- Generative Pool Settings (Timestamp/RRN, Formatted Date, Random Min/Max, Sequential, Device Serial/Model) -->
          <div v-if="draftPoolType === 'generator'" class="gen-pool-box">
            <div class="two-col">
              <div>
                <label class="lp-label">{{ t('adv.modeLabel') }}</label>
                <select v-model="draftGenerator.mode" class="lp-select">
                  <option value="emv_tlv">💳 {{ t('adv.modeEmvTlv') }}</option>
                  <option value="js_script">⚡ {{ t('adv.modeJsScript') }}</option>
                  <option value="timestamp_rrn">{{ t('adv.modeTimestampRrn') }}</option>
                  <option value="date_formatted">{{ t('adv.modeDateFormatted') }}</option>
                  <option value="random_numeric">{{ t('adv.modeRandomNumeric') }}</option>
                  <option value="random_alphanumeric">{{ t('adv.modeRandomAlpha') }}</option>
                  <option value="sequential">{{ t('adv.modeSequential') }}</option>
                  <option value="device_serial">{{ t('adv.modeDeviceSerial') }}</option>
                  <option value="device_model">{{ t('adv.modeDeviceModel') }}</option>
                </select>
              </div>
              <div>
                <label class="lp-label">{{ t('adv.prefixLabel') }}</label>
                <input v-model="draftGenerator.prefix" class="lp-input lp-mono" placeholder="Ej. RRN- / TERM-" />
              </div>
            </div>

            <!-- EMV Data Approved Sale TLV Tags Options -->
            <template v-if="draftGenerator.mode === 'emv_tlv'">
              <div class="two-col">
                <div>
                  <label class="lp-label">{{ t('adv.emvAmountLabel') }}</label>
                  <input
                    v-model="draftGenerator.emvAmount"
                    class="lp-input lp-mono"
                    placeholder="100.00"
                  />
                </div>
                <div>
                  <label class="lp-label">{{ t('adv.emvCvmLabel') }}</label>
                  <select v-model="draftGenerator.emvCvm" class="lp-select lp-mono">
                    <option value="420300">420300 · Online PIN</option>
                    <option value="1E0300">1E0300 · Firma / Signature</option>
                    <option value="1F0300">1F0300 · Sin CVM / Contactless</option>
                  </select>
                </div>
              </div>
              <div class="two-col">
                <div>
                  <label class="lp-label">{{ t('adv.emvCurrencyLabel') }}</label>
                  <input
                    v-model="draftGenerator.emvCurrency"
                    class="lp-input lp-mono"
                    placeholder="0484 (MXN)"
                  />
                </div>
                <div>
                  <label class="lp-label">{{ t('adv.emvCountryLabel') }}</label>
                  <input
                    v-model="draftGenerator.emvCountry"
                    class="lp-input lp-mono"
                    placeholder="0484 (MX)"
                  />
                </div>
              </div>
              <div class="field-row">
                <label class="lp-label">{{ t('adv.emvAidLabel') }}</label>
                <input
                  v-model="draftGenerator.emvAid"
                  class="lp-input lp-mono"
                  placeholder="A0000000031010"
                />
                <div class="val-chips">
                  <button
                    v-for="preset in emvAidPresets"
                    :key="preset.value"
                    type="button"
                    class="lp-btn sm-btn lp-mono"
                    :class="{ 'lp-btn-selected': draftGenerator.emvAid === preset.value }"
                    @click="draftGenerator.emvAid = preset.value"
                  >
                    {{ preset.label }}
                  </button>
                </div>
              </div>
              <small class="emv-tags-legend lp-mono">
                {{ t('adv.emvTagsIncludedHint') }}
              </small>
            </template>

            <!-- Programmable JavaScript Generator -->
            <template v-else-if="draftGenerator.mode === 'js_script'">
              <div class="field-row">
                <label class="lp-label">{{ t('adv.jsTemplatesLabel') }}</label>
                <div class="val-chips">
                  <button
                    v-for="tpl in jsScriptTemplates"
                    :key="tpl.id"
                    type="button"
                    class="lp-btn sm-btn lp-mono"
                    @click="applyJsTemplate(tpl.code)"
                  >
                    ⚡ {{ t(tpl.labelKey) }}
                  </button>
                </div>
              </div>
              <div class="field-row">
                <label class="lp-label">{{ t('adv.jsScriptLabel') }}</label>
                <textarea
                  v-model="draftGenerator.script"
                  class="lp-textarea lp-mono js-script-area"
                  rows="7"
                  :placeholder="t('adv.jsScriptPlaceholder')"
                />
                <small class="emv-tags-legend lp-mono">
                  {{ t('adv.jsHelpersHint') }}
                </small>
              </div>
            </template>

            <!-- Date / Time Formatted Options -->
            <template v-else-if="draftGenerator.mode === 'date_formatted'">
              <div class="field-row">
                <label class="lp-label">{{ t('adv.dateFormatLabel') }}</label>
                <input
                  v-model="draftGenerator.dateFormat"
                  class="lp-input lp-mono"
                  placeholder="YYYY-MM-DDTHH:mm:ssZ"
                />
                <div class="val-chips">
                  <button
                    v-for="fmt in dateFormatPresets"
                    :key="fmt"
                    type="button"
                    class="lp-btn sm-btn lp-mono"
                    :class="{ 'lp-btn-selected': draftGenerator.dateFormat === fmt }"
                    @click="draftGenerator.dateFormat = fmt"
                  >
                    {{ fmt }}
                  </button>
                </div>
              </div>
              <label class="autobind-check">
                <input v-model="draftGenerator.useUtc" type="checkbox" />
                <span>{{ t('adv.useUtcLabel') }}</span>
              </label>
            </template>

            <!-- Min / Max Length for Random, Timestamp RRN, Sequential, Device Serial -->
            <template v-else-if="draftGenerator.mode !== 'device_model'">
              <div class="two-col">
                <div>
                  <label class="lp-label">{{ t('adv.minLengthLabel') }}</label>
                  <input
                    v-model.number="draftGenerator.minLength"
                    type="number"
                    min="1"
                    max="64"
                    class="lp-input lp-mono"
                  />
                </div>
                <div>
                  <label class="lp-label">{{ t('adv.maxLengthLabel') }}</label>
                  <input
                    v-model.number="draftGenerator.maxLength"
                    type="number"
                    min="1"
                    max="64"
                    class="lp-input lp-mono"
                  />
                </div>
              </div>

              <div v-if="draftGenerator.mode === 'sequential'" class="field-row">
                <label class="lp-label">{{ t('adv.seqStartLabel') }}</label>
                <input v-model.number="draftGenerator.seqStart" type="number" min="0" class="lp-input lp-mono" />
              </div>
              <div v-else-if="draftGenerator.mode === 'device_serial'" class="two-col">
                <div>
                  <label class="lp-label">{{ t('adv.charsetLabel') }}</label>
                  <select v-model="draftGenerator.charset" class="lp-select">
                    <option value="alphanumeric">{{ t('adv.charsetAlpha') }}</option>
                    <option value="hex">{{ t('adv.charsetHex') }}</option>
                    <option value="numeric">{{ t('adv.charsetNum') }}</option>
                  </select>
                </div>
                <label class="autobind-check" style="align-self: end;">
                  <input v-model="draftGenerator.includeHyphens" type="checkbox" />
                  <span>{{ t('adv.includeHyphensLabel') }}</span>
                </label>
              </div>
            </template>

            <div v-if="draftGenerator.mode === 'device_model'" class="field-row">
              <label class="lp-label">{{ t('adv.devicePlatformLabel') }}</label>
              <select v-model="draftGenerator.devicePlatform" class="lp-select">
                <option value="any">{{ t('adv.platformAny') }}</option>
                <option value="android">{{ t('adv.platformAndroid') }}</option>
                <option value="ios">{{ t('adv.platformIos') }}</option>
                <option value="pc">{{ t('adv.platformPc') }}</option>
              </select>
            </div>

            <div class="gen-preview-row">
              <button type="button" class="lp-btn sm-btn" @click="runGeneratorPreview">
                🎲 {{ t('adv.previewBtn') }}
              </button>
              <code v-if="generatorPreview" class="gen-preview-output lp-mono">
                {{ generatorPreview }}
              </code>
            </div>
          </div>

          <div v-else class="field-row">
            <label class="lp-label">{{ t('pools.valuesLabel') }}</label>
            <div class="val-add-row">
              <input
                v-model="newValueInput"
                class="lp-input"
                :placeholder="t('pools.valuesPlaceholder')"
                @keyup.enter="addDraftValues"
              />
              <button type="button" class="lp-btn sm-btn" @click="addDraftValues">
                + {{ t('pools.addValBtn') }}
              </button>
            </div>
            <div class="val-chips">
              <div
                v-for="(val, idx) in draftValues"
                :key="val"
                class="val-chip lp-mono"
                :class="{ active: draftActiveValue === val }"
                @click="draftActiveValue = val"
              >
                <span v-if="draftActiveValue === val">★</span>
                <span>{{ val }}</span>
                <button type="button" class="chip-x" @click.stop="removeDraftValue(idx)">×</button>
              </div>
            </div>
          </div>

          <div class="editor-acts">
            <button type="button" class="lp-btn sm-btn" @click="editing = false">
              {{ t('tabs.cancel') }}
            </button>
            <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="submitPool">
              {{ t('pools.saveBtn') }}
            </button>
          </div>
        </div>

        <!-- Scope Filter Tabs -->
        <div class="scope-tabs">
          <button
            type="button"
            class="lp-btn sm-btn"
            :class="scopeFilter === 'all' ? 'lp-btn-primary' : ''"
            @click="scopeFilter = 'all'"
          >
            {{ t('pools.filterAll') }}
          </button>
          <button
            type="button"
            class="lp-btn sm-btn"
            :class="scopeFilter === 'global' ? 'lp-btn-primary' : ''"
            @click="scopeFilter = 'global'"
          >
            🌐 {{ t('pools.filterGlobal') }}
          </button>
          <button
            type="button"
            class="lp-btn sm-btn"
            :class="scopeFilter === 'variant' ? 'lp-btn-primary' : ''"
            @click="scopeFilter = 'variant'"
          >
            ● {{ t('pools.filterVariant') }}
          </button>
          <button
            v-if="store.deletedProjectPools.length > 0"
            type="button"
            class="lp-btn sm-btn"
            :class="scopeFilter === 'deleted' ? 'lp-btn-primary' : ''"
            @click="scopeFilter = 'deleted'"
          >
            🗑 {{ t('pools.filterDeleted') }} ({{ store.deletedProjectPools.length }})
          </button>
        </div>

        <!-- Pools List -->
        <div class="pools-list">
          <div v-if="filteredPools.length === 0" class="pools-empty lp-mono">
            {{ t('pools.empty') }}
          </div>

          <div v-for="pool in filteredPools" :key="pool.id" class="pool-card lp-card-muted">
            <div class="pool-card-top">
              <div class="pool-info">
                <span class="pool-name lp-mono">{{ pool.name }}</span>
                <span v-if="pool.poolType === 'generator'" class="lp-badge lp-badge-success lp-mono">
                  ⚡ {{ pool.generator?.mode || 'auto' }}
                </span>
                <span v-if="pool.variableName" class="lp-badge lp-mono pool-var-badge">
                  {{ pool.variableName }}
                </span>
                <span
                  class="lp-badge"

                >
                  {{
                    pool.scope === 'variant'
                      ? `● ${store.getVariantById(pool.variantId)?.name || pool.variantId}`
                      : `🌐 ${t('pools.scopeGlobalShort')}`
                  }}
                </span>
              </div>
              <div class="pool-card-acts">
                <template v-if="pool.deletedAt">
                  <span class="lp-badge lp-badge-warning">{{ t('pools.deletedFlag') }}</span>
                  <button
                    type="button"
                    class="lp-btn lp-btn-primary sm-btn"
                    @click="store.restoreVariablePool(pool.id)"
                  >
                    ↺ {{ t('pools.restoreBtn') }}
                  </button>
                </template>
                <template v-else>
                  <button
                    type="button"
                    class="lp-btn sm-btn"
                    :class="autoBindPoolId === pool.id ? 'lp-btn-selected' : ''"
                    :title="t('pools.autoBindTooltip')"
                    @click="openAutoBindPanel(pool)"
                  >
                    🔗 {{ t('pools.autoBindBtn') }}
                  </button>
                  <button type="button" class="lp-btn sm-btn" @click="openEditPool(pool)">
                    ✎ {{ t('variants.editBtn') }}
                  </button>
                  <button type="button" class="lp-btn sm-btn" @click="duplicatePool(pool)">
                    {{ t('pools.duplicateBtn') }}
                  </button>
                  <button type="button" class="lp-btn lp-btn-danger sm-btn" @click="handleDeletePool(pool)">
                    ×
                  </button>
                </template>
              </div>
            </div>

            <!-- Inline Bulk Auto-Bind by Variable Name Panel -->
            <div v-if="autoBindPoolId === pool.id" class="autobind-box">
              <div class="autobind-title lp-label">{{ t('pools.autoBindTitle') }}</div>
              <small class="autobind-hint">{{ t('pools.autoBindHint') }}</small>
              <input
                v-model="autoBindFieldsInput"
                class="lp-input lp-mono"
                :placeholder="t('pools.variableNamePlaceholder')"
                @keyup.enter="runAutoBind(pool, true)"
              />
              <label class="autobind-check">
                <input v-model="autoBindApplyValue" type="checkbox" />
                <span>{{ t('pools.autoBindApplyValLabel') }}</span>
              </label>
              <div class="autobind-acts">
                <button
                  type="button"
                  class="lp-btn sm-btn"
                  :disabled="autoBindBusy"
                  @click="runAutoBind(pool, true)"
                >
                  {{ t('pools.autoBindPreviewBtn') }}
                </button>
                <button
                  type="button"
                  class="lp-btn lp-btn-primary sm-btn"
                  :disabled="autoBindBusy"
                  @click="runAutoBind(pool, false)"
                >
                  ⚡ {{ t('pools.autoBindConfirmBtn') }}
                </button>
              </div>
              <div v-if="autoBindPreview && autoBindPreview.poolId === pool.id" class="autobind-preview lp-mono">
                <span v-if="autoBindPreview.matchedApiCount > 0">
                  {{
                    t('pools.autoBindPreviewFound', {
                      apis: autoBindPreview.matchedApiCount,
                      fields: autoBindPreview.matchedFieldCount,
                      list: autoBindPreview.updatedApiNames.slice(0, 8).join(', ') +
                        (autoBindPreview.updatedApiNames.length > 8 ? ` (+${autoBindPreview.updatedApiNames.length - 8})` : ''),
                    })
                  }}
                </span>
                <span v-else>{{ t('pools.autoBindPreviewEmpty') }}</span>
              </div>
            </div>

            <details class="pool-detail">
              <summary>{{ t('pools.valueCount', { count: pool.values.length }) }}</summary>
            <div v-if="pool.description" class="pool-sub">{{ pool.description }}</div>

            <div class="pool-values-row">
              <button
                v-for="val in pool.values"
                :key="val"
                type="button"
                class="val-chip lp-mono"
                :class="{ active: pool.activeValue === val }"
                :disabled="propagatingId === pool.id"
                :title="t('pools.clickToPropagateHint')"
                @click="handlePropagate(pool, val)"
              >
                <span v-if="pool.activeValue === val">★</span>
                <span>{{ val }}</span>
              </button>
            </div>

            <div class="pool-card-foot">
              <span class="active-label lp-mono">
                {{ t('pools.activeValLabel') }}: <strong>{{ pool.activeValue || '—' }}</strong>
              </span>
              <button
                type="button"
                class="lp-btn lp-btn-primary sm-btn"
                :disabled="!pool.activeValue || propagatingId === pool.id"
                @click="handlePropagate(pool, pool.activeValue)"
              >
                ⚡ {{ t('pools.propagateBtn') }}
              </button>
            </div>
            </details>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.pools-modal {
  max-width: 700px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pools-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.pools-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pools-head-acts {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sm-btn {
  padding: 4px 9px;
  font-size: 10.5px;
}

.pools-desc {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.prop-banner {
  padding: 7px 10px;
  border-radius: 5px;
  background: var(--lp-success-soft);
  border: 1px solid var(--lp-success-border);
  color: var(--lp-success);
  font-size: 11px;
  font-weight: 700;
}

.pool-var-badge {
  border-color: var(--lp-accent-muted);
  color: var(--lp-accent-muted);
}

.autobind-box {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 9px 10px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-canvas);
  border: 1px dashed var(--lp-accent-muted);
}

.autobind-hint {
  font-size: 11px;
  color: var(--lp-text-muted);
  line-height: 1.35;
}

.autobind-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--lp-text);
  cursor: pointer;
}

.autobind-acts {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.autobind-preview {
  padding: 6px 8px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-accent-soft);
  border: 1px solid var(--lp-accent-muted);
  font-size: 11px;
  line-height: 1.4;
}

.gen-pool-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 9px 10px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
}

.gen-preview-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pool-editor {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px;
  border-left: 3px solid var(--lp-accent);
}

.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.field-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.val-add-row {
  display: flex;
  gap: 6px;
}

.val-chips,
.pool-values-row {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 4px;
}

.val-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface-elevated);
  color: var(--lp-text);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.val-chip:hover {
  border-color: var(--lp-accent);
}

.val-chip.active {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: #ffffff;
}

.chip-x {
  border: none;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 0 2px;
  font-weight: 900;
}

.editor-acts {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
}

.scope-tabs {
  display: flex;
  gap: 5px;
}

.pools-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 48vh;
  overflow-y: auto;
}

.pools-empty {
  padding: 20px 10px;
  text-align: center;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.pool-detail {
  font-size: 11px;
  color: var(--lp-text-muted);
}
.pool-detail summary {
  cursor: pointer;
  width: fit-content;
}
.pool-detail[open] summary {
  margin-bottom: 6px;
}

.pool-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
}

.pool-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.pool-info {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.pool-name {
  font-size: 12.5px;
  font-weight: 800;
  color: var(--lp-text);
}

.pool-card-acts {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 5px;
}

.pool-sub {
  font-size: 11.5px;
  color: var(--lp-text-muted);
}

.pool-card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 5px;
  border-top: 1px dashed var(--lp-border);
  flex-wrap: wrap;
}

.active-label {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.active-label strong {
  color: var(--lp-accent-muted);
}

.emv-tags-legend {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  line-height: 1.4;
}

.js-script-area {
  font-size: 11.5px;
  line-height: 1.45;
  resize: vertical;
  min-height: 120px;
}

.gen-preview-output {
  display: block;
  max-width: 100%;
  word-break: break-all;
  padding: 5px 8px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-success);
  background: color-mix(in srgb, var(--lp-success) 10%, var(--lp-canvas));
  color: var(--lp-success);
  font-size: 11px;
  line-height: 1.4;
}
</style>
