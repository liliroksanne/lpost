<!--
  Left Sidebar API Tree with drag-and-drop folder and API reordering/moving, collapsible folders, existing-folder combobox, copy/paste API, duplicate, rename, and delete confirmation.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { APIOrderItem, APISummary, QAAPIIssue } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const search = ref('');
const treeScroll = ref<HTMLElement | null>(null);
const locatingApi = ref(false);

async function revealActiveApi(manual = false): Promise<void> {
  const api = store.activeApi;
  if (!api || (manual && locatingApi.value) || (!manual && search.value.trim())) return;
  if (manual) locatingApi.value = true;
  try {
    if (manual) {
      search.value = '';
      if (!store.filteredApiSummaries.some((item) => item.id === api.id)) {
        await store.selectVariant(api.variant || '__general__');
      }
    }
    if (store.activeApi?.id !== api.id || store.activeProject?.id !== api.projectId) return;
    const summary = store.filteredApiSummaries.find((item) => item.id === api.id);
    if (!summary) return;
    const folder = summary.folder.trim() || '__root__';
    if (store.isFolderCollapsed(folder)) void store.toggleFolderCollapsed(folder);

    await nextTick();
    const tree = treeScroll.value;
    const row = tree?.querySelector<HTMLElement>('[data-active-api]');
    if (!tree || !row || store.activeApi?.id !== api.id || store.activeProject?.id !== api.projectId) return;
    const area = tree.getBoundingClientRect();
    const position = row.getBoundingClientRect();
    tree.scrollTop += position.top - area.top - (tree.clientHeight - position.height) / 2;
  } finally {
    if (manual) locatingApi.value = false;
  }
}

watch(
  () => [
    store.activeProject?.id,
    store.activeApi?.id,
    store.filteredApiSummaries.find((item) => item.id === store.activeApi?.id)?.folder,
  ],
  (current, previous) => {
    if (current[1] && current.some((value, index) => value !== previous?.[index])) void revealActiveApi();
  },
  { immediate: true, flush: 'post' },
);
const creating = ref(false);
const newName = ref('');
const folderMode = ref('__root__');
const customFolder = ref('');
const newMethod = ref('GET');
const newPath = ref('/v1/');

const renamingId = ref<string | null>(null);
const renameDraft = ref('');
const renameInputRef = ref<HTMLInputElement[] | HTMLInputElement | null>(null);

const renamingFolder = ref<string | null>(null);
const folderRenameDraft = ref('');
const folderRenameInputRef = ref<HTMLInputElement[] | HTMLInputElement | null>(null);

const openToolsApiId = ref<string | null>(null);

// Multi-selection state for Shift+Click / Ctrl+Click batch operations on APIs and named folders.
const selectedApiIds = ref<string[]>([]);
const lastSelectedApiId = ref<string | null>(null);
const selectedFolders = ref<string[]>([]);
const lastSelectedFolder = ref<string | null>(null);

const selectedApiSet = computed(() => new Set(selectedApiIds.value));
const selectedFolderSet = computed(() => new Set(selectedFolders.value));

// Right-click floating context menu state for single or multi-selected APIs and named folders.
const ctxMenu = ref<
  | { open: false }
  | { open: true; kind: 'api'; x: number; y: number; api: APISummary }
  | { open: true; kind: 'api-multi'; x: number; y: number; count: number }
  | { open: true; kind: 'folder'; x: number; y: number; folder: string; count: number }
  | { open: true; kind: 'folder-multi'; x: number; y: number; count: number; apiCount: number }
>({ open: false });

// Drag-and-drop state supporting both folder reordering and API reordering / cross-folder moves.
const draggingType = ref<'folder' | 'api' | null>(null);
const draggingFolderKey = ref<string | null>(null);
const draggingApiId = ref<string | null>(null);
const dropTargetFolderKey = ref<string | null>(null);
const dropTargetApiId = ref<string | null>(null);

// Modal state for copying or moving 1 or multiple APIs to another Variant.
const variantAssignModal = ref<{
  open: boolean;
  mode: 'copy' | 'move';
  apiIds: string[];
  targetVariantId: string;
}>({
  open: false,
  mode: 'copy',
  apiIds: [],
  targetVariantId: '',
});

// openAssignVariantModal opens the target Variant picker for copying or moving APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openAssignVariantModal(mode: 'copy' | 'move', apiIds: string[]): void {
  closeContextMenu();
  if (apiIds.length === 0) return;
  const fallback =
    store.projectVariants.find((v) => v.id !== store.activeVariantId)?.id ??
    store.projectVariants[0]?.id ??
    '__general__';
  variantAssignModal.value = {
    open: true,
    mode,
    apiIds: [...apiIds],
    targetVariantId: fallback,
  };
}

// submitAssignVariant executes batch copy or move to the chosen target Variant.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitAssignVariant(): Promise<void> {
  const { mode, apiIds, targetVariantId } = variantAssignModal.value;
  variantAssignModal.value.open = false;
  const targetName =
    targetVariantId === '__general__' || !targetVariantId
      ? t('sidebar.variantGeneral')
      : store.getVariantById(targetVariantId)?.name ?? targetVariantId;
  if (mode === 'copy') {
    await store.copyApisToVariant(apiIds, targetVariantId);
    store.showInfo(t('sidebar.title'), t('sidebar.copiedToVariantNotice', { count: apiIds.length, variant: targetName }));
  } else {
    await store.moveApisToVariant(apiIds, targetVariantId);
    clearMultiSelection();
    store.showInfo(t('sidebar.title'), t('sidebar.movedToVariantNotice', { count: apiIds.length, variant: targetName }));
  }
}

