<!--
  Main Desktop Workspace View: slim titlebar, Project Tabs (with pinned Settings/License tab & compact expandable menu), and bold left-aligned project section tabs.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { decodeSectionText, snapshotMatrixText } from '@/services/sectionDecode';
import { computed, onBeforeUnmount, onMounted, nextTick, ref, watch } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import LPostLogo from '@/components/LPostLogo.vue';
import TopMenuBar from '@/components/TopMenuBar.vue';
import ProjectTabBar from '@/components/ProjectTabBar.vue';
import BaseUrlCombobox from '@/components/BaseUrlCombobox.vue';
import VariantStripBar from '@/components/VariantStripBar.vue';
import ApiSidebar from '@/components/ApiSidebar.vue';
import RequestEditor from '@/components/RequestEditor.vue';
import ResponseViewer from '@/components/ResponseViewer.vue';
import FlowBuilderView from '@/views/FlowBuilderView.vue';
import StressTestView from '@/views/StressTestView.vue';
import DbPromptView from '@/views/DbPromptView.vue';
import DashboardView from '@/views/DashboardView.vue';
import SettingsHubView from '@/views/SettingsHubView.vue';
import ImportExportModal from '@/components/ImportExportModal.vue';
import DriveBackupModal from '@/components/DriveBackupModal.vue';
import SyncConflictModal from '@/components/SyncConflictModal.vue';
import AboutCreditsModal from '@/components/AboutCreditsModal.vue';
import AlertConfirmModal from '@/components/AlertConfirmModal.vue';
import BootSplashOverlay from '@/components/BootSplashOverlay.vue';
import HttpLogDock from '@/components/HttpLogDock.vue';
import GlobalEditContextMenu from '@/components/GlobalEditContextMenu.vue';
import ChangeHistoryModal from '@/components/ChangeHistoryModal.vue';
import VariablePoolsModal from '@/components/VariablePoolsModal.vue';
import SectionGuideBanner from '@/components/SectionGuideBanner.vue';

const store = useWorkspaceStore();
const { t } = useI18n();
const isMaximized = ref(false);
const booting = ref(true);
const bootStep = ref(1);
const workspaceRef = ref<HTMLElement | null>(null);

watch(
  () => ({
    project: store.activeProject?.id,
    settings: store.showSettingsTab,
    section: store.uiState.activeSection,
    variant: store.activeVariantId,
    api: store.activeApi?.id,
    flow: store.activeFlow?.id,
    stress: store.activeStress?.id,
    requestTab: store.uiState.requestTab,
    responseTab: store.uiState.responseTab,
  }),
  async (current, previous, onCleanup) => {
    const before = workspaceRef.value;
    if (booting.value || !before || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

    const apiChange = current.project === previous.project && !current.settings && !previous.settings &&
      current.section === 'apis' && previous.section === 'apis' && current.api !== previous.api;
    const oldText = snapshotMatrixText(before);
    let currentNavigation = true;
    let stop: (() => void) | undefined;
    onCleanup(() => {
      currentNavigation = false;
      stop?.();
    });

    await nextTick();
    const workspace = workspaceRef.value;
    if (!currentNavigation || !workspace) return;

    const sameApiSection = current.project === previous.project && !current.settings && !previous.settings &&
      current.section === 'apis' && previous.section === 'apis' && !apiChange && current.variant === previous.variant;
    const onePane = sameApiSection && current.requestTab !== previous.requestTab
      ? '.editor-body'
      : sameApiSection && current.responseTab !== previous.responseTab ? '.resp-body' : '';
    const pane = onePane ? workspace.querySelector<HTMLElement>(onePane) : workspace;
    if (pane) stop = decodeSectionText(pane, oldText, apiChange ? 'json' : 'all');
  },
);

// Interactive draggable panel splitter state (Sidebar <-> RequestEditor <-> ResponseViewer).
const workbenchRef = ref<HTMLElement | null>(null);
const resizingHandle = ref<'left' | 'right' | null>(null);
let dragStartX = 0;
let dragStartWidth = 0;

const sidebarWidth = computed(() => store.uiState.sidebarWidthPx || 250);
const responseWidth = computed(() => store.uiState.responseWidthPx || 360);

const workbenchGridStyle = computed(() => {
  const s = `${sidebarWidth.value}px`;
  const r = `${responseWidth.value}px`;
  if (store.sidebarCollapsed && store.editorExpanded) {
    return { gridTemplateColumns: '1fr' };
  }
  if (store.sidebarCollapsed) {
    return { gridTemplateColumns: `minmax(280px, 1fr) 8px ${r}` };
  }
  if (store.editorExpanded) {
    return { gridTemplateColumns: `${s} 8px minmax(280px, 1fr)` };
  }
  return { gridTemplateColumns: `${s} 8px minmax(280px, 1fr) 8px ${r}` };
});

// startResize initiates live horizontal pointer resizing for the left or right workbench divider.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function startResize(side: 'left' | 'right', event: MouseEvent): void {
  event.preventDefault();
  resizingHandle.value = side;
  dragStartX = event.clientX;
  dragStartWidth = side === 'left' ? sidebarWidth.value : responseWidth.value;
  window.addEventListener('mousemove', onResizeMove);
  window.addEventListener('mouseup', stopResize);
  document.body.style.cursor = 'col-resize';
  document.body.style.userSelect = 'none';
}

