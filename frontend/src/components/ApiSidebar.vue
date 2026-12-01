<!--
  Left Sidebar API Tree with drag-and-drop folder and API reordering/moving, collapsible folders, existing-folder combobox, copy/paste API, duplicate, rename, and delete confirmation.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { APIOrderItem, APISummary } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const search = ref('');
const creating = ref(false);
const newName = ref('');
const folderMode = ref('__root__');
const customFolder = ref('');
const newMethod = ref('GET');
const newPath = ref('/v1/');

const renamingId = ref<string | null>(null);
const renameDraft = ref('');
const openToolsApiId = ref<string | null>(null);

// Drag-and-drop state supporting both folder reordering and API reordering / cross-folder moves.
const draggingType = ref<'folder' | 'api' | null>(null);
const draggingFolderKey = ref<string | null>(null);
const draggingApiId = ref<string | null>(null);
const dropTargetFolderKey = ref<string | null>(null);
const dropTargetApiId = ref<string | null>(null);

const groupedApis = computed(() => {
  const q = search.value.trim().toLowerCase();
  const filtered = store.apiSummaries.filter(
    (a) =>
      !q ||
      a.name.toLowerCase().includes(q) ||
      a.path.toLowerCase().includes(q) ||
      a.folder.toLowerCase().includes(q),
  );

  const groups = new Map<string, APISummary[]>();
  for (const api of filtered) {
    const folderKey = api.folder.trim() || '';
    const bucket = groups.get(folderKey) ?? [];
    bucket.push(api);
    groups.set(folderKey, bucket);
  }

  for (const [, bucket] of groups) {
    bucket.sort((a, b) => {
      if (a.sortOrder !== b.sortOrder) return a.sortOrder - b.sortOrder;
      return a.name.localeCompare(b.name);
    });
  }

  const savedOrder = store.getFolderOrder();
  const rank = (key: string): number => {
    const idx = savedOrder.indexOf(key || '__root__');
    return idx === -1 ? Number.MAX_SAFE_INTEGER : idx;
  };

  return Array.from(groups.entries()).sort((a, b) => {
    const ra = rank(a[0]);
    const rb = rank(b[0]);
    if (ra !== rb) return ra - rb;
    return a[0].localeCompare(b[0]);
  });
});

// methodClass maps HTTP verbs to subtle Light Cyberpunk semantic badge classes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function methodClass(method: string): string {
  switch (method.toUpperCase()) {
    case 'GET':
      return 'm-get';
    case 'POST':
      return 'm-post';
    case 'PUT':
    case 'PATCH':
      return 'm-put';
    case 'DELETE':
      return 'm-del';
    default:
      return 'm-other';
  }
}

// resolveChosenFolder returns the folder string chosen from the combobox or custom input.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function resolveChosenFolder(): string {
  if (folderMode.value === '__root__') return '';
  if (folderMode.value === '__new__') return customFolder.value.trim();
  return folderMode.value;
}

// submitCreate validates required API name and creates a new endpoint inside activeProject.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitCreate(): Promise<void> {
  const name = newName.value.trim();
  if (!name) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingApiName'));
    return;
  }
  try {
    await store.createApi(name, resolveChosenFolder(), newMethod.value, newPath.value.trim());
    midiSound.play('save');
    newName.value = '';
    folderMode.value = '__root__';
    customFolder.value = '';
    newMethod.value = 'GET';
    newPath.value = '/v1/';
    creating.value = false;
  } catch {
    // Error pop-up is surfaced through store.
  }
}

// handleCopyApi copies the complete API definition (without execution history) to LPost's clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleCopyApi(api: APISummary): Promise<void> {
  const copied = await store.copyApiDefinition(api.id);
  if (copied) {
    store.showInfo(t('sidebar.title'), t('sidebar.apiCopiedNotice', { name: copied.name }));
  }
}

// handlePasteApi creates a fresh clone from the copied API definition (all config except history).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handlePasteApi(): Promise<void> {
  await store.pasteCopiedApi();
  midiSound.play('save');
}

// confirmDeleteApi prompts for confirmation before soft-deleting an API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteApi(api: APISummary): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteApi', { name: api.name }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteApi(api.id);
    midiSound.play('delete');
  }
}