const groupedApis = computed(() => {
  const q = search.value.trim().toLowerCase();
  const filtered = store.filteredApiSummaries.filter(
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

// visibleApiOrder flattens currently visible (uncollapsed) APIs in display order for Shift+Click ranges.
const visibleApiOrder = computed<APISummary[]>(() => {
  const flat: APISummary[] = [];
  for (const [folder, items] of groupedApis.value) {
    if (!store.isFolderCollapsed(folder || '__root__')) {
      flat.push(...items);
    }
  }
  return flat;
});

// visibleNamedFolders lists non-root folder names in current display order for Shift+Click ranges.
const visibleNamedFolders = computed<string[]>(() =>
  groupedApis.value.map(([folder]) => folder).filter((f) => f.length > 0),
);

const selectedFoldersApiCount = computed<number>(() => {
  if (selectedFolders.value.length === 0) return 0;
  const folderSet = selectedFolderSet.value;
  return store.apiSummaries.filter((a) => folderSet.has(a.folder.trim())).length;
});

// clearMultiSelection resets both API and folder multi-selection sets.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function clearMultiSelection(): void {
  selectedApiIds.value = [];
  selectedFolders.value = [];
}

watch(
  () => [store.activeProject?.id, store.activeVariantId],
  () => {
    clearMultiSelection();
    lastSelectedApiId.value = null;
    lastSelectedFolder.value = null;
  },
);

watch(
  () => store.apiSummaries,
  (list) => {
    if (selectedApiIds.value.length > 0) {
      const validIds = new Set(list.map((a) => a.id));
      selectedApiIds.value = selectedApiIds.value.filter((id) => validIds.has(id));
    }
    if (selectedFolders.value.length > 0) {
      const validFolders = new Set(list.map((a) => a.folder.trim()).filter(Boolean));
      selectedFolders.value = selectedFolders.value.filter((f) => validFolders.has(f));
    }
  },
);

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

// startRename opens inline rename editing for an API item and auto-focuses the input.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function startRename(api: APISummary): Promise<void> {
  closeContextMenu();
  renamingId.value = api.id;
  renameDraft.value = api.name;
  await nextTick();
  const el = Array.isArray(renameInputRef.value) ? renameInputRef.value[0] : renameInputRef.value;
  el?.focus();
  el?.select();
}

// commitRename persists canonical API name-ID rename safely.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitRename(api: APISummary): Promise<void> {
  if (renamingId.value !== api.id) return;
  const next = renameDraft.value.trim();
  renamingId.value = null;
  if (!next || next === api.name) return;
  await store.renameApi(api.id, next);
  midiSound.play('save');
}

// startRenameFolder opens inline rename editing for a named folder and auto-focuses the input.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function startRenameFolder(folderName: string): Promise<void> {
  closeContextMenu();
  if (!folderName) return;
  renamingFolder.value = folderName;
  folderRenameDraft.value = folderName;
  await nextTick();
  const el = Array.isArray(folderRenameInputRef.value) ? folderRenameInputRef.value[0] : folderRenameInputRef.value;
  el?.focus();
  el?.select();
}

// commitRenameFolder applies folder renaming across all member APIs in activeProject.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitRenameFolder(oldFolderName: string): Promise<void> {
  if (renamingFolder.value !== oldFolderName) return;
  const next = folderRenameDraft.value.trim();
  renamingFolder.value = null;
  if (!next || next === oldFolderName) return;
  await store.renameFolder(oldFolderName, next);
  midiSound.play('save');
}

// clampMenuCoords keeps the right-click context menu fully inside the visible viewport.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function clampMenuCoords(clientX: number, clientY: number, menuW = 210, menuH = 165): { x: number; y: number } {
  const maxX = Math.max(8, window.innerWidth - menuW - 8);
  const maxY = Math.max(8, window.innerHeight - menuH - 8);
  return {
    x: Math.min(Math.max(8, clientX), maxX),
    y: Math.min(Math.max(8, clientY), maxY),
  };
}

// formatNamePreview builds a compact comma-separated preview of selected item names for dialogs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatNamePreview(names: string[], maxItems = 6): string {
  if (names.length <= maxItems) return names.join(', ');
  const head = names.slice(0, maxItems).join(', ');
  return `${head} (+${names.length - maxItems})`;
}

// confirmDeleteSelectedApis prompts for confirmation before batch-deleting all multi-selected APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteSelectedApis(): Promise<void> {
  const ids = [...selectedApiIds.value];
  if (ids.length === 0) return;
  const idSet = new Set(ids);
  const names = store.apiSummaries.filter((a) => idSet.has(a.id)).map((a) => a.name);
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteApisMulti', { count: ids.length, names: formatNamePreview(names) }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteApis(ids);
    clearMultiSelection();
    midiSound.play('delete');
  }
}

// confirmDeleteSelectedFolders prompts for confirmation before batch-deleting all multi-selected folders.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteSelectedFolders(): Promise<void> {
  const folders = [...selectedFolders.value];
  if (folders.length === 0) return;
  const apiCount = selectedFoldersApiCount.value;
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteFoldersMulti', {
      count: folders.length,
      apiCount,
      names: formatNamePreview(folders),
    }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.deleteFolders(folders);
    clearMultiSelection();
    midiSound.play('delete');
  }
}