// onResizeMove clamps panel widths cleanly so the center editor always stays spacious.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onResizeMove(event: MouseEvent): void {
  if (!resizingHandle.value) return;
  const delta = event.clientX - dragStartX;
  const containerW = workbenchRef.value?.clientWidth || 1100;
  if (resizingHandle.value === 'left') {
    const maxW = Math.max(240, Math.min(480, containerW - 420));
    store.uiState.sidebarWidthPx = Math.round(Math.min(maxW, Math.max(170, dragStartWidth + delta)));
  } else {
    const maxW = Math.max(260, Math.min(680, containerW - 420));
    store.uiState.responseWidthPx = Math.round(Math.min(maxW, Math.max(220, dragStartWidth - delta)));
  }
}

// stopResize completes drag resizing and persists chosen widths to SQLite app_settings.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function stopResize(): void {
  if (!resizingHandle.value) return;
  resizingHandle.value = null;
  window.removeEventListener('mousemove', onResizeMove);
  window.removeEventListener('mouseup', stopResize);
  document.body.style.cursor = '';
  document.body.style.userSelect = '';
  void store.persistUIState();
}

// resetPanelWidth restores the default column width on double-click of a splitter.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function resetPanelWidth(side: 'left' | 'right'): void {
  if (side === 'left') {
    store.uiState.sidebarWidthPx = 250;
  } else {
    store.uiState.responseWidthPx = 360;
  }
  void store.persistUIState();
}

// handleMinimize triggers native OS window minimize via Wails runtime.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleMinimize(): Promise<void> {
  await wailsBridge.windowMinimize();
}

// handleToggleMaximize switches between maximized and restored desktop window states.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleToggleMaximize(): Promise<void> {
  isMaximized.value = await wailsBridge.windowToggleMaximize();
}

// handleClose flushes all pending UI selections and drafts to SQLite before terminating the app.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleClose(): Promise<void> {
  await store.flushStateBeforeClose();
  await wailsBridge.windowClose();
}

// onBeforeUnload ensures state is flushed if closed via OS shortcut (Alt+F4 / taskbar close).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onBeforeUnload(): void {
  void store.flushStateBeforeClose();
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
}

// onGlobalKeyDown intercepts Ctrl+S / Cmd+S (save with multi-API prompt) and Ctrl+Z / Cmd+Z (per-section Undo).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
let lastFindPanel = 'request';

function rememberFindPanel(event: PointerEvent): void {
  const element = event.target;
  if (!(element instanceof Element)) return;
  const panel = element.closest<HTMLElement>('[data-find-panel]')?.dataset.findPanel;
  if (panel) lastFindPanel = panel;
}

