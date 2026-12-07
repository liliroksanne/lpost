<!--
  Friendly Collapsible Quick-Start Tutorial Banner ("Guía rápida paso a paso") embedded in every major LPost workspace section.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{
  sectionKey: 'dashboard' | 'apis' | 'flows' | 'stress' | 'dbPrompt' | 'pools';
  compact?: boolean;
}>();

const { t } = useI18n();

const storageKey = computed(() => `lpost.guide.open.${props.sectionKey}`);
const isOpen = ref<boolean>(
  typeof localStorage !== 'undefined' ? localStorage.getItem(storageKey.value) === '1' : false,
);

function toggleGuide(): void {
  isOpen.value = !isOpen.value;
  try {
    localStorage.setItem(storageKey.value, isOpen.value ? '1' : '0');
  } catch {
    // Ignore storage quota issues.
  }
}
</script>

<template>
  <div class="guide-shell" :class="{ 'guide-compact': compact }">
    <div class="guide-bar">
      <button
        type="button"
        class="guide-toggle lp-mono"
        :aria-expanded="isOpen"
        @click="toggleGuide"
      >
        <span class="guide-ico">💡</span>
        <strong>{{ t(`guide.${sectionKey}.title`) }}</strong>
        <span class="guide-sub">{{ t(`guide.${sectionKey}.summary`) }}</span>
        <span class="guide-pill">
          {{ isOpen ? t('guide.hideBtn') : t('guide.showBtn') }}
        </span>
      </button>
    </div>

    <div v-if="isOpen" class="guide-body lp-card-muted">
      <p class="guide-intro">{{ t(`guide.${sectionKey}.whatFor`) }}</p>
      <div class="guide-steps">
        <div class="guide-step">
          <span class="step-num lp-mono">1</span>
          <div>
            <strong class="step-title">{{ t(`guide.${sectionKey}.step1Title`) }}</strong>
            <p class="step-desc">{{ t(`guide.${sectionKey}.step1Desc`) }}</p>
          </div>
        </div>
        <div class="guide-step">
          <span class="step-num lp-mono">2</span>
          <div>
            <strong class="step-title">{{ t(`guide.${sectionKey}.step2Title`) }}</strong>
            <p class="step-desc">{{ t(`guide.${sectionKey}.step2Desc`) }}</p>
          </div>
        </div>
        <div class="guide-step">
          <span class="step-num lp-mono">3</span>
          <div>
            <strong class="step-title">{{ t(`guide.${sectionKey}.step3Title`) }}</strong>
            <p class="step-desc">{{ t(`guide.${sectionKey}.step3Desc`) }}</p>
          </div>
        </div>
      </div>
      <div class="guide-tip lp-mono">
        ★ {{ t(`guide.${sectionKey}.tip`) }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.guide-shell {
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex-shrink: 0;
}

.guide-bar {
  display: flex;
  align-items: center;
}

.guide-toggle {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 10px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid color-mix(in srgb, var(--lp-accent) 42%, var(--lp-border));
  background: color-mix(in srgb, var(--lp-accent-soft) 55%, var(--lp-surface));
  color: var(--lp-text);
  font-size: 11px;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.14s ease, background 0.14s ease;
}

.guide-toggle:hover {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
}

.guide-ico {
  font-size: 13px;
  flex-shrink: 0;
}

.guide-sub {
  color: var(--lp-text-muted);
  font-weight: 400;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.guide-pill {
  margin-left: auto;
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 800;
  color: var(--lp-accent-hover);
  padding: 1px 7px;
  border-radius: 999px;
  border: 1px solid var(--lp-accent);
  background: var(--lp-surface);
}

.guide-body {
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  border: 1px solid color-mix(in srgb, var(--lp-accent) 35%, var(--lp-border));
}

.guide-intro {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text);
  line-height: 1.4;
}

.guide-steps {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
  gap: 8px;
}

.guide-step {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  padding: 7px 8px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
}

.step-num {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--lp-accent);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 800;
  flex-shrink: 0;
}

.step-title {
  display: block;
  font-size: 11.5px;
  color: var(--lp-text);
  margin-bottom: 2px;
}

.step-desc {
  margin: 0;
  font-size: 11px;
  color: var(--lp-text-muted);
  line-height: 1.35;
}

.guide-tip {
  font-size: 11px;
  color: var(--lp-accent-hover);
  background: var(--lp-surface);
  border-left: 3px solid var(--lp-accent);
  padding: 5px 8px;
  border-radius: 3px;
}

.guide-compact .guide-toggle {
  padding: 4px 8px;
  font-size: 10.5px;
}
</style>
