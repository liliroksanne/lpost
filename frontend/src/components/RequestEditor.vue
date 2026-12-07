<!--
  Phase 2/3 Request Editor with 3 Synchronized Modes, Advanced JSON Field Generators (RRN/Random/Sequential/Enum), Copy Fields to Another API, Folder Combobox, Auth, and Assertions.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { formatRequestJson, requestValueRanges } from '@/services/requestJsonLayout';
import { linkedBodyFields } from '@/services/linkedBodyFields';
import { parseRequestJson, requestPin } from '@/services/requestPin';
import { computed, nextTick, ref, watch } from 'vue';
import type { RequestEditorTab, SchemaFieldAdvanced, SchemaFieldDef } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import { midiSound } from '@/services/midiSoundService';
import AdvancedFieldModal from '@/components/AdvancedFieldModal.vue';
import CopyFieldsModal from '@/components/CopyFieldsModal.vue';
import TerminalSpinnerOverlay from '@/components/TerminalSpinnerOverlay.vue';
import PanelFind from '@/components/PanelFind.vue';
import JsonSyntaxEditor from '@/components/JsonSyntaxEditor.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

const isUsingGlobalAuth = computed<boolean>(() => {
  const apiType = (store.activeApi?.auth?.type || 'none').toLowerCase();
  const globalType = (store.activeProject?.globalAuth?.type || 'none').toLowerCase();
  return (apiType === 'none' || apiType === 'inherit' || apiType === '') && globalType !== 'none' && globalType !== '';
});

const effectiveAuthBadge = computed<string>(() => {
  const apiType = (store.activeApi?.auth?.type || 'none').toLowerCase();
  const globalType = (store.activeProject?.globalAuth?.type || 'none').toLowerCase();
  if (apiType === 'no_auth') {
    return t('auth.noAuthShort');
  }
  if (apiType === 'none' || apiType === 'inherit' || apiType === '') {
    if (globalType && globalType !== 'none') {
      return `GLOBAL · ${globalType.toUpperCase()}`;
    }
    return 'GLOBAL';
  }
  return apiType.toUpperCase();
});

const activeTab = computed<RequestEditorTab>({
  get: () => store.uiState.requestTab,
  set: (tab) => {
    void store.setRequestTab(tab);
  },
});
const savedFlash = ref(false);

const editingAdvancedIndex = ref<number | null>(null);
const copyModalFields = ref<SchemaFieldDef[] | null>(null);

// Inline API rename directly from the RequestEditor top header.
const renamingActiveApi = ref(false);
const activeApiNameDraft = ref('');
const activeApiNameInputRef = ref<HTMLInputElement | null>(null);

// startInlineApiRename opens inline editing for the active API's display name right in the header.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function startInlineApiRename(): Promise<void> {
  if (!store.activeApi) return;
  renamingActiveApi.value = true;
  activeApiNameDraft.value = store.activeApi.name;
  await nextTick();
  activeApiNameInputRef.value?.focus();
  activeApiNameInputRef.value?.select();
}

// commitInlineApiRename persists canonical API name-ID rename safely when edited from the RequestEditor header.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function commitInlineApiRename(): Promise<void> {
  if (!renamingActiveApi.value || !store.activeApi) return;
  const oldId = store.activeApi.id;
  const oldName = store.activeApi.name;
  const next = activeApiNameDraft.value.trim();
  renamingActiveApi.value = false;
  if (!next || next === oldName) return;
  await store.renameApi(oldId, next);
  midiSound.play('save');
}

// Parameter search state for Form View, Raw JSON, and JSON Definition.
const formSearchOpen = ref(false);
const formSearchQuery = ref('');
const linksOutsideSchema = computed(() => {
  const paths = new Set(store.activeApi?.schema?.map((field) => field.path) ?? []);
  const term = formSearchQuery.value.trim().toLowerCase();
  return bodyLinks.value.filter((field) => !paths.has(field.path) &&
    (!term || [field.path, field.value, linkLabel(field.path)].join(' ').toLowerCase().includes(term)));
});
const formSearchInputRef = ref<HTMLInputElement | null>(null);

const rawSearchOpen = ref(false);
const rawSearchQuery = ref('');
const rawSearchMatchIdx = ref(0);
const rawSearchInputRef = ref<HTMLInputElement | null>(null);
const rawEditorRef = ref<InstanceType<typeof JsonSyntaxEditor> | null>(null);
const bodyPreviewOpen = ref(true);
const requestFind = ref<InstanceType<typeof PanelFind> | null>(null);
const requestFindTarget = ref<HTMLElement | null>(null);
const bodyPreviewLoading = ref(false);
const bodyPreview = ref('');
const bodyPreviewError = ref('');
const bodyPreviewInput = computed(() => {
  const api = store.activeApi;
  return api && /\{\{response:(?:_self|[a-z0-9-]+):[^{}]*\}\}/.test(api.rawBody)
    ? [api.projectId, api.id, api.rawBody] as const
    : null;
});

watch(() => [store.activeApi?.projectId, store.activeApi?.id, activeTab.value], () => {
  bodyPreviewOpen.value = true;
});

watch(
  [bodyPreviewOpen, bodyPreviewInput, activeTab, () => store.activeProject?.activeEnvId, () => store.activeProject?.customBaseUrl,
    () => store.executionHistory],
  async ([open, input, tab], _, onCleanup) => {
    bodyPreview.value = '';
    bodyPreviewError.value = '';
    bodyPreviewLoading.value = false;
    if (!input || (tab !== 'form' && (tab !== 'raw' || !open))) return;

    let current = true;
    onCleanup(() => { current = false; });
    bodyPreviewLoading.value = true;
    try {
      const preview = await wailsBridge.previewResponseBody(...input);
      if (current) bodyPreview.value = preview;
    } catch (error) {
      if (current) bodyPreviewError.value = error instanceof Error ? error.message : String(error);
    } finally {
      if (current) bodyPreviewLoading.value = false;
    }
  },
  { immediate: true },
);

const showResolvedBody = computed(() => bodyPreviewOpen.value && bodyPreviewInput.value !== null);
const bodyLinks = computed(() => bodyPreviewInput.value
  ? linkedBodyFields(bodyPreviewInput.value[2], bodyPreview.value, bodyPreviewInput.value[1])
  : []);
const markedRawValues = computed(() => {
  const text = showResolvedBody.value ? bodyPreview.value : store.activeApi?.rawBody ?? '';
  if (activeTab.value !== 'raw' || !bodyLinks.value.length) return [];
  const ranges = requestValueRanges(text);
  return bodyLinks.value.flatMap(({ path }) => {
    const range = ranges.get(path);
    return range ? [{ ...range, title: t('extract.linkSource', { source: linkLabel(path) }) }] : [];
  });
});
const templateRanges = computed(() => requestValueRanges(store.activeApi?.rawBody ?? ''));
const currentLink = ref('');
const linksExpanded = ref(false);
const selectedLink = computed(() => bodyLinks.value.find((field) => field.path === currentLink.value));
watch(() => [activeTab.value, store.activeApi?.id, store.activeApi?.projectId], () => {
  currentLink.value = '';
  linksExpanded.value = false;
});
const linksByPath = computed(() => new Map(bodyLinks.value.map((field) => [field.path, field])));
function openLink(path: string): void {
  linksExpanded.value = true;
  currentLink.value = path;
}

async function editLinkedValue(path: string): Promise<void> {
  currentLink.value = '';
  if (activeTab.value !== 'raw') await store.setRequestTab('raw');
  await nextTick();
  bodyPreviewOpen.value = false;
  await nextTick();
  const range = templateRanges.value.get(path);
  if (range) rawEditorRef.value?.scrollToRange(range.start, range.end, true);
}

async function goToLinkSource(apiId: string): Promise<void> {
  const project = store.activeProject;
  const summary = store.apiSummaries.find((api) => api.id === apiId);
  if (!project || !summary) {
    store.showError(t('extract.sourceTitle'), t('extract.sourceUnavailable'));
    return;
  }
  currentLink.value = '';
  try {
    if (!store.filteredApiSummaries.some((api) => api.id === apiId)) {
      await store.selectVariant(summary.variant || '__general__');
    }
    if (store.activeApi?.id !== apiId) await store.selectApi(apiId);
    if (store.activeApi?.id !== apiId || store.activeApi.projectId !== project.id) return;
    const env = project.environments.find((item) => item.id === project.activeEnvId) ?? project.environments[0];
    const baseUrl = (project.customBaseUrl ?? '').trim() || env?.baseUrl || '';
    const recent = await wailsBridge.listExecutionHistory(project.id, apiId, 200);
    if (store.activeApi?.id !== apiId || store.activeProject?.id !== project.id) return;
    const run = (recent ?? []).find((item) => item.envId === (env?.id ?? project.activeEnvId) && item.baseUrl === baseUrl);
    if (run) {
      store.lastRun = run;
      await store.setResponseTab('body');
    } else {
      await store.setRequestTab('raw');
    }
  } catch (error) {
    store.showError(t('extract.sourceTitle'), error instanceof Error ? error.message : String(error));
  }
}

function linkLabel(path: string): string {
  return linksByPath.value.get(path)?.sources.map(({ apiId, pointer }) =>
    `${store.apiSummaries.find((api) => api.id === apiId)?.name ?? apiId} · ${pointer}`).join(' | ') ?? '';
}
const schemaSearchOpen = ref(false);
const schemaSearchQuery = ref('');
const schemaSearchInputRef = ref<HTMLInputElement | null>(null);
const activeSchemaColorIdx = ref<number | null>(null);