function onGlobalKeyDown(event: KeyboardEvent): void {
  const mod = event.ctrlKey || event.metaKey;
  if (!mod) return;
  const key = event.key.toLowerCase();
  if (key === 'f' && !event.altKey && !event.shiftKey && !store.dialog.open && !document.querySelector('.lp-modal-backdrop')) {
    const workspace = workspaceRef.value;
    if (!workspace) return;
    const focused = document.activeElement?.closest<HTMLElement>('[data-find-panel]');
    const panel = focused && workspace.contains(focused)
      ? focused
      : workspace.querySelector<HTMLElement>(`[data-find-panel="${lastFindPanel}"]`) ??
        workspace.querySelector<HTMLElement>('[data-find-panel]');
    if (panel) {
      event.preventDefault();
      panel.dispatchEvent(new Event('find-panel'));
    }
    return;
  }
  if (key === 's') {
    event.preventDefault();
    void store.handleSaveShortcut(
      t('save.multiTitle'),
      (count, names) => t('save.multiMessage', { count, names }),
      t('save.saveAllBtn'),
      t('save.savedSingleNotice'),
      (count) => t('save.savedAllNotice', { count }),
    );
    return;
  }
  if (key === 'z' && !event.shiftKey) {
    // Let native browser text undo handle Ctrl+Z while typing inside a field unless Alt is also held.
    if (isTypingTarget(event.target) && !event.altKey) return;
    if (store.dialog.open) return;
    if (store.undoableChangeCount > 0) {
      event.preventDefault();
      void store.undoLastChangeForSection(store.uiState.activeSection);
    }
  }
}

onMounted(async () => {
  window.addEventListener('beforeunload', onBeforeUnload);
  window.addEventListener('keydown', onGlobalKeyDown);
  bootStep.value = 1;
  const step2Timer = setTimeout(() => {
    bootStep.value = Math.max(bootStep.value, 2);
  }, 180);
  const step3Timer = setTimeout(() => {
    bootStep.value = Math.max(bootStep.value, 3);
  }, 420);

  try {
    isMaximized.value = await wailsBridge.windowIsMaximized();
  } catch {
    isMaximized.value = false;
  }

  const startMs = Date.now();
  await store.initialize();
  clearTimeout(step2Timer);
  clearTimeout(step3Timer);
  bootStep.value = 4;

  const remaining = Math.max(0, 820 - (Date.now() - startMs));
  setTimeout(async () => {
    booting.value = false;
    // Recommend Cloud Backup exactly once on first launch when not yet configured.
    if (!store.cloudDriveStatus.connected && !store.uiState.cloudBackupPromptShown) {
      store.uiState.cloudBackupPromptShown = true;
      await store.persistUIState();
      const openNow = await store.askConfirm(
        t('boot.cloudRecommendTitle'),
        t('boot.cloudRecommendBody'),
        t('boot.cloudRecommendBtn'),
      );
      if (openNow) {
        store.showDriveBackupModal = true;
      }
    }
  }, remaining);
});

onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', onBeforeUnload);
  window.removeEventListener('keydown', onGlobalKeyDown);
  window.removeEventListener('mousemove', onResizeMove);
  window.removeEventListener('mouseup', stopResize);
});
</script>