// openApiContextMenu opens the right-click action menu for a single API or multi-selected APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openApiContextMenu(api: APISummary, event: MouseEvent): void {
  midiSound.play('click');
  if (selectedApiIds.value.length > 1 && selectedApiSet.value.has(api.id)) {
    const { x, y } = clampMenuCoords(event.clientX, event.clientY, 225, 115);
    ctxMenu.value = { open: true, kind: 'api-multi', x, y, count: selectedApiIds.value.length };
    return;
  }
  const { x, y } = clampMenuCoords(event.clientX, event.clientY, 220, 175);
  ctxMenu.value = { open: true, kind: 'api', x, y, api };
}

// openFolderContextMenu opens the right-click action menu for a single folder or multi-selected folders.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openFolderContextMenu(folder: string, count: number, event: MouseEvent): void {
  if (!folder) return;
  midiSound.play('click');
  if (selectedFolders.value.length > 1 && selectedFolderSet.value.has(folder)) {
    const { x, y } = clampMenuCoords(event.clientX, event.clientY, 235, 115);
    ctxMenu.value = {
      open: true,
      kind: 'folder-multi',
      x,
      y,
      count: selectedFolders.value.length,
      apiCount: selectedFoldersApiCount.value,
    };
    return;
  }
  const { x, y } = clampMenuCoords(event.clientX, event.clientY, 210, 105);
  ctxMenu.value = { open: true, kind: 'folder', x, y, folder, count };
}

// closeContextMenu dismisses any open right-click menu.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function closeContextMenu(): void {
  if (ctxMenu.value.open) {
    ctxMenu.value = { open: false };
  }
}

// QA Failure Diagnostic Pop-up state for failing APIs and folders containing failing APIs.
const qaIssueModal = ref<{
  open: boolean;
  title: string;
  subtitle: string;
  issues: QAAPIIssue[];
}>({
  open: false,
  title: '',
  subtitle: '',
  issues: [],
});

function getApiQaIssue(apiId: string): QAAPIIssue | undefined {
  return store.qaApiIssuesById[apiId];
}

function getFolderQaIssues(items: APISummary[]): QAAPIIssue[] {
  const out: QAAPIIssue[] = [];
  for (const api of items) {
    const issue = store.qaApiIssuesById[api.id];
    if (issue) out.push(issue);
  }
  return out;
}

function openApiQaIssuePopup(api: APISummary): void {
  const issue = getApiQaIssue(api.id);
  if (!issue) return;
  midiSound.play('click');
  qaIssueModal.value = {
    open: true,
    title: api.name,
    subtitle: `${api.method} ${api.path}`,
    issues: [issue],
  };
}

function openFolderQaIssuePopup(folder: string, items: APISummary[]): void {
  const issues = getFolderQaIssues(items);
  if (issues.length === 0) return;
  midiSound.play('click');
  qaIssueModal.value = {
    open: true,
    title: folder || t('sidebar.ungrouped'),
    subtitle: t('qaIssue.folderSubtitle', { count: issues.length }),
    issues,
  };
}

function formatQaIssueDate(iso?: string): string {
  if (!iso) return '—';
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
}

async function jumpToApiFromIssue(apiId: string): Promise<void> {
  qaIssueModal.value.open = false;
  if (!apiId) return;
  await store.selectApi(apiId);
  await store.setActiveSection('apis');
}

async function jumpToFlowFromIssue(flowId: string): Promise<void> {
  qaIssueModal.value.open = false;
  if (!flowId) return;
  await store.selectFlow(flowId);
  await store.setActiveSection('flows');
}

// ctxDeleteApi closes the context menu and prompts for API deletion confirmation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ctxDeleteApi(api: APISummary): void {
  closeContextMenu();
  void confirmDeleteApi(api);
}

// ctxDeleteSelectedApis closes the context menu and prompts for multi-API deletion confirmation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ctxDeleteSelectedApis(): void {
  closeContextMenu();
  void confirmDeleteSelectedApis();
}

// ctxSendFolderToFlow creates or updates a QA Flow with all APIs in folder plus a top global Pool block.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ctxSendFolderToFlow(folder: string): void {
  closeContextMenu();
  const group = groupedApis.value.find(([f]) => f === folder);
  if (!group) return;
  void store.sendFolderToQaFlow(folder, group[1]);
}

// ctxDeleteFolder closes the context menu and prompts for folder deletion confirmation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ctxDeleteFolder(folder: string, count: number): void {
  closeContextMenu();
  void confirmDeleteFolder(folder, count);
}

// ctxDeleteSelectedFolders closes the context menu and prompts for multi-folder deletion confirmation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ctxDeleteSelectedFolders(): void {
  closeContextMenu();
  void confirmDeleteSelectedFolders();
}

// onFolderDeleteBtnClick deletes either all multi-selected folders (if clicked folder is selected) or just this folder.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onFolderDeleteBtnClick(folder: string, count: number): void {
  if (selectedFolders.value.length > 1 && selectedFolderSet.value.has(folder)) {
    void confirmDeleteSelectedFolders();
    return;
  }
  void confirmDeleteFolder(folder, count);
}

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
}

function onGlobalKey(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    closeContextMenu();
    if (!renamingId.value && !renamingFolder.value) {
      clearMultiSelection();
    }
    return;
  }
  if (event.key === 'Delete') {
    if (store.dialog.open || renamingId.value || renamingFolder.value || isEditableElement(event.target)) {
      return;
    }
    if (selectedApiIds.value.length > 0) {
      event.preventDefault();
      void confirmDeleteSelectedApis();
    } else if (selectedFolders.value.length > 0) {
      event.preventDefault();
      void confirmDeleteSelectedFolders();
    }
  }
}