const labelColorPresets = [
  { name: 'Magenta', hex: '#A90B6A' },
  { name: 'Ciruela', hex: '#7C1555' },
  { name: 'Cian', hex: '#0E6F8C' },
  { name: 'Menta', hex: '#16794B' },
  { name: 'Ámbar', hex: '#8C6410' },
  { name: 'Carmesí', hex: '#B4234A' },
  { name: 'Morado', hex: '#7C3AED' },
  { name: 'Azul', hex: '#2563EB' },
  { name: 'Turquesa', hex: '#0F766E' },
  { name: 'Naranja', hex: '#C2410C' },
  { name: 'Índigo', hex: '#4F46E5' },
  { name: 'Cielo', hex: '#0284C7' },
];

// filteredFormFields filters Form View schema fields by label, path, default value, or current body value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const filteredFormFields = computed(() => {
  const all = store.activeApi?.schema ?? [];
  const q = formSearchQuery.value.trim().toLowerCase();
  if (!q) return all;
  return all.filter((f) => {
    const currVal = [readFormFieldString(f), linksByPath.value.get(f.path)?.value, linkLabel(f.path)].join(' ').toLowerCase();
    return (
      (f.label || '').toLowerCase().includes(q) ||
      (f.path || '').toLowerCase().includes(q) ||
      (f.defaultValue || '').toLowerCase().includes(q) ||
      currVal.includes(q)
    );
  });
});

// Collapsible state for nested JSON object sections (e.g. emvData.*, customer.address.*) plus Query/Headers drawers.
const collapsedFormGroups = ref<Record<string, boolean>>({});
const queryDrawerOpen = ref(false);
const headersDrawerOpen = ref(false);

// groupedFormFields clusters dot-path schema attributes by parent object so nested JSONs render as collapsible sections.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const groupedFormFields = computed<{ key: string; title: string; fields: SchemaFieldDef[]; isNested: boolean }[]>(() => {
  const map = new Map<string, SchemaFieldDef[]>();
  const order: string[] = [];
  for (const field of filteredFormFields.value) {
    const cleanPath = (field.path || '').trim();
    const dotIdx = cleanPath.lastIndexOf('.');
    const groupKey = dotIdx > 0 ? cleanPath.slice(0, dotIdx) : '__root__';
    if (!map.has(groupKey)) {
      map.set(groupKey, []);
      order.push(groupKey);
    }
    map.get(groupKey)!.push(field);
  }
  return order.map((key) => ({
    key,
    title: key === '__root__' ? t('req.rootGroupTitle') : key,
    fields: map.get(key)!,
    isNested: key !== '__root__',
  }));
});

const hasNestedFormGroups = computed(() => groupedFormFields.value.some((g) => g.isNested));

// isFormGroupCollapsed returns false while searching so nested matches remain immediately visible.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function isFormGroupCollapsed(groupKey: string): boolean {
  if (formSearchQuery.value.trim()) return false;
  return Boolean(collapsedFormGroups.value[groupKey]);
}

// toggleFormGroup expands or collapses a nested JSON form group.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleFormGroup(groupKey: string): void {
  collapsedFormGroups.value[groupKey] = !collapsedFormGroups.value[groupKey];
  midiSound.play('click');
}

// setAllFormGroupsCollapsed expands or collapses all nested form groups in one click.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function setAllFormGroupsCollapsed(collapsed: boolean): void {
  for (const g of groupedFormFields.value) {
    if (g.isNested || groupedFormFields.value.length > 1) {
      collapsedFormGroups.value[g.key] = collapsed;
    }
  }
  midiSound.play('click');
}

// filteredSchemaRows preserves original schema indices while filtering rows in JSON Definition view.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const filteredSchemaRows = computed(() => {
  const all = store.activeApi?.schema ?? [];
  const q = schemaSearchQuery.value.trim().toLowerCase();
  return all
    .map((field, index) => ({ field, index }))
    .filter(({ field }) => {
      if (!q) return true;
      return (
        (field.path || '').toLowerCase().includes(q) ||
        (field.label || '').toLowerCase().includes(q) ||
        (field.defaultValue || '').toLowerCase().includes(q)
      );
    });
});

// rawSearchMatches locates all case-insensitive occurrences of rawSearchQuery inside rawBody.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const rawSearchMatches = computed<{ start: number; end: number }[]>(() => {
  const q = rawSearchQuery.value.trim().toLowerCase();
  const body = showResolvedBody.value ? bodyPreview.value : store.activeApi?.rawBody ?? '';
  if (!q || !body) return [];
  const lower = body.toLowerCase();
  const matches: { start: number; end: number }[] = [];
  let pos = 0;
  while (pos <= lower.length - q.length) {
    const found = lower.indexOf(q, pos);
    if (found === -1) break;
    matches.push({ start: found, end: found + q.length });
    pos = found + q.length;
  }
  return matches;
});

watch([rawSearchQuery, rawSearchMatches], () => {
  rawSearchMatchIdx.value = 0;
  if (rawSearchMatches.value.length > 0) {
    const m = rawSearchMatches.value[0];
    rawEditorRef.value?.scrollToRange(m.start, m.end, false);
  }
});

// toggleFormSearch opens or clears the Form View parameter search bar.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function toggleFormSearch(): Promise<void> {
  formSearchOpen.value = !formSearchOpen.value;
  if (!formSearchOpen.value) {
    formSearchQuery.value = '';
    return;
  }
  await nextTick();
  formSearchInputRef.value?.focus();
}

// toggleRawSearch opens or clears the Raw JSON search bar and focuses the query box.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function toggleRawSearch(): Promise<void> {
  rawSearchOpen.value = !rawSearchOpen.value;
  if (!rawSearchOpen.value) {
    rawSearchQuery.value = '';
    rawSearchMatchIdx.value = 0;
    return;
  }
  await nextTick();
  rawSearchInputRef.value?.focus();
}

async function showRequestFind(): Promise<void> {
  const tab = activeTab.value;
  if (tab === 'form') {
    formSearchOpen.value = true;
    await nextTick();
    formSearchInputRef.value?.select();
    formSearchInputRef.value?.focus();
  } else if (tab === 'raw') {
    rawSearchOpen.value = true;
    await nextTick();
    rawSearchInputRef.value?.select();
    rawSearchInputRef.value?.focus();
  } else if (tab === 'schema') {
    schemaSearchOpen.value = true;
    await nextTick();
    schemaSearchInputRef.value?.select();
    schemaSearchInputRef.value?.focus();
  } else {
    await requestFind.value?.show();
  }
}

// jumpRawMatch steps forward or backward through Raw JSON search matches and scrolls directly to the hit.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function jumpRawMatch(delta: number): void {
  const list = rawSearchMatches.value;
  if (list.length === 0) return;
  const next = (rawSearchMatchIdx.value + delta + list.length) % list.length;
  rawSearchMatchIdx.value = next;
  const match = list[next];
  rawEditorRef.value?.scrollToRange(match.start, match.end, false);
}

// toggleSchemaSearch opens or clears the JSON Definition field filter bar.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function toggleSchemaSearch(): Promise<void> {
  schemaSearchOpen.value = !schemaSearchOpen.value;
  if (!schemaSearchOpen.value) {
    schemaSearchQuery.value = '';
    return;
  }
  await nextTick();
  schemaSearchInputRef.value?.focus();
}

// applyPresetColor assigns a quick swatch color to the currently selected schema field (or all fields if none focused).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function applyPresetColor(hex: string): void {
  const schema = store.activeApi?.schema;
  if (!schema || schema.length === 0) return;
  if (activeSchemaColorIdx.value !== null && schema[activeSchemaColorIdx.value]) {
    schema[activeSchemaColorIdx.value].labelColor = hex;
  } else {
    schema[0].labelColor = hex;
    activeSchemaColorIdx.value = 0;
  }
}

// randomizeLabelColors assigns shuffled high-contrast colors to all schema fields, avoiding identical adjacent colors.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function randomizeLabelColors(): void {
  const schema = store.activeApi?.schema;
  if (!schema || schema.length === 0) return;
  const pool = labelColorPresets.map((p) => p.hex);
  const shuffle = (arr: string[]): string[] => {
    const copy = [...arr];
    for (let i = copy.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [copy[i], copy[j]] = [copy[j], copy[i]];
    }
    return copy;
  };

  let bag = shuffle(pool);
  let lastColor = '';
  for (const field of schema) {
    if (bag.length === 0) {
      bag = shuffle(pool);
    }
    let nextColor = bag.pop()!;
    if (nextColor === lastColor && bag.length > 0) {
      const alt = bag.pop()!;
      bag.unshift(nextColor);
      nextColor = alt;
    }
    field.labelColor = nextColor;
    lastColor = nextColor;
  }
  midiSound.play('toggle');
}

// clearAllLabelColors resets every schema field's label color back to the default workspace theme color.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function clearAllLabelColors(): void {
  const schema = store.activeApi?.schema;
  if (!schema || schema.length === 0) return;
  for (const field of schema) {
    field.labelColor = '';
  }
  midiSound.play('click');
}

// resolvedUrlPreview computes the live target URL from active environment Base URL + relative path + enabled query params.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const resolvedUrlPreview = computed(() => {
  const api = store.activeApi;
  if (!api) return '';
  const base = store.effectiveBaseUrl.replace(/\/+$/, '');
  const raw = api.path.trim().replaceAll('{{baseUrl}}', base);
  let target = raw;
  if (!/^https?:\/\//i.test(raw)) {
    if (base) {
      target = raw.startsWith('/') ? `${base}${raw}` : `${base}/${raw}`;
    }
  }
  const activeParams = api.queryParams.filter((q) => q.enabled && q.key.trim() !== '');
  if (activeParams.length > 0) {
    const qs = activeParams
      .map((q) => `${encodeURIComponent(q.key.trim())}=${encodeURIComponent(q.value)}`)
      .join('&');
    target += (target.includes('?') ? '&' : '?') + qs;
  }
  return target;
});

