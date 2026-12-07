<!--
  Horizontal Client/Host Variants Strip Bar with collapsible per-variant Notes drawer, Clone-from-Variant modal, and safe Delete modal.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { ProjectVariant } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';
import HelpTipButton from '@/components/HelpTipButton.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

const colorPresets = [
  '#A90B6A',
  '#0E6F8C',
  '#16794B',
  '#8C6410',
  '#B4234A',
  '#7C3AED',
  '#2563EB',
  '#0F766E',
];

const notesOpen = ref(false);
const notesDraft = ref('');
const notesSavedFlash = ref(false);

// Modal state for creating, editing, or cloning a Variant.
const modalOpen = ref(false);
const modalMode = ref<'create' | 'edit' | 'clone'>('create');
const editingVariantId = ref('');
const draftName = ref('');
const draftColor = ref('#A90B6A');
const draftNotes = ref('');
const draftCopyFrom = ref('');
const draftCopyNotes = ref(true);
const savingModal = ref(false);

// Delete choice modal state so users can either keep APIs in General or delete them with the variant.
const deleteTarget = ref<ProjectVariant | null>(null);

// Right-click context menu on variant pills.
const ctxMenu = ref<
  | { open: false }
  | { open: true; x: number; y: number; variant: ProjectVariant }
>({ open: false });

// Drag-and-drop state for reordering Variants directly in the bar.
const draggingVariantId = ref<string | null>(null);
const dropTargetVariantId = ref<string | null>(null);

// Adaptive overflow measurement so Variants stay on one clean row and spill into a combobox when space is tight.
const pillsHostRef = ref<HTMLElement | null>(null);
const hostWidthPx = ref(720);
let resizeObserver: ResizeObserver | null = null;

const maxVisibleVariants = computed<number>(() => {
  const w = hostWidthPx.value;
  // Reserve space for "Todas" (~84px), optional "General" (~96px), and overflow combobox (~165px) if needed.
  const baseReserved = 92 + (generalApiCount.value > 0 ? 100 : 0);
  const available = Math.max(0, w - baseReserved);
  const perPill = 132;
  const fitAll = Math.floor(available / perPill);
  if (store.projectVariants.length <= fitAll) {
    return store.projectVariants.length;
  }
  return Math.max(1, Math.floor(Math.max(0, available - 170) / perPill));
});

const visibleVariants = computed<ProjectVariant[]>(() =>
  store.projectVariants.slice(0, maxVisibleVariants.value),
);

const overflowVariants = computed<ProjectVariant[]>(() =>
  store.projectVariants.slice(maxVisibleVariants.value),
);

const activeIsInOverflow = computed<boolean>(() =>
  overflowVariants.value.some((v) => v.id === store.activeVariantId),
);

// onOverflowSelect switches to a variant picked from the overflow combobox.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onOverflowSelect(event: Event): void {
  const val = (event.target as HTMLSelectElement).value;
  if (val !== '__more__') {
    void store.selectVariant(val);
  }
}

// onVariantDragStart starts drag-and-drop reordering of a Variant pill.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onVariantDragStart(variantId: string, event: DragEvent): void {
  draggingVariantId.value = variantId;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', variantId);
  }
}

// onVariantDragOver highlights the target Variant pill during drag.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onVariantDragOver(variantId: string, event: DragEvent): void {
  if (!draggingVariantId.value || draggingVariantId.value === variantId) return;
  event.preventDefault();
  dropTargetVariantId.value = variantId;
}

// onVariantDrop persists the reordered Variant sequence in SQLite via store.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onVariantDrop(targetId: string, event: DragEvent): Promise<void> {
  event.preventDefault();
  const fromId = draggingVariantId.value;
  onVariantDragEnd();
  if (!fromId || fromId === targetId) return;
  const ids = store.projectVariants.map((v) => v.id);
  const fromIdx = ids.indexOf(fromId);
  const toIdx = ids.indexOf(targetId);
  if (fromIdx === -1 || toIdx === -1) return;
  const next = [...ids];
  const [moved] = next.splice(fromIdx, 1);
  next.splice(toIdx, 0, moved);
  await store.reorderVariants(next);
}

function onVariantDragEnd(): void {
  draggingVariantId.value = null;
  dropTargetVariantId.value = null;
}

