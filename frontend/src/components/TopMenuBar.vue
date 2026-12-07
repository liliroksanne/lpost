<!--
  Desktop Application Top Menu Bar (File, Edit, Tools, View, Help) providing 1-click access to Import/Export, Save, Undo, Pools, Auth Cache, Views, and Preferences.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';

type MenuKey = 'file' | 'edit' | 'tools' | 'view' | 'help';

const store = useWorkspaceStore();
const { t } = useI18n();

const openMenu = ref<MenuKey | null>(null);
const barRef = ref<HTMLElement | null>(null);
const toastMsg = ref('');

function flashToast(msg: string): void {
  toastMsg.value = msg;
  setTimeout(() => {
    if (toastMsg.value === msg) toastMsg.value = '';
  }, 1800);
}

function toggleMenu(key: MenuKey): void {
  openMenu.value = openMenu.value === key ? null : key;
}

function hoverMenu(key: MenuKey): void {
  if (openMenu.value && openMenu.value !== key) {
    openMenu.value = key;
  }
}

function closeMenus(): void {
  openMenu.value = null;
}

function onDocClick(ev: MouseEvent): void {
  if (!openMenu.value) return;
  if (barRef.value && ev.target instanceof Node && !barRef.value.contains(ev.target)) {
    closeMenus();
  }
}

function onDocKey(ev: KeyboardEvent): void {
  if (ev.key === 'Escape' && openMenu.value) {
    closeMenus();
  }
}

onMounted(() => {
  window.addEventListener('mousedown', onDocClick);
  window.addEventListener('keydown', onDocKey);
});

onBeforeUnmount(() => {
  window.removeEventListener('mousedown', onDocClick);
  window.removeEventListener('keydown', onDocKey);
});

async function actSave(): Promise<void> {
  closeMenus();
  await store.handleSaveShortcut(
    t('save.multiTitle'),
    (count, names) => t('save.multiMessage', { count, names }),
    t('save.saveAllBtn'),
    t('save.savedSingleNotice'),
    (count) => t('save.savedAllNotice', { count }),
  );
}

function actImportExport(): void {
  closeMenus();
  store.showImportExportModal = true;
}

function actCloudBackup(): void {
  closeMenus();
  store.showDriveBackupModal = true;
}

function actSettings(): void {
  closeMenus();
  store.showSettingsTab = true;
}

async function actUndo(): Promise<void> {
  closeMenus();
  if (store.undoableChangeCount > 0) {
    await store.undoLastChangeForSection(store.uiState.activeSection);
  }
}

function actHistory(): void {
  closeMenus();
  store.showChangeHistoryModal = true;
}

function actFind(): void {
  closeMenus();
  const panel = document.querySelector<HTMLElement>('[data-find-panel]');
  panel?.dispatchEvent(new Event('find-panel'));
}

async function actCopyApi(): Promise<void> {
  closeMenus();
  if (store.activeApi) {
    await store.copyApiDefinition(store.activeApi.id);
    flashToast(t('portability.copied'));
  }
}

async function actPasteApi(): Promise<void> {
  closeMenus();
  if (store.copiedApiDraft) {
    await store.pasteCopiedApi();
  }
}

function actOpenPools(): void {
  closeMenus();
  store.showVariablePoolsModal = true;
}

async function actClearAuthCache(): Promise<void> {
  closeMenus();
  await wailsBridge.clearAuthTokenCache();
  flashToast(t('auth.tokenCacheCleared'));
}

function actGoSection(sec: 'apis' | 'flows' | 'stress' | 'db-prompt' | 'dashboard'): void {
  closeMenus();
  store.showSettingsTab = false;
  void store.setActiveSection(sec);
}

function actToggleSidebar(): void {
  closeMenus();
  store.sidebarCollapsed = !store.sidebarCollapsed;
}

function actToggleHttpLog(): void {
  closeMenus();
  store.httpLogOpen = !store.httpLogOpen;
}

async function actToggleTheme(): Promise<void> {
  closeMenus();
  await store.toggleThemeMode();
}

async function actToggleLanguage(): Promise<void> {
  closeMenus();
  const next = store.localeInfo?.effective === 'es' ? 'en' : 'es';
  await store.setLanguage(next);
}

function actAbout(): void {
  closeMenus();
  store.showAboutModal = true;
}
</script>