// confirmDeleteFolder prompts for confirmation in the pop-up before deleting a folder and all its APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteFolder(folderName: string, apiCount: number): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteFolder', { name: folderName, count: apiCount }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteFolder(folderName);
    midiSound.play('delete');
  }
}

// startRename opens inline rename editing for an API item.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function startRename(api: APISummary): void {
  renamingId.value = api.id;
  renameDraft.value = api.name;
}

// commitRename persists canonical API name-ID rename safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitRename(oldId: string): Promise<void> {
  const next = renameDraft.value.trim();
  renamingId.value = null;
  if (!next) return;
  await store.renameApi(oldId, next);
  midiSound.play('save');
}

// toggleApiTools expands or collapses the per-API tools drawer without crowding the API title.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleApiTools(apiId: string): void {
  midiSound.play('click');
  openToolsApiId.value = openToolsApiId.value === apiId ? null : apiId;
}

// onSelectApi plays a tactile MIDI click and loads apiID.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onSelectApi(apiId: string): Promise<void> {
  midiSound.play('click');
  if (openToolsApiId.value && openToolsApiId.value !== apiId) {
    openToolsApiId.value = null;
  }
  await store.selectApi(apiId);
}

// onFolderDragStart initiates drag reordering of a folder group.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onFolderDragStart(folder: string, e: DragEvent): void {
  const key = folder || '__root__';
  draggingType.value = 'folder';
  draggingFolderKey.value = key;
  draggingApiId.value = null;
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', `folder:${key}`);
  }
}

// onApiDragStart initiates dragging an API item for reordering or moving between folders.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onApiDragStart(api: APISummary, e: DragEvent): void {
  draggingType.value = 'api';
  draggingApiId.value = api.id;
  draggingFolderKey.value = null;
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', `api:${api.id}`);
  }
}

// onDragEnd clears active drag indicators cleanly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onDragEnd(): void {
  draggingType.value = null;
  draggingFolderKey.value = null;
  draggingApiId.value = null;
  dropTargetFolderKey.value = null;
  dropTargetApiId.value = null;
}

// onFolderDragOver highlights a folder header as a drop target for either another folder or an API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onFolderDragOver(folder: string, e: DragEvent): void {
  e.preventDefault();
  dropTargetFolderKey.value = folder || '__root__';
  dropTargetApiId.value = null;
}

// onApiDragOver highlights an API row as a drop insertion point.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onApiDragOver(api: APISummary, e: DragEvent): void {
  if (draggingType.value !== 'api') return;
  e.preventDefault();
  dropTargetApiId.value = api.id;
  dropTargetFolderKey.value = null;
}

// onDropOnFolder reorders folders when dragging a folder, or moves an API into targetFolder when dragging an API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onDropOnFolder(targetFolder: string, e: DragEvent): Promise<void> {
  e.preventDefault();
  const targetKey = targetFolder || '__root__';

  if (draggingType.value === 'folder' && draggingFolderKey.value && draggingFolderKey.value !== targetKey) {
    const currentKeys = groupedApis.value.map(([f]) => f || '__root__');
    const fromIdx = currentKeys.indexOf(draggingFolderKey.value);
    const toIdx = currentKeys.indexOf(targetKey);
    if (fromIdx !== -1 && toIdx !== -1) {
      const next = [...currentKeys];
      const [moved] = next.splice(fromIdx, 1);
      next.splice(toIdx, 0, moved);
      await store.saveFolderOrder(next);
    }
    onDragEnd();
    return;
  }

  if (draggingType.value === 'api' && draggingApiId.value) {
    await applyApiMove(draggingApiId.value, targetFolder, null);
  }
  onDragEnd();
}

// onDropOnApi inserts the dragged API right before targetApi (also adopting targetApi's folder).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onDropOnApi(targetApi: APISummary, e: DragEvent): Promise<void> {
  e.preventDefault();
  if (draggingType.value === 'api' && draggingApiId.value && draggingApiId.value !== targetApi.id) {
    await applyApiMove(draggingApiId.value, targetApi.folder.trim(), targetApi.id);
  }
  onDragEnd();
}