const activeSectionItems = computed<Array<{ variant?: string }>>(() => {
  if (store.uiState.activeSection === 'flows') return store.flowSummaries;
  if (store.uiState.activeSection === 'stress') return store.stressSummaries;
  return store.apiSummaries;
});

const totalApiCount = computed(() => activeSectionItems.value.length);

const generalApiCount = computed(
  () => activeSectionItems.value.filter((a) => !(a.variant ?? '').trim()).length,
);

// countItemsForVariant returns how many items in the current section (APIs, Flows, or Stress) belong to variantId.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function countItemsForVariant(variantId: string): number {
  return activeSectionItems.value.filter((a) => (a.variant ?? '').trim() === variantId).length;
}

// countApisForVariant returns how many APIs are linked to variantId (used in Create/Clone and Delete modals).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function countApisForVariant(variantId: string): number {
  return store.apiSummaries.filter((a) => (a.variant ?? '').trim() === variantId).length;
}

const totalProjectApiCount = computed(() => store.apiSummaries.length);
const generalProjectApiCount = computed(
  () => store.apiSummaries.filter((a) => !(a.variant ?? '').trim()).length,
);

watch(
  () => store.activeVariant,
  (v) => {
    if (v) {
      notesDraft.value = v.notes ?? '';
    } else {
      notesOpen.value = false;
      notesDraft.value = '';
    }
  },
  { immediate: true },
);

// openCreateModal opens the modal to add a new Variant with optional API copying.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openCreateModal(): void {
  closeContextMenu();
  modalMode.value = 'create';
  editingVariantId.value = '';
  draftName.value = '';
  draftColor.value = colorPresets[store.projectVariants.length % colorPresets.length];
  draftNotes.value = '';
  // Smart default: if user is viewing a specific variant, pre-select copying from it; else none.
  draftCopyFrom.value = store.activeVariant?.id ?? '';
  draftCopyNotes.value = true;
  modalOpen.value = true;
}

// openEditModal opens the modal to rename, recolor, or edit notes for an existing Variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openEditModal(v: ProjectVariant): void {
  closeContextMenu();
  modalMode.value = 'edit';
  editingVariantId.value = v.id;
  draftName.value = v.name;
  draftColor.value = v.color || '#A90B6A';
  draftNotes.value = v.notes || '';
  draftCopyFrom.value = '';
  draftCopyNotes.value = false;
  modalOpen.value = true;
}

// openCloneModal opens the modal pre-populated to clone an existing Variant's APIs and notes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openCloneModal(v: ProjectVariant): void {
  closeContextMenu();
  modalMode.value = 'clone';
  editingVariantId.value = '';
  draftName.value = `${v.name} 2`;
  draftColor.value = colorPresets[(store.projectVariants.length + 1) % colorPresets.length];
  draftNotes.value = v.notes || '';
  draftCopyFrom.value = v.id;
  draftCopyNotes.value = true;
  modalOpen.value = true;
}

// submitVariantModal validates and persists the created/edited/cloned Variant via Go SQLite service.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitVariantModal(): Promise<void> {
  const name = draftName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('variants.missingName'));
    return;
  }
  savingModal.value = true;
  try {
    const payload: ProjectVariant = {
      id: modalMode.value === 'edit' ? editingVariantId.value : '',
      name,
      notes: draftNotes.value,
      color: draftColor.value,
    };
    const copyFrom = modalMode.value === 'edit' ? '' : draftCopyFrom.value;
    const copyNotes = modalMode.value === 'edit' ? false : draftCopyNotes.value;
    await store.saveVariant(payload, copyFrom, copyNotes);
    modalOpen.value = false;
  } catch {
    // Error dialog is already shown by store.
  } finally {
    savingModal.value = false;
  }
}

// saveInlineNotes persists quick edits from the collapsible Notes drawer.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function saveInlineNotes(): Promise<void> {
  const v = store.activeVariant;
  if (!v) return;
  if (notesDraft.value === (v.notes ?? '')) return;
  await store.saveVariantNotes(v.id, notesDraft.value);
  notesSavedFlash.value = true;
  setTimeout(() => {
    notesSavedFlash.value = false;
  }, 1600);
}

// requestDeleteVariant prompts with safe delete options (keep APIs vs delete APIs).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function requestDeleteVariant(v: ProjectVariant): Promise<void> {
  closeContextMenu();
  const count = countApisForVariant(v.id);
  if (count === 0) {
    const ok = await store.askConfirm(
      t('variants.deleteModalTitle'),
      t('variants.deleteConfirmText', { name: v.name, count: 0 }),
      t('dialog.deleteConfirmBtn'),
    );
    if (ok) {
      await store.deleteVariant(v.id, false);
    }
    return;
  }
  deleteTarget.value = v;
}

