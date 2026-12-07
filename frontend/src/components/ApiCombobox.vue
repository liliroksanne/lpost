<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue';
import type { APISummary } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { filterApis } from '@/services/apiSearch';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{
  apis: readonly APISummary[];
  label: string;
  emptyLabel?: string;
  primaryVariant?: string;
  sameApiId?: string;
  disabled?: boolean;
}>();

const model = defineModel<string | undefined>({ required: true });
const { t } = useI18n();
const store = useWorkspaceStore();

const listId = useId();
const anchor = ref<HTMLElement | null>(null);
const input = ref<HTMLInputElement | null>(null);
const popup = ref<HTMLElement | null>(null);
const opened = ref(false);
const query = ref('');
const highlighted = ref(-1);
const position = ref<Record<string, string>>({});

function variantLabel(id: string): string {
  return store.getVariantById(id)?.name ?? id;
}

const selected = computed(() => props.apis.find((api) => api.id === model.value));
const displayValue = computed(() => selected.value?.name ?? (model.value || props.emptyLabel || ''));
const options = computed(() => {
  const results = filterApis(props.apis, query.value, variantLabel);
  const primary = props.primaryVariant;
  const grouped = primary && props.apis.some((api) => (api.variant ?? '') !== primary);
  const entries = grouped
    ? [
        ...results.filter((api) => (api.variant ?? '') === primary).map((api) => ({
          api, group: t('variants.activeVariantGroup', { name: variantLabel(primary) }),
        })),
        ...results.filter((api) => (api.variant ?? '') !== primary).map((api) => ({
          api, group: t('variants.otherVariantsGroup'),
        })),
      ]
    : results.map((api) => ({ api, group: '' }));
  const rows = entries.map(({ api, group }) => ({
    id: api.id,
    name: api.id === props.sameApiId ? `${api.name} (${t('extract.sameApi')})` : api.name,
    detail: [api.method, api.path, api.folder, variantLabel(api.variant ?? '')].filter(Boolean).join(' · '),
    group,
  }));

  if (props.emptyLabel !== undefined && !query.value.trim()) {
    rows.unshift({ id: '', name: props.emptyLabel, detail: '', group: '' });
  }
  return rows;
});

function reposition(event?: Event): void {
  if (!anchor.value || (event?.target instanceof Node && popup.value?.contains(event.target))) return;
  const box = anchor.value.getBoundingClientRect();
  if (box.bottom < 0 || box.top > window.innerHeight) {
    opened.value = false;
    return;
  }
  const availableBelow = window.innerHeight - box.bottom - 9;
  const availableAbove = box.top - 9;
  const above = availableBelow < 200 && availableAbove > availableBelow;
  const width = Math.min(Math.max(box.width, 285), window.innerWidth - 16);
  position.value = {
    left: `${Math.max(8, Math.min(box.left, window.innerWidth - width - 8))}px`,
    width: `${width}px`,
    maxHeight: `${Math.max(30, Math.min(310, above ? availableAbove : availableBelow))}px`,
    ...(above ? { bottom: `${window.innerHeight - box.top + 4}px` } : { top: `${box.bottom + 4}px` }),
  };
}

watch(opened, (open, _, onCleanup) => {
  if (!open) return;
  reposition();
  window.addEventListener('resize', reposition);
  window.addEventListener('scroll', reposition, true);
  onCleanup(() => {
    window.removeEventListener('resize', reposition);
    window.removeEventListener('scroll', reposition, true);
  });
});

watch(() => props.disabled, (disabled) => {
  if (disabled) opened.value = false;
});

function open(): void {
  if (props.disabled || opened.value) return;
  query.value = '';
  highlighted.value = options.value.findIndex((entry) => entry.id === model.value);
  opened.value = true;
  if (highlighted.value !== -1) revealOption();
}

function updateQuery(event: Event): void {
  if (event instanceof InputEvent && event.isComposing) return;
  open();
  query.value = (event.target as HTMLInputElement).value;
  highlighted.value = options.value.length ? 0 : -1;
  if (popup.value) popup.value.scrollTop = 0;
}

