<!--
  Pinned Settings, Cloud Backup, Preferences, and Mandatory License Hub View displayed under the ⚙ Settings tab.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const syncFeedback = ref('');
const syncError = ref('');

const syncStateLabel = computed(() => {
  switch (store.cloudDriveStatus.state) {
    case 'synced':
      return t('drive.statusSynced');
    case 'syncing':
      return t('drive.statusSyncing');
    case 'pending':
      return t('drive.statusPending');
    case 'error':
      return t('drive.statusError');
    default:
      return t('drive.statusDisconnected');
  }
});

// onLangChange switches interface language immediately and persists it.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onLangChange(e: Event): Promise<void> {
  midiSound.play('click');
  const sel = e.target as HTMLSelectElement;
  await store.setLanguage(sel.value);
}

// quickSync runs a manual Cloud Backup sync directly from the Settings Hub tab.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function quickSync(): Promise<void> {
  syncFeedback.value = '';
  syncError.value = '';
  midiSound.play('send');
  try {
    const res = await store.syncDriveNow('sync');
    if (res.status === 'conflict') {
      midiSound.play('toggle');
      syncFeedback.value = t('syncConflict.detectedBanner');
    } else {
      midiSound.play('success');
      syncFeedback.value = res.message;
    }
  } catch (err) {
    midiSound.play('error');
    syncError.value = err instanceof Error ? err.message : String(err);
  }
}

onMounted(() => {
  void store.refreshCloudDriveStatus();
});
</script>

<template>
  <section class="settings-hub">
    <div class="hub-top lp-card">
      <span class="lp-section-header">{{ t('settings.title') }}</span>
      <span class="lp-badge">{{ store.appInfo.name }} {{ store.appInfo.version }}</span>
    </div>

    <div class="hub-grid">
      <!-- Left Column: Cloud Backup & Workspace Preferences -->
      <div class="hub-col">
        <section class="lp-card hub-card">
          <div class="card-head">
            <span class="lp-section-header">{{ t('settings.cloudTitle') }}</span>
            <span class="sync-pill lp-mono" :class="'state-' + store.cloudDriveStatus.state">
              {{ syncStateLabel }}
            </span>
          </div>

          <div class="meta-rows lp-mono">
            <div>
              <span class="lp-label">{{ t('drive.selectedFolder') }}</span>
              <div class="meta-val">
                {{ store.cloudDriveStatus.folderPath || store.cloudDriveStatus.folderName || t('drive.noFolderSelected') }}
              </div>
            </div>
            <div>
              <span class="lp-label">{{ t('drive.lastSyncLabel') }}</span>
              <div class="meta-val">{{ store.cloudDriveStatus.lastSyncAt || t('drive.neverSynced') }}</div>
            </div>
          </div>

          <div class="action-row">
            <button type="button" class="lp-btn lp-btn-primary" @click="store.showDriveBackupModal = true">
              ☁ {{ t('settings.openCloudBtn') }}
            </button>
            <button
              v-if="store.cloudDriveStatus.connected && store.cloudDriveStatus.folderId"
              type="button"
              class="lp-btn"
              :disabled="store.syncingDrive"
              @click="quickSync"
            >
              {{ store.syncingDrive ? t('drive.syncing') : t('settings.syncNowBtn') }}
            </button>
          </div>

          <p v-if="syncFeedback" class="msg-ok lp-mono">{{ syncFeedback }}</p>
          <p v-if="syncError" class="msg-err lp-mono">{{ t('status.errorPrefix') }}{{ syncError }}</p>
        </section>

        <section class="lp-card hub-card">
          <span class="lp-section-header">{{ t('settings.prefsTitle') }}</span>

          <div>
            <label class="lp-label">{{ t('app.languageLabel') }}</label>
            <select
              class="lp-select"
              :value="store.localeInfo.preference"
              @change="onLangChange"
            >
              <option value="auto">{{ t('app.languageAuto', { os: store.localeInfo.osLocale }) }}</option>
              <option value="en">{{ t('app.languageEn') }}</option>
              <option value="es">{{ t('app.languageEs') }}</option>
            </select>
          </div>

          <div class="pref-row">
            <span class="lp-mono pref-text">
              {{ store.uiState.themeMode === 'dark' ? t('settings.themeDarkLabel') : t('settings.themeLightLabel') }}
            </span>
            <button
              type="button"
              class="lp-btn lp-btn-primary"
              @click="store.toggleThemeMode()"
            >
              {{ store.uiState.themeMode === 'dark' ? t('app.themeLight') : t('app.themeDark') }}
            </button>
          </div>

          <div class="pref-row">
            <span class="lp-mono pref-text">
              {{ store.uiState.midiSoundEnabled ? t('settings.midiEnabled') : t('settings.midiDisabled') }}
            </span>
            <button
              type="button"
              class="lp-btn"
              :class="store.uiState.midiSoundEnabled ? 'lp-btn-primary' : 'lp-btn-selected'"
              @click="store.toggleMidiSound()"
            >
              {{ store.uiState.midiSoundEnabled ? t('app.midiOn') : t('app.midiOff') }}
            </button>
          </div>

          <div class="action-row">
            <button type="button" class="lp-btn lp-btn-primary" @click="store.showImportExportModal = true">
              ⇄ {{ t('app.importExportButton') }}
            </button>
          </div>
        </section>
      </div>

      <!-- Right Column: About, Ownership & Mandatory License -->
      <div class="hub-col">
        <section class="lp-card hub-card license-card">
          <span class="lp-section-header">{{ t('about.title') }}</span>

          <div class="about-grid">
            <div>
              <span class="lp-label">{{ t('about.ownerLabel') }}</span>
              <div class="owner-highlight lp-mono">{{ store.appInfo.owner }}</div>
            </div>
            <div>
              <span class="lp-label">{{ t('about.versionLabel') }}</span>
              <div class="meta-val lp-mono">{{ store.appInfo.name }} {{ store.appInfo.version }}</div>
            </div>
            <div>
              <span class="lp-label">{{ t('about.osLocaleLabel') }}</span>
              <div class="meta-val lp-mono">{{ store.localeInfo.osLocale }} → {{ store.localeInfo.effective }}</div>
            </div>
            <div>
              <span class="lp-label">{{ t('about.dataDirLabel') }}</span>
              <div class="meta-val lp-mono break-all">{{ store.appInfo.dataDir }}</div>
            </div>
          </div>

          <div class="license-wrap">
            <span class="lp-label">{{ t('about.licenseLabel') }}</span>
            <pre class="license-box lp-mono">{{ store.appInfo.licenseText }}</pre>
          </div>
        </section>
      </div>
    </div>
  </section>
