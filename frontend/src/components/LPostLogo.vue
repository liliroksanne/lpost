<!--
  LPost Pink Linux-Console Monogram "L" Logo Component.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
withDefaults(
  defineProps<{
    size?: number;
  }>(),
  {
    size: 28,
  },
);
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 64 64"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    class="lpost-logo"
    aria-label="LPost"
  >
    <!-- Linux terminal frame in deep plum-charcoal with hot-pink console border -->
    <rect x="3" y="3" width="58" height="58" rx="10" fill="#1E161B" stroke="#EB5E9B" stroke-width="3" />
    <!-- Subtle Linux terminal top header strip -->
    <path d="M5 14H59" stroke="#9E3B6B" stroke-width="2" stroke-opacity="0.7" />
    <circle cx="12" cy="8.8" r="2" fill="#EB5E9B" />
    <circle cx="19" cy="8.8" r="2" fill="#9E3B6B" />
    <circle cx="26" cy="8.8" r="2" fill="#6E5D68" />
    <!-- Bold monospace pink "L" -->
    <path
      d="M19 22V48H39"
      stroke="#EB5E9B"
      stroke-width="6.5"
      stroke-linecap="square"
      stroke-linejoin="miter"
    />
    <!-- Linux console block cursor beside the L -->
    <rect x="43" y="42" width="8" height="8" rx="1" fill="#F8A8CA" class="cursor-blink" />
  </svg>
</template>

<style scoped>
.lpost-logo {
  display: inline-block;
  flex-shrink: 0;
  vertical-align: middle;
}

.cursor-blink {
  animation: lp-cursor 1.15s steps(2, start) infinite;
}

@keyframes lp-cursor {
  0%,
  49% {
    opacity: 1;
  }
  50%,
  100% {
    opacity: 0.25;
  }
}
</style>