// parsedBodyState safely parses rawBody for bidirectional Form View <-> Raw JSON synchronization.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const parsedBodyState = computed<{ obj: Record<string, unknown>; valid: boolean }>(() => {
  const raw = store.activeApi?.rawBody?.trim() ?? '';
  if (!raw) return { obj: {}, valid: true };
  try {
    const parsed = parseRequestJson(raw);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return { obj: parsed as Record<string, unknown>, valid: true };
    }
    return { obj: {}, valid: true };
  } catch {
    return { obj: {}, valid: false };
  }
});

// getNestedValue retrieves a value from a nested JSON object using a dot-delimited path.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function getNestedValue(obj: Record<string, unknown>, dotPath: string): unknown {
  const parts = dotPath.split('.').filter(Boolean);
  let curr: unknown = obj;
  for (const part of parts) {
    if (curr && typeof curr === 'object' && part in (curr as Record<string, unknown>)) {
      curr = (curr as Record<string, unknown>)[part];
    } else {
      return undefined;
    }
  }
  return curr;
}

// setNestedValue assigns a value at a dot-delimited path inside a cloned JSON object.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function setNestedValue(obj: Record<string, unknown>, dotPath: string, value: unknown): Record<string, unknown> {
  const clone: Record<string, unknown> = JSON.parse(JSON.stringify(obj));
  const parts = dotPath.split('.').filter(Boolean);
  if (parts.length === 0) return clone;
  let curr: Record<string, unknown> = clone;
  for (let i = 0; i < parts.length - 1; i++) {
    const k = parts[i];
    if (!curr[k] || typeof curr[k] !== 'object' || Array.isArray(curr[k])) {
      curr[k] = {};
    }
    curr = curr[k] as Record<string, unknown>;
  }
  curr[parts[parts.length - 1]] = value;
  return clone;
}

// readFormFieldString formats a nested JSON value for display inside a Form View input.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function readFormFieldString(field: SchemaFieldDef): string {
  const val = getNestedValue(parsedBodyState.value.obj, field.path);
  if (val === undefined || val === null) return '';
  if (typeof val === 'object') return JSON.stringify(val);
  return String(val);
}

// readFormFieldBool extracts a boolean value for Form View checkbox inputs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function readFormFieldBool(field: SchemaFieldDef): boolean {
  const val = getNestedValue(parsedBodyState.value.obj, field.path);
  return Boolean(val);
}

// isFieldMissingRequired flags required schema attributes that lack a value (unless auto-generated on send).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function isFieldMissingRequired(field: SchemaFieldDef): boolean {
  if (!field.required) return false;
  if (
    field.advanced?.autoGenerate &&
    field.advanced.mode &&
    field.advanced.mode !== 'none' &&
    field.advanced.mode !== 'enum'
  ) {
    return false;
  }
  const val = getNestedValue(parsedBodyState.value.obj, field.path);
  return val === undefined || val === null || String(val).trim() === '';
}

// coerceFieldValue converts a Form View string input into its schema-defined JSON type.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function coerceFieldValue(type: string, rawVal: string): unknown {
  switch (type) {
    case 'number': {
      const n = Number(rawVal);
      return Number.isNaN(n) ? rawVal : n;
    }
    case 'boolean':
      return rawVal === 'true' || rawVal === '1';
    case 'object':
    case 'array':
      try {
        return JSON.parse(rawVal);
      } catch {
        return rawVal;
      }
    default:
      return rawVal;
  }
}

// onFormFieldInput synchronizes a Form View field edit directly back into Raw JSON rawBody.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function onFormFieldInput(field: SchemaFieldDef, value: string | boolean): void {
  if (!store.activeApi) return;
  const coerced = typeof value === 'boolean' ? value : coerceFieldValue(field.type, value);
  const updated = setNestedValue(parsedBodyState.value.obj, field.path, coerced);
  store.activeApi.rawBody = JSON.stringify(updated, null, 2);
}

// generateFieldNow fills a Form View field immediately with a generated random/RRN/sequential value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function generateFieldNow(field: SchemaFieldDef): Promise<void> {
  const generated = await wailsBridge.previewAdvancedFieldValue(field);
  onFormFieldInput(field, generated);
}

// saveAdvancedField updates a schema field's advanced generator/enum settings from AdvancedFieldModal.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function saveAdvancedField(adv: SchemaFieldAdvanced): void {
  if (store.activeApi && editingAdvancedIndex.value !== null) {
    const field = store.activeApi.schema[editingAdvancedIndex.value];
    if (field) {
      field.advanced = adv;
    }
  }
  editingAdvancedIndex.value = null;
}

// advancedBadgeLabel formats a compact badge describing an active advanced field rule.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function advancedBadgeLabel(field: SchemaFieldDef): string {
  const adv = field.advanced;
  if (!adv || !adv.mode || adv.mode === 'none') return '';
  switch (adv.mode) {
    case 'random_numeric':
      return `RND-NUM · ${adv.maxDigits || adv.length || 12}`;
    case 'random_alphanumeric':
      return `RND-STR · ${adv.maxDigits || adv.length || 12}`;
    case 'timestamp_rrn':
      return `RRN · ${adv.maxDigits || adv.length || 12}`;
    case 'sequential':
      return `SEQ · ${adv.maxDigits || adv.length || 6}`;
    case 'device_model':
      return `MODEL · ${(adv.devicePlatform || 'any').toUpperCase()}`;
    case 'device_serial':
      return `SERIAL · ${adv.maxDigits || adv.length || 16}${adv.includeHyphens ? '-' : ''}`;
    case 'enum':
      return `ENUM (${adv.enumValues?.length ?? 0})`;
    case 'pool': {
      const p = store.getPoolById(adv.poolId);
      return p ? `🎱 POOL · ${p.name}` : '🎱 POOL';
    }
    default:
      return '';
  }
}

// poolManagedFields lists schema fields on activeApi currently governed by a Variable Pool.
const poolManagedFields = computed(() => {
  const schema = store.activeApi?.schema ?? [];
  return schema
    .filter((f) => f.advanced?.mode === 'pool' && f.advanced?.poolId)
    .map((f) => {
      const pool = store.getPoolById(f.advanced?.poolId);
      return {
        field: f,
        pool,
      };
    })
    .filter((item) => item.pool !== null);
});

async function onFormPoolValuePick(poolId: string, nextValue: string): Promise<void> {
  if (!poolId) return;
  await store.propagateVariablePool(poolId, nextValue);
}

const authCacheCleared = ref(false);
async function clearCachedAuthTokens(): Promise<void> {
  await wailsBridge.clearAuthTokenCache();
  authCacheCleared.value = true;
  setTimeout(() => {
    authCacheCleared.value = false;
  }, 1600);
}

// formatRawJson pretty-prints the Raw JSON editor payload in place.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatRawJson(): void {
  if (!store.activeApi || !store.activeApi.rawBody.trim()) return;
  try {
    store.activeApi.rawBody = formatRequestJson(store.activeApi.rawBody);
  } catch {
    store.showError(t('dialog.validationTitle'), t('extract.formatInvalid'));
  }
}

// inferSchema derives SchemaFieldDef rows from the current Raw JSON payload.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function inferSchema(): Promise<void> {
  if (!store.activeApi) return;
  const inferred = await wailsBridge.inferSchemaFromJSON(store.activeApi.rawBody);
  if (inferred.length > 0) {
    store.activeApi.schema = inferred;
    activeTab.value = 'schema';
  }
}

// syncDefaultsToJson populates missing schema attributes into rawBody using their configured defaults.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function syncDefaultsToJson(): void {
  if (!store.activeApi) return;
  let obj: Record<string, unknown> = { ...parsedBodyState.value.obj };
  for (const field of store.activeApi.schema) {
    if (!field.path.trim()) continue;
    const current = getNestedValue(obj, field.path);
    if (current === undefined) {
      const def =
        field.advanced?.mode === 'enum' && field.advanced.enumValues?.length
          ? field.advanced.enumValues[0]
          : field.defaultValue ?? '';
      obj = setNestedValue(obj, field.path, coerceFieldValue(field.type, def));
    }
  }
  store.activeApi.rawBody = JSON.stringify(obj, null, 2);
}

// addQueryParam appends a new enabled query parameter row.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addQueryParam(): void {
  store.activeApi?.queryParams.push({ key: '', value: '', enabled: true });
}

// addHeader appends a new enabled HTTP header row.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addHeader(): void {
  store.activeApi?.headers.push({ key: '', value: '', enabled: true });
}

// addSchemaField appends a new attribute definition in JSON Definition View.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addSchemaField(): void {
  store.activeApi?.schema.push({
    path: '',
    type: 'string',
    label: '',
    required: false,
    defaultValue: '',
  });
}

// addAssertion appends a new expected response assertion rule.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addAssertion(): void {
  store.activeApi?.assertions.push({
    id: `rule-${Date.now()}`,
    type: 'json_equals',
    path: '$.status',
    expected: '',
    enabled: true,
  });
}

// handleCopyCurrentApi copies the active API definition (without history) to LPost clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleCopyCurrentApi(): Promise<void> {
  const copied = await store.copyApiDefinition();
  if (copied) {
    store.showInfo(t('req.section'), t('sidebar.apiCopiedNotice', { name: copied.name }));
  }
}

// handleSave persists the active API immediately and flashes SAVED confirmation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSave(): Promise<void> {
  await store.saveActiveApi();
  savedFlash.value = true;
  setTimeout(() => {
    savedFlash.value = false;
  }, 1400);
}