<template>
  <nav ref="barRef" class="top-menubar" aria-label="Application Menu">
    <!-- FILE -->
    <div class="menu-group">
      <button
        type="button"
        class="menu-trigger"
        :class="{ open: openMenu === 'file' }"
        @click="toggleMenu('file')"
        @mouseenter="hoverMenu('file')"
      >
        {{ t('menubar.file') }}
      </button>
      <div v-if="openMenu === 'file'" class="menu-drop lp-card">
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actSave">
          <span>💾 {{ t('menubar.save') }}</span>
          <kbd class="lp-mono">Ctrl+S</kbd>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actImportExport">
          <span>⇄ {{ t('menubar.importExport') }}</span>
        </button>
        <button type="button" class="menu-item" @click="actCloudBackup">
          <span>☁ {{ t('menubar.cloudBackup') }}</span>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" @click="actSettings">
          <span>⚙ {{ t('menubar.settings') }}</span>
        </button>
      </div>
    </div>

    <!-- EDIT -->
    <div class="menu-group">
      <button
        type="button"
        class="menu-trigger"
        :class="{ open: openMenu === 'edit' }"
        @click="toggleMenu('edit')"
        @mouseenter="hoverMenu('edit')"
      >
        {{ t('menubar.edit') }}
      </button>
      <div v-if="openMenu === 'edit'" class="menu-drop lp-card">
        <button type="button" class="menu-item" :disabled="store.undoableChangeCount === 0" @click="actUndo">
          <span>↶ {{ t('history.undoBtn') }}</span>
          <kbd class="lp-mono">Ctrl+Z</kbd>
        </button>
        <button type="button" class="menu-item" @click="actHistory">
          <span>↺ {{ t('history.openBtn') }}</span>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" @click="actFind">
          <span>🔍 {{ t('menubar.find') }}</span>
          <kbd class="lp-mono">Ctrl+F</kbd>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" :disabled="!store.activeApi" @click="actCopyApi">
          <span>📋 {{ t('menubar.copyApi') }}</span>
        </button>
        <button type="button" class="menu-item" :disabled="!store.copiedApiDraft" @click="actPasteApi">
          <span>📥 {{ t('menubar.pasteApi') }}</span>
        </button>
      </div>
    </div>

    <!-- TOOLS -->
    <div class="menu-group">
      <button
        type="button"
        class="menu-trigger"
        :class="{ open: openMenu === 'tools' }"
        @click="toggleMenu('tools')"
        @mouseenter="hoverMenu('tools')"
      >
        {{ t('menubar.tools') }}
      </button>
      <div v-if="openMenu === 'tools'" class="menu-drop lp-card">
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actOpenPools">
          <span>🎱 {{ t('pools.barBtn') }}</span>
        </button>
        <button type="button" class="menu-item" @click="actClearAuthCache">
          <span>🔄 {{ t('auth.clearTokenCacheBtn') }}</span>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actGoSection('db-prompt')">
          <span>🗄️ {{ t('app.navDbPrompt') }}</span>
        </button>
        <button type="button" class="menu-item" @click="actToggleHttpLog">
          <span>🧾 {{ t('menubar.toggleHttpLog') }}</span>
        </button>
      </div>
    </div>

    <!-- VIEW -->
    <div class="menu-group">
      <button
        type="button"
        class="menu-trigger"
        :class="{ open: openMenu === 'view' }"
        @click="toggleMenu('view')"
        @mouseenter="hoverMenu('view')"
      >
        {{ t('menubar.view') }}
      </button>
      <div v-if="openMenu === 'view'" class="menu-drop lp-card">
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actGoSection('apis')">
          <span>⚡ {{ t('app.navApis') }}</span>
        </button>
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actGoSection('flows')">
          <span>🔀 {{ t('app.navFlows') }}</span>
        </button>
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actGoSection('stress')">
          <span>🔥 {{ t('app.navStress') }}</span>
        </button>
        <button type="button" class="menu-item" :disabled="!store.activeProject" @click="actGoSection('dashboard')">
          <span>📊 {{ t('app.navDashboard') }}</span>
        </button>
        <div class="menu-sep" />
        <button type="button" class="menu-item" @click="actToggleSidebar">
          <span>◧ {{ t('menubar.toggleSidebar') }}</span>
        </button>
        <button type="button" class="menu-item" @click="actToggleTheme">
          <span>◑ {{ t('menubar.toggleTheme') }}</span>
        </button>
        <button type="button" class="menu-item" @click="actToggleLanguage">
          <span>🌐 {{ t('menubar.toggleLang') }}</span>
        </button>
      </div>
    </div>

    <!-- HELP -->
    <div class="menu-group">
      <button
        type="button"
        class="menu-trigger"
        :class="{ open: openMenu === 'help' }"
        @click="toggleMenu('help')"
        @mouseenter="hoverMenu('help')"
      >
        {{ t('menubar.help') }}
      </button>
      <div v-if="openMenu === 'help'" class="menu-drop lp-card">
        <button type="button" class="menu-item" @click="actAbout">
          <span>♥ {{ t('menubar.about') }}</span>
        </button>
      </div>
    </div>

    <span v-if="toastMsg" class="menubar-toast lp-badge lp-badge-success lp-mono">{{ toastMsg }}</span>
  </nav>
</template>

<style scoped>
.top-menubar {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 2px 8px;
  background: var(--lp-surface);
  border-bottom: 1px solid var(--lp-border);
  flex-shrink: 0;
  user-select: none;
  z-index: 90;
}

.menu-group {
  position: relative;
}

.menu-trigger {
  border: none;
  background: transparent;
  color: var(--lp-text);
  font-size: 11.5px;
  font-weight: 600;
  padding: 3px 9px;
  border-radius: 4px;
  cursor: pointer;
}

.menu-trigger:hover,
.menu-trigger.open {
  background: var(--lp-accent-soft);
  color: var(--lp-accent);
}

.menu-drop {
  position: absolute;
  left: 0;
  top: calc(100% + 2px);
  min-width: 235px;
  padding: 4px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  z-index: 250;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.22);
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  border: none;
  background: transparent;
  color: var(--lp-text);
  font-size: 11.5px;
  padding: 5px 8px;
  border-radius: 4px;
  text-align: left;
  cursor: pointer;
}

.menu-item:hover:not(:disabled) {
  background: var(--lp-accent-soft);
  color: var(--lp-accent);
}

.menu-item:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.menu-item kbd {
  font-size: 10px;
  color: var(--lp-text-muted);
}

.menu-sep {
  height: 1px;
  background: var(--lp-border);
  margin: 3px 4px;
}

.menubar-toast {
  margin-left: auto;
  font-size: 10px;
}
</style>
