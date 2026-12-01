<!--
  Cloud Backup Modal ("Respaldo en la Nube") offering two modes:
  1) Easy Desktop Cloud Folder (Google Drive G:\Mi unidad\lpost, OneDrive, Dropbox — zero API setup)
  2) Direct Google Drive API OAuth 2.0 (with 3-step guide & cloud folder browser).
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import { midiSound } from '@/services/midiSoundService';
import HelpTipButton from '@/components/HelpTipButton.vue';
import type { CloudDriveFolder, DetectedCloudFolder } from '@/models/workspace';

const store = useWorkspaceStore();
const { t } = useI18n();

const backupMode = ref<'desktop' | 'api'>(
  store.cloudDriveStatus.provider === 'google-drive' && store.cloudDriveStatus.connected ? 'api' : 'desktop',
);

// Desktop Cloud Folder state (Google Drive Desktop, OneDrive, Dropbox).
const detectedFolders = ref<DetectedCloudFolder[]>([]);
const desktopPath = ref(
  store.cloudDriveStatus.provider === 'local-folder' ? store.cloudDriveStatus.folderPath || '' : '',
);

// Direct Google Drive API state.
const selectedApiProvider = ref('google-drive');
const clientId = ref(store.cloudDriveStatus.clientId || '');
const clientSecret = ref('');
const showGuide = ref(!store.cloudDriveStatus.hasClientId);

// Shared backup options.
const autoSync = ref(store.cloudDriveStatus.autoSync);
const scrubSecrets = ref(store.cloudDriveStatus.scrubSecrets);

// Google Drive API folder browser state.
const breadcrumbs = ref<{ id: string; name: string }[]>([{ id: 'root', name: t('drive.myDrive') }]);
const folders = ref<CloudDriveFolder[]>([]);
const loadingFolders = ref(false);
const folderSearch = ref('');
const newFolderName = ref('');

const feedback = ref('');
const errText = ref('');

const currentParent = computed(() => breadcrumbs.value[breadcrumbs.value.length - 1]);
const currentPathLabel = computed(() => breadcrumbs.value.map((b) => b.name).join(' / '));
const apiProviders = computed(() =>
  store.cloudDriveStatus.providers.filter((p) => p.id !== 'local-folder'),
);

const statusBadgeLabel = computed(() => {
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

// switchMode changes between Easy Desktop Folder mode and Direct Google Drive API mode.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function switchMode(mode: 'desktop' | 'api'): void {
  midiSound.play('click');
  backupMode.value = mode;
  feedback.value = '';
  errText.value = '';
}

// handleBrowseDesktop opens the native OS directory chooser and fills desktopPath.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleBrowseDesktop(): Promise<void> {
  midiSound.play('click');
  try {
    const picked = await store.browseLocalBackupFolder(desktopPath.value.trim());
    if (picked) {
      desktopPath.value = picked;
    }
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

// handlePickDetected applies a 1-click auto-detected Google Drive / OneDrive / Dropbox folder and connects immediately.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handlePickDetected(item: DetectedCloudFolder): Promise<void> {
  desktopPath.value = item.suggestedPath;
  await handleSaveDesktopFolder();
}

// handleSaveDesktopFolder creates/binds the chosen desktop cloud folder with zero OAuth required.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSaveDesktopFolder(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  const path = desktopPath.value.trim();
  if (!path) {
    store.showError(t('dialog.validationTitle'), t('drive.desktopMissingPath'));
    return;
  }
  try {
    const st = await store.selectLocalBackupFolder(path, autoSync.value, scrubSecrets.value);
    midiSound.play('success');
    feedback.value = `${t('drive.desktopConnected')}: ${st.folderPath}`;
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
    midiSound.play('error');
  }
}

// openStepUrl opens the exact Google Cloud Console setup step in the user's default browser.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function openStepUrl(url: string): Promise<void> {
  midiSound.play('click');
  try {
    await wailsBridge.openExternalURL(url);
  } catch {
    window.open(url, '_blank');
  }
}