// handleSend validates resolved URL and required JSON schema fields, showing a clear pop-up if incomplete.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleSend(): Promise<void> {
  if (!store.activeApi) return;
  const resolved = resolvedUrlPreview.value.trim();
  if (!/^https?:\/\/[^/\s]+/i.test(resolved)) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingRequestUrl'));
    return;
  }
  const missingFields = store.activeApi.schema
    .filter((f) => f.path.trim() !== '' && isFieldMissingRequired(f))
    .map((f) => `• ${f.label || f.path} (${f.path})`);
  if (missingFields.length > 0) {
    store.showError(
      t('dialog.validationTitle'),
      t('dialog.missingRequiredSchema', { fields: missingFields.join('\n') }),
    );
    return;
  }
  await store.executeActiveApi();
}
</script>

<template>
  <section class="req-panel lp-card" data-find-panel="request" @find-panel="showRequestFind">
    <template v-if="store.activeApi">
      <div class="req-header">
        <div class="req-title-group">
          <button
            type="button"
            class="lp-btn compact-btn"
            :title="t('req.toggleSidebar')"
            @click="store.sidebarCollapsed = !store.sidebarCollapsed"
          >
            {{ store.sidebarCollapsed ? '▶' : '◀' }}
          </button>
          <button
            type="button"
            class="lp-btn compact-btn"
            :class="store.editorExpanded ? 'lp-btn-selected' : ''"
            :title="store.editorExpanded ? t('req.restoreEditor') : t('req.expandEditor')"
            @click="store.editorExpanded = !store.editorExpanded"
          >
            {{ store.editorExpanded ? '⤡' : '⤢' }}
          </button>
          <input
            v-if="renamingActiveApi"
            ref="activeApiNameInputRef"
            v-model="activeApiNameDraft"
            class="lp-input api-rename-in"
            @keyup.enter="commitInlineApiRename"
            @keyup.esc="renamingActiveApi = false"
            @blur="commitInlineApiRename"
          />
          <button
            v-else
            type="button"
            class="lp-badge api-id-badge api-name-btn"
            :title="`${store.activeApi.name} (${store.activeApi.id}) — ${t('sidebar.rename')}`"
            @click="startInlineApiRename"
          >
            <span class="api-name-txt">{{ store.activeApi.name }}</span>
            <span class="edit-ico">✎</span>
          </button>
          <span
            class="lp-badge"
            :class="
              store.savingApi || store.isApiDirty(store.activeApi.id)
                ? 'lp-badge-warning'
                : 'lp-badge-success'
            "
          >
            {{
              store.savingApi
                ? t('req.autoSaving')
                : store.isApiDirty(store.activeApi.id)
                  ? t('save.unsavedTag')
                  : t('req.autoSaved')
            }}
          </span>
        </div>
        <div class="req-top-actions">
          <select
            v-if="store.projectVariants.length > 0"
            v-model="store.activeApi.variant"
            class="lp-select variant-inline-select"
            :title="t('variants.reqVariantLabel')"
          >
            <option value="">{{ t('variants.general') }}</option>
            <option v-for="v in store.projectVariants" :key="v.id" :value="v.id">
              {{ v.name }}
            </option>
          </select>
          <input
            v-model="store.activeApi.folder"
            list="lpost-existing-folders"
            class="lp-input folder-input"
            :placeholder="t('req.folderLabel')"
          />
          <datalist id="lpost-existing-folders">
            <option v-for="folder in store.existingFolders" :key="folder" :value="folder" />
          </datalist>
          <button
            class="lp-btn compact-btn"
            :title="t('sidebar.copyApi')"
            @click="handleCopyCurrentApi"
          >
            📋
          </button>
          <button
            class="lp-btn compact-btn"
            :disabled="store.savingApi"
            :title="t('save.shortcutHint')"
            @click="handleSave"
          >
            {{ savedFlash ? t('req.saved') : t('req.save') }}
          </button>
          <button
            class="lp-btn lp-btn-primary compact-btn"
            :disabled="store.executing"
            @click="handleSend"
          >
            {{ store.executing ? t('req.sending') : t('req.send') }}
          </button>
        </div>
      </div>

      <div class="url-bar">
        <select v-model="store.activeApi.method" class="lp-select method-select">
          <option value="GET">GET</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="PATCH">PATCH</option>
          <option value="DELETE">DELETE</option>
          <option value="HEAD">HEAD</option>
          <option value="OPTIONS">OPTIONS</option>
        </select>

        <input
          v-model="store.activeApi.path"
          class="lp-input path-input"
          data-extractor-field="path"
          :placeholder="t('sidebar.pathPlaceholder')"
          @keyup.enter="handleSend"
        />
      </div>

      <div class="resolved-strip lp-mono">
        <span class="resolved-label">{{ t('req.resolvedPreview') }}:</span>
        <span class="resolved-val">{{ resolvedUrlPreview || '—' }}</span>
      </div>

      <div v-if="requestPin?.projectId === store.activeApi.projectId" class="req-pin">
        <span class="lp-badge lp-badge-warning" role="status">
          📌 {{ t('extract.pinSummary', { api: requestPin.apiName, field: requestPin.key || t('extract.pin.' + requestPin.field) }) }}
        </span>
        <button type="button" class="lp-btn tiny-btn" @click="requestPin = null">{{ t('extract.pinClear') }}</button>
      </div>

      <div class="mode-tabs">
        <button
          class="mode-tab lp-mono"
          :class="{ active: activeTab === 'form' }"
          @click="activeTab = 'form'"
        >
          <span>{{ t('req.modeForm') }}</span>
        </button>
        <button
          class="mode-tab lp-mono"
          :class="{ active: activeTab === 'raw' }"
          @click="activeTab = 'raw'"
        >
          <span>{{ t('req.modeRaw') }}</span>
        </button>
        <button
          class="mode-tab lp-mono"
          :class="{ active: activeTab === 'schema' }"
          @click="activeTab = 'schema'"
        >
          <span>{{ t('req.modeSchema') }}</span> ({{ store.activeApi.schema.length }})
        </button>
        <button
          class="mode-tab lp-mono"
          :class="{ active: activeTab === 'auth', 'auth-global-tab': isUsingGlobalAuth }"
          @click="activeTab = 'auth'"
        >
          <span>{{ t('req.modeAuth') }}</span> [{{ effectiveAuthBadge }}]
        </button>
        <button
          class="mode-tab lp-mono"
          :class="{ active: activeTab === 'assertions' }"
          @click="activeTab = 'assertions'"
        >
          <span>{{ t('req.modeAssertions') }}</span> ({{ store.activeApi.assertions.length }})
        </button>
      </div>

      <div v-if="bodyLinks.length && (activeTab === 'raw' || activeTab === 'form')" class="extractor-banner">
        <button type="button" class="lp-btn extractor-summary lp-mono"
          :aria-expanded="linksExpanded" :title="t('extract.bodyHasLinks')" @click="linksExpanded = !linksExpanded">
          {{ linksExpanded ? '▾' : '▸' }} {{ t('extract.linkCount', { count: bodyLinks.length }) }}
        </button>
        <div v-if="linksExpanded" class="extractor-links">
          <button v-for="field in bodyLinks" :key="field.path" type="button" class="lp-btn extractor-link lp-mono"
            :title="t('extract.linkSource', { source: linkLabel(field.path) })"
            :aria-expanded="currentLink === field.path" @click="openLink(field.path)">
            {{ field.path }}
          </button>
        </div>
        <div v-if="linksExpanded && selectedLink" class="extractor-details">
          <span class="link-source lp-mono">{{ t('extract.linkSource', { source: linkLabel(selectedLink.path) }) }}</span>
          <button v-for="source in selectedLink.sources" :key="source.apiId + source.pointer" type="button" class="lp-btn tiny-btn"
            @click="goToLinkSource(source.apiId)">
            {{ t('extract.goToSource', { api: store.apiSummaries.find((api) => api.id === source.apiId)?.name ?? source.apiId }) }}
          </button>
          <button type="button" class="lp-btn tiny-btn" @click="editLinkedValue(selectedLink.path)">
            {{ t('extract.editReference') }}
          </button>
        </div>
      </div>
      <PanelFind v-if="activeTab !== 'form' && activeTab !== 'raw' && activeTab !== 'schema'"
        ref="requestFind" :target="requestFindTarget" />
      <div :key="activeTab" ref="requestFindTarget" class="editor-body">
        <!-- MODE 1: FORM VIEW -->
        <div v-if="activeTab === 'form'" class="pane-stack">
          <div class="sub-block lp-card-muted">
            <div class="sub-header">
              <span class="lp-label">{{ t('req.bodyFields') }}</span>
              <div class="sub-actions">
                <button
                  type="button"
                  class="lp-btn tiny-btn"
                  :class="formSearchOpen ? 'lp-btn-selected' : ''"
                  @click="toggleFormSearch"
                >
                  🔍 {{ t('req.searchBtn') }}
                </button>
                <button
                  v-if="store.activeApi.schema.length > 0"
                  type="button"
                  class="lp-btn tiny-btn"
                  :title="t('req.schemaColorRandomize')"
                  @click="randomizeLabelColors"
                >
                  🎲 {{ t('req.schemaColorRandomizeShort') }}
                </button>
                <button
                  v-if="hasNestedFormGroups"
                  type="button"
                  class="lp-btn tiny-btn"
                  :title="t('req.expandAllGroups')"
                  @click="setAllFormGroupsCollapsed(false)"
                >
                  ▾+
                </button>
                <button
                  v-if="hasNestedFormGroups"
                  type="button"
                  class="lp-btn tiny-btn"
                  :title="t('req.collapseAllGroups')"
                  @click="setAllFormGroupsCollapsed(true)"
                >
                  ▸-
                </button>
                <button class="lp-btn tiny-btn" @click="inferSchema">{{ t('req.inferSchema') }}</button>
                <button class="lp-btn tiny-btn" @click="syncDefaultsToJson">{{ t('req.applyDefaults') }}</button>
              </div>
            </div>

            <div v-if="formSearchOpen" class="param-search-bar">
              <input
                ref="formSearchInputRef"
                v-model="formSearchQuery"
                class="lp-input search-in"
                :placeholder="t('req.searchFormPlaceholder')"
                @keyup.esc="toggleFormSearch"
              />
              <span class="lp-badge search-count">
                {{ filteredFormFields.length }} / {{ store.activeApi.schema.length }}
              </span>
              <button
                v-if="formSearchQuery"
                type="button"
                class="lp-btn tiny-btn"
                @click="formSearchQuery = ''"
              >
                ×
              </button>
            </div>

            <div v-if="linksOutsideSchema.length" class="linked-fields">
              <div v-for="field in linksOutsideSchema" :key="field.path" class="linked-field">
                <span class="lp-label">{{ field.path }}</span>
                <input class="lp-input extracted-value" readonly :title="linkLabel(field.path)" :value="field.value ?? ''" :placeholder="t('extract.linkUnavailable')" />
                <button type="button" class="lp-btn extractor-origin lp-mono" :title="linkLabel(field.path)"
                  @click="openLink(field.path)">{{ t('extract.originButton') }}</button>
              </div>
            </div>
            <div v-if="bodyPreviewError && bodyLinks.length" class="hint-text lp-mono" role="alert">
              {{ t('extract.previewError', { message: bodyPreviewError }) }}
            </div>
            <div v-if="store.activeApi.schema.length === 0 && !bodyLinks.length" class="hint-text lp-mono">
              {{ t('req.noSchemaHint') }}
            </div>
            <div v-else-if="filteredFormFields.length === 0 && !linksOutsideSchema.length" class="hint-text lp-mono">
              {{ t('req.searchNoMatches') }}
            </div>
            <div v-else class="nested-groups-stack">
              <div
                v-for="group in groupedFormFields"
                :key="group.key"
                class="nested-group-box"
                :class="{ 'is-nested': group.isNested }"
              >
                <button
                  v-if="group.isNested || groupedFormFields.length > 1"
                  type="button"
                  class="nested-group-head lp-mono"
                  @click="toggleFormGroup(group.key)"
                >
                  <span class="nested-group-left">
                    <span class="nested-chev">{{ isFormGroupCollapsed(group.key) ? '▸' : '▾' }}</span>
                    <span>{{ group.isNested ? `{ } ${group.title}` : group.title }}</span>
                  </span>
                  <span class="lp-badge nested-count">{{ group.fields.length }}</span>
                </button>

                <div v-if="!isFormGroupCollapsed(group.key)" class="form-fields-grid">
                  <div
                    v-for="(field, idx) in group.fields"
                    :key="field.path || idx"
                    class="dyn-field"
                    :class="{ invalid: isFieldMissingRequired(field), colored: !!field.labelColor }"
                    :style="field.labelColor ? { borderLeftColor: field.labelColor } : undefined"
                  >
                    <div class="dyn-field-top">
                      <label
                        class="lp-label dyn-label"
                        :style="field.labelColor ? { color: field.labelColor } : undefined"
                      >
                        {{ field.label || field.path }}
                        <span class="field-path">({{ field.path }} · {{ field.type }})</span>
                      </label>
                      <div class="dyn-badges">
                        <span v-if="advancedBadgeLabel(field)" class="lp-badge adv-mini-badge">
                          {{ advancedBadgeLabel(field) }}
                        </span>
                        <span v-if="field.required" class="req-pill lp-mono">{{ t('req.requiredTag') }}</span>
                      </div>
                    </div>

                    <div v-if="linksByPath.has(field.path)" class="linked-field">
                      <input class="lp-input extracted-value" readonly :title="linkLabel(field.path)" :aria-label="field.label || field.path"
                        :value="linksByPath.get(field.path)?.value ?? ''" :placeholder="t('extract.linkUnavailable')" />
                      <button type="button" class="lp-btn extractor-origin lp-mono" :title="linkLabel(field.path)"
                        @click="openLink(field.path)">{{ t('extract.originButton') }}</button>
                    </div>
                    <!-- Variable Pool Combobox (Propagates across consuming APIs) -->
                    <div
                      v-else-if="field.advanced?.mode === 'pool' && store.getPoolById(field.advanced.poolId)"
                      class="pool-form-row"
                    >
                      <select
                        class="lp-select"
                        :value="store.getPoolById(field.advanced.poolId)?.activeValue || readFormFieldString(field)"
                        @change="
                          onFormPoolValuePick(
                            field.advanced!.poolId!,
                            ($event.target as HTMLSelectElement).value,
                          )
                        "
                      >
                        <option
                          v-for="opt in store.getPoolById(field.advanced.poolId)?.values ?? []"
                          :key="opt"
                          :value="opt"
                        >
                          {{ opt }}
                        </option>
                      </select>
                      <button
                        type="button"
                        class="lp-btn tiny-btn"
                        :title="t('pools.openTooltip')"
                        @click="store.showVariablePoolsModal = true"
                      >
                        🎱
                      </button>
                    </div>

                    <!-- Enum Combobox -->
                    <select
                      v-else-if="field.advanced?.mode === 'enum' && (field.advanced.enumValues?.length ?? 0) > 0"
                      class="lp-select"
                      :value="readFormFieldString(field)"
                      @change="onFormFieldInput(field, ($event.target as HTMLSelectElement).value)"
                    >
                      <option value="">--</option>
                      <option v-for="opt in field.advanced.enumValues" :key="opt" :value="opt">
                        {{ opt }}
                      </option>
                    </select>

                    <!-- Boolean Checkbox -->
                    <label v-else-if="field.type === 'boolean'" class="bool-check lp-mono">
                      <input
                        type="checkbox"
                        :checked="readFormFieldBool(field)"
                        @change="onFormFieldInput(field, ($event.target as HTMLInputElement).checked)"
                      />
                      <span>{{ readFormFieldBool(field) ? 'true' : 'false' }}</span>
                    </label>

                    <!-- Text / Number / Generator Input -->
                    <div v-else class="gen-input-row">
                      <input
                        class="lp-input"
                        :type="field.type === 'number' ? 'number' : 'text'"
                        :value="readFormFieldString(field)"
                        :placeholder="field.defaultValue"
                        @input="onFormFieldInput(field, ($event.target as HTMLInputElement).value)"
                      />
                      <button
                        v-if="
                          field.advanced?.mode &&
                          field.advanced.mode !== 'none' &&
                          field.advanced.mode !== 'enum'
                        "
                        class="lp-btn tiny-btn"
                        :title="t('adv.generateNow')"
                        @click="generateFieldNow(field)"
                      >
                        ⚡
                      </button>
                    </div>

                    <span v-if="isFieldMissingRequired(field)" class="err-hint lp-mono">
                      {{ t('req.missingRequired') }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="sub-block lp-card-muted compact-drawer">
            <div class="sub-header clickable-head" @click="queryDrawerOpen = !queryDrawerOpen">
              <span class="lp-label">
                {{ queryDrawerOpen ? '▾' : '▸' }} {{ t('req.queryParams') }} ({{ store.activeApi.queryParams.length }})
              </span>
              <button class="lp-btn tiny-btn" @click.stop="queryDrawerOpen = true; addQueryParam()">
                {{ t('req.addRow') }}
              </button>
            </div>
            <template v-if="queryDrawerOpen || store.activeApi.queryParams.length > 0">
              <div v-for="(item, idx) in store.activeApi.queryParams" :key="idx" class="kv-row">
                <input v-model="item.enabled" type="checkbox" />
                <input v-model="item.key" class="lp-input" :placeholder="t('req.keyPlaceholder')" />
                <input v-model="item.value" class="lp-input" :placeholder="t('req.valuePlaceholder')"
                  data-extractor-field="query" :data-extractor-index="idx" />
                <button class="lp-btn tiny-btn" @click="store.activeApi.queryParams.splice(idx, 1)">×</button>
              </div>
            </template>
          </div>

          <div class="sub-block lp-card-muted compact-drawer">
            <div class="sub-header clickable-head" @click="headersDrawerOpen = !headersDrawerOpen">
              <span class="lp-label">
                {{ headersDrawerOpen ? '▾' : '▸' }} {{ t('req.headers') }} ({{ store.activeApi.headers.length }})
              </span>
              <button class="lp-btn tiny-btn" @click.stop="headersDrawerOpen = true; addHeader()">
                {{ t('req.addRow') }}
              </button>
            </div>
            <template v-if="headersDrawerOpen || store.activeApi.headers.length > 0">
              <div v-for="(item, idx) in store.activeApi.headers" :key="idx" class="kv-row">
                <input v-model="item.enabled" type="checkbox" />
                <input v-model="item.key" class="lp-input" :placeholder="t('req.keyPlaceholder')" />
                <input v-model="item.value" class="lp-input" :placeholder="t('req.valuePlaceholder')"
                  data-extractor-field="header" :data-extractor-index="idx" />
                <button class="lp-btn tiny-btn" @click="store.activeApi.headers.splice(idx, 1)">×</button>
              </div>
            </template>
          </div>
        </div>

        <!-- MODE 2: RAW JSON VIEW -->
        <div v-else-if="activeTab === 'raw'" class="pane-stack pane-fill">
          <div class="sub-header">
            <span v-if="showResolvedBody" class="lp-badge">{{ t('extract.previewMode') }}</span>
            <span v-else-if="!parsedBodyState.valid" class="lp-badge lp-badge-error">
              {{ t('req.invalidJson') }}
            </span>
            <span v-else class="lp-badge lp-badge-success">JSON OK</span>
            <div class="sub-actions">
              <button v-if="bodyPreviewInput" type="button" class="lp-btn lp-btn-primary tiny-btn"
                :aria-pressed="bodyPreviewOpen" @click="bodyPreviewOpen = !bodyPreviewOpen">
                {{ t(bodyPreviewOpen ? 'extract.editTemplate' : 'extract.previewBody') }}
              </button>
              <button
                type="button"
                class="lp-btn tiny-btn"
                :class="rawSearchOpen ? 'lp-btn-selected' : ''"
                @click="toggleRawSearch"
              >
                🔍 {{ t('req.searchBtn') }}
              </button>
              <button class="lp-btn tiny-btn" @click="formatRawJson">{{ t('req.formatJson') }}</button>
              <button v-if="!showResolvedBody" class="lp-btn tiny-btn" @click="inferSchema">{{ t('req.inferSchema') }}</button>
            </div>
          </div>

          <details v-if="poolManagedFields.length" class="raw-pool-notice lp-mono">
            <summary :title="t('pools.rawJsonNoticeTitle')">
              {{ t('pools.boundFields', { count: poolManagedFields.length }) }}
            </summary>
            <div class="raw-pool-chips">
              <span
                v-for="item in poolManagedFields"
                :key="item.field.path"
                class="lp-badge"
                :class="item.pool?.deletedAt ? 'lp-badge-warning' : ''"
              >
                {{ item.field.path }} → {{ item.pool?.name }}
                <template v-if="item.pool?.deletedAt"> ({{ t('pools.deletedFlag') }})</template>
                <template v-else-if="item.pool?.poolType === 'generator'"> ⚡ {{ t('pools.genOnSendShort') }}</template>
              </span>
              <button type="button" class="lp-btn tiny-btn" @click="store.showVariablePoolsModal = true">
                {{ t('pools.manageBtn') }}
              </button>
            </div>
          </details>


          <div v-if="rawSearchOpen" class="param-search-bar">
            <input
              ref="rawSearchInputRef"
              v-model="rawSearchQuery"
              class="lp-input search-in"
              :placeholder="t('req.searchRawPlaceholder')"
              @keydown.enter.exact.prevent="jumpRawMatch(1)"
              @keydown.shift.enter.prevent="jumpRawMatch(-1)"
              @keyup.esc="toggleRawSearch"
            />
            <span class="lp-badge search-count">
              {{ rawSearchMatches.length > 0 ? `${rawSearchMatchIdx + 1} / ${rawSearchMatches.length}` : '0' }}
            </span>
            <button
              type="button"
              class="lp-btn tiny-btn"
              :disabled="rawSearchMatches.length === 0"
              :title="t('req.searchPrev')"
              @click="jumpRawMatch(-1)"
            >
              ▲
            </button>
            <button
              type="button"
              class="lp-btn tiny-btn"
              :disabled="rawSearchMatches.length === 0"
              :title="t('req.searchNext')"
              @click="jumpRawMatch(1)"
            >
              ▼
            </button>
            <button
              v-if="rawSearchQuery"
              type="button"
              class="lp-btn tiny-btn"
              @click="rawSearchQuery = ''"
            >
              ×
            </button>
          </div>

          <template v-if="showResolvedBody">
            <p v-if="bodyPreviewLoading" class="lp-mono" role="status">{{ t('status.loading') }}</p>
            <p v-else-if="bodyPreviewError" class="lp-mono" role="alert">
              {{ t('extract.previewError', { message: bodyPreviewError }) }}
            </p>
            <JsonSyntaxEditor v-else ref="rawEditorRef" :model-value="bodyPreview" :marked-values="markedRawValues"
              :search-query="rawSearchOpen ? rawSearchQuery : ''" read-only />
          </template>
          <JsonSyntaxEditor v-else
            ref="rawEditorRef"
            v-model="store.activeApi.rawBody"
            extractor-target
            :marked-values="markedRawValues"
            :search-query="rawSearchOpen ? rawSearchQuery : ''"
            placeholder="{}"
          />
        </div>

        <!-- MODE 3: JSON DEFINITION (SCHEMA) VIEW -->
        <div v-else-if="activeTab === 'schema'" class="pane-stack">
          <div class="sub-header">
            <button class="lp-btn lp-btn-primary tiny-btn" @click="addSchemaField">
              {{ t('req.schemaAddField') }}
            </button>
            <div class="sub-actions">
              <button
                type="button"
                class="lp-btn tiny-btn"
                :class="schemaSearchOpen ? 'lp-btn-selected' : ''"
                @click="toggleSchemaSearch"
              >
                🔍 {{ t('req.searchBtn') }}
              </button>
              <button
                v-if="store.activeApi.schema.length > 0"
                class="lp-btn tiny-btn"
                @click="copyModalFields = [...store.activeApi.schema]"
              >
                📤 {{ t('copyFields.button') }}
              </button>
              <button class="lp-btn tiny-btn" @click="inferSchema">{{ t('req.inferSchema') }}</button>
              <button class="lp-btn tiny-btn" @click="syncDefaultsToJson">{{ t('req.applyDefaults') }}</button>
            </div>
          </div>

          <div v-if="schemaSearchOpen" class="param-search-bar">
            <input
              ref="schemaSearchInputRef"
              v-model="schemaSearchQuery"
              class="lp-input search-in"
              :placeholder="t('req.searchSchemaPlaceholder')"
              @keyup.esc="toggleSchemaSearch"
            />
            <span class="lp-badge search-count">
              {{ filteredSchemaRows.length }} / {{ store.activeApi.schema.length }}
            </span>
            <button
              v-if="schemaSearchQuery"
              type="button"
              class="lp-btn tiny-btn"
              @click="schemaSearchQuery = ''"
            >
              ×
            </button>
          </div>

          <!-- Quick Label Color Presets & Randomize Bar -->
          <div v-if="store.activeApi.schema.length > 0" class="color-presets-bar lp-mono">
            <span class="presets-lbl">{{ t('req.schemaColorPaletteLabel') }}</span>
            <button
              v-for="swatch in labelColorPresets"
              :key="swatch.hex"
              type="button"
              class="swatch-dot"
              :style="{ background: swatch.hex }"
              :title="`${swatch.name} (${swatch.hex})`"
              @click="applyPresetColor(swatch.hex)"
            />
            <button
              type="button"
              class="lp-btn tiny-btn"
              :title="t('req.schemaColorReset')"
              @click="applyPresetColor('')"
            >
              ↺
            </button>
            <button
              type="button"
              class="lp-btn lp-btn-primary tiny-btn"
              :title="t('req.schemaColorRandomize')"
              @click="randomizeLabelColors"
            >
              🎲 {{ t('req.schemaColorRandomize') }}
            </button>
            <button
              type="button"
              class="lp-btn tiny-btn"
              :title="t('req.schemaColorClearAll')"
              @click="clearAllLabelColors"
            >
              {{ t('req.schemaColorClearAll') }}
            </button>
          </div>

          <div class="schema-table">
            <div class="schema-row schema-head lp-mono">
              <span>{{ t('req.schemaPath') }}</span>
              <span>{{ t('req.schemaType') }}</span>
              <span>{{ t('req.schemaLabel') }}</span>
              <span>{{ t('req.schemaColor') }}</span>
              <span>{{ t('req.schemaDefault') }}</span>
              <span>{{ t('req.schemaRequired') }}</span>
              <span>{{ t('adv.button') }}</span>
              <span />
            </div>
            <div
              v-for="{ field, index } in filteredSchemaRows"
              :key="index"
              class="schema-row"
              :class="{ 'schema-row-selected': activeSchemaColorIdx === index }"
              @click="activeSchemaColorIdx = index"
            >
              <input v-model="field.path" class="lp-input" placeholder="rrn" @focus="activeSchemaColorIdx = index" />
              <select v-model="field.type" class="lp-select" @focus="activeSchemaColorIdx = index">
                <option value="string">string</option>
                <option value="number">number</option>
                <option value="boolean">boolean</option>
                <option value="object">object</option>
                <option value="array">array</option>
              </select>
              <input
                v-model="field.label"
                class="lp-input"
                :style="field.labelColor ? { color: field.labelColor, borderLeft: `3px solid ${field.labelColor}`, fontWeight: 700 } : undefined"
                placeholder="RRN"
                @focus="activeSchemaColorIdx = index"
              />
              <div class="color-cell">
                <input
                  type="color"
                  class="color-picker-in"
                  :value="field.labelColor || '#A90B6A'"
                  :title="t('req.schemaColorTitle')"
                  @input="field.labelColor = ($event.target as HTMLInputElement).value"
                />
                <button
                  v-if="field.labelColor"
                  type="button"
                  class="lp-btn tiny-btn color-reset-btn"
                  :title="t('req.schemaColorReset')"
                  @click.stop="field.labelColor = ''"
                >
                  ↺
                </button>
              </div>
              <input v-model="field.defaultValue" class="lp-input" placeholder="0" @focus="activeSchemaColorIdx = index" />
              <input v-model="field.required" type="checkbox" class="center-chk" />
              <button
                class="lp-btn tiny-btn"
                :class="{
                  'lp-btn-primary': field.advanced?.mode && field.advanced.mode !== 'none',
                }"
                :title="t('adv.title')"
                @click="editingAdvancedIndex = index"
              >
                ⚙ {{ advancedBadgeLabel(field) || t('adv.button') }}
              </button>
              <div class="row-mini-acts">
                <button
                  class="lp-btn tiny-btn"
                  :title="t('copyFields.singleTooltip')"
                  @click="copyModalFields = [field]"
                >
                  →
                </button>
                <button class="lp-btn tiny-btn" @click="store.activeApi.schema.splice(index, 1)">×</button>
              </div>
            </div>
            <div v-if="filteredSchemaRows.length === 0 && store.activeApi.schema.length > 0" class="hint-text lp-mono">
              {{ t('req.searchNoMatches') }}
            </div>
          </div>
        </div>

        <!-- AUTHENTICATION PANEL -->
        <div v-else-if="activeTab === 'auth'" class="pane-stack">
          <div
            v-if="
              store.activeProject?.globalAuth?.type &&
              store.activeProject.globalAuth.type !== 'none' &&
              (store.activeApi.auth.type === 'none' || store.activeApi.auth.type === 'inherit' || !store.activeApi.auth.type)
            "
            class="global-inherit-banner lp-mono"
          >
            {{ t('globalAuth.inheritBanner', { type: store.activeProject.globalAuth.type.toUpperCase() }) }}
          </div>

          <div>
            <label class="lp-label">{{ t('auth.typeLabel') }}</label>
            <select v-model="store.activeApi.auth.type" class="lp-select">
              <option value="none">
                {{
                  store.activeProject?.globalAuth?.type && store.activeProject.globalAuth.type !== 'none'
                    ? t('auth.inheritActive', { type: store.activeProject.globalAuth.type.toUpperCase() })
                    : t('auth.inherit')
                }}
              </option>
              <option value="no_auth">{{ t('auth.noAuthOverride') }}</option>
              <option value="jwt">{{ t('auth.jwt') }}</option>
              <option value="oauth2">{{ t('auth.oauth2') }}</option>
              <option value="bearer">{{ t('auth.bearer') }}</option>
              <option value="basic">{{ t('auth.basic') }}</option>
              <option value="apikey">{{ t('auth.apikey') }}</option>
            </select>
          </div>

          <div v-if="store.activeApi.auth.type === 'bearer'" class="sub-block lp-card-muted">
            <label class="lp-label">{{ t('auth.tokenLabel') }}</label>
            <input v-model="store.activeApi.auth.token" data-extractor-field="token" class="lp-input" type="password" />
          </div>

          <div v-else-if="store.activeApi.auth.type === 'basic'" class="sub-block lp-card-muted auth-grid">
            <div>
              <label class="lp-label">{{ t('auth.username') }}</label>
              <input v-model="store.activeApi.auth.username" class="lp-input" />
            </div>
            <div>
              <label class="lp-label">{{ t('auth.password') }}</label>
              <input v-model="store.activeApi.auth.password" class="lp-input" type="password" />
            </div>
          </div>

          <div v-else-if="store.activeApi.auth.type === 'apikey'" class="sub-block lp-card-muted auth-grid">
            <div>
              <label class="lp-label">{{ t('auth.apiKeyName') }}</label>
              <input v-model="store.activeApi.auth.apiKeyName" class="lp-input" placeholder="X-API-Key" />
            </div>
            <div>
              <label class="lp-label">{{ t('auth.apiKeyValue') }}</label>
              <input v-model="store.activeApi.auth.apiKeyValue" data-extractor-field="apiKey" class="lp-input" type="password" />
            </div>
            <div>
              <label class="lp-label">{{ t('auth.apiKeyLocation') }}</label>
              <select v-model="store.activeApi.auth.apiKeyLocation" class="lp-select">
                <option value="header">{{ t('auth.locHeader') }}</option>
                <option value="query">{{ t('auth.locQuery') }}</option>
              </select>
            </div>
          </div>

          <div v-else-if="store.activeApi.auth.type === 'jwt'" class="sub-block lp-card-muted pane-stack">
            <div>
              <label class="lp-label">{{ t('auth.jwtModeLabel') }}</label>
              <select v-model="store.activeApi.auth.jwtMode" class="lp-select">
                <option value="static">{{ t('auth.jwtStatic') }}</option>
                <option value="hs256">{{ t('auth.jwtHs256') }}</option>
                <option value="login">{{ t('auth.jwtLogin') }}</option>
              </select>
            </div>

            <div v-if="(store.activeApi.auth.jwtMode || 'static') === 'static'">
              <label class="lp-label">{{ t('auth.tokenLabel') }}</label>
              <textarea v-model="store.activeApi.auth.token" class="lp-textarea" rows="3" />
            </div>

            <template v-else-if="store.activeApi.auth.jwtMode === 'hs256'">
              <div>
                <label class="lp-label">{{ t('auth.jwtSecret') }}</label>
                <input v-model="store.activeApi.auth.jwtSecret" class="lp-input" type="password" />
              </div>
              <div>
                <label class="lp-label">{{ t('auth.jwtClaims') }}</label>
                <textarea
                  v-model="store.activeApi.auth.jwtClaimsJson"
                  class="lp-textarea"
                  rows="4"
                  placeholder='{"sub":"user-1","role":"admin"}'
                />
              </div>
            </template>

            <template v-else>
              <div>
                <label class="lp-label">{{ t('auth.jwtLoginUrl') }}</label>
                <input
                  v-model="store.activeApi.auth.jwtLoginUrl"
                  class="lp-input"
                  placeholder="{{baseUrl}}/auth/login"
                />
              </div>
              <div>
                <label class="lp-label">{{ t('auth.jwtTokenPath') }}</label>
                <input
                  v-model="store.activeApi.auth.jwtTokenPath"
                  class="lp-input"
                  placeholder="$.access_token"
                />
              </div>
              <div>
                <label class="lp-label">{{ t('auth.jwtLoginBody') }}</label>
                <textarea
                  v-model="store.activeApi.auth.jwtLoginBody"
                  class="lp-textarea"
                  rows="4"
                  placeholder='{"username":"admin","password":"secret"}'
                />
              </div>
            </template>
          </div>

          <div v-else-if="store.activeApi.auth.type === 'oauth2'" class="sub-block lp-card-muted pane-stack">
            <div class="auth-grid">
              <div>
                <label class="lp-label">{{ t('auth.oauthGrant') }}</label>
                <select v-model="store.activeApi.auth.oauth2GrantType" class="lp-select">
                  <option value="client_credentials">client_credentials</option>
                  <option value="password">password</option>
                  <option value="refresh_token">refresh_token</option>
                </select>
              </div>
              <div>
                <label class="lp-label">{{ t('auth.oauthScope') }}</label>
                <input v-model="store.activeApi.auth.oauth2Scope" class="lp-input" placeholder="read write" />
              </div>
            </div>
            <div>
              <label class="lp-label">{{ t('auth.oauthTokenUrl') }}</label>
              <input
                v-model="store.activeApi.auth.oauth2TokenUrl"
                class="lp-input"
                placeholder="{{baseUrl}}/oauth/token"
              />
            </div>
            <div class="auth-grid">
              <div>
                <label class="lp-label">{{ t('auth.oauthClientId') }}</label>
                <input v-model="store.activeApi.auth.oauth2ClientId" class="lp-input" />
              </div>
              <div>
                <label class="lp-label">{{ t('auth.oauthClientSecret') }}</label>
                <input v-model="store.activeApi.auth.oauth2ClientSecret" class="lp-input" type="password" />
              </div>
            </div>
            <div v-if="store.activeApi.auth.oauth2GrantType === 'password'" class="auth-grid">
              <div>
                <label class="lp-label">{{ t('auth.username') }}</label>
                <input v-model="store.activeApi.auth.oauth2Username" class="lp-input" />
              </div>
              <div>
                <label class="lp-label">{{ t('auth.password') }}</label>
                <input v-model="store.activeApi.auth.oauth2Password" class="lp-input" type="password" />
              </div>
            </div>
            <div v-if="store.activeApi.auth.oauth2GrantType === 'refresh_token'">
              <label class="lp-label">{{ t('auth.oauthRefreshToken') }}</label>
              <input v-model="store.activeApi.auth.oauth2RefreshToken" class="lp-input" type="password" />
            </div>
          </div>

          <!-- Token Cache TTL & Manual Renewal (for OAuth2 & JWT) -->
          <div
            v-if="store.activeApi.auth.type === 'oauth2' || (store.activeApi.auth.type === 'jwt' && store.activeApi.auth.jwtMode !== 'static')"
            class="auth-card lp-card-muted"
          >
            <div class="auth-grid">
              <div>
                <label class="lp-label">{{ t('auth.tokenTtlLabel') }}</label>
                <input
                  v-model.number="store.activeApi.auth.tokenTtlSeconds"
                  type="number"
                  min="0"
                  step="60"
                  class="lp-input lp-mono"
                  :placeholder="t('auth.tokenTtlPlaceholder')"
                />
              </div>
              <div class="auth-cache-act">
                <button type="button" class="lp-btn tiny-btn" @click="clearCachedAuthTokens">
                  🔄 {{ authCacheCleared ? t('auth.tokenCacheCleared') : t('auth.clearTokenCacheBtn') }}
                </button>
              </div>
            </div>
            <small class="hint-text">{{ t('auth.tokenTtlHint') }}</small>
          </div>
        </div>

        <!-- ASSERTIONS PANEL -->
        <div v-else-if="activeTab === 'assertions'" class="pane-stack">
          <div class="sub-header">
            <span class="lp-label">{{ t('assert.title') }}</span>
            <button class="lp-btn lp-btn-primary tiny-btn" @click="addAssertion">
              {{ t('assert.add') }}
            </button>
          </div>
          <div v-if="store.activeApi.assertions.length === 0" class="hint-text lp-mono">
            {{ t('assert.noneDefined') }}
          </div>
          <div v-for="(rule, idx) in store.activeApi.assertions" :key="rule.id || idx" class="assert-row">
            <input v-model="rule.enabled" type="checkbox" />
            <select v-model="rule.type" class="lp-select">
              <option value="status">{{ t('assert.typeStatus') }}</option>
              <option value="json_exists">{{ t('assert.typeExists') }}</option>
              <option value="json_not_empty">{{ t('assert.typeNotEmpty') }}</option>
              <option value="json_equals">{{ t('assert.typeEquals') }}</option>
              <option value="json_contains">{{ t('assert.typeContains') }}</option>
            </select>
            <input
              v-model="rule.path"
              class="lp-input"
              :disabled="rule.type === 'status'"
              :placeholder="t('assert.pathPlaceholder')"
            />
            <input
              v-model="rule.expected"
              class="lp-input"
              :disabled="rule.type === 'json_exists' || rule.type === 'json_not_empty'"
              :placeholder="t('assert.expectedPlaceholder')"
            />
            <button class="lp-btn tiny-btn" @click="store.activeApi.assertions.splice(idx, 1)">×</button>
          </div>
        </div>
      </div>

      <AdvancedFieldModal
        v-if="editingAdvancedIndex !== null && store.activeApi.schema[editingAdvancedIndex]"
        :field="store.activeApi.schema[editingAdvancedIndex]"
        @close="editingAdvancedIndex = null"
        @save="saveAdvancedField"
      />

      <CopyFieldsModal
        v-if="copyModalFields !== null"
        :fields="copyModalFields"
        @close="copyModalFields = null"
      />

      <TerminalSpinnerOverlay
        v-if="store.executing"
        :command-line="`curl -X ${store.activeApi.method} ${resolvedUrlPreview}`"
        :message="t('req.sendingWait')"
      />
    </template>

    <div v-else class="empty-req lp-mono">
      {{ t('req.selectPrompt') }}
    </div>
  </section>