// executeDeleteVariant completes variant removal according to the user's choice for linked APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function executeDeleteVariant(deleteAPIs: boolean): Promise<void> {
  if (!deleteTarget.value) return;
  const target = deleteTarget.value;
  deleteTarget.value = null;
  await store.deleteVariant(target.id, deleteAPIs);
}

function openVariantContextMenu(v: ProjectVariant, event: MouseEvent): void {
  const maxX = Math.max(8, window.innerWidth - 210);
  const maxY = Math.max(8, window.innerHeight - 165);
  midiSound.play('click');
  ctxMenu.value = {
    open: true,
    x: Math.min(Math.max(8, event.clientX), maxX),
    y: Math.min(Math.max(8, event.clientY), maxY),
    variant: v,
  };
}

function closeContextMenu(): void {
  if (ctxMenu.value.open) {
    ctxMenu.value = { open: false };
  }
}

function openNotesFromCtx(v: ProjectVariant): void {
  closeContextMenu();
  void store.selectVariant(v.id).then(() => {
    notesOpen.value = true;
  });
}

function onGlobalKey(e: KeyboardEvent): void {
  if (e.key === 'Escape') {
    closeContextMenu();
  }
}

onMounted(() => {
  window.addEventListener('click', closeContextMenu);
  window.addEventListener('keydown', onGlobalKey);
  if (pillsHostRef.value) {
    hostWidthPx.value = pillsHostRef.value.clientWidth || 720;
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver((entries) => {
        for (const entry of entries) {
          hostWidthPx.value = entry.contentRect.width || 720;
        }
      });
      resizeObserver.observe(pillsHostRef.value);
    }
  }
});

onBeforeUnmount(() => {
  window.removeEventListener('click', closeContextMenu);
  window.removeEventListener('keydown', onGlobalKey);
  if (resizeObserver) {
    resizeObserver.disconnect();
    resizeObserver = null;
  }
});
</script>