// loadFolders fetches subfolders for the current breadcrumb folder from Google Drive API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function loadFolders(): Promise<void> {
  if (!store.cloudDriveStatus.connected || store.cloudDriveStatus.provider !== 'google-drive') {
    folders.value = [];
    return;
  }
  loadingFolders.value = true;
  errText.value = '';
  try {
    folders.value = await store.listDriveFolders(currentParent.value.id, folderSearch.value.trim());
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  } finally {
    loadingFolders.value = false;
  }
}

// handleSaveOptions persists autoSync and scrubSecrets for whichever backup mode is currently active.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSaveOptions(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  try {
    if (store.cloudDriveStatus.provider === 'local-folder' && store.cloudDriveStatus.folderPath) {
      await store.selectLocalBackupFolder(store.cloudDriveStatus.folderPath, autoSync.value, scrubSecrets.value);
    } else {
      await store.saveDriveConfig({
        provider: store.cloudDriveStatus.provider || selectedApiProvider.value,
        clientId: clientId.value.trim(),
        clientSecret: clientSecret.value.trim(),
        autoSync: autoSync.value,
        scrubSecrets: scrubSecrets.value,
      });
    }
    midiSound.play('save');
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

// handleSaveDriveConfig saves Google Drive API OAuth Client ID/secret locally.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSaveDriveConfig(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  try {
    await store.saveDriveConfig({
      provider: selectedApiProvider.value,
      clientId: clientId.value.trim(),
      clientSecret: clientSecret.value.trim(),
      autoSync: autoSync.value,
      scrubSecrets: scrubSecrets.value,
    });
    clientSecret.value = '';
    midiSound.play('save');
    feedback.value = t('bootstrap.saved');
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
    midiSound.play('error');
  }
}

// handleLoginDrive saves credentials if typed, then launches browser OAuth 2.0 sign-in for Google Drive API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleLoginDrive(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  if (!clientId.value.trim() && !store.cloudDriveStatus.hasClientId) {
    showGuide.value = true;
    store.showError(t('dialog.validationTitle'), t('drive.missingClientId'));
    return;
  }
  try {
    midiSound.play('send');
    await store.saveDriveConfig({
      provider: selectedApiProvider.value,
      clientId: clientId.value.trim(),
      clientSecret: clientSecret.value.trim(),
      autoSync: autoSync.value,
      scrubSecrets: scrubSecrets.value,
    });
    clientSecret.value = '';
    await store.loginDrive();
    midiSound.play('success');
    breadcrumbs.value = [{ id: 'root', name: t('drive.myDrive') }];
    await loadFolders();
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
    midiSound.play('error');
  }
}