// applyApiMove recalculates deterministic sortOrder across affected folders and persists via SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function applyApiMove(sourceApiId: string, targetFolder: string, beforeApiId: string | null): Promise<void> {
  const all = [...store.apiSummaries];
  const source = all.find((a) => a.id === sourceApiId);
  if (!source) return;

  const cleanTargetFolder = targetFolder.trim();
  const buckets = new Map<string, APISummary[]>();
  for (const api of all) {
    if (api.id === sourceApiId) continue;
    const fk = api.folder.trim();
    const list = buckets.get(fk) ?? [];
    list.push(api);
    buckets.set(fk, list);
  }
  for (const [, list] of buckets) {
    list.sort((a, b) => (a.sortOrder !== b.sortOrder ? a.sortOrder - b.sortOrder : a.name.localeCompare(b.name)));
  }

  const destList = buckets.get(cleanTargetFolder) ?? [];
  const movedCopy: APISummary = { ...source, folder: cleanTargetFolder };
  if (beforeApiId) {
    const insertIdx = destList.findIndex((a) => a.id === beforeApiId);
    if (insertIdx >= 0) {
      destList.splice(insertIdx, 0, movedCopy);
    } else {
      destList.push(movedCopy);
    }
  } else {
    destList.push(movedCopy);
  }
  buckets.set(cleanTargetFolder, destList);

  const payload: APIOrderItem[] = [];
  for (const [fk, list] of buckets.entries()) {
    list.forEach((api, idx) => {
      payload.push({ id: api.id, folder: fk, sortOrder: idx });
    });
  }
  await store.reorderProjectApis(payload);
}
</script>