<template>
  <section class="variant-strip-wrap">
    <div class="variant-bar lp-card">
      <div class="variant-bar-left">
        <span class="variant-label lp-mono">{{ t('variants.barLabel') }}</span>
        <HelpTipButton
          title-key="variants.helpTitle"
          body-key="variants.helpBody"
        />

        <div ref="pillsHostRef" class="variant-pills">
          <button
            type="button"
            class="v-pill lp-mono"
            :class="{ active: store.activeVariantId === '' }"
            @click="store.selectVariant('')"
          >
            {{ t('variants.all') }}
            <span class="v-cnt">{{ totalApiCount }}</span>
          </button>

          <button
            v-if="store.projectVariants.length > 0 && generalApiCount > 0"
            type="button"
            class="v-pill lp-mono"
            :class="{ active: store.activeVariantId === '__general__' }"
            @click="store.selectVariant('__general__')"
          >
            {{ t('variants.general') }}
            <span class="v-cnt">{{ generalApiCount }}</span>
          </button>

          <button
            v-for="v in visibleVariants"
            :key="v.id"
            type="button"
            class="v-pill lp-mono"
            :class="{
              active: store.activeVariantId === v.id,
              'v-dragging': draggingVariantId === v.id,
              'v-drop-target': dropTargetVariantId === v.id,
            }"
            :style="
              store.activeVariantId === v.id
                ? { background: v.color || 'var(--lp-accent)', borderColor: v.color || 'var(--lp-accent)' }
                : undefined
            "
            :title="
              (v.notes ? `${v.name} — ${v.notes.slice(0, 90)}` : v.name) +
              ` (${t('variants.dragToReorderHint')})`
            "
            draggable="true"
            @dragstart="onVariantDragStart(v.id, $event)"
            @dragover="onVariantDragOver(v.id, $event)"
            @drop="onVariantDrop(v.id, $event)"
            @dragend="onVariantDragEnd"
            @click="store.selectVariant(v.id)"
            @contextmenu.prevent.stop="openVariantContextMenu(v, $event)"
          >
            <span class="v-grip" aria-hidden="true">⋮⋮</span>
            <span
              class="v-dot"
              :style="{
                background: store.activeVariantId === v.id ? '#FFFFFF' : v.color || 'var(--lp-accent)',
              }"
            />
            <span>{{ v.name }}</span>
            <span v-if="v.notes && v.notes.trim()" class="v-note-dot" aria-hidden="true">📝</span>
            <span class="v-cnt">{{ countItemsForVariant(v.id) }}</span>
          </button>

          <!-- Adaptive Overflow Combobox when Variants exceed available single-row width -->
          <select
            v-if="overflowVariants.length > 0"
            class="lp-select v-overflow-select lp-mono"
            :class="{ 'v-overflow-active': activeIsInOverflow }"
            :value="activeIsInOverflow ? store.activeVariantId : '__more__'"
            :title="t('variants.overflowComboTitle')"
            @change="onOverflowSelect"
          >
            <option value="__more__">
              {{ t('variants.moreVariantsOption', { count: overflowVariants.length }) }}
            </option>
            <option v-for="v in overflowVariants" :key="v.id" :value="v.id">
              {{ v.name }} ({{ countItemsForVariant(v.id) }})
            </option>
            <option value="">{{ t('variants.all') }} ({{ totalApiCount }})</option>
            <option v-if="generalApiCount > 0" value="__general__">
              {{ t('variants.general') }} ({{ generalApiCount }})
            </option>
          </select>
        </div>
      </div>

      <div class="variant-bar-right">
        <template v-if="store.activeVariant">
          <button
            type="button"
            class="v-act-btn lp-mono"
            :class="{ 'v-act-on': notesOpen, 'has-notes': !!(store.activeVariant.notes || '').trim() }"
            :title="t('variants.notesBtn')"
            @click="notesOpen = !notesOpen"
          >
            📝 {{ t('variants.notesBtn') }}
          </button>
          <button
            type="button"
            class="v-act-btn lp-mono"
            :title="t('variants.editBtn')"
            @click="openEditModal(store.activeVariant)"
          >
            ✎
          </button>
          <button
            type="button"
            class="v-act-btn lp-mono"
            :title="t('variants.cloneBtn')"
            @click="openCloneModal(store.activeVariant)"
          >
            ⧉
          </button>
          <button
            type="button"
            class="v-act-btn v-act-del lp-mono"
            :title="t('variants.deleteBtn')"
            @click="requestDeleteVariant(store.activeVariant)"
          >
            ×
          </button>
        </template>

        <button
          type="button"
          class="v-act-btn lp-mono"
          :title="t('pools.openTooltip')"
          @click="store.showVariablePoolsModal = true"
        >
          🎱 {{ t('pools.barBtn') }}
          <span v-if="store.projectPools.length > 0" class="v-cnt">{{ store.projectPools.length }}</span>
        </button>

        <button
          type="button"
          class="lp-btn lp-btn-primary v-new-btn"
          @click="openCreateModal"
        >
          {{ t('variants.newBtn') }}
        </button>
      </div>
    </div>

    <!-- Collapsible Per-Variant Notes Drawer -->
    <div v-if="notesOpen && store.activeVariant" class="notes-drawer lp-card">
      <div class="notes-head">
        <span class="lp-section-header notes-title">
          {{ t('variants.notesTitle', { name: store.activeVariant.name }) }}
        </span>
        <div class="notes-actions">
          <span v-if="notesSavedFlash" class="lp-badge lp-badge-success">{{ t('variants.notesSaved') }}</span>
          <button type="button" class="lp-btn lp-btn-primary notes-save-btn" @click="saveInlineNotes">
            {{ t('variants.notesSave') }}
          </button>
          <button type="button" class="v-act-btn lp-mono" @click="notesOpen = false">✕</button>
        </div>
      </div>
      <textarea
        v-model="notesDraft"
        class="lp-textarea notes-area"
        rows="3"
        :placeholder="t('variants.notesPlaceholder')"
        @blur="saveInlineNotes"
      />
    </div>

    <!-- Right-Click Context Menu on Variant Pills -->
    <Teleport to="body">
      <div
        v-if="ctxMenu.open"
        class="ctx-menu lp-card lp-mono"
        :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }"
        @click.stop
        @contextmenu.prevent
      >
        <div class="ctx-head">● {{ ctxMenu.variant.name }}</div>
        <button type="button" class="ctx-item" @click="openNotesFromCtx(ctxMenu.variant)">
          📝 {{ t('variants.notesBtn') }}
        </button>
        <button type="button" class="ctx-item" @click="openEditModal(ctxMenu.variant)">
          ✎ {{ t('variants.editBtn') }}
        </button>
        <button type="button" class="ctx-item" @click="openCloneModal(ctxMenu.variant)">
          ⧉ {{ t('variants.cloneBtn') }}
        </button>
        <div class="ctx-sep" />
        <button type="button" class="ctx-item ctx-del" @click="requestDeleteVariant(ctxMenu.variant)">
          × {{ t('variants.deleteBtn') }}
        </button>
      </div>
    </Teleport>

    <!-- Create / Edit / Clone Variant Modal -->
    <Teleport to="body">
      <div v-if="modalOpen" class="lp-modal-backdrop" @click.self="modalOpen = false">
        <div class="lp-modal variant-modal">
          <div class="v-modal-head">
            <span class="lp-section-header">
              {{
                modalMode === 'edit'
                  ? t('variants.modalEditTitle')
                  : modalMode === 'clone'
                    ? t('variants.modalCloneTitle')
                    : t('variants.modalCreateTitle')
              }}
            </span>
            <button type="button" class="lp-btn v-close-btn" @click="modalOpen = false">✕</button>
          </div>

          <div class="v-field">
            <label class="lp-label">{{ t('variants.nameLabel') }}</label>
            <input
              v-model="draftName"
              class="lp-input"
              :placeholder="t('variants.namePlaceholder')"
              @keyup.enter="submitVariantModal"
            />
          </div>

          <div class="v-field">
            <label class="lp-label">{{ t('variants.colorLabel') }}</label>
            <div class="color-swatches">
              <button
                v-for="hex in colorPresets"
                :key="hex"
                type="button"
                class="swatch-btn"
                :class="{ selected: draftColor === hex }"
                :style="{ background: hex }"
                @click="draftColor = hex"
              />
            </div>
          </div>

          <div v-if="modalMode !== 'edit'" class="v-field">
            <label class="lp-label">{{ t('variants.copyFromLabel') }}</label>
            <select v-model="draftCopyFrom" class="lp-select">
              <option value="">{{ t('variants.copyNoneOption') }}</option>
              <option v-if="generalProjectApiCount > 0" value="__general__">
                {{ t('variants.copyGeneralOption', { count: generalProjectApiCount }) }}
              </option>
              <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
                {{ v.name }} ({{ countApisForVariant(v.id) }} APIs)
              </option>
              <option v-if="totalProjectApiCount > 0" value="__all__">
                {{ t('variants.copyAllOption', { count: totalProjectApiCount }) }}
              </option>
            </select>
            <label
              v-if="draftCopyFrom && draftCopyFrom !== '__general__' && draftCopyFrom !== '__all__'"
              class="v-check-row lp-mono"
            >
              <input v-model="draftCopyNotes" type="checkbox" />
              <span>{{ t('variants.copyNotesCheck') }}</span>
            </label>
          </div>

          <div class="v-field">
            <label class="lp-label">{{ t('variants.notesFieldLabel') }}</label>
            <textarea
              v-model="draftNotes"
              class="lp-textarea"
              rows="4"
              :placeholder="t('variants.notesPlaceholder')"
            />
          </div>

          <div class="v-modal-actions">
            <button type="button" class="lp-btn" @click="modalOpen = false">
              {{ t('tabs.cancel') }}
            </button>
            <button
              type="button"
              class="lp-btn lp-btn-primary"
              :disabled="savingModal"
              @click="submitVariantModal"
            >
              {{ modalMode === 'edit' ? t('variants.saveBtn') : t('variants.createBtn') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Delete Variant Safe Choice Modal -->
    <Teleport to="body">
      <div v-if="deleteTarget" class="lp-modal-backdrop" @click.self="deleteTarget = null">
        <div class="lp-modal variant-del-modal">
          <div class="v-modal-head">
            <span class="lp-section-header">{{ t('variants.deleteModalTitle') }}</span>
            <button type="button" class="lp-btn v-close-btn" @click="deleteTarget = null">✕</button>
          </div>
          <p class="del-msg">
            {{
              t('variants.deleteConfirmText', {
                name: deleteTarget.name,
                count: countApisForVariant(deleteTarget.id),
              })
            }}
          </p>
          <div class="del-choices">
            <button type="button" class="lp-btn" @click="executeDeleteVariant(false)">
              {{ t('variants.deleteKeepApis') }}
            </button>
            <button type="button" class="lp-btn lp-btn-danger" @click="executeDeleteVariant(true)">
              {{ t('variants.deleteWithApis', { count: countApisForVariant(deleteTarget.id) }) }}
            </button>
            <button type="button" class="lp-btn" @click="deleteTarget = null">
              {{ t('tabs.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </section>
</template>

<style scoped>
.variant-strip-wrap {
  display: flex;
  flex-direction: column;
  gap: 5px;
  flex-shrink: 0;
}

.variant-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 5px 10px;
  flex-wrap: nowrap;
}

.variant-bar-left {
  display: flex;
  align-items: center;
  gap: 7px;
  flex: 1;
  min-width: 0;
  flex-wrap: nowrap;
}

.variant-label {
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: var(--lp-text-muted);
  text-transform: uppercase;
  flex-shrink: 0;
}

.variant-pills {
  display: flex;
  align-items: center;
  gap: 5px;
  flex: 1;
  min-width: 0;
  flex-wrap: nowrap;
  overflow: hidden;
}

.v-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  border-radius: 5px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
  color: var(--lp-text);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
  user-select: none;
  transition: background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease, opacity 0.14s ease;
}

.v-grip {
  font-size: 9px;
  opacity: 0.45;
  cursor: grab;
  letter-spacing: -1px;
}

.v-pill.v-dragging {
  opacity: 0.42;
}

.v-pill.v-drop-target {
  border-left: 3px solid var(--lp-accent);
  box-shadow: 0 0 0 1px var(--lp-accent);
}

.v-overflow-select {
  width: auto;
  min-width: 145px;
  max-width: 210px;
  padding: 3px 8px;
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
}

.v-overflow-select.v-overflow-active {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: #ffffff;
}

.v-overflow-select.v-overflow-active option {
  background: var(--lp-surface-elevated);
  color: var(--lp-text);
}

.v-pill:hover {
  border-color: var(--lp-accent-muted);
  background: var(--lp-surface-elevated);
}

.v-pill.active {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: #ffffff;
}

.v-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.v-note-dot {
  font-size: 10px;
  line-height: 1;
}

.v-cnt {
  font-size: 9.5px;
  opacity: 0.85;
  padding: 0 4px;
  border-radius: 3px;
  background: rgba(0, 0, 0, 0.08);
}

.v-pill.active .v-cnt {
  background: rgba(255, 255, 255, 0.22);
  color: #ffffff;
}

.variant-bar-right {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.v-act-btn {
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
  color: var(--lp-text);
  font-size: 10.5px;
  font-weight: 700;
  cursor: pointer;
}

.v-act-btn:hover {
  border-color: var(--lp-accent);
  color: var(--lp-accent-muted);
}

.v-act-btn.has-notes {
  background: var(--lp-info-soft);
  border-color: var(--lp-info-border);
  color: var(--lp-info);
}

.v-act-btn.v-act-on {
  background: var(--lp-selected-bg);
  border-color: var(--lp-accent);
  color: var(--lp-selected-text);
}

.v-act-del:hover {
  border-color: var(--lp-error);
  color: var(--lp-error);
  background: var(--lp-error-soft);
}

.v-new-btn {
  padding: 4px 10px;
  font-size: 10.5px;
}

.notes-drawer {
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  border-left: 3px solid var(--lp-accent);
}

.notes-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.notes-title {
  font-size: 10.5px;
}

.notes-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.notes-save-btn {
  padding: 3px 9px;
  font-size: 10px;
}

.notes-area {
  min-height: 62px;
  resize: vertical;
  font-size: 12px;
  line-height: 1.4;
}

.variant-modal {
  max-width: 500px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.variant-del-modal {
  max-width: 460px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.v-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.v-close-btn {
  padding: 3px 8px;
  font-size: 11px;
}

.v-field {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.color-swatches {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.swatch-btn {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}

.swatch-btn:hover {
  transform: scale(1.1);
}

.swatch-btn.selected {
  border-color: var(--lp-text);
  box-shadow: 0 0 0 2px var(--lp-surface-elevated);
}

.v-check-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--lp-text-muted);
  margin-top: 3px;
  cursor: pointer;
}

.v-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}

.del-msg {
  margin: 0;
  font-size: 13px;
  color: var(--lp-text);
}

.del-choices {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