// handleDisconnect confirms and disconnects the active cloud backup connection without touching local SQLite projects.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleDisconnect(): Promise<void> {
  const confirmed = await store.askConfirm(
    t('drive.title'),
    t('drive.confirmDisconnect'),
    t('drive.disconnectBtn'),
  );
  if (!confirmed) return;
  feedback.value = '';
  errText.value = '';
  try {
    await store.disconnectDrive();
    midiSound.play('delete');
    folders.value = [];
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

async function openSubfolder(folder: CloudDriveFolder): Promise<void> {
  midiSound.play('click');
  breadcrumbs.value.push({ id: folder.id, name: folder.name });
  folderSearch.value = '';
  await loadFolders();
}

async function navigateUp(): Promise<void> {
  if (breadcrumbs.value.length <= 1) return;
  midiSound.play('click');
  breadcrumbs.value.pop();
  folderSearch.value = '';
  await loadFolders();
}

async function jumpToBreadcrumb(index: number): Promise<void> {
  midiSound.play('click');
  breadcrumbs.value = breadcrumbs.value.slice(0, index + 1);
  folderSearch.value = '';
  await loadFolders();
}

async function pickFolder(folder: CloudDriveFolder): Promise<void> {
  feedback.value = '';
  errText.value = '';
  const pathStr = `${currentPathLabel.value} / ${folder.name}`;
  try {
    await store.selectDriveFolder(folder.id, folder.name, pathStr);
    midiSound.play('save');
    feedback.value = `${t('drive.selectedFolder')}: ${pathStr}`;
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

async function pickCurrentFolder(): Promise<void> {
  feedback.value = '';
  errText.value = '';
  try {
    await store.selectDriveFolder(currentParent.value.id, currentParent.value.name, currentPathLabel.value);
    midiSound.play('save');
    feedback.value = `${t('drive.selectedFolder')}: ${currentPathLabel.value}`;
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
  }
}

async function handleCreateAndSelectFolder(): Promise<void> {
  const cleanName = newFolderName.value.trim();
  if (!cleanName) {
    store.showError(t('dialog.validationTitle'), t('drive.missingFolderName'));
    return;
  }
  feedback.value = '';
  errText.value = '';
  try {
    const created = await store.createDriveFolder(currentParent.value.id, cleanName);
    newFolderName.value = '';
    const pathStr = `${currentPathLabel.value} / ${created.name}`;
    await store.selectDriveFolder(created.id, created.name, pathStr);
    midiSound.play('success');
    feedback.value = `${t('drive.selectedFolder')}: ${pathStr}`;
    await loadFolders();
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
    midiSound.play('error');
  }
}

// handleSync triggers a manual sync, push, or pull against either the desktop cloud folder or Google Drive API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSync(direction: 'sync' | 'push' | 'pull'): Promise<void> {
  feedback.value = '';
  errText.value = '';
  midiSound.play('send');
  try {
    const res = await store.syncDriveNow(direction);
    if (res.status === 'conflict') {
      midiSound.play('toggle');
      feedback.value = t('syncConflict.detectedBanner');
    } else {
      midiSound.play('success');
      feedback.value = res.message;
    }
  } catch (err) {
    errText.value = err instanceof Error ? err.message : String(err);
    midiSound.play('error');
  }
}

onMounted(async () => {
  await store.refreshCloudDriveStatus();
  try {
    detectedFolders.value = await store.detectDesktopCloudFolders();
  } catch {
    detectedFolders.value = [];
  }
  clientId.value = store.cloudDriveStatus.clientId || '';
  autoSync.value = store.cloudDriveStatus.autoSync;
  scrubSecrets.value = store.cloudDriveStatus.scrubSecrets;

  if (store.cloudDriveStatus.provider === 'local-folder') {
    backupMode.value = 'desktop';
    desktopPath.value = store.cloudDriveStatus.folderPath || '';
  } else if (store.cloudDriveStatus.provider === 'google-drive' && store.cloudDriveStatus.connected) {
    backupMode.value = 'api';
    await loadFolders();
  } else {
    backupMode.value = 'desktop';
    if (!desktopPath.value && detectedFolders.value.length > 0) {
      desktopPath.value = detectedFolders.value[0].suggestedPath;
    }
  }
  showGuide.value = !store.cloudDriveStatus.hasClientId && !store.cloudDriveStatus.connected;
});
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="store.showDriveBackupModal = false">
    <div class="lp-modal drive-modal">
      <div class="modal-top">
        <div class="title-row">
          <span class="lp-section-header">{{ t('drive.title') }}</span>
          <span class="sync-pill lp-mono" :class="'state-' + store.cloudDriveStatus.state">
            {{ statusBadgeLabel }}
          </span>
        </div>
        <button class="lp-btn" @click="store.showDriveBackupModal = false">
          {{ t('bootstrap.skip') }}
        </button>
      </div>

      <!-- 2-Option Backup Mode Selector -->
      <section class="lp-card sub-card">
        <label class="lp-label">{{ t('drive.modeTitle') }}</label>
        <div class="mode-grid">
          <button
            type="button"
            class="mode-card"
            :class="{ active: backupMode === 'desktop' }"
            @click="switchMode('desktop')"
          >
            <strong>{{ t('drive.modeDesktopTitle') }}</strong>
            <span>{{ t('drive.modeDesktopDesc') }}</span>
          </button>
          <button
            type="button"
            class="mode-card"
            :class="{ active: backupMode === 'api' }"
            @click="switchMode('api')"
          >
            <strong>{{ t('drive.modeApiTitle') }}</strong>
            <span>{{ t('drive.modeApiDesc') }}</span>
          </button>
        </div>
      </section>

      <!-- OPTION 1: EASY DESKTOP CLOUD FOLDER (Google Drive G:\Mi unidad, OneDrive, Dropbox) -->
      <div v-if="backupMode === 'desktop'" class="drive-body">
        <section class="lp-card sub-card">
          <label class="lp-label">{{ t('drive.desktopTitle') }}</label>

          <div
            v-if="store.cloudDriveStatus.provider === 'local-folder' && store.cloudDriveStatus.connected"
            class="connected-banner"
          >
            <div class="connected-meta">
              <span class="lp-label">{{ t('drive.desktopConnected') }}</span>
              <strong class="lp-mono selected-folder">📁 {{ store.cloudDriveStatus.folderPath }}</strong>
            </div>
            <button type="button" class="lp-btn lp-btn-danger sm-btn" @click="handleDisconnect">
              {{ t('drive.disconnectBtn') }}
            </button>
          </div>

          <!-- 1-Click Auto-Detected Desktop Cloud Folders -->
          <div v-if="detectedFolders.length > 0" class="detected-box">
            <label class="lp-label">{{ t('drive.detectedTitle') }}</label>
            <div class="detected-list">
              <div v-for="item in detectedFolders" :key="item.suggestedPath" class="detected-row">
                <div class="detected-info">
                  <strong>{{ item.label }}</strong>
                  <span class="lp-mono muted">{{ item.suggestedPath }}</span>
                </div>
                <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="handlePickDetected(item)">
                  {{ t('drive.useDetectedBtn') }}
                </button>
              </div>
            </div>
          </div>

          <div>
            <label class="lp-label">{{ t('drive.desktopPathLabel') }}</label>
            <div class="path-row">
              <input
                v-model="desktopPath"
                class="lp-input lp-mono"
                :placeholder="t('drive.desktopPathPlaceholder')"
                @keyup.enter="handleSaveDesktopFolder"
              />
              <button type="button" class="lp-btn" @click="handleBrowseDesktop">
                {{ t('drive.browseFolderBtn') }}
              </button>
              <button type="button" class="lp-btn lp-btn-primary" @click="handleSaveDesktopFolder">
                {{ t('drive.saveDesktopBtn') }}
              </button>
            </div>
          </div>
        </section>
      </div>

      <!-- OPTION 2: DIRECT GOOGLE DRIVE API (OAuth 2.0 PKCE + Cloud Folder Browser) -->
      <div v-else class="drive-body">
        <section class="lp-card sub-card">
          <label class="lp-label">{{ t('drive.providerTitle') }}</label>
          <div class="provider-grid">
            <button
              v-for="p in apiProviders"
              :key="p.id"
              type="button"
              class="provider-card"
              :class="{
                active: selectedApiProvider === p.id && p.available,
                disabled: !p.available,
              }"
              :disabled="!p.available"
              @click="selectedApiProvider = p.id"
            >
              <div class="provider-head">
                <span class="provider-name">{{ p.name }}</span>
                <span class="lp-badge" :class="p.available ? 'badge-ok' : 'badge-soon'">
                  {{ p.available ? t('drive.activeBadge') : t('drive.comingSoon') }}
                </span>
              </div>
            </button>
          </div>
        </section>

        <section class="lp-card sub-card">
          <label class="lp-label">{{ t('drive.accountTitle') }}</label>

          <div
            v-if="store.cloudDriveStatus.provider === 'google-drive' && store.cloudDriveStatus.connected"
            class="connected-banner"
          >
            <div class="connected-meta">
              <span class="lp-label">{{ t('drive.connectedAs') }}</span>
              <strong class="lp-mono">
                {{ store.cloudDriveStatus.accountName || 'Google Drive' }}
                <span v-if="store.cloudDriveStatus.accountEmail" class="muted">
                  ({{ store.cloudDriveStatus.accountEmail }})
                </span>
              </strong>
            </div>
            <button type="button" class="lp-btn lp-btn-danger" @click="handleDisconnect">
              {{ t('drive.disconnectBtn') }}
            </button>
          </div>

          <div v-else class="creds-grid">
            <div>
              <label class="lp-label">{{ t('drive.clientIdLabel') }}</label>
              <input
                v-model="clientId"
                class="lp-input lp-mono"
                :placeholder="t('drive.clientIdPlaceholder')"
              />
            </div>
            <div>
              <label class="lp-label">{{ t('drive.clientSecretLabel') }}</label>
              <input
                v-model="clientSecret"
                type="password"
                class="lp-input lp-mono"
                :placeholder="store.cloudDriveStatus.hasClientSecret ? '•••••••• (guardado)' : t('drive.clientSecretPlaceholder')"
              />
            </div>
            <p class="hint">{{ t('drive.clientHint') }}</p>

            <div class="row-actions">
              <button type="button" class="lp-btn" @click="handleSaveDriveConfig">
                {{ t('drive.saveCreds') }}
              </button>
              <button
                type="button"
                class="lp-btn lp-btn-primary"
                :disabled="store.loggingInDrive"
                @click="handleLoginDrive"
              >
                {{ store.loggingInDrive ? t('drive.loggingIn') : t('drive.loginBtn') }}
              </button>
              <button type="button" class="lp-btn" @click="showGuide = !showGuide">
                {{ t('drive.guideToggle') }}
              </button>
            </div>

            <div v-if="showGuide" class="guide-box">
              <div class="guide-step">
                <div class="guide-text">
                  <strong>{{ t('drive.step1Title') }}</strong>
                  <span>{{ t('drive.step1Desc') }}</span>
                </div>
                <button
                  type="button"
                  class="lp-btn sm-btn"
                  @click="openStepUrl('https://console.cloud.google.com/apis/library/drive.googleapis.com')"
                >
                  {{ t('drive.step1Btn') }}
                </button>
              </div>
              <div class="guide-step">
                <div class="guide-text">
                  <strong>{{ t('drive.step2Title') }}</strong>
                  <span>{{ t('drive.step2Desc') }}</span>
                </div>
                <button
                  type="button"
                  class="lp-btn sm-btn"
                  @click="openStepUrl('https://console.cloud.google.com/apis/credentials/consent')"
                >
                  {{ t('drive.step2Btn') }}
                </button>
              </div>
              <div class="guide-step">
                <div class="guide-text">
                  <strong>{{ t('drive.step3Title') }}</strong>
                  <span>{{ t('drive.step3Desc') }}</span>
                </div>
                <button
                  type="button"
                  class="lp-btn sm-btn"
                  @click="openStepUrl('https://console.cloud.google.com/apis/credentials/oauthclient')"
                >
                  {{ t('drive.step3Btn') }}
                </button>
              </div>
              <div class="bat-tip lp-mono">{{ t('drive.batTip') }}</div>
            </div>
          </div>
        </section>

        <!-- Interactive Google Drive API Folder Picker -->
        <section
          v-if="store.cloudDriveStatus.provider === 'google-drive' && store.cloudDriveStatus.connected"
          class="lp-card sub-card"
        >
          <div class="section-head">
            <label class="lp-label">{{ t('drive.folderTitle') }}</label>
            <span class="selected-folder lp-mono">
              {{ store.cloudDriveStatus.folderPath || store.cloudDriveStatus.folderName || t('drive.noFolderSelected') }}
            </span>
          </div>

          <div class="browser-toolbar">
            <div class="breadcrumbs lp-mono">
              <button
                v-for="(crumb, idx) in breadcrumbs"
                :key="crumb.id"
                type="button"
                class="crumb-btn"
                @click="jumpToBreadcrumb(idx)"
              >
                {{ idx > 0 ? '/ ' : '' }}{{ crumb.name }}
              </button>
            </div>
            <div class="row-actions">
              <button type="button" class="lp-btn sm-btn" :disabled="breadcrumbs.length <= 1" @click="navigateUp">
                {{ t('drive.upFolder') }}
              </button>
              <button type="button" class="lp-btn sm-btn" @click="pickCurrentFolder">
                {{ t('drive.useCurrentFolder') }}
              </button>
              <button type="button" class="lp-btn sm-btn" :disabled="loadingFolders" @click="loadFolders">
                {{ t('drive.refreshFolders') }}
              </button>
            </div>
          </div>

          <div class="folder-tools">
            <input
              v-model="folderSearch"
              class="lp-input lp-mono"
              :placeholder="t('drive.searchPlaceholder')"
              @keyup.enter="loadFolders"
            />
            <div class="create-folder-row">
              <input
                v-model="newFolderName"
                class="lp-input lp-mono"
                :placeholder="t('drive.newFolderPlaceholder')"
                @keyup.enter="handleCreateAndSelectFolder"
              />
              <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="handleCreateAndSelectFolder">
                {{ t('drive.createFolderBtn') }}
              </button>
            </div>
          </div>

          <div class="folder-list">
            <div v-if="loadingFolders" class="folder-empty lp-mono">{{ t('status.loading') }}</div>
            <div v-else-if="folders.length === 0" class="folder-empty">{{ t('drive.emptyFolders') }}</div>
            <div
              v-for="f in folders"
              :key="f.id"
              class="folder-row"
              :class="{ selected: store.cloudDriveStatus.folderId === f.id }"
              @dblclick="openSubfolder(f)"
            >
              <span class="folder-name lp-mono">📁 {{ f.name }}</span>
              <div class="row-actions">
                <button type="button" class="lp-btn sm-btn" @click="openSubfolder(f)">
                  {{ t('drive.openFolder') }}
                </button>
                <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="pickFolder(f)">
                  {{ t('drive.useFolder') }}
                </button>
              </div>
            </div>
          </div>
        </section>
      </div>

      <!-- Shared Backup Options & Sync Actions -->
      <section class="lp-card sub-card">
        <div class="title-row">
          <label class="lp-label">{{ t('drive.optionsTitle') }}</label>
          <HelpTipButton title-key="drive.helpSyncTitle" body-key="drive.helpSyncBody" />
        </div>
        <div class="checks">
          <label class="check-row">
            <input v-model="autoSync" type="checkbox" @change="handleSaveOptions" />
            <span>{{ t('drive.autoSyncLabel') }}</span>
          </label>
          <label class="check-row">
            <input v-model="scrubSecrets" type="checkbox" @change="handleSaveOptions" />
            <span>{{ t('drive.scrubSecretsLabel') }}</span>
          </label>
        </div>

        <div class="sync-meta lp-mono">
          <span>{{ t('drive.lastSyncLabel') }}: {{ store.cloudDriveStatus.lastSyncAt || t('drive.neverSynced') }}</span>
          <span v-if="store.cloudDriveStatus.lastSyncMessage">{{ store.cloudDriveStatus.lastSyncMessage }}</span>
        </div>

        <div class="row-actions">
          <button
            type="button"
            class="lp-btn lp-btn-primary"
            :disabled="!store.cloudDriveStatus.connected || !store.cloudDriveStatus.folderId || store.syncingDrive"
            @click="handleSync('sync')"
          >
            {{ store.syncingDrive ? t('drive.syncing') : t('drive.syncNowBtn') }}
          </button>
          <button
            type="button"
            class="lp-btn"
            :disabled="!store.cloudDriveStatus.connected || !store.cloudDriveStatus.folderId || store.syncingDrive"
            @click="handleSync('push')"
          >
            {{ t('drive.pushBtn') }}
          </button>
          <button
            type="button"
            class="lp-btn"
            :disabled="!store.cloudDriveStatus.connected || !store.cloudDriveStatus.folderId || store.syncingDrive"
            @click="handleSync('pull')"
          >
            {{ t('drive.pullBtn') }}
          </button>
        </div>
      </section>

      <p v-if="feedback" class="msg-ok lp-mono">{{ feedback }}</p>
      <p v-if="errText" class="msg-err lp-mono">{{ t('status.errorPrefix') }}{{ errText }}</p>
    </div>
  </div>
</template>

<style scoped>
.drive-modal {
  width: min(780px, 94vw);
  max-height: 88vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 10px;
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

.mode-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

@media (max-width: 680px) {
  .mode-grid {
    grid-template-columns: 1fr;
  }
}

.mode-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  text-align: left;
  border-radius: 5px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface-elevated);
  color: var(--lp-text);
  cursor: pointer;
}