function revealOption(): void {
  void nextTick(() => {
    if (!opened.value || !popup.value) return;
    const option = document.getElementById(`${listId}-${highlighted.value}`);
    if (!option) return;
    const list = popup.value.getBoundingClientRect();
    const row = option.getBoundingClientRect();
    if (row.top < list.top) popup.value.scrollTop += row.top - list.top;
    if (row.bottom > list.bottom) popup.value.scrollTop += row.bottom - list.bottom;
  });
}

function choose(id: string): void {
  model.value = id;
  opened.value = false;
}

function toggle(): void {
  if (opened.value) {
    opened.value = false;
    return;
  }
  input.value?.focus();
  open();
}

function keydown(event: KeyboardEvent): void {
  if (event.isComposing) return;
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault();
    const wasOpen = opened.value;
    open();
    const count = options.value.length;
    if (!count) return;
    if (!wasOpen || highlighted.value < 0) {
      highlighted.value = event.key === 'ArrowDown' ? 0 : count - 1;
    } else {
      highlighted.value = (highlighted.value + (event.key === 'ArrowDown' ? 1 : -1) + count) % count;
    }
    revealOption();
  } else if (event.key === 'Enter' && opened.value) {
    event.preventDefault();
    const chosen = options.value[highlighted.value];
    if (chosen) choose(chosen.id);
  } else if (event.key === 'Escape' && opened.value) {
    event.preventDefault();
    event.stopPropagation();
    opened.value = false;
  }
}
</script>

<template>
  <div ref="anchor" class="api-combobox">
    <input
      ref="input"
      class="lp-input"
      type="text"
      role="combobox"
      aria-autocomplete="list"
      :aria-label="label"
      :aria-expanded="opened"
      :aria-controls="opened ? listId : undefined"
      :aria-activedescendant="opened && options[highlighted] ? listId + '-' + highlighted : undefined"
      :disabled="disabled"
      :value="opened ? query : displayValue"
      :placeholder="t('apiSearch.placeholder')"
      autocomplete="off"
      spellcheck="false"
      @focus="open"
      @click="open"
      @blur="opened = false"
      @input="updateQuery"
      @compositionend="updateQuery"
      @keydown="keydown"
    />
    <button
      type="button"
      class="api-arrow"
      :aria-label="label"
      :disabled="disabled"
      tabindex="-1"
      @mousedown.prevent
      @click="toggle"
    >▾</button>
    <Teleport to="body">
      <div v-if="opened" ref="popup" class="api-popup lp-card" :style="position">
        <div :id="listId" role="listbox" :aria-label="label">
          <template v-for="(option, index) in options" :key="option.id">
            <div v-if="option.group && options[index - 1]?.group !== option.group" class="api-group lp-label">
              {{ option.group }}
            </div>
            <div
              :id="listId + '-' + index"
              role="option"
              :aria-selected="model === option.id"
              class="api-option"
              :class="{ 'api-highlight': highlighted === index }"
              @mousedown.prevent
              @click="choose(option.id)"
            >
              <span class="api-name">{{ option.name }}</span>
              <span v-if="option.detail" class="api-detail lp-mono">{{ option.detail }}</span>
            </div>
          </template>
        </div>
        <div v-if="!options.length" class="api-empty lp-mono" role="status">{{ t('apiSearch.empty') }}</div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.api-combobox {
  position: relative;
  min-width: 0;
}

.api-combobox .lp-input {
  padding-right: 30px;
  text-overflow: ellipsis;
}

.api-arrow {
  position: absolute;
  inset: 1px 1px 1px auto;
  width: 28px;
  border: 0;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
}

.api-arrow:disabled {
  cursor: default;
}

.api-popup {
  position: fixed;
  z-index: 280;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 4px;
}

.api-group {
  display: block;
  padding: 7px 8px 4px;
}

.api-option {
  display: grid;
  gap: 2px;
  padding: 6px 8px;
  border-radius: var(--lp-radius-sm);
  cursor: pointer;
}

.api-option:hover,
.api-highlight {
  background: var(--lp-accent-soft);
  color: var(--lp-accent-hover);
}

.api-name {
  font-size: 12px;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.api-detail,
.api-empty {
  font-size: 11px;
  color: var(--lp-text-muted);
  overflow-wrap: anywhere;
}

.api-empty {
  padding: 8px;
}
</style>
