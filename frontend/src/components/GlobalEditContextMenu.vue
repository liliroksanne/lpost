<!--
  Global Right-Click Edit Context Menu (Undo, Redo, Cut, Copy, Paste, Delete, Select All) for all inputs, textareas, Form fields, JSON editors, and text selections across LPost.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { pinCandidate, requestPin, type RequestPin } from '@/services/requestPin';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const { t } = useI18n();
const store = useWorkspaceStore();
const availablePin = ref<RequestPin | null>(null);

type EditableEl = HTMLInputElement | HTMLTextAreaElement;

const menu = ref<{
  open: boolean;
  x: number;
  y: number;
  mode: 'editable' | 'selection';
  readOnly: boolean;
  hasSelection: boolean;
  hasValue: boolean;
}>({
  open: false,
  x: 0,
  y: 0,
  mode: 'editable',
  readOnly: false,
  hasSelection: false,
  hasValue: false,
});

let targetEl: EditableEl | null = null;
let savedStart = 0;
let savedEnd = 0;
let savedWindowText = '';

const NON_TEXT_INPUT_TYPES = new Set([
  'checkbox',
  'radio',
  'button',
  'submit',
  'reset',
  'color',
  'range',
  'file',
  'hidden',
  'image',
]);

// isTextEditable checks whether an element supports text selection and clipboard editing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function isTextEditable(el: EventTarget | null): el is EditableEl {
  if (el instanceof HTMLTextAreaElement) {
    return !el.disabled;
  }
  if (el instanceof HTMLInputElement) {
    const type = (el.type || 'text').toLowerCase();
    return !el.disabled && !NON_TEXT_INPUT_TYPES.has(type);
  }
  return false;
}

// clampPos keeps the floating edit menu strictly inside the visible viewport.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function clampPos(clientX: number, clientY: number, menuW: number, menuH: number): { x: number; y: number } {
  return {
    x: Math.min(Math.max(8, clientX), Math.max(8, window.innerWidth - menuW - 8)),
    y: Math.min(Math.max(8, clientY), Math.max(8, window.innerHeight - menuH - 8)),
  };
}

// onContextMenu intercepts right-clicks on editable inputs/textareas or selected read-only text.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onContextMenu(event: MouseEvent): void {
  if (event.defaultPrevented) {
    closeMenu();
    return;
  }

  if (isTextEditable(event.target)) {
    event.preventDefault();
    const el = event.target;
    targetEl = el;
    const start = el.selectionStart ?? 0;
    const end = el.selectionEnd ?? start;
    savedStart = start;
    savedEnd = end;
    savedWindowText = '';

    availablePin.value = store.activeApi && !el.readOnly
      ? pinCandidate(store.activeApi, el, start, end)
      : null;
    const { x, y } = clampPos(event.clientX, event.clientY, 255, availablePin.value ? 286 : 250);
    midiSound.play('click');
    menu.value = {
      open: true,
      x,
      y,
      mode: 'editable',
      readOnly: el.readOnly,
      hasSelection: end > start,
      hasValue: el.value.length > 0,
    };
    return;
  }

  const selText = window.getSelection()?.toString() ?? '';
  if (selText.length > 0) {
    event.preventDefault();
    targetEl = null;
    savedWindowText = selText;
    const { x, y } = clampPos(event.clientX, event.clientY, 185, 58);
    midiSound.play('click');
    menu.value = {
      open: true,
      x,
      y,
      mode: 'selection',
      readOnly: true,
      hasSelection: true,
      hasValue: true,
    };
    return;
  }

  closeMenu();
}

function setRequestPin(): void {
  requestPin.value = availablePin.value;
  closeMenu();
}

function closeMenu(): void {
  if (menu.value.open) {
    menu.value.open = false;
  }
}

// applyReplacement replaces [start, end] inside targetEl and triggers Vue v-model reactivity cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function applyReplacement(el: EditableEl, start: number, end: number, insertText: string): void {
  el.focus();
  try {
    el.setSelectionRange(start, end);
    if (typeof el.setRangeText === 'function') {
      el.setRangeText(insertText, start, end, 'end');
    } else {
      el.value = el.value.slice(0, start) + insertText + el.value.slice(end);
      const caret = start + insertText.length;
      el.setSelectionRange(caret, caret);
    }
  } catch {
    el.value = el.value.slice(0, start) + insertText + el.value.slice(end);
  }
  el.dispatchEvent(new Event('input', { bubbles: true }));
  el.dispatchEvent(new Event('change', { bubbles: true }));
}

function doUndo(): void {
  const el = targetEl;
  closeMenu();
  if (!el) return;
  el.focus();
  document.execCommand('undo');
  el.dispatchEvent(new Event('input', { bubbles: true }));
}

function doRedo(): void {
  const el = targetEl;
  closeMenu();
  if (!el) return;
  el.focus();
  document.execCommand('redo');
  el.dispatchEvent(new Event('input', { bubbles: true }));
}

async function doCut(): Promise<void> {
  const el = targetEl;
  const start = savedStart;
  const end = savedEnd;
  closeMenu();
  if (!el || el.readOnly || end <= start) return;
  const selected = el.value.slice(start, end);
  try {
    await navigator.clipboard.writeText(selected);
  } catch {
    el.focus();
    el.setSelectionRange(start, end);
    document.execCommand('copy');
  }
  applyReplacement(el, start, end, '');
}

