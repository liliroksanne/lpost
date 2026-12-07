<!--
  Light Cyberpunk Console Linux-Style Boot Splash ("Cargando LPost...") displayed cleanly on application startup.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import LPostLogo from '@/components/LPostLogo.vue';
import { useI18n } from '@/services/i18nService';

defineProps<{
  visible: boolean;
  step: number;
  version: string;
  owner: string;
}>();

const { t } = useI18n();
</script>

<template>
  <transition name="boot-fade">
    <div v-if="visible" class="boot-backdrop">
      <div class="boot-card lp-card">
        <div class="boot-header">
          <div class="boot-brand">
            <LPostLogo :size="32" />
            <div>
              <div class="lp-section-header boot-title">{{ t('boot.title') }}</div>
              <div class="boot-sub lp-mono">LPost {{ version }} — {{ owner }}</div>
            </div>
          </div>
          <span class="lp-badge">TTY0 // LPOST</span>
        </div>

        <div class="boot-console lp-mono">
          <div v-if="step >= 1" class="boot-line">
            <span class="ok-tag">[  OK  ]</span>
            <span>{{ t('boot.line1') }}</span>
          </div>
          <div v-if="step >= 2" class="boot-line">
            <span class="ok-tag">[  OK  ]</span>
            <span>{{ t('boot.line2') }}</span>
          </div>
          <div v-if="step >= 3" class="boot-line">
            <span class="ok-tag">[  OK  ]</span>
            <span>{{ t('boot.line3') }}</span>
          </div>
          <div v-if="step >= 4" class="boot-line">
            <span class="ok-tag">[  OK  ]</span>
            <span>{{ t('boot.line4') }}</span>
          </div>

          <div class="boot-prompt">
            <span class="prompt-prefix">lpost@boot:~$</span>
            <span>{{ t('boot.loading') }}</span>
            <span class="boot-cursor">█</span>
          </div>
        </div>

        <div class="boot-progress-track">
          <div class="boot-progress-bar" :style="{ transform: 'scaleX(' + Math.min(1, step / 4) + ')' }" />
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.boot-backdrop {
  position: fixed;
  inset: 0;
  z-index: 250;
  background: var(--lp-canvas);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.boot-card {
  width: min(600px, 92vw);
  padding: 22px 24px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  border: 2px solid var(--lp-accent);
  background: var(--lp-surface-elevated);
  box-shadow: 0 18px 46px rgba(30, 22, 27, 0.12);
}

.boot-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-bottom: 1px solid var(--lp-border);
  padding-bottom: 12px;
}

.boot-brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.boot-title {
  font-size: 13.5px;
}

.boot-sub {
  font-size: 11px;
  color: var(--lp-text-muted);
  margin-top: 2px;
}

.boot-console {
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: 5px;
  padding: 14px 16px;
  min-height: 148px;
  display: flex;
  flex-direction: column;
  gap: 7px;
  font-size: 12px;
  color: var(--lp-text);
}

.boot-line {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  line-height: 1.4;
}

.ok-tag {
  color: var(--lp-success);
  font-weight: 800;
  flex-shrink: 0;
}

.boot-prompt {
  margin-top: auto;
  padding-top: 8px;
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  color: var(--lp-accent-hover);
}

.prompt-prefix {
  color: var(--lp-accent-muted);
}

.boot-cursor {
  color: var(--lp-accent);
  animation: bootBlink 0.7s steps(2, start) infinite;
}

@keyframes bootBlink {
  to {
    visibility: hidden;
  }
}

.boot-progress-track {
  height: 7px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: 999px;
  overflow: hidden;
}

.boot-progress-bar {
  height: 100%;
  background: var(--lp-accent);
  transform-origin: left center;
  transition: transform var(--lp-motion-view) var(--lp-motion-ease);
}

.boot-fade-enter-active,
.boot-fade-leave-active {
  transition: opacity var(--lp-motion-view) var(--lp-motion-ease);
}

.boot-fade-enter-from,
.boot-fade-leave-to {
  opacity: 0;
}
</style>
