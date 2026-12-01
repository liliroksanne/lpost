<!--
  Live Editable JSON Syntax-Highlighted Editor coloring keys, typed values, and {{variables}} in real time.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import { highlightJsonHtml } from '@/services/jsonHighlight';

const props = defineProps<{
  modelValue: string;
  placeholder?: string;
  searchQuery?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const preRef = ref<HTMLPreElement | null>(null);
const textareaRef = ref<HTMLTextAreaElement | null>(null);

// escapeHtml escapes special characters to match highlighted HTML text segments safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function escapeHtml(text: string): string {
  return text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');
}

// escapeRegExp escapes regex metacharacters for literal search matching.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

// applySearchHighlight wraps literal search matches inside HTML text nodes without corrupting syntax tags.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function applySearchHighlight(html: string, query: string): string {
  const clean = query.trim();
  if (!clean) return html;
  const escapedQuery = escapeRegExp(escapeHtml(clean));
  if (!escapedQuery) return html;
  const rx = new RegExp(`(${escapedQuery})`, 'gi');
  return html
    .split(/(<[^>]+>)/g)
    .map((part, idx) => (idx % 2 === 1 ? part : part.replace(rx, '<mark class="syn-search-hit">$1</mark>')))
    .join('');
}

const highlighted = computed(() => {
  const src = props.modelValue || '';
  const baseHtml = highlightJsonHtml(src) + (src.endsWith('\n') ? ' ' : '');
  return applySearchHighlight(baseHtml, props.searchQuery || '');
});

// scrollToRange scrolls the Raw JSON editor smoothly to the target character offset and highlights the selection.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function scrollToRange(start: number, end: number, focusEditor = false): void {
  const ta = textareaRef.value;
  if (!ta) return;
  const src = props.modelValue || '';
  const lineIndex = src.slice(0, Math.max(0, start)).split('\n').length - 1;
  const lineHeight = parseFloat(window.getComputedStyle(ta).lineHeight) || 19.4;
  const targetTop = Math.max(0, lineIndex * lineHeight - ta.clientHeight * 0.35);
  ta.scrollTop = targetTop;
  if (preRef.value) {
    preRef.value.scrollTop = targetTop;
    preRef.value.scrollLeft = ta.scrollLeft;
  }
  if (focusEditor) {
    ta.focus();
  }
  ta.setSelectionRange(start, end);
}

defineExpose({ scrollToRange });

// syncScroll keeps the highlighted backdrop locked to the textarea scroll offsets.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function syncScroll(event: Event): void {
  const ta = event.target as HTMLTextAreaElement;
  if (preRef.value) {
    preRef.value.scrollTop = ta.scrollTop;
    preRef.value.scrollLeft = ta.scrollLeft;
  }
}

// onInput propagates edits cleanly to v-model.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onInput(event: Event): void {
  emit('update:modelValue', (event.target as HTMLTextAreaElement).value);
}
</script>

<template>
  <div class="syn-editor-wrap">
    <pre
      ref="preRef"
      class="syn-backdrop lp-mono"
      aria-hidden="true"
      v-html="highlighted"
    />
    <textarea
      ref="textareaRef"
      :value="modelValue"
      class="syn-textarea lp-mono"
      :placeholder="placeholder"
      spellcheck="false"
      autocomplete="off"
      @input="onInput"
      @scroll="syncScroll"
    />
  </div>
</template>

<style scoped>
.syn-editor-wrap {
  position: relative;
  width: 100%;
  flex: 1;
  min-height: 360px;
  height: clamp(360px, 52vh, 720px);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface);
  overflow: hidden;
  resize: vertical;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.syn-editor-wrap:focus-within {
  border-color: var(--lp-accent);
  box-shadow: 0 0 0 2px var(--lp-accent-soft);
  background: var(--lp-surface-elevated);
}

.syn-backdrop,
.syn-textarea {
  position: absolute;
  inset: 0;
  margin: 0;
  padding: 10px 12px;
  font-size: 12.5px;
  line-height: 1.55;
  tab-size: 2;
  white-space: pre-wrap;
  word-wrap: break-word;
  overflow: auto;
  border: none;
  outline: none;
}

.syn-backdrop {
  pointer-events: none;
  color: var(--lp-text);
  z-index: 1;
}

.syn-textarea {
  z-index: 2;
  background: transparent;
  color: transparent;
  caret-color: var(--lp-accent-hover);
  resize: none;
}

.syn-textarea::placeholder {
  color: var(--lp-text-muted);
}

.syn-textarea::selection {
  background: rgba(235, 94, 155, 0.28);
  color: transparent;
}
</style>