<template>
  <div class="shell">
    <!-- Custom frameless Windows titlebar with pink Linux-console L logo and native-style controls -->
    <div class="win-titlebar" @dblclick="handleToggleMaximize">
      <div class="win-titlebar-left">
        <LPostLogo :size="20" />
        <span class="lp-section-header brand-title">{{ t('app.header') }}</span>
        <span class="lp-badge">{{ t('app.phaseBadge') }}</span>
        <span v-if="store.lastSaveFlash" class="lp-badge lp-badge-success">{{ store.lastSaveFlash }}</span>
        <span v-else-if="store.dirtyApiCount > 0" class="lp-badge lp-badge-warning">
          {{ t('save.pendingBadge', { count: store.dirtyApiCount }) }}
        </span>
      </div>

      <div class="win-controls" @dblclick.stop>
        <button
          type="button"
          class="win-ctrl-btn"
          :title="t('window.minimize')"
          :aria-label="t('window.minimize')"
          @click="handleMinimize"
        >
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path d="M1.5 6H10.5" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
          </svg>
        </button>

        <button
          type="button"
          class="win-ctrl-btn"
          :title="isMaximized ? t('window.restore') : t('window.maximize')"
          :aria-label="isMaximized ? t('window.restore') : t('window.maximize')"
          @click="handleToggleMaximize"
        >
          <svg v-if="!isMaximized" width="12" height="12" viewBox="0 0 12 12" fill="none">
            <rect x="1.5" y="1.5" width="9" height="9" stroke="currentColor" stroke-width="1.5" />
          </svg>
          <svg v-else width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path d="M3.5 3.5V1.5H10.5V8.5H8.5" stroke="currentColor" stroke-width="1.4" />
            <rect x="1.5" y="3.5" width="7" height="7" stroke="currentColor" stroke-width="1.4" />
          </svg>
        </button>

        <button
          type="button"
          class="win-ctrl-btn win-ctrl-close"
          :title="t('window.close')"
          :aria-label="t('window.close')"
          @click="handleClose"
        >
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path d="M2 2L10 10M10 2L2 10" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
          </svg>
        </button>
      </div>
    </div>

    <!-- Desktop Application Top Menu Bar (File, Edit, Tools, View, Help) -->
    <TopMenuBar />

    <!-- Single Unified Project Bar (includes pinned ⚙ Settings/License tab + compact ☰ expandable menu) -->
    <ProjectTabBar />

    <main ref="workspaceRef" class="workspace-main" @pointerdown.capture="rememberFindPanel">
      <SettingsHubView v-if="store.showSettingsTab" />

      <template v-else-if="store.activeProject">
        <!-- Prominent, left-aligned, vertically centered Project Section Tabs (Dashboard first, APIs second) -->
        <nav class="project-tabs-strip" aria-label="Project Sections">
          <button
            type="button"
            class="section-tab lp-mono"
            :class="store.uiState.activeSection === 'dashboard' ? 'tab-selected' : 'tab-pink'"
            @click="store.setActiveSection('dashboard')"
          >
            <span class="tab-ico">📊</span>
            <span>{{ t('app.navDashboard') }}</span>
          </button>
          <button
            type="button"
            class="section-tab lp-mono"
            :class="store.uiState.activeSection === 'apis' ? 'tab-selected' : 'tab-pink'"
            @click="store.setActiveSection('apis')"
          >
            <span class="tab-ico">⚡</span>
            <span>{{ t('app.navApis') }}</span>
          </button>
          <button
            type="button"
            class="section-tab lp-mono"
            :class="store.uiState.activeSection === 'flows' ? 'tab-selected' : 'tab-pink'"
            @click="store.setActiveSection('flows')"
          >
            <span class="tab-ico">🔀</span>
            <span>{{ t('app.navFlows') }}</span>
          </button>
          <button
            type="button"
            class="section-tab lp-mono"
            :class="store.uiState.activeSection === 'stress' ? 'tab-selected' : 'tab-pink'"
            @click="store.setActiveSection('stress')"
          >
            <span class="tab-ico">🔥</span>
            <span>{{ t('app.navStress') }}</span>
          </button>
          <button
            type="button"
            class="section-tab lp-mono"
            :class="store.uiState.activeSection === 'db-prompt' ? 'tab-selected' : 'tab-pink'"
            @click="store.setActiveSection('db-prompt')"
          >
            <span class="tab-ico">🗄️</span>
            <span>{{ t('app.navDbPrompt') }}</span>
          </button>

          <div class="nav-right-tools">
            <button
              type="button"
              class="lp-btn nav-tool-btn lp-mono"
              :disabled="store.undoableChangeCount === 0"
              :title="t('history.undoShortcutTitle')"
              @click="store.undoLastChangeForSection(store.uiState.activeSection)"
            >
              ↶ {{ t('history.undoBtn') }}
            </button>
            <button
              type="button"
              class="lp-btn nav-tool-btn lp-mono"
              :title="t('history.openBtnTitle')"
              @click="store.showChangeHistoryModal = true"
            >
              ↺ {{ t('history.openBtn') }}
              <span v-if="store.undoableChangeCount > 0" class="hist-pill-cnt">
                {{ store.undoableChangeCount }}
              </span>
            </button>
          </div>
        </nav>

        <BaseUrlCombobox />

        <VariantStripBar
          v-if="
            store.uiState.activeSection === 'apis' ||
            store.uiState.activeSection === 'flows' ||
            store.uiState.activeSection === 'stress'
          "
        />

        <SectionGuideBanner v-if="store.uiState.activeSection === 'apis'" section-key="apis" compact />

        <div
          v-if="store.uiState.activeSection === 'apis'"
          ref="workbenchRef"
          class="workbench-grid"
          :key="store.activeProject.id"
          :class="{
            'sidebar-collapsed': store.sidebarCollapsed,
            'editor-expanded': store.editorExpanded,
          }"
          :style="workbenchGridStyle"
        >
          <ApiSidebar v-if="!store.sidebarCollapsed" />
          <div
            v-if="!store.sidebarCollapsed"
            class="panel-resizer"
            :class="{ active: resizingHandle === 'left' }"
            :title="t('workspace.resizeHint')"
            @mousedown="startResize('left', $event)"
            @dblclick="resetPanelWidth('left')"
          />
          <RequestEditor />
          <div
            v-if="!store.editorExpanded"
            class="panel-resizer"
            :class="{ active: resizingHandle === 'right' }"
            :title="t('workspace.resizeHint')"
            @mousedown="startResize('right', $event)"
            @dblclick="resetPanelWidth('right')"
          />
          <ResponseViewer v-if="!store.editorExpanded" />
        </div>

        <DashboardView :key="store.activeProject.id" v-else-if="store.uiState.activeSection === 'dashboard'" />

        <FlowBuilderView :key="store.activeProject.id" v-else-if="store.uiState.activeSection === 'flows'" />

        <StressTestView :key="store.activeProject.id" v-else-if="store.uiState.activeSection === 'stress'" />

        <DbPromptView :key="store.activeProject.id" v-else />
      </template>

      <section v-else class="lp-card empty-state">
        <span class="lp-section-header">{{ t('workspace.emptyTitle') }}</span>
        <p>{{ t('workspace.emptyHint') }}</p>
      </section>
    </main>

    <!-- Collapsible Bottom HTTP Wire & Error Log Console -->
    <HttpLogDock />

    <footer class="footer lp-mono">
      <div class="footer-brand">
        <LPostLogo :size="18" />
        <span>{{ t('app.ownerCredit', { owner: store.appInfo.owner }) }}</span>
      </div>
      <span>{{ store.appInfo.name }} {{ store.appInfo.version }}</span>
    </footer>

    <Transition name="lp-dialog">
      <ImportExportModal v-if="store.showImportExportModal" />
    </Transition>
    <Transition name="lp-dialog">
      <DriveBackupModal v-if="store.showDriveBackupModal" />
    </Transition>
    <SyncConflictModal />
    <ChangeHistoryModal />
    <VariablePoolsModal />
    <GlobalEditContextMenu />
    <Transition name="lp-dialog">
      <AboutCreditsModal v-if="store.showAboutModal" />
    </Transition>
    <Transition name="lp-dialog">
      <div
        v-if="store.poolSyncNotice"
        class="pool-sync-toast lp-card lp-mono"
        role="status"
        aria-live="polite"
      >
        <span class="pool-sync-msg">{{ store.poolSyncNotice.message }}</span>
        <button
          type="button"
          class="pool-sync-close"
          :aria-label="t('tabs.close')"
          @click="store.dismissPoolSyncNotice()"
        >
          ×
        </button>
      </div>
    </Transition>

    <AlertConfirmModal />
    <BootSplashOverlay
      :visible="booting"
      :step="bootStep"
      :version="store.appInfo.version"
      :owner="store.appInfo.owner"
    />
  </div>