<template>
  <aside class="sidebar lp-card">
    <div class="sidebar-top">
      <span class="lp-section-header">{{ t('sidebar.title') }}</span>
      <div class="top-btns">
        <button
          v-if="store.copiedApiDraft"
          class="lp-btn mini-btn"
          :title="store.copiedApiDraft.name"
          @click="handlePasteApi"
        >
          {{ t('sidebar.pasteApi') }}
        </button>
        <button class="lp-btn lp-btn-primary mini-btn" @click="creating = !creating">
          {{ t('sidebar.newApi') }}
        </button>
      </div>
    </div>

    <input
      v-model="search"
      class="lp-input search-input"
      :placeholder="t('sidebar.searchPlaceholder')"
    />

    <div class="drag-tip lp-mono">{{ t('sidebar.dragHint') }}</div>

    <div v-if="creating" class="create-box lp-card-muted">
      <div>
        <label class="lp-label">{{ t('sidebar.apiName') }}</label>
        <input
          v-model="newName"
          class="lp-input"
          :placeholder="t('sidebar.apiNamePlaceholder')"
          @keyup.enter="submitCreate"
        />
      </div>
      <div>
        <label class="lp-label">{{ t('sidebar.existingFolder') }}</label>
        <select v-model="folderMode" class="lp-select">
          <option value="__root__">{{ t('sidebar.noFolderOption') }}</option>
          <option v-for="folder in store.existingFolders" :key="folder" :value="folder">
            {{ folder }}
          </option>
          <option value="__new__">{{ t('sidebar.newFolderOption') }}</option>
        </select>
        <input
          v-if="folderMode === '__new__'"
          v-model="customFolder"
          class="lp-input new-folder-in"
          :placeholder="t('sidebar.folderPlaceholder')"
        />
      </div>
      <div class="create-row">
        <select v-model="newMethod" class="lp-select method-pick">
          <option value="GET">GET</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="PATCH">PATCH</option>
          <option value="DELETE">DELETE</option>
        </select>
        <input
          v-model="newPath"
          class="lp-input"
          :placeholder="t('sidebar.pathPlaceholder')"
          @keyup.enter="submitCreate"
        />
      </div>
      <div class="create-actions">
        <button class="lp-btn lp-btn-primary mini-btn" @click="submitCreate">
          {{ t('tabs.create') }}
        </button>
        <button class="lp-btn mini-btn" @click="creating = false">
          {{ t('tabs.cancel') }}
        </button>
      </div>
    </div>

    <div class="tree-scroll">
      <div v-if="groupedApis.length === 0" class="empty-tree lp-mono">
        {{ t('sidebar.empty') }}
      </div>

      <div v-for="[folder, items] in groupedApis" :key="folder || '__root__'" class="folder-group">
        <div
          role="button"
          tabindex="0"
          class="folder-header lp-mono"
          :class="{
            'drop-folder': dropTargetFolderKey === (folder || '__root__'),
            'is-dragging': draggingType === 'folder' && draggingFolderKey === (folder || '__root__'),
          }"
          draggable="true"
          @dragstart="onFolderDragStart(folder, $event)"
          @dragover="onFolderDragOver(folder, $event)"
          @drop="onDropOnFolder(folder, $event)"
          @dragend="onDragEnd"
          @click="store.toggleFolderCollapsed(folder || '__root__')"
          @keyup.enter="store.toggleFolderCollapsed(folder || '__root__')"
        >
          <span class="folder-left">
            <span class="drag-grip" aria-hidden="true">⋮⋮</span>
            <span class="chevron">{{ store.isFolderCollapsed(folder || '__root__') ? '▸' : '▾' }}</span>
            <span class="folder-label">{{ folder || t('sidebar.ungrouped') }}</span>
          </span>
          <span class="folder-right">
            <span class="folder-count">{{ items.length }}</span>
            <button
              v-if="folder"
              type="button"
              class="folder-del-btn"
              :title="t('sidebar.deleteFolder')"
              :aria-label="t('sidebar.deleteFolder')"
              @click.stop="confirmDeleteFolder(folder, items.length)"
              @mousedown.stop
            >
              ×
            </button>
          </span>
        </div>

        <template v-if="!store.isFolderCollapsed(folder || '__root__')">
          <div
            v-for="api in items"
            :key="api.id"
            class="api-item-wrap"
          >
            <div
              class="api-row"
              :class="{
                active: store.activeApi?.id === api.id,
                'drop-before': dropTargetApiId === api.id,
                'is-dragging': draggingType === 'api' && draggingApiId === api.id,
              }"
              draggable="true"
              @dragstart="onApiDragStart(api, $event)"
              @dragover="onApiDragOver(api, $event)"
              @drop="onDropOnApi(api, $event)"
              @dragend="onDragEnd"
              @click="onSelectApi(api.id)"
            >
              <span class="drag-grip" aria-hidden="true">⋮⋮</span>
              <span class="method-tag lp-mono" :class="methodClass(api.method)">
                {{ api.method }}
              </span>

              <div class="api-meta">
                <input
                  v-if="renamingId === api.id"
                  v-model="renameDraft"
                  class="lp-input rename-input"
                  @click.stop
                  @keyup.enter="commitRename(api.id)"
                  @keyup.esc="renamingId = null"
                  @blur="commitRename(api.id)"
                />
                <template v-else>
                  <div class="api-name lp-mono" :title="api.name">{{ api.name }}</div>
                  <div class="api-path lp-mono" :title="api.path">{{ api.path }}</div>
                </template>
              </div>

              <button
                type="button"
                class="tools-toggle-btn"
                :class="{ open: openToolsApiId === api.id }"
                :title="t('sidebar.toolsTooltip')"
                @click.stop="toggleApiTools(api.id)"
              >
                ⚙
              </button>
            </div>

            <div v-if="openToolsApiId === api.id" class="api-tools-drawer" @click.stop>
              <button
                type="button"
                class="tool-chip lp-mono"
                @click="handleCopyApi(api); openToolsApiId = null"
              >
                📋 {{ t('sidebar.copyApi') }}
              </button>
              <button
                type="button"
                class="tool-chip lp-mono"
                @click="store.duplicateApi(api.id); openToolsApiId = null"
              >
                ⧉ {{ t('sidebar.duplicate') }}
              </button>
              <button
                type="button"
                class="tool-chip lp-mono"
                @click="startRename(api); openToolsApiId = null"
              >
                ✎ {{ t('sidebar.rename') }}
              </button>
              <button
                type="button"
                class="tool-chip tool-chip-del lp-mono"
                @click="confirmDeleteApi(api); openToolsApiId = null"
              >
                × {{ t('sidebar.delete') }}
              </button>
            </div>
          </div>
        </template>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 12px;
  min-height: 0;
  overflow: hidden;
}

.sidebar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.top-btns {
  display: flex;
  gap: 4px;
}

.mini-btn {
  padding: 5px 8px;
  font-size: 10.5px;
}

.search-input {
  padding: 6px 8px;
  font-size: 12px;
}