onMounted(() => {
  window.addEventListener('click', closeContextMenu);
  window.addEventListener('keydown', onGlobalKey);
});

onBeforeUnmount(() => {
  window.removeEventListener('click', closeContextMenu);
  window.removeEventListener('keydown', onGlobalKey);
});

// toggleApiTools expands or collapses the per-API tools drawer without crowding the API title.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleApiTools(apiId: string): void {
  midiSound.play('click');
  openToolsApiId.value = openToolsApiId.value === apiId ? null : apiId;
}

// onFolderClick handles Shift+Click range selection, Ctrl/Cmd+Click toggle selection, or normal collapse toggle.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onFolderClick(folder: string, event: MouseEvent): void {
  if (folder && renamingFolder.value === folder) return;
  if (folder && (event.shiftKey || event.ctrlKey || event.metaKey)) {
    window.getSelection()?.removeAllRanges();
    selectedApiIds.value = [];
    midiSound.play('click');

    if (event.shiftKey) {
      const ordered = visibleNamedFolders.value;
      const anchor =
        lastSelectedFolder.value && ordered.includes(lastSelectedFolder.value)
          ? lastSelectedFolder.value
          : folder;
      const aIdx = ordered.indexOf(anchor);
      const bIdx = ordered.indexOf(folder);
      if (aIdx !== -1 && bIdx !== -1) {
        const range = ordered.slice(Math.min(aIdx, bIdx), Math.max(aIdx, bIdx) + 1);
        if (event.ctrlKey || event.metaKey) {
          selectedFolders.value = Array.from(new Set([...selectedFolders.value, ...range]));
        } else {
          selectedFolders.value = range;
        }
      }
      if (!lastSelectedFolder.value) {
        lastSelectedFolder.value = anchor;
      }
      return;
    }

    const next = new Set(selectedFolders.value);
    if (next.has(folder)) {
      next.delete(folder);
    } else {
      next.add(folder);
    }
    selectedFolders.value = Array.from(next);
    lastSelectedFolder.value = folder;
    return;
  }

  clearMultiSelection();
  if (folder) {
    lastSelectedFolder.value = folder;
  }
  void store.toggleFolderCollapsed(folder || '__root__');
}