async function doCopy(): Promise<void> {
  const el = targetEl;
  const start = savedStart;
  const end = savedEnd;
  const winText = savedWindowText;
  const mode = menu.value.mode;
  closeMenu();
  if (mode === 'selection') {
    if (winText) {
      try {
        await navigator.clipboard.writeText(winText);
      } catch {
        document.execCommand('copy');
      }
    }
    return;
  }
  if (!el || end <= start) return;
  const selected = el.value.slice(start, end);
  try {
    await navigator.clipboard.writeText(selected);
  } catch {
    el.focus();
    el.setSelectionRange(start, end);
    document.execCommand('copy');
  }
}

async function doPaste(): Promise<void> {
  const el = targetEl;
  const start = savedStart;
  const end = savedEnd;
  closeMenu();
  if (!el || el.readOnly) return;
  try {
    const text = await navigator.clipboard.readText();
    applyReplacement(el, start, end, text);
  } catch {
    el.focus();
    el.setSelectionRange(start, end);
    document.execCommand('paste');
    el.dispatchEvent(new Event('input', { bubbles: true }));
  }
}

function doDelete(): void {
  const el = targetEl;
  const start = savedStart;
  const end = savedEnd;
  closeMenu();
  if (!el || el.readOnly || end <= start) return;
  applyReplacement(el, start, end, '');
}

function doSelectAll(): void {
  const el = targetEl;
  closeMenu();
  if (!el) return;
  el.focus();
  el.select();
}

function onKeyDown(e: KeyboardEvent): void {
  if (e.key === 'Escape') closeMenu();
}

onMounted(() => {
  window.addEventListener('contextmenu', onContextMenu);
  window.addEventListener('click', closeMenu);
  window.addEventListener('keydown', onKeyDown);
  window.addEventListener('scroll', closeMenu, true);
});

onBeforeUnmount(() => {
  window.removeEventListener('contextmenu', onContextMenu);
  window.removeEventListener('click', closeMenu);
  window.removeEventListener('keydown', onKeyDown);
  window.removeEventListener('scroll', closeMenu, true);
});
</script>

<template>
  <Teleport to="body">
    <div
      v-if="menu.open"
      class="ctx-menu edit-ctx-menu lp-card lp-mono"
      :style="{ left: menu.x + 'px', top: menu.y + 'px' }"
      @mousedown.prevent
      @click.stop
      @contextmenu.prevent
    >
      <template v-if="menu.mode === 'editable'">
        <template v-if="availablePin">
          <button type="button" class="ctx-item edit-row" @click="setRequestPin">
            <span>📌 {{ t('extract.pinAction') }}</span>
          </button>
          <div class="ctx-sep" />
        </template>
        <button type="button" class="ctx-item edit-row" :disabled="menu.readOnly" @click="doUndo">
          <span>↶ {{ t('editMenu.undo') }}</span>
          <span class="edit-kbd">Ctrl+Z</span>
        </button>
        <button type="button" class="ctx-item edit-row" :disabled="menu.readOnly" @click="doRedo">
          <span>↷ {{ t('editMenu.redo') }}</span>
          <span class="edit-kbd">Ctrl+Y</span>
        </button>
        <div class="ctx-sep" />
        <button
          type="button"
          class="ctx-item edit-row"
          :disabled="menu.readOnly || !menu.hasSelection"
          @click="doCut"
        >
          <span>✂ {{ t('editMenu.cut') }}</span>
          <span class="edit-kbd">Ctrl+X</span>
        </button>
        <button
          type="button"
          class="ctx-item edit-row"
          :disabled="!menu.hasSelection"
          @click="doCopy"
        >
          <span>📋 {{ t('editMenu.copy') }}</span>
          <span class="edit-kbd">Ctrl+C</span>
        </button>
        <button type="button" class="ctx-item edit-row" :disabled="menu.readOnly" @click="doPaste">
          <span>📥 {{ t('editMenu.paste') }}</span>
          <span class="edit-kbd">Ctrl+V</span>
        </button>
        <button
          type="button"
          class="ctx-item edit-row ctx-del"
          :disabled="menu.readOnly || !menu.hasSelection"
          @click="doDelete"
        >
          <span>⌫ {{ t('editMenu.delete') }}</span>
          <span class="edit-kbd">Del</span>
        </button>
        <div class="ctx-sep" />
        <button
          type="button"
          class="ctx-item edit-row"
          :disabled="!menu.hasValue"
          @click="doSelectAll"
        >
          <span>▣ {{ t('editMenu.selectAll') }}</span>
          <span class="edit-kbd">Ctrl+A</span>
        </button>
      </template>

      <template v-else>
        <button type="button" class="ctx-item edit-row" @click="doCopy">
          <span>📋 {{ t('editMenu.copy') }}</span>
          <span class="edit-kbd">Ctrl+C</span>
        </button>
      </template>
    </div>
  </Teleport>
</template>

<style scoped>
.edit-ctx-menu {
  z-index: 360;
  min-width: 210px;
}

.edit-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.edit-row:disabled {
  opacity: 0.42;
  cursor: not-allowed;
}

.edit-row:disabled:hover {
  background: transparent;
  border-color: transparent;
}

.edit-kbd {
  font-size: 9.5px;
  color: var(--lp-text-muted);
  font-weight: 600;
}
</style>