.drag-tip {
  font-size: 9.5px;
  color: var(--lp-text-muted);
  opacity: 0.85;
}

.create-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.new-folder-in {
  margin-top: 6px;
}

.create-row {
  display: flex;
  gap: 6px;
}

.method-pick {
  width: 92px;
  flex-shrink: 0;
  padding: 6px;
}

.create-actions {
  display: flex;
  gap: 6px;
}

.tree-scroll {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 2px;
}

.empty-tree {
  font-size: 12px;
  color: var(--lp-text-muted);
  padding: 12px 4px;
}

.folder-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.folder-header {
  width: 100%;
  border: 1px solid transparent;
  border-bottom: 1px dashed var(--lp-border);
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--lp-text-muted);
  padding: 4px 4px;
  cursor: grab;
  border-radius: 3px;
}

.folder-header:hover {
  color: var(--lp-accent-muted);
}

.folder-header.drop-folder {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
  color: var(--lp-accent-hover);
}

.folder-left {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.folder-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.folder-right {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.folder-del-btn {
  border: 1px solid transparent;
  background: transparent;
  color: var(--lp-text-muted);
  border-radius: 3px;
  width: 18px;
  height: 18px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
  transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
}

.folder-del-btn:hover {
  color: var(--lp-error);
  border-color: var(--lp-error);
  background: rgba(214, 54, 92, 0.12);
}

.drag-grip {
  font-size: 10px;
  color: var(--lp-text-muted);
  opacity: 0.55;
  cursor: grab;
  user-select: none;
  flex-shrink: 0;
}

.chevron {
  color: var(--lp-accent);
  font-size: 11px;
}

.folder-count {
  color: var(--lp-accent-muted);
}

.api-row {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 6px 6px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid transparent;
  background: var(--lp-canvas);
  cursor: pointer;
}

.api-row:hover {
  border-color: var(--lp-border);
}

.api-row.active {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
}

.api-row.drop-before {
  border-top: 2px solid var(--lp-accent);
  background: rgba(235, 94, 155, 0.08);
}

.is-dragging {
  opacity: 0.45;
}

.method-tag {
  font-size: 10px;
  font-weight: 800;
  padding: 2px 5px;
  border-radius: 3px;
  flex-shrink: 0;
  min-width: 42px;
  text-align: center;
}

.m-get {
  background: rgba(31, 138, 91, 0.14);
  color: var(--lp-success);
}

.m-post {
  background: rgba(235, 94, 155, 0.2);
  color: var(--lp-accent-muted);
}

.m-put {
  background: rgba(200, 125, 24, 0.18);
  color: var(--lp-warning);
}

.m-del {
  background: rgba(214, 54, 92, 0.18);
  color: var(--lp-error);
}

.m-other {
  background: var(--lp-surface);
  color: var(--lp-text-muted);
}

.api-meta {
  flex: 1;
  min-width: 0;
}

.api-name {
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.api-path {
  font-size: 10px;
  color: var(--lp-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.rename-input {
  padding: 3px 6px;
  font-size: 12px;
}

.api-actions {
  display: flex;
  gap: 1px;
  flex-shrink: 0;
}

.icon-act {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 2px 3px;
  font-size: 11px;
}

.icon-act:hover {
  color: var(--lp-accent-hover);
}

.icon-del:hover {
  color: var(--lp-error);
}

.api-item-wrap {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.tools-toggle-btn {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
  border: 1px solid transparent;
  border-radius: 4px;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
}

.tools-toggle-btn:hover,
.tools-toggle-btn.open {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
  color: var(--lp-accent-hover);
}

.api-tools-drawer {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 5px 6px;
  margin-left: 12px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-left: 2px solid var(--lp-accent);
  border-radius: 4px;
}

.tool-chip {
  border: 1px solid var(--lp-border);
  background: var(--lp-surface-elevated);
  color: var(--lp-text);
  border-radius: 3px;
  padding: 3px 6px;
  font-size: 10.5px;
  font-weight: 700;
  cursor: pointer;
}

.tool-chip:hover {
  border-color: var(--lp-accent);
  color: var(--lp-accent-hover);
}

.tool-chip-del:hover {
  border-color: var(--lp-error);
  color: var(--lp-error);
}

@media (max-width: 860px) {
  .sidebar {
    max-height: 260px;
  }
}
</style>