</template>

<style scoped>
.extractor-banner {
  display: grid;
  justify-items: start;
  flex-shrink: 0;
  gap: 4px;
  padding: 0 2px;
  font-size: 11px;
}
.extractor-summary,
.extractor-origin {
  padding: 2px 6px;
  color: var(--lp-accent-muted);
  font-size: 10.5px;
}
.extractor-origin {
  justify-self: start;
}
.extractor-links,
.extractor-details {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
  align-items: center;
}
.extractor-links {
  max-height: 70px;
  overflow-y: auto;
}
.extractor-link,
.lp-input.extracted-value {
  color: var(--lp-accent-muted);
  border-color: var(--lp-accent-muted);
}
.extractor-link[aria-expanded="true"],
.lp-input.extracted-value {
  background: var(--lp-accent-soft);
}

.linked-fields,
.linked-field {
  display: grid;
  gap: 5px;
  min-width: 0;
}
.link-source {
  font-size: 11px;
  color: var(--lp-text-muted);
  overflow-wrap: anywhere;
}

.req-pin {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}

.req-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px 10px;
  min-height: 0;
  overflow: hidden;
}

.req-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: nowrap;
  min-width: 0;
}

.req-title-group {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
  overflow: hidden;
}

.req-top-actions {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.api-id-badge {
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.api-name-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
}

.api-name-btn:hover {
  border-color: var(--lp-accent);
  color: var(--lp-accent-hover);
}

.api-name-txt {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.edit-ico {
  font-size: 10px;
  opacity: 0.75;
  flex-shrink: 0;
}

.api-rename-in {
  width: 190px;
  padding: 3px 7px;
  font-size: 11.5px;
  font-weight: 700;
}

.folder-input {
  width: 105px;
  padding: 4px 7px;
  font-size: 11px;
}

.variant-inline-select {
  width: 108px;
  padding: 4px 6px;
  font-size: 11px;
  font-weight: 700;
}

.compact-btn {
  padding: 4px 8px;
  font-size: 10.5px;
}

.mini-btn {
  padding: 5px 9px;
  font-size: 11px;
}

.tiny-btn {
  padding: 3px 7px;
  font-size: 10px;
}

.url-bar {
  display: flex;
  gap: 6px;
}

.method-select {
  width: 96px;
  flex-shrink: 0;
  padding: 5px 7px;
  font-size: 12px;
  font-weight: 800;
}

.path-input {
  flex: 1;
  padding: 5px 8px;
  font-size: 12.5px;
}

.resolved-strip {
  font-size: 10.5px;
  padding: 2px 7px;
  border-radius: var(--lp-radius-sm);
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.resolved-label {
  color: var(--lp-text-muted);
  margin-right: 5px;
}

.resolved-val {
  color: var(--lp-accent-muted);
  font-weight: 700;
}

.mode-tabs {
  display: flex;
  gap: 4px;
  border-bottom: 1px solid var(--lp-border);
  padding-bottom: 4px;
  flex-wrap: nowrap;
  overflow-x: auto;
  flex-shrink: 0;
}

.mode-tab {
  border: 1px solid var(--lp-accent);
  background: var(--lp-accent);
  color: #FFFFFF;
  font-size: 10.5px;
  font-weight: 800;
  padding: 4px 9px;
  border-radius: 5px 5px 0 0;
  white-space: nowrap;
  cursor: pointer;
}

.mode-tab.active {
  background: var(--lp-selected-bg);
  border-color: var(--lp-selected-border);
  color: var(--lp-selected-text);
  box-shadow: inset 0 2px 0 var(--lp-accent);
}

.editor-body {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
  padding-right: 2px;
  display: flex;
  flex-direction: column;
}

.pane-stack {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.pane-fill {
  flex: 1;
  min-height: 0;
}

.nested-groups-stack {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.nested-group-box.is-nested {
  border: 1px solid var(--lp-border);
  border-left: 3px solid var(--lp-accent-muted);
  border-radius: 5px;
  background: var(--lp-surface-elevated);
  padding: 6px 8px;
}

.nested-group-head {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  border: none;
  background: transparent;
  color: var(--lp-text);
  font-size: 11px;
  font-weight: 800;
  padding: 2px 2px 5px 2px;
  cursor: pointer;
  text-align: left;
}

.nested-group-left {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.nested-chev {
  color: var(--lp-accent);
}

.nested-count {
  font-size: 9.5px;
  padding: 1px 6px;
}

.compact-drawer {
  padding: 6px 8px;
}

.clickable-head {
  cursor: pointer;
}

.clickable-head .lp-label {
  margin-bottom: 0;
}

.global-inherit-banner {
  padding: 8px 10px;
  border-radius: 4px;
  border: 1px solid var(--lp-success);
  background: rgba(31, 138, 91, 0.1);
  color: var(--lp-success);
  font-size: 11.5px;
  font-weight: 700;
}

.sub-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.sub-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.sub-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.hint-text {
  font-size: 11.5px;
  color: var(--lp-text-muted);
}

.form-fields-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}

.dyn-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dyn-field.colored {
  border-left: 3px solid var(--lp-accent);
  padding-left: 8px;
  border-radius: 2px;
}

.dyn-label {
  font-weight: 800;
}

.param-search-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  background: var(--lp-surface-elevated);
  border: 1px solid var(--lp-accent-muted);
  border-radius: 4px;
}

.search-in {
  padding: 5px 8px;
  font-size: 12px;
}

.search-count {
  white-space: nowrap;
  flex-shrink: 0;
}

.color-presets-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  padding: 5px 8px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  font-size: 10.5px;
}

.presets-lbl {
  color: var(--lp-text-muted);
  font-weight: 700;
}

.swatch-dot {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 2px solid var(--lp-surface-elevated);
  box-shadow: 0 0 0 1px var(--lp-border);
  cursor: pointer;
  padding: 0;
  transition: transform 0.1s ease;
}

.swatch-dot:hover {
  transform: scale(1.18);
}

.color-cell {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.color-picker-in {
  width: 34px;
  height: 28px;
  padding: 2px;
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  background: var(--lp-surface-elevated);
  cursor: pointer;
}

.color-reset-btn {
  padding: 3px 5px;
  font-size: 10px;
}

.dyn-field.invalid .lp-input,
.dyn-field.invalid .lp-select {
  border-color: var(--lp-error);
}

.dyn-field-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
}

.dyn-badges {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.adv-mini-badge {
  font-size: 9.5px;
  padding: 1px 5px;
}

.gen-input-row {
  display: flex;
  gap: 4px;
}

.field-path {
  color: var(--lp-text-muted);
  font-weight: 400;
}

.req-pill {
  font-size: 9px;
  font-weight: 800;
  color: var(--lp-error);
}

.err-hint {
  font-size: 10px;
  color: var(--lp-error);
}

.bool-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.kv-row {
  display: grid;
  grid-template-columns: 20px 1fr 1.4fr 30px;
  gap: 6px;
  align-items: center;
}

.raw-editor {
  min-height: 280px;
  resize: vertical;
  font-size: 12px;
}

.schema-table {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.schema-row {
  display: grid;
  grid-template-columns: 1.05fr 0.72fr 0.85fr 66px 0.8fr 26px 108px 58px;
  gap: 5px;
  align-items: center;
  padding: 2px 3px;
  border-radius: 4px;
}

.schema-row-selected {
  background: var(--lp-accent-soft);
}

.schema-head {
  font-size: 10px;
  font-weight: 700;
  color: var(--lp-text-muted);
  letter-spacing: 0.08em;
}

.row-mini-acts {
  display: flex;
  gap: 3px;
}

.center-chk {
  justify-self: center;
}

.auth-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.assert-row {
  display: grid;
  grid-template-columns: 20px 1.2fr 1.2fr 1fr 30px;
  gap: 6px;
  align-items: center;
}

@media (max-width: 860px) {
  .req-panel {
    min-height: 460px;
  }
  .form-fields-grid,
  .auth-grid {
    grid-template-columns: 1fr;
  }
  .schema-row {
    grid-template-columns: 1fr 1fr;
  }
  .kv-row,
  .assert-row {
    grid-template-columns: 20px 1fr 30px;
  }
}

.empty-req {
  padding: 40px 16px;
  text-align: center;
  color: var(--lp-text-muted);
  font-size: 12px;
}

.pool-form-row {
  display: flex;
  gap: 5px;
  align-items: center;
}

.raw-pool-notice {
  color: var(--lp-text-muted);
  font-size: 10.5px;
}
.raw-pool-notice summary {
  cursor: pointer;
  width: fit-content;
}
.raw-pool-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
