<!--
  Linux-Terminal Style Blocking Overlay with Animated Braille Spinner for Active HTTP & Workflow Executions.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from '@/services/i18nService';

defineProps<{
  commandLine: string;
  message: string;
}>();

const { t } = useI18n();

const brailleFrames = ['⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'];
const frameIdx = ref(0);
const elapsedSec = ref('0.0');

let spinTimer: ReturnType<typeof setInterval> | null = null;
let startedAt = 0;

const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const lightMotion = document.documentElement.dataset.motion === 'light';

function startSpinner() {
  if (spinTimer !== null) clearInterval(spinTimer);

  const animate = !reducedMotion.matches;
  if (!animate) frameIdx.value = 0;

  spinTimer = setInterval(() => {
    if (animate) frameIdx.value = (frameIdx.value + 1) % brailleFrames.length;
    elapsedSec.value = ((performance.now() - startedAt) / 1000).toFixed(1);
  }, reducedMotion.matches ? 500 : lightMotion ? 150 : 85);
}

onMounted(() => {
  startedAt = performance.now();
  startSpinner();
  reducedMotion.addEventListener('change', startSpinner);
});

onBeforeUnmount(() => {
  reducedMotion.removeEventListener('change', startSpinner);
  if (spinTimer !== null) {
    clearInterval(spinTimer);
    spinTimer = null;
  }
});
</script>

<template>
  <div class="term-overlay" role="status" aria-live="polite" @click.stop @mousedown.stop>
    <div class="term-card">
      <div class="term-chrome">
        <div class="term-dots">
          <span class="dot dot-pink" />
          <span class="dot dot-plum" />
          <span class="dot dot-muted" />
        </div>
        <span class="term-title lp-mono">{{ t('req.terminalTitle') }}</span>
      </div>

      <div class="term-body lp-mono">
        <div class="term-cmd">
          <span class="prompt">lpost@local:~$</span>
          <span class="cmd-text">{{ commandLine }}</span>
        </div>

        <div class="term-status">
          <span class="braille-spin" aria-hidden="true">{{ brailleFrames[frameIdx] }}</span>
          <span class="status-text">{{ message }}</span>
          <span class="term-cursor" aria-hidden="true">█</span>
        </div>

        <div class="term-footer" aria-hidden="true">
          <span>{{ t('req.elapsedLabel') }}: {{ elapsedSec }}s</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.term-overlay {
  position: absolute;
  inset: 0;
  z-index: 45;
  background: var(--lp-overlay-backdrop);
  backdrop-filter: var(--lp-motion-overlay-filter);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  cursor: wait;
}

.term-card {
  width: 100%;
  max-width: 460px;
  background: var(--lp-surface-elevated);
  border: 2px solid var(--lp-accent);
  border-radius: 8px;
  box-shadow: 0 16px 38px var(--lp-shadow), 0 0 0 3px var(--lp-accent-soft);
  overflow: hidden;
}

.term-chrome {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: var(--lp-surface);
  border-bottom: 1px solid var(--lp-border);
}

.term-dots {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
}

.dot-pink {
  background: var(--lp-accent);
}

.dot-plum {
  background: var(--lp-accent-muted);
}

.dot-muted {
  background: var(--lp-border);
}

.term-title {
  font-size: 11px;
  font-weight: 700;
  color: var(--lp-accent-muted);
  letter-spacing: 0.06em;
}

.term-body {
  padding: 16px 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  color: var(--lp-text);
}

.term-cmd {
  font-size: 11.5px;
  display: flex;
  gap: 6px;
  align-items: baseline;
  overflow: hidden;
}

.prompt {
  color: var(--lp-accent);
  font-weight: 800;
  flex-shrink: 0;
}

.cmd-text {
  color: var(--lp-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.term-status {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13.5px;
  font-weight: 700;
  color: var(--lp-text);
}

.braille-spin {
  font-size: 20px;
  line-height: 1;
  color: var(--lp-accent);
}

.term-cursor {
  color: var(--lp-accent);
  font-size: 12px;
  animation: lp-blink 0.9s steps(2, start) infinite;
}

.term-footer {
  font-size: 11px;
  color: var(--lp-text-muted);
  border-top: 1px dashed var(--lp-border);
  padding-top: 8px;
}

@keyframes lp-blink {
  0%,
  49% {
    opacity: 1;
  }
  50%,
  100% {
    opacity: 0.15;
  }
}
</style>