.mode-card strong {
  font-family: var(--lp-font-mono);
  font-size: 11.5px;
  color: var(--lp-accent-muted);
}

.mode-card span {
  font-size: 11.5px;
  color: var(--lp-text-muted);
  line-height: 1.35;
}

.mode-card.active {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
  box-shadow: inset 0 -2px 0 var(--lp-accent);
}

.drive-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sub-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
}

.detected-box {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.detected-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.detected-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 10px;
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  background: var(--lp-canvas);
}

.detected-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  min-width: 0;
}

.path-row {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.path-row .lp-input {
  flex: 1;
  min-width: 240px;
}

.provider-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

.provider-card {
  border: 1px solid var(--lp-border);
  background: var(--lp-surface-elevated);
  border-radius: 4px;
  padding: 8px 10px;
  cursor: pointer;
  text-align: left;
  color: var(--lp-text);
}

.provider-card.active {
  border-color: var(--lp-accent);
  box-shadow: 0 0 0 2px var(--lp-accent-soft);
}

.provider-card.disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.provider-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.provider-name {
  font-weight: 700;
  font-size: 12.5px;
}

.badge-ok {
  border-color: var(--lp-success);
  color: var(--lp-success);
}

.badge-soon {
  color: var(--lp-text-muted);
}

.connected-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 8px 10px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-success);
  border-radius: 4px;
}

