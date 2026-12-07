<!--
  Variable Pools Manager Modal: define Global or Variant-Local value pools (e.g. terminalSerialNumber, affiliation), pick the active value, and propagate it across all consuming APIs in 1 click.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import type { VariablePool } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const store = useWorkspaceStore();
const { t } = useI18n();

const scopeFilter = ref<'all' | 'global' | 'variant'>('all');
const editing = ref(false);
const draftId = ref('');
const draftName = ref('');
const draftNameInput = ref<HTMLInputElement | null>(null);
const draftScope = ref<'global' | 'variant'>('global');
const draftVariantId = ref('');
const draftDesc = ref('');
const draftValues = ref<string[]>([]);
const draftActiveValue = ref('');
const newValueInput = ref('');
const propagationBanner = ref('');
const propagatingId = ref<string | null>(null);

const filteredPools = computed<VariablePool[]>(() => {
  const all = store.projectPools;
  if (scopeFilter.value === 'global') {
    return all.filter((p) => (p.scope || 'global') !== 'variant');
  }
  if (scopeFilter.value === 'variant') {
    return all.filter((p) => (p.scope || 'global') === 'variant');
  }
  return all;
});

function openCreatePool(): void {
  editing.value = true;
  draftId.value = '';
  draftName.value = '';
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
    scope: draftScope.value,
    variantId: draftScope.value === 'variant' ? draftVariantId.value : '',
    values: [...draftValues.value],
    activeValue: draftActiveValue.value || draftValues.value[0] || '',
    description: draftDesc.value.trim(),
  });
  editing.value = false;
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

          <div class="field-row">
            <label class="lp-label">{{ t('pools.descLabel') }}</label>
            <input v-model="draftDesc" class="lp-input" :placeholder="t('pools.descPlaceholder')" />
          </div>

          <div class="field-row">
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
                <button type="button" class="lp-btn sm-btn" @click="openEditPool(pool)">
                  ✎ {{ t('variants.editBtn') }}
                </button>
                <button type="button" class="lp-btn sm-btn" @click="duplicatePool(pool)">
                  {{ t('pools.duplicateBtn') }}
                </button>
                <button type="button" class="lp-btn lp-btn-danger sm-btn" @click="handleDeletePool(pool)">
                  ×
                </button>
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
</style>
