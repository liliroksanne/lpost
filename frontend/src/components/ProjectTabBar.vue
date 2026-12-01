<!--
  Top Project Tab Bar with pinned Settings/License tab, lazy project switching, + creation, inline rename, close, reopen menu, and compact expandable quick-actions menu.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { ref } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const creating = ref(false);
const newProjectName = ref('');
const renamingId = ref<string | null>(null);
const renameDraft = ref('');
const showClosedMenu = ref(false);
const showQuickMenu = ref(false);

// submitCreate validates and creates a new project tab keyed by canonical name-ID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitCreate(): Promise<void> {
  const name = newProjectName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingProjectName'));
    return;
  }
  try {
    await store.createProject(name);
    midiSound.play('save');
    newProjectName.value = '';
    creating.value = false;
  } catch {
    // Error pop-up is surfaced through store.
  }
}

// startRename opens inline editing for the selected tab's display name.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function startRename(id: string, currentName: string): void {
  renamingId.value = id;
  renameDraft.value = currentName;
}

// commitRename applies canonical name-ID rename safely through SQLite cascade.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitRename(oldId: string): Promise<void> {
  const next = renameDraft.value.trim();
  renamingId.value = null;
  if (!next) return;
  try {
    await store.renameProject(oldId, next);
    midiSound.play('save');
  } catch {
    // Error is surfaced through store.errorMessage.
  }
}

// reopenProject lazily hydrates a previously closed project tab.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function reopenProject(id: string): Promise<void> {
  showClosedMenu.value = false;
  await store.selectTab(id);
}

// onQuickLangChange switches language from the compact expandable menu.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onQuickLangChange(event: Event): Promise<void> {
  midiSound.play('click');
  const select = event.target as HTMLSelectElement;
  await store.setLanguage(select.value);
}

// openCloudFromMenu opens the Cloud Backup modal and collapses the dropdown.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openCloudFromMenu(): void {
  midiSound.play('click');
  showQuickMenu.value = false;
  store.showDriveBackupModal = true;
}

// openImportExportFromMenu opens Import/Export and collapses the dropdown.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openImportExportFromMenu(): void {
  midiSound.play('click');
  showQuickMenu.value = false;
  store.showImportExportModal = true;
}

// openSettingsFromMenu activates the pinned Settings & License tab and collapses the dropdown.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function openSettingsFromMenu(): Promise<void> {
  showQuickMenu.value = false;
  await store.openSettingsTab();
}
</script>