</template>

<style scoped>
.shell {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  overflow: hidden;
}

.pool-sync-toast {
  position: fixed;
  top: 66px;
  right: 16px;
  z-index: 260;
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: min(460px, calc(100vw - 32px));
  padding: 7px 11px;
  font-size: 11px;
  font-weight: 700;
  color: var(--lp-text);
  background: var(--lp-surface-elevated);
  border: 1px solid var(--lp-accent);
  border-left: 4px solid var(--lp-accent);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.22);
}

.pool-sync-msg {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pool-sync-close {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  font-size: 14px;
  line-height: 1;
  padding: 0 2px;
}

.pool-sync-close:hover {
  color: var(--lp-accent);
}

.win-titlebar {
  position: relative;
  z-index: 90;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 32px;
  min-height: 32px;
  padding-left: 10px;
  background: var(--lp-surface-elevated);
  border-bottom: 1px solid var(--lp-border);
  user-select: none;
  flex-shrink: 0;
  --wails-draggable: drag;
}

.win-titlebar-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
}

.win-controls {
  display: flex;
  align-items: stretch;
  height: 100%;
  flex-shrink: 0;
  --wails-draggable: no-drag;
}

.win-ctrl-btn {
  width: 46px;
  min-width: 46px;
  height: 100%;
  flex-shrink: 0;
  border: none;
  border-left: 1px solid var(--lp-border);
  background: var(--lp-surface);
  color: var(--lp-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--lp-motion-fast) var(--lp-motion-ease), color var(--lp-motion-fast) var(--lp-motion-ease);
}