// onSelectApi handles Shift+Click range selection, Ctrl/Cmd+Click toggle selection, or normal API activation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onSelectApi(apiId: string, event?: MouseEvent): Promise<void> {
  if (renamingId.value === apiId) return;

  if (event && (event.shiftKey || event.ctrlKey || event.metaKey)) {
    window.getSelection()?.removeAllRanges();
    selectedFolders.value = [];
    midiSound.play('click');

    const orderedIds = visibleApiOrder.value.map((a) => a.id);
    if (event.shiftKey) {
      const candidateAnchor = lastSelectedApiId.value ?? store.activeApi?.id ?? apiId;
      const anchor = orderedIds.includes(candidateAnchor) ? candidateAnchor : apiId;
      const aIdx = orderedIds.indexOf(anchor);
      const bIdx = orderedIds.indexOf(apiId);
      if (aIdx !== -1 && bIdx !== -1) {
        const range = orderedIds.slice(Math.min(aIdx, bIdx), Math.max(aIdx, bIdx) + 1);
        if (event.ctrlKey || event.metaKey) {
          selectedApiIds.value = Array.from(new Set([...selectedApiIds.value, ...range]));
        } else {
          selectedApiIds.value = range;
        }
      }
      if (!lastSelectedApiId.value) {
        lastSelectedApiId.value = anchor;
      }
      return;
    }

    const next = new Set(selectedApiIds.value);
    if (next.size === 0) {
      const seed = lastSelectedApiId.value ?? store.activeApi?.id ?? null;
      if (seed && seed !== apiId && orderedIds.includes(seed)) {
        next.add(seed);
      }
    }
    if (next.has(apiId)) {
      next.delete(apiId);
    } else {
      next.add(apiId);
    }
    selectedApiIds.value = Array.from(next);
    lastSelectedApiId.value = apiId;
    return;
  }

  clearMultiSelection();
  lastSelectedApiId.value = apiId;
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

    <div class="sidebar-search">
      <input v-model="search" class="lp-input search-input" :placeholder="t('sidebar.searchPlaceholder')" />
      <button type="button" class="lp-btn locate-api" :disabled="!store.activeApi || locatingApi"
        :title="t('sidebar.revealActive')" :aria-label="t('sidebar.revealActive')" @click="revealActiveApi(true)">
        <svg width="15" height="15" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
          <circle cx="10" cy="10" r="6" /><circle cx="10" cy="10" r="1.5" />
          <path d="M10 1v5m0 8v5M1 10h5m8 0h5" />
        </svg>
      </button>
    </div>

    <div class="drag-tip lp-mono">{{ t('sidebar.multiSelectHint') }}</div>

    <!-- Bulk Selection Action Bar (APIs or Folders) -->
    <div v-if="selectedApiIds.length > 0 || selectedFolders.length > 0" class="bulk-bar lp-mono">
      <span class="bulk-count">
        <template v-if="selectedApiIds.length > 0">
          ✓ {{ t('sidebar.selectedApisCount', { count: selectedApiIds.length }) }}
        </template>
        <template v-else>
          ✓ {{ t('sidebar.selectedFoldersCount', { count: selectedFolders.length, apiCount: selectedFoldersApiCount }) }}
        </template>
      </span>
      <div class="bulk-actions">
        <button
          type="button"
          class="bulk-del-btn lp-mono"
          @click="selectedApiIds.length > 0 ? confirmDeleteSelectedApis() : confirmDeleteSelectedFolders()"
        >
          × {{ t('sidebar.deleteSelected') }}
        </button>
        <button
          type="button"
          class="bulk-clear-btn lp-mono"
          :title="t('sidebar.clearSelection')"
          @click="clearMultiSelection"
        >
          ✕
        </button>
      </div>
    </div>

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

    <div ref="treeScroll" class="tree-scroll">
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
            'multi-selected': !!folder && selectedFolderSet.has(folder),
          }"
          draggable="true"
          @dragstart="onFolderDragStart(folder, $event)"
          @dragover="onFolderDragOver(folder, $event)"
          @drop="onDropOnFolder(folder, $event)"
          @dragend="onDragEnd"
          @click="onFolderClick(folder, $event)"
          @contextmenu.prevent.stop="openFolderContextMenu(folder, items.length, $event)"
          @keyup.enter="store.toggleFolderCollapsed(folder || '__root__')"
        >
          <span class="folder-left">
            <span v-if="folder && selectedFolderSet.has(folder)" class="sel-check" aria-hidden="true">✓</span>
            <span class="drag-grip" aria-hidden="true">⋮⋮</span>
            <span class="chevron">{{ store.isFolderCollapsed(folder || '__root__') ? '▸' : '▾' }}</span>
            <input
              v-if="folder && renamingFolder === folder"
              ref="folderRenameInputRef"
              v-model="folderRenameDraft"
              class="lp-input rename-input"
              @click.stop
              @keyup.enter="commitRenameFolder(folder)"
              @keyup.esc="renamingFolder = null"
              @blur="commitRenameFolder(folder)"
            />
            <span
              v-else
              class="folder-label"
              @dblclick.stop="folder && startRenameFolder(folder)"
            >
              {{ folder || t('sidebar.ungrouped') }}
            </span>
          </span>
          <span class="folder-right">
            <button
              v-if="getFolderQaIssues(items).length > 0"
              type="button"
              class="qa-warn-btn folder-warn-btn lp-mono"
              :title="t('qaIssue.folderBadgeTitle', { count: getFolderQaIssues(items).length })"
              @click.stop="openFolderQaIssuePopup(folder, items)"
              @mousedown.stop
            >
              ⚠️<span v-if="getFolderQaIssues(items).length > 1">{{ getFolderQaIssues(items).length }}</span>
            </button>
            <span class="folder-count">{{ items.length }}</span>
            <button
              v-if="folder"
              type="button"
              class="folder-flow-btn"
              :title="t('sidebar.sendFolderToFlowTitle')"
              :aria-label="t('sidebar.sendFolderToFlow')"
              @click.stop="store.sendFolderToQaFlow(folder, items)"
              @mousedown.stop
            >
              🔀
            </button>
            <button
              v-if="folder"
              type="button"
              class="folder-del-btn"
              :title="t('sidebar.deleteFolder')"
              :aria-label="t('sidebar.deleteFolder')"
              @click.stop="onFolderDeleteBtnClick(folder, items.length)"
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
              :data-active-api="store.activeApi?.id === api.id ? '' : undefined"
              :aria-current="store.activeApi?.id === api.id ? 'true' : undefined"
              :class="{
                active: store.activeApi?.id === api.id,
                'multi-selected': selectedApiSet.has(api.id),
                'drop-before': dropTargetApiId === api.id,
                'is-dragging': draggingType === 'api' && draggingApiId === api.id,
              }"
              draggable="true"
              @dragstart="onApiDragStart(api, $event)"
              @dragover="onApiDragOver(api, $event)"
              @drop="onDropOnApi(api, $event)"
              @dragend="onDragEnd"
              @click="onSelectApi(api.id, $event)"
              @contextmenu.prevent.stop="openApiContextMenu(api, $event)"
            >
              <span v-if="selectedApiSet.has(api.id)" class="sel-check" aria-hidden="true">✓</span>
              <span class="drag-grip" aria-hidden="true">⋮⋮</span>
              <span class="method-tag lp-mono" :class="methodClass(api.method)">
                {{ api.method }}
              </span>

              <div class="api-meta">
                <input
                  v-if="renamingId === api.id"
                  ref="renameInputRef"
                  v-model="renameDraft"
                  class="lp-input rename-input"
                  @click.stop
                  @keyup.enter="commitRename(api)"
                  @keyup.esc="renamingId = null"
                  @blur="commitRename(api)"
                />
                <template v-else>
                  <div
                    class="api-name lp-mono"
                    :title="`${api.name} (${t('sidebar.rightClickHint')})`"
                    @dblclick.stop="startRename(api)"
                  >
                    <span v-if="store.isApiDirty(api.id)" class="dirty-dot" title="Ctrl+S">●</span>
                    <span>{{ api.name }}</span>
                    <span
                      v-if="!store.activeVariantId && api.variant && store.getVariantById(api.variant)"
                      class="api-variant-tag"
                      :style="{
                        borderColor: store.getVariantById(api.variant)?.color || 'var(--lp-accent)',
                        color: store.getVariantById(api.variant)?.color || 'var(--lp-accent-muted)',
                      }"
                    >
                      {{ store.getVariantById(api.variant)?.name }}
                    </span>
                  </div>
                  <div class="api-path lp-mono" :title="api.path">{{ api.path }}</div>
                </template>
              </div>

              <button
                v-if="getApiQaIssue(api.id)"
                type="button"
                class="qa-warn-btn api-warn-btn"
                :title="t('qaIssue.apiBadgeTitle')"
                @click.stop="openApiQaIssuePopup(api)"
                @mousedown.stop
              >
                ⚠️
              </button>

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

    <!-- Floating Right-Click Context Menu (APIs & Folders) -->
    <Teleport to="body">
      <div
        v-if="ctxMenu.open"
        class="ctx-menu lp-card lp-mono"
        :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }"
        @click.stop
        @contextmenu.prevent
      >
        <template v-if="ctxMenu.kind === 'api'">
          <div class="ctx-head">{{ ctxMenu.api.name }}</div>
          <button type="button" class="ctx-item" @click="startRename(ctxMenu.api)">
            ✎ {{ t('sidebar.rename') }}
          </button>
          <button
            type="button"
            class="ctx-item"
            @click="handleCopyApi(ctxMenu.api); closeContextMenu()"
          >
            📋 {{ t('sidebar.copyApi') }}
          </button>
          <button
            type="button"
            class="ctx-item"
            @click="store.duplicateApi(ctxMenu.api.id); closeContextMenu()"
          >
            ⧉ {{ t('sidebar.duplicate') }}
          </button>
          <template v-if="store.projectVariants.length > 0">
            <div class="ctx-sep" />
            <button
              type="button"
              class="ctx-item"
              @click="openAssignVariantModal('copy', [ctxMenu.api.id])"
            >
              ⇄ {{ t('sidebar.copyToVariant') }}
            </button>
            <button
              type="button"
              class="ctx-item"
              @click="openAssignVariantModal('move', [ctxMenu.api.id])"
            >
              → {{ t('sidebar.moveToVariant') }}
            </button>
          </template>
          <div class="ctx-sep" />
          <button
            type="button"
            class="ctx-item ctx-del"
            @click="ctxDeleteApi(ctxMenu.api)"
          >
            × {{ t('sidebar.delete') }}
          </button>
        </template>

        <template v-else-if="ctxMenu.kind === 'api-multi'">
          <div class="ctx-head">✓ {{ t('sidebar.selectedApisCount', { count: ctxMenu.count }) }}</div>
          <template v-if="store.projectVariants.length > 0">
            <button
              type="button"
              class="ctx-item"
              @click="openAssignVariantModal('copy', selectedApiIds)"
            >
              ⇄ {{ t('sidebar.copyToVariant') }}
            </button>
            <button
              type="button"
              class="ctx-item"
              @click="openAssignVariantModal('move', selectedApiIds)"
            >
              → {{ t('sidebar.moveToVariant') }}
            </button>
            <div class="ctx-sep" />
          </template>
          <button type="button" class="ctx-item ctx-del" @click="ctxDeleteSelectedApis()">
            × {{ t('sidebar.deleteSelectedApis', { count: ctxMenu.count }) }}
          </button>
          <div class="ctx-sep" />
          <button type="button" class="ctx-item" @click="clearMultiSelection(); closeContextMenu()">
            ✕ {{ t('sidebar.clearSelection') }}
          </button>
        </template>

        <template v-else-if="ctxMenu.kind === 'folder'">
          <div class="ctx-head">📁 {{ ctxMenu.folder }}</div>
          <button type="button" class="ctx-item" @click="ctxSendFolderToFlow(ctxMenu.folder)">
            🔀 {{ t('sidebar.sendFolderToFlow') }}
          </button>
          <button type="button" class="ctx-item" @click="startRenameFolder(ctxMenu.folder)">
            ✎ {{ t('sidebar.renameFolder') }}
          </button>
          <div class="ctx-sep" />
          <button
            type="button"
            class="ctx-item ctx-del"
            @click="ctxDeleteFolder(ctxMenu.folder, ctxMenu.count)"
          >
            × {{ t('sidebar.deleteFolder') }}
          </button>
        </template>

        <template v-else-if="ctxMenu.kind === 'folder-multi'">
          <div class="ctx-head">
            📁 {{ t('sidebar.selectedFoldersCount', { count: ctxMenu.count, apiCount: ctxMenu.apiCount }) }}
          </div>
          <button type="button" class="ctx-item ctx-del" @click="ctxDeleteSelectedFolders()">
            × {{ t('sidebar.deleteSelectedFolders', { count: ctxMenu.count, apiCount: ctxMenu.apiCount }) }}
          </button>
          <div class="ctx-sep" />
          <button type="button" class="ctx-item" @click="clearMultiSelection(); closeContextMenu()">
            ✕ {{ t('sidebar.clearSelection') }}
          </button>
        </template>
      </div>
    </Teleport>

    <!-- Copy / Move APIs to Variant Modal -->
    <Teleport to="body">
      <div
        v-if="variantAssignModal.open"
        class="lp-modal-backdrop"
        @click.self="variantAssignModal.open = false"
      >
        <div class="lp-modal assign-var-modal">
          <div class="assign-var-head">
            <span class="lp-section-header">{{ t('sidebar.assignVariantTitle') }}</span>
            <button type="button" class="lp-btn mini-btn" @click="variantAssignModal.open = false">✕</button>
          </div>
          <div class="assign-var-body">
            <label class="lp-label">{{ t('sidebar.assignVariantTargetLabel') }}</label>
            <select v-model="variantAssignModal.targetVariantId" class="lp-select">
              <option value="__general__">{{ t('sidebar.variantGeneral') }}</option>
              <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
                {{ v.name }}
              </option>
            </select>
          </div>
          <div class="assign-var-actions">
            <button type="button" class="lp-btn mini-btn" @click="variantAssignModal.open = false">
              {{ t('tabs.cancel') }}
            </button>
            <button type="button" class="lp-btn lp-btn-primary mini-btn" @click="submitAssignVariant">
              {{
                variantAssignModal.mode === 'copy'
                  ? t('sidebar.assignVariantActionCopy')
                  : t('sidebar.assignVariantActionMove')
              }}
              ({{ variantAssignModal.apiIds.length }})
            </button>
          </div>
        </div>
      </div>

      <!-- QA Failure Diagnostic Pop-up (LPost config vs API provider vs Network) -->
      <div
        v-if="qaIssueModal.open"
        class="lp-modal-backdrop"
        @click.self="qaIssueModal.open = false"
      >
        <div class="lp-modal qa-issue-modal" role="dialog" aria-modal="true">
          <div class="assign-var-head">
            <div class="qa-issue-head-meta">
              <span class="lp-section-header">⚠️ {{ t('qaIssue.modalTitle') }} · {{ qaIssueModal.title }}</span>
              <span class="qa-issue-sub lp-mono">{{ qaIssueModal.subtitle }}</span>
            </div>
            <button type="button" class="lp-btn mini-btn" @click="qaIssueModal.open = false">✕</button>
          </div>

          <div class="qa-issue-list">
            <div v-for="issue in qaIssueModal.issues" :key="issue.apiId + issue.runId" class="qa-issue-card lp-card-muted">
              <div class="qa-issue-card-top">
                <strong class="lp-mono">{{ issue.apiLabel }}</strong>
                <span
                  class="lp-badge lp-mono"
                  :class="
                    issue.source === 'provider'
                      ? 'lp-badge-error'
                      : issue.source === 'network'
                        ? 'lp-badge-warning'
                        : 'qa-badge-lpost'
                  "
                >
                  {{ t(`qaIssue.source.${issue.source}`) }}
                </span>
                <span v-if="issue.httpStatus" class="lp-badge lp-mono">HTTP {{ issue.httpStatus }}</span>
              </div>

              <div class="qa-issue-meta lp-mono">
                <span>{{ t('qaIssue.flowLabel') }}: <strong>{{ issue.flowName }}</strong></span>
                <span>· {{ formatQaIssueDate(issue.executedAt) }}</span>
              </div>

              <div class="qa-issue-diag">
                <div class="qa-diag-block">
                  <span class="lp-label">{{ t('qaIssue.whatHappenedLabel') }}</span>
                  <p class="qa-diag-txt">{{ t(`qaIssue.reason.${issue.reasonCode}.what`) }}</p>
                </div>
                <div class="qa-diag-block qa-diag-fix">
                  <span class="lp-label">{{ t('qaIssue.howToFixLabel') }}</span>
                  <p class="qa-diag-txt">{{ t(`qaIssue.reason.${issue.reasonCode}.fix`) }}</p>
                </div>
              </div>

              <div v-if="issue.error" class="qa-issue-err lp-mono">
                {{ t('qaIssue.rawErrorLabel') }}: {{ issue.error }}
              </div>
              <pre v-if="issue.responseSnippet" class="qa-issue-snippet lp-mono">{{ issue.responseSnippet }}</pre>

              <div class="qa-issue-acts">
                <button type="button" class="lp-btn mini-btn lp-btn-primary" @click="jumpToApiFromIssue(issue.apiId)">
                  ⚡ {{ t('qaIssue.openApiBtn') }}
                </button>
                <button type="button" class="lp-btn mini-btn" @click="jumpToFlowFromIssue(issue.flowId)">
                  🔀 {{ t('qaIssue.openFlowBtn') }}
                </button>
              </div>
            </div>
          </div>

          <div class="assign-var-actions">
            <button type="button" class="lp-btn mini-btn" @click="qaIssueModal.open = false">
              {{ t('portability.close') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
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

.sidebar-search {
  display: flex;
  align-items: stretch;
  gap: 5px;
}
.locate-api {
  display: grid;
  place-items: center;
  padding: 0;
  width: 32px;
  flex-shrink: 0;
  color: var(--lp-accent-muted);
}
.search-input {
  min-width: 0;
  padding: 6px 8px;
  font-size: 12px;
}

.drag-tip {
  font-size: 9.5px;
  color: var(--lp-text-muted);
  opacity: 0.85;
  line-height: 1.3;
}

.bulk-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 5px 7px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-accent);
  background: var(--lp-accent-soft);
  font-size: 10.5px;
  font-weight: 700;
  color: var(--lp-text);
}