<template>
  <div class="tabbar">
    <div class="tabbar-scroll">
      <!-- Pinned Settings, Cloud Backup & License Tab -->
      <div
        class="tab-item settings-tab"
        :class="{ active: store.showSettingsTab }"
        @click="store.openSettingsTab()"
      >
        <span class="drive-dot" :class="'dot-' + store.cloudDriveStatus.state" />
        <span class="tab-name lp-mono">{{ t('tabs.settingsTab') }}</span>
      </div>

      <div
        v-for="tab in store.openTabs"
        :key="tab.id"
        class="tab-item"
        :class="{ active: !store.showSettingsTab && store.activeProject?.id === tab.id }"
        @click="store.selectTab(tab.id)"
      >
        <template v-if="renamingId === tab.id">
          <input
            v-model="renameDraft"
            class="lp-input tab-rename-input"
            @click.stop
            @keyup.enter="commitRename(tab.id)"
            @keyup.esc="renamingId = null"
            @blur="commitRename(tab.id)"
          />
        </template>
        <template v-else>
          <span class="tab-name lp-mono" @dblclick.stop="startRename(tab.id, tab.name)">
            {{ tab.name }}
          </span>
          <button
            class="tab-icon-btn"
            :title="t('tabs.rename')"
            @click.stop="startRename(tab.id, tab.name)"
          >
            ✎
          </button>
          <button
            class="tab-icon-btn"
            :title="t('tabs.close')"
            @click.stop="store.closeTab(tab.id)"
          >
            ×
          </button>
        </template>
      </div>

      <div v-if="creating" class="tab-create-inline">
        <input
          v-model="newProjectName"
          class="lp-input tab-create-input"
          :placeholder="t('tabs.newProjectPlaceholder')"
          @keyup.enter="submitCreate"
          @keyup.esc="creating = false"
        />
        <button class="lp-btn lp-btn-primary tab-mini-btn" @click="submitCreate">
          {{ t('tabs.create') }}
        </button>
        <button class="lp-btn tab-mini-btn" @click="creating = false">
          {{ t('tabs.cancel') }}
        </button>
      </div>
      <button
        v-else
        class="lp-btn lp-btn-primary tab-add-btn"
        :title="t('tabs.newProject')"
        @click="creating = true"
      >
        +
      </button>
    </div>

    <div class="tabbar-right">
      <div v-if="store.closedProjects.length > 0" class="dropdown-anchor">
        <button class="lp-btn tab-mini-btn" @click="showClosedMenu = !showClosedMenu; showQuickMenu = false">
          {{ t('tabs.reopen', { count: store.closedProjects.length }) }}
        </button>
        <div v-if="showClosedMenu" class="dropdown-menu lp-card">
          <button
            v-for="closed in store.closedProjects"
            :key="closed.id"
            class="dropdown-item lp-mono"
            @click="reopenProject(closed.id)"
          >
            {{ closed.name }} <span class="closed-id">({{ closed.id }})</span>
          </button>
        </div>
      </div>

      <!-- Quick 1-click Light/Dark theme switch -->
      <button
        type="button"
        class="lp-btn tab-mini-btn theme-quick-btn"
        :title="t('app.themeTooltip')"
        :aria-label="t('app.themeTooltip')"
        @click="store.toggleThemeMode()"
      >
        {{ store.uiState.themeMode === 'dark' ? '☀️' : '🌙' }}
      </button>

      <!-- Compact Expandable Quick Menu aligned right on the project tabs row -->
      <div class="dropdown-anchor">
        <button
          type="button"
          class="lp-btn tab-mini-btn quick-menu-btn"
          :class="showQuickMenu ? 'lp-btn-selected' : 'lp-btn-primary'"
          @click="showQuickMenu = !showQuickMenu; showClosedMenu = false"
        >
          <span class="drive-dot" :class="'dot-' + store.cloudDriveStatus.state" />
          {{ t('tabs.quickMenu') }}
        </button>

        <div v-if="showQuickMenu" class="dropdown-menu quick-dropdown lp-card">
          <button type="button" class="dropdown-item lp-mono" @click="openCloudFromMenu">
            ☁ {{ t('app.driveBackupButton') }}
          </button>
          <button type="button" class="dropdown-item lp-mono" @click="openImportExportFromMenu">
            ⇄ {{ t('app.importExportButton') }}
          </button>
          <button type="button" class="dropdown-item lp-mono" @click="store.toggleThemeMode()">
            {{ store.uiState.themeMode === 'dark' ? t('app.themeLight') : t('app.themeDark') }}
          </button>
          <button type="button" class="dropdown-item lp-mono" @click="store.toggleMidiSound()">
            {{ store.uiState.midiSoundEnabled ? t('app.midiOn') : t('app.midiOff') }}
          </button>
          <div class="menu-lang-box">
            <label class="lp-label">{{ t('app.languageLabel') }}</label>
            <select
              class="lp-select menu-lang-select"
              :value="store.localeInfo.preference"
              @change="onQuickLangChange"
            >
              <option value="auto">{{ t('app.languageAuto', { os: store.localeInfo.osLocale }) }}</option>
              <option value="en">{{ t('app.languageEn') }}</option>
              <option value="es">{{ t('app.languageEs') }}</option>
            </select>
          </div>
          <button type="button" class="dropdown-item lp-mono" @click="openSettingsFromMenu">
            ℹ {{ t('app.aboutButton') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tabbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 7px 14px 0 14px;
  background: var(--lp-surface);
  border-bottom: 1px solid var(--lp-border);
  flex-shrink: 0;
}

.tabbar-scroll {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  padding-bottom: 7px;
}

.tab-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  cursor: pointer;
  white-space: nowrap;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.tab-item:hover {
  border-color: var(--lp-accent-muted);
}

.tab-item.active {
  background: var(--lp-surface-elevated);
  border-color: var(--lp-accent);
  box-shadow: inset 0 -2px 0 var(--lp-accent);
}

.settings-tab {
  border-style: dashed;
}

.tab-name {
  font-size: 12px;
  font-weight: 700;
  color: var(--lp-text);
}

.tab-icon-btn {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 0 3px;
  font-size: 12px;
  line-height: 1;
}

.tab-icon-btn:hover {
  color: var(--lp-accent-hover);
}

.tab-add-btn {
  padding: 6px 11px;
  font-size: 14px;
  line-height: 1;
}

.tab-create-inline {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.tab-create-input,
.tab-rename-input {
  width: 190px;
  padding: 4px 8px;
  font-size: 12px;
}

.tab-mini-btn {
  padding: 5px 10px;
  font-size: 11px;
}

.quick-menu-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.theme-quick-btn {
  padding: 5px 8px;
  font-size: 13px;
  line-height: 1;
}

.tabbar-right {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-bottom: 7px;
  flex-shrink: 0;
}

.dropdown-anchor {
  position: relative;
}

.dropdown-menu {
  position: absolute;
  right: 0;
  top: 34px;
  min-width: 230px;
  padding: 8px;
  z-index: 60;
  display: flex;
  flex-direction: column;
  gap: 5px;
  box-shadow: 0 10px 26px rgba(30, 22, 27, 0.16);
}

.dropdown-item {
  width: 100%;
  text-align: left;
  padding: 7px 9px;
  border: 1px solid transparent;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-canvas);
  color: var(--lp-text);
  cursor: pointer;
  font-size: 11.5px;
  font-weight: 700;
}

.dropdown-item:hover {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
}

.menu-lang-box {
  padding: 6px 4px 2px 4px;
  border-top: 1px solid var(--lp-border);
  border-bottom: 1px solid var(--lp-border);
}

.menu-lang-select {
  padding: 5px 8px;
  font-size: 11.5px;
}

.closed-id {
  color: var(--lp-text-muted);
  font-size: 11px;
}

.drive-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #FAF8FA;
  border: 1px solid rgba(30, 22, 27, 0.25);
  flex-shrink: 0;
}

.drive-dot.dot-synced {
  background: var(--lp-success);
}

.drive-dot.dot-syncing,
.drive-dot.dot-pending {
  background: var(--lp-warning);
}

.drive-dot.dot-error {
  background: var(--lp-error);
}
</style>