.win-ctrl-btn:hover {
  background: var(--lp-accent-soft);
  color: var(--lp-accent-hover);
}

.win-ctrl-close:hover {
  background: var(--lp-error);
  color: var(--lp-surface-elevated);
}

.brand-title {
  font-size: 13px;
}

.workspace-main {
  flex: 1;
  min-height: 0;
  padding: 5px 10px 6px 10px;
  display: flex;
  flex-direction: column;
  gap: 5px;
  overflow: hidden;
}

/* Bold, crisp, left-aligned section tabs clearly scoped to the active project */
.project-tabs-strip {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 5px;
  padding: 0 2px;
  border-bottom: 2px solid var(--lp-border);
  flex-shrink: 0;
  flex-wrap: nowrap;
  overflow-x: auto;
}

.section-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 29px;
  padding: 5px 12px;
  margin-bottom: -2px;
  border: 1px solid transparent;
  border-bottom: 2px solid transparent;
  border-radius: 5px 5px 0 0;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color var(--lp-motion-fast) var(--lp-motion-ease), color var(--lp-motion-fast) var(--lp-motion-ease), border-color var(--lp-motion-fast) var(--lp-motion-ease);
}

.tab-ico {
  font-size: 13px;
  line-height: 1;
}

.nav-right-tools {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.nav-tool-btn {
  padding: 4px 9px;
  font-size: 10.5px;
}

.hist-pill-cnt {
  padding: 0 5px;
  border-radius: 99px;
  background: var(--lp-accent);
  color: #ffffff;
  font-size: 9.5px;
  font-weight: 800;
}

.section-tab.tab-pink {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  border-bottom-color: var(--lp-accent-hover);
  color: #FFFFFF;
}

.section-tab.tab-pink:hover {
  background: var(--lp-accent-hover);
  border-color: var(--lp-accent-hover);
  color: #FFFFFF;
}

.section-tab.tab-selected {
  background: var(--lp-selected-bg);
  border-color: var(--lp-selected-border);
  border-bottom-color: var(--lp-selected-bg);
  color: var(--lp-selected-text);
  box-shadow: inset 0 3px 0 var(--lp-accent);
}

.workbench-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  gap: 0;
  overflow: hidden;
}

.panel-resizer {
  width: 8px;
  cursor: col-resize;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  user-select: none;
}

.panel-resizer::after {
  content: '';
  width: 2px;
  height: 44px;
  border-radius: 2px;
  background: var(--lp-border);
  transition: background-color var(--lp-motion-fast) var(--lp-motion-ease), height 0.12s ease, width 0.12s ease;
}

.panel-resizer:hover::after,
.panel-resizer.active::after {
  width: 3px;
  height: 76px;
  background: var(--lp-accent);
}

@media (max-width: 860px) {
  .workspace-main {
    overflow-y: auto;
  }
  .workbench-grid,
  .workbench-grid.sidebar-collapsed,
  .workbench-grid.editor-expanded {
    grid-template-columns: 1fr !important;
    gap: 8px;
    overflow: visible;
    flex: none;
  }
  .panel-resizer {
    display: none;
  }
  .project-tabs-strip {
    gap: 4px;
  }
  .section-tab {
    padding: 6px 10px;
    font-size: 11px;
    min-height: 32px;
  }
  .footer {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
}

.empty-state {
  text-align: center;
  padding: 40px 20px;
}

.footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 14px;
  background: var(--lp-surface);
  border-top: 1px solid var(--lp-border);
  color: var(--lp-text-muted);
  font-size: 11px;
  flex-shrink: 0;
}

.footer-brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
</style>