</template>

<style scoped>
.settings-hub {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-y: auto;
  padding-right: 2px;
}

.hub-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
}

.hub-grid {
  display: grid;
  grid-template-columns: 1fr 1.15fr;
  gap: 10px;
  align-items: start;
}

@media (max-width: 960px) {
  .hub-grid {
    grid-template-columns: 1fr;
  }
}

.hub-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hub-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.sync-pill {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
}

.sync-pill.state-synced {
  color: var(--lp-success);
  border-color: var(--lp-success);
}

.sync-pill.state-syncing,
.sync-pill.state-pending {
  color: var(--lp-warning);
  border-color: var(--lp-warning);
}

.sync-pill.state-error {
  color: var(--lp-error);
  border-color: var(--lp-error);
}

.meta-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.meta-val {
  font-size: 12px;
  color: var(--lp-text);
}

.break-all {
  word-break: break-all;
}

.owner-highlight {
  font-size: 13px;
  font-weight: 800;
  color: var(--lp-accent-hover);
}

.pref-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 10px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: 4px;
}

.pref-text {
  font-size: 12px;
  color: var(--lp-text);
}

.action-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.about-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.license-wrap {
  display: flex;
  flex-direction: column;
}

.license-box {
  margin: 0;
  padding: 12px;
  max-height: 280px;
  overflow-y: auto;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  font-size: 11px;
  line-height: 1.5;
  white-space: pre-wrap;
  color: var(--lp-text);
}

.msg-ok {
  margin: 0;
  font-size: 12px;
  font-weight: 700;
  color: var(--lp-success);
}

.msg-err {
  margin: 0;
  font-size: 12px;
  font-weight: 700;
  color: var(--lp-error);
}
</style>
