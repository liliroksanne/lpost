<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{
  title: string;
  unit: string;
  points: { time: number; value: number }[];
  duration: number;
  start?: number;
  ceiling?: number;
  tone?: 'primary' | 'secondary';
}>();
const { t } = useI18n();
const width = 320;
const height = 88;
const axis = 24;
const bottom = 70;
const top = 8;
const max = computed(() => Math.max(props.ceiling ?? 1, ...props.points.map((point) => point.value)));
const begin = computed(() => props.start ?? 0);
const end = computed(() => Math.max(begin.value + 1000, props.duration, props.points.at(-1)?.time ?? 0));
const coords = computed(() => props.points.map((point) => ({
  x: axis + (width - axis - 8) * (point.time - begin.value) / (end.value - begin.value),
  y: bottom - (bottom - top) * point.value / max.value,
})));
const polyline = computed(() => coords.value.map((point) => `${point.x},${point.y}`).join(' '));
const last = computed(() => props.points.at(-1)?.value);
const format = (value: number, digits = 1) => new Intl.NumberFormat(undefined, { maximumFractionDigits: digits }).format(value);
</script>

<template>
  <article class="time-chart lp-card-muted" :class="{ secondary: tone === 'secondary' }">
    <div class="chart-header">
      <span class="lp-label">{{ title }}</span>
      <strong v-if="last !== undefined" class="lp-mono">{{ format(last) }} {{ unit }}</strong>
    </div>
    <svg v-if="coords.length" :viewBox="`0 0 ${width} ${height}`" role="img"
      :aria-label="`${title} · ${format(last ?? 0)} ${unit}`" preserveAspectRatio="xMidYMid meet">
      <path :d="`M${axis} ${top}H${width - 8} M${axis} ${(top + bottom) / 2}H${width - 8} M${axis} ${bottom}H${width - 8}`" class="grid" />
      <polyline v-if="coords.length > 1" :points="polyline" class="series" />
      <circle :cx="coords.at(-1)?.x" :cy="coords.at(-1)?.y" r="2.6" class="last-point" />
      <text x="0" :y="top + 3">{{ format(max, 0) }}</text>
      <text x="10" :y="bottom + 3">0</text>
      <text :x="axis" y="85">{{ format(begin / 1000) }} s</text>
      <text :x="width - 8" y="85" text-anchor="end">{{ format(end / 1000) }} s</text>
    </svg>
    <small v-else>{{ t('stress.noChartSamples') }}</small>
  </article>
</template>

<style scoped>
.time-chart { display: grid; gap: 5px; min-width: 0; padding: 9px; }
.chart-header { display: flex; justify-content: space-between; align-items: center; gap: 6px; }
.chart-header strong { color: var(--lp-accent-muted); font-size: 12px; white-space: nowrap; }
.time-chart svg { width: 100%; display: block; min-height: 78px; }
.grid { stroke: var(--lp-border); stroke-width: 0.7; fill: none; }
.series { fill: none; stroke: var(--lp-accent); stroke-width: 1.8; vector-effect: non-scaling-stroke; }
.last-point { fill: var(--lp-accent); }
.secondary .series { stroke: var(--lp-info); }
.secondary .last-point { fill: var(--lp-info); }
.time-chart text, .time-chart small { fill: var(--lp-text-muted); color: var(--lp-text-muted); font: 9px var(--lp-font-mono); }
</style>