.bulk-count {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--lp-accent-muted);
}

.bulk-actions {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.bulk-del-btn {
  border: 1px solid var(--lp-error);
  background: rgba(214, 54, 92, 0.14);
  color: var(--lp-error);
  border-radius: 3px;
  padding: 2px 7px;
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
}

.bulk-del-btn:hover {
  background: var(--lp-error);
  color: #fff;
}

.bulk-clear-btn {
  border: 1px solid var(--lp-border);
  background: var(--lp-surface-elevated);
  color: var(--lp-text-muted);
  border-radius: 3px;
  width: 20px;
  height: 20px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  cursor: pointer;
}

.bulk-clear-btn:hover {
  border-color: var(--lp-accent);
  color: var(--lp-text);
}

.sel-check {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 14px;
  height: 14px;
  border-radius: 3px;
  background: var(--lp-accent);
  color: #fff;
  font-size: 9.5px;
  font-weight: 900;
  flex-shrink: 0;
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
  user-select: none;
}

.folder-header:hover {
  color: var(--lp-accent-muted);
}

.folder-header.multi-selected {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
  border-bottom-style: solid;
  color: var(--lp-text);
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

.folder-flow-btn {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 0 3px;
  font-size: 11px;
  line-height: 1;
  border-radius: 4px;
}

.folder-flow-btn:hover {
  background: var(--lp-accent-soft);
  color: var(--lp-accent);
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
  user-select: none;
}

.api-row:hover {
  border-color: var(--lp-border);
}

.api-row.active {
  background: color-mix(in srgb, var(--lp-accent) 18%, var(--lp-canvas));
  border-color: var(--lp-accent);
  box-shadow: inset 4px 0 0 var(--lp-accent);
}
.api-row.active .api-name {
  color: var(--lp-accent-muted);
  font-weight: 800;
}

.api-row.multi-selected {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
  box-shadow: inset 2px 0 0 var(--lp-accent);
}

.api-row.drop-before {
  border-top: 2px solid var(--lp-accent);
  background: var(--lp-accent-soft);
}

.is-dragging {
  opacity: 0.45;
}

.method-tag {
  font-size: 10px;
  font-weight: 800;
  padding: 2px 5px;
  border-radius: 4px;
  border: 1px solid transparent;
  flex-shrink: 0;
  min-width: 42px;
  text-align: center;
}

.m-get {
  background: var(--lp-success-soft);
  border-color: var(--lp-success-border);
  color: var(--lp-success);
}

.m-post {
  background: var(--lp-accent-soft);
  border-color: rgba(169, 11, 106, 0.34);
  color: var(--lp-accent-muted);
}

.m-put {
  background: var(--lp-warning-soft);
  border-color: var(--lp-warning-border);
  color: var(--lp-warning);
}

.m-del {
  background: var(--lp-error-soft);
  border-color: var(--lp-error-border);
  color: var(--lp-error);
}

.m-other {
  background: var(--lp-info-soft);
  border-color: var(--lp-info-border);
  color: var(--lp-info);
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
  display: flex;
  align-items: center;
  gap: 4px;
}

.api-variant-tag {
  font-size: 9px;
  font-weight: 800;
  padding: 0 4px;
  border-radius: 3px;
  border: 1px solid var(--lp-accent);
  background: var(--lp-surface-elevated);
  flex-shrink: 0;
  margin-left: auto;
}

.assign-var-modal {
  max-width: 400px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.assign-var-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.assign-var-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.assign-var-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.dirty-dot {
  color: var(--lp-accent);
  margin-right: 3px;
  font-size: 10px;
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
  user-select: text;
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

<style>
.ctx-menu {
  position: fixed;
  z-index: 320;
  min-width: 205px;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 3px;
  border: 1px solid var(--lp-accent-muted);
  box-shadow: 0 12px 28px var(--lp-shadow);
}

.ctx-head {
  font-size: 10px;
  font-weight: 800;
  color: var(--lp-accent-muted);
  padding: 3px 6px 5px 6px;
  border-bottom: 1px solid var(--lp-border);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 220px;
}

.ctx-item {
  width: 100%;
  text-align: left;
  padding: 6px 8px;
  border: 1px solid transparent;
  border-radius: 4px;
  background: transparent;
  color: var(--lp-text);
  font-family: var(--lp-font-mono);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.ctx-item:hover {
  background: var(--lp-accent-soft);
  border-color: var(--lp-accent);
  color: var(--lp-text);
}

.ctx-sep {
  height: 1px;
  background: var(--lp-border);
  margin: 2px 0;
}

.ctx-del {
  color: var(--lp-error);
}

.ctx-del:hover {
  background: rgba(214, 54, 92, 0.14);
  border-color: var(--lp-error);
  color: var(--lp-error);
}

.qa-warn-btn {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  border: 1px solid color-mix(in srgb, var(--lp-warning, #d97706) 65%, var(--lp-border));
  background: color-mix(in srgb, var(--lp-warning, #d97706) 16%, var(--lp-surface));
  color: var(--lp-warning, #d97706);
  border-radius: 999px;
  padding: 1px 5px;
  font-size: 10px;
  font-weight: 800;
  line-height: 1.2;
  cursor: pointer;
  flex-shrink: 0;
}

.qa-warn-btn:hover {
  background: color-mix(in srgb, var(--lp-error) 20%, var(--lp-surface));
  border-color: var(--lp-error);
  transform: scale(1.06);
}

.api-warn-btn {
  margin-right: 2px;
}

.qa-issue-modal {
  max-width: 600px;
  width: min(600px, calc(100vw - 28px));
  max-height: 82vh;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.qa-issue-head-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.qa-issue-sub {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.qa-issue-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-y: auto;
  max-height: 60vh;
  padding-right: 2px;
}

.qa-issue-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
  border: 1px solid color-mix(in srgb, var(--lp-error) 40%, var(--lp-border));
}

.qa-issue-card-top {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.qa-badge-lpost {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
  color: var(--lp-accent-hover);
}

.qa-issue-meta {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  font-size: 11px;
  color: var(--lp-text-muted);
}

.qa-issue-diag {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 8px;
}

.qa-diag-block {
  padding: 7px 9px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
}

.qa-diag-fix {
  border-left: 3px solid var(--lp-accent);
}

.qa-diag-txt {
  margin: 3px 0 0;
  font-size: 11.5px;
  color: var(--lp-text);
  line-height: 1.4;
}

.qa-issue-err {
  font-size: 11px;
  color: var(--lp-error);
  font-weight: 700;
  word-break: break-word;
}

.qa-issue-snippet {
  margin: 0;
  padding: 7px 8px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-canvas);
  border: 1px solid var(--lp-border);
  font-size: 10.5px;
  max-height: 110px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
}

.qa-issue-acts {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
</style>
