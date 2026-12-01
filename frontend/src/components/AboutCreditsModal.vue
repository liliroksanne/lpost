<!--
  About, Mandatory Owner Attribution (Liliana Roksanne Diaz Maldonado), LICENSE Viewer & Language Settings Modal.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import LPostLogo from '@/components/LPostLogo.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

// onLanguageChange updates language preference via Go LocaleService.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onLanguageChange(event: Event): Promise<void> {
  const target = event.target as HTMLSelectElement;
  await store.setLanguage(target.value);
}
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="store.showAboutModal = false">
    <div class="lp-modal">
      <div class="modal-top">
        <div class="modal-brand">
          <LPostLogo :size="28" />
          <span class="lp-section-header">{{ t('about.title') }}</span>
        </div>
        <button class="lp-btn" @click="store.showAboutModal = false">
          {{ t('about.close') }}
        </button>
      </div>

      <div class="meta-grid lp-card-muted">
        <div>
          <span class="lp-label">{{ t('about.ownerLabel') }}</span>
          <div class="lp-mono owner-highlight">{{ store.appInfo.owner }}</div>
        </div>
        <div>
          <span class="lp-label">{{ t('about.versionLabel') }}</span>
          <div class="lp-mono">{{ store.appInfo.name }} {{ store.appInfo.version }}</div>
        </div>
        <div>
          <span class="lp-label">{{ t('about.osLocaleLabel') }}</span>
          <div class="lp-mono">
            {{ store.localeInfo.osLocale }} → {{ store.localeInfo.effective }}
          </div>
        </div>
        <div>
          <span class="lp-label">{{ t('about.dataDirLabel') }}</span>
          <div class="lp-mono path-text">{{ store.appInfo.dataDir }}</div>
        </div>
      </div>

      <div class="lang-box">
        <label class="lp-label">{{ t('app.languageLabel') }}</label>
        <select
          class="lp-select"
          :value="store.localeInfo.preference"
          @change="onLanguageChange"
        >
          <option value="auto">{{ t('app.languageAuto', { os: store.localeInfo.osLocale }) }}</option>
          <option value="en">{{ t('app.languageEn') }}</option>
          <option value="es">{{ t('app.languageEs') }}</option>
        </select>
      </div>

      <div>
        <label class="lp-label">{{ t('about.licenseLabel') }}</label>
        <pre class="license-box lp-mono">{{ store.appInfo.licenseText }}</pre>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}

.modal-brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 14px;
}

.owner-highlight {
  font-weight: 800;
  color: var(--lp-accent-muted);
}

.path-text {
  font-size: 12px;
  word-break: break-all;
}

.lang-box {
  margin-bottom: 14px;
}

.license-box {
  margin: 0;
  padding: 12px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  white-space: pre-wrap;
  font-size: 11px;
  max-height: 220px;
  overflow-y: auto;
  color: var(--lp-text);
}
</style>