.connected-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.muted {
  color: var(--lp-text-muted);
  font-weight: 400;
  font-size: 11px;
}

.creds-grid {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.hint {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
  line-height: 1.4;
}

.guide-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 4px;
  border: 1px dashed var(--lp-accent);
  background: var(--lp-canvas);
}

.guide-step {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--lp-border);
}

.guide-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11.5px;
}

.guide-text strong {
  color: var(--lp-accent-muted);
}

.guide-text span {
  color: var(--lp-text-muted);
}

.bat-tip {
  font-size: 11px;
  color: var(--lp-text);
  background: var(--lp-accent-soft);
  padding: 6px 8px;
  border-radius: 4px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.selected-folder {
  font-size: 12px;
  color: var(--lp-accent-hover);
  font-weight: 700;
}

.browser-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.breadcrumbs {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  font-size: 12px;
}

.crumb-btn {
  border: none;
  background: transparent;
  color: var(--lp-text);
  font-family: inherit;
  font-weight: 700;
  cursor: pointer;
  padding: 2px 4px;
}

.crumb-btn:hover {
  color: var(--lp-accent-hover);
}

.folder-tools {
  display: grid;
  grid-template-columns: 1fr 1.2fr;
  gap: 8px;
}

.create-folder-row {
  display: flex;
  gap: 6px;
}

.folder-list {
  max-height: 180px;
  overflow-y: auto;
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  background: var(--lp-surface-elevated);
}

.folder-empty {
  padding: 14px;
  text-align: center;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.folder-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-bottom: 1px solid var(--lp-border);
}

.folder-row:last-child {
  border-bottom: none;
}

.folder-row.selected {
  background: var(--lp-accent-soft);
}

.folder-name {
  font-size: 12.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.checks {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.check-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  cursor: pointer;
}

.sync-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11.5px;
  color: var(--lp-text-muted);
}

.row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.sm-btn {
  padding: 4px 8px;
  font-size: 11px;
  flex-shrink: 0;
}

.msg-ok {
  margin: 0;
  color: var(--lp-success);
  font-size: 12px;
  font-weight: 700;
}

.msg-err {
  margin: 0;
  color: var(--lp-error);
  font-size: 12px;
  font-weight: 700;
}
</style>
