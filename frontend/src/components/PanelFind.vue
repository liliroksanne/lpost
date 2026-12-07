<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{ target: HTMLElement | null }>();
const { t } = useI18n();
const open = ref(false);
const query = ref('');
const matches = ref<Range[]>([]);
const index = ref(0);
const input = ref<HTMLInputElement | null>(null);
const id = useId();
const general = 'lp-find-' + id;
const focused = 'lp-find-active-' + id;
const rules = document.createElement('style');
rules.textContent = `::highlight(${general}) { background: var(--lp-warning-soft); color: var(--lp-text); } ::highlight(${focused}) { background: var(--lp-accent); color: white; }`;
document.head.append(rules);

function paint(): void {
  if (!CSS.highlights) return;
  CSS.highlights.delete(general);
  CSS.highlights.delete(focused);
  if (open.value && matches.value.length) {
    CSS.highlights.set(general, new Highlight(...matches.value));
    const active = new Highlight(matches.value[index.value]);
    active.priority = 1;
    CSS.highlights.set(focused, active);
  }
}

function reveal(): void {
  const range = matches.value[index.value];
  const target = props.target;
  if (!range || !target) return;
  let node = range.startContainer.parentElement;
  while (node && target.contains(node)) {
    if (node.scrollHeight > node.clientHeight && /auto|scroll/.test(getComputedStyle(node).overflowY)) {
      const row = range.getBoundingClientRect();
      const box = node.getBoundingClientRect();
      if (row.top < box.top || row.bottom > box.bottom) node.scrollTop += row.top - box.top - 12;
    }
    node = node.parentElement;
  }
}

function search(): void {
  const target = props.target;
  matches.value = [];
  index.value = 0;
  const phrase = query.value.trim();
  if (target && open.value && phrase) {
    const walker = document.createTreeWalker(target, NodeFilter.SHOW_TEXT);
    const offsets: { node: Text; start: number; end: number }[] = [];
    let text = '';
    for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
      const element = node.parentElement;
      if (!element || element.closest('[aria-hidden="true"], style, script') || !element.getClientRects().length) continue;
      const start = text.length;
      text += node.data;
      offsets.push({ node, start, end: text.length });
    }

    const escaped = phrase.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const pattern = new RegExp(escaped, 'giu');
    const ranges: Range[] = [];
    let nodeIndex = 0;
    for (const found of text.matchAll(pattern)) {
      const end = found.index + found[0].length;
      while (offsets[nodeIndex].end <= found.index) nodeIndex++;
      const first = offsets[nodeIndex];
      let lastIndex = nodeIndex;
      while (offsets[lastIndex].end < end) lastIndex++;
      const last = offsets[lastIndex];
      const range = document.createRange();
      range.setStart(first.node, found.index - first.start);
      range.setEnd(last.node, end - last.start);
      ranges.push(range);
      if (ranges.length >= 2000) break;
    }
    matches.value = ranges;
  }
  paint();
  reveal();
}

watch([open, query, () => props.target], (_, __, onCleanup) => {
  search();
  if (!open.value || !props.target) return;
  const observer = new MutationObserver(search);
  observer.observe(props.target, { childList: true, subtree: true, characterData: true });
  onCleanup(() => observer.disconnect());
}, { flush: 'post' });

function jump(delta: number): void {
  if (!matches.value.length) return;
  index.value = (index.value + delta + matches.value.length) % matches.value.length;
  paint();
  reveal();
}

async function show(): Promise<void> {
  open.value = true;
  await nextTick();
  input.value?.focus();
  input.value?.select();
}

function close(): void {
  open.value = false;
  query.value = '';
}

const count = computed(() => matches.value.length ? `${index.value + 1} / ${matches.value.length}` : '0');
defineExpose({ show });
onBeforeUnmount(() => {
  CSS.highlights?.delete(general);
  CSS.highlights?.delete(focused);
  rules.remove();
});
</script>

<template>
  <div v-if="open" class="panel-find">
    <input ref="input" v-model="query" class="lp-input" :aria-label="t('find.panel')" :placeholder="t('find.panel')"
      @keydown.enter.exact.prevent="jump(1)" @keydown.shift.enter.prevent="jump(-1)" @keydown.esc.stop="close" />
    <span class="lp-badge lp-mono" aria-live="polite">{{ count }}</span>
    <button type="button" class="lp-btn" :disabled="!matches.length" :title="t('req.searchPrev')" @click="jump(-1)">↑</button>
    <button type="button" class="lp-btn" :disabled="!matches.length" :title="t('req.searchNext')" @click="jump(1)">↓</button>
    <button type="button" class="lp-btn" :aria-label="t('tabs.close')" @click="close">×</button>
  </div>
</template>

<style scoped>
.panel-find {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}
.panel-find .lp-input {
  min-width: 0;
}
.panel-find .lp-btn {
  padding: 4px 7px;
}
</style>
