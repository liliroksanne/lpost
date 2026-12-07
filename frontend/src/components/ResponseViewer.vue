<!--
  Right Panel Response Viewer: Raw JSON Body, Collapsible Read-Only Ticket/Voucher View + Designer + AI Prompt/Loader, Assertions, Headers, and Execution History.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { applyRequestPin, pinLocation, requestPin, responseReference } from '@/services/requestPin';
import { readTicketValue, ticketPathParts } from '@/services/ticketPath';
import PanelFind from '@/components/PanelFind.vue';
import ApiCombobox from '@/components/ApiCombobox.vue';
import { computed, nextTick, ref, watch } from 'vue';
import type {
  ExecutionRecord,
  ResponseFieldDef,
  ResponseViewDef,
  ResponseViewerTab,
} from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { highlightJsonHtml } from '@/services/jsonHighlight';
import { midiSound } from '@/services/midiSoundService';
import ResponseTicketModal from '@/components/ResponseTicketModal.vue';

const store = useWorkspaceStore();
const { t } = useI18n();

const activeTab = computed<ResponseViewerTab>({
  get: () => store.uiState.responseTab,
  set: (tab) => {
    void store.setResponseTab(tab);
  },
});

const responseFind = ref<InstanceType<typeof PanelFind> | null>(null);
const responseFindTarget = ref<HTMLElement | null>(null);
const copiedNotice = ref(false);
const copiedTicketNotice = ref(false);
const restoredNotice = ref(false);

// Ticket / Voucher view & designer state.
const ticketMode = ref<'view' | 'design'>('view');
const ticketSearch = ref('');
const showTicketModal = ref(false);
const ticketSelection = ref<{ index: number; added: boolean } | null>(null);
const highlightedTicketRow = ref<number | null>(null);
const ticketDesignerRef = ref<HTMLElement | null>(null);
watch(() => [store.activeApi?.projectId, store.activeApi?.id], () => {
  ticketSelection.value = null;
  highlightedTicketRow.value = null;
});
const collapsedSections = ref<Record<string, boolean>>({});

const ticketColorPalette = [
  '#A90B6A',
  '#0E6F8C',
  '#16794B',
  '#8C6410',
  '#B4234A',
  '#7C3AED',
  '#2563EB',
  '#0F766E',
  '#C2410C',
  '#7C1555',
];

const formattedBody = computed(() => {
  const raw = store.lastRun?.responseBody ?? '';
  if (!raw.trim()) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
});

const parsedTicketResponse = computed<unknown>(() => {
  const raw = store.lastRun?.responseBody?.trim() ?? '';
  try {
    return JSON.parse(raw);
  } catch {
    return undefined;
  }
});

const parsedResponseObj = computed<Record<string, unknown> | null>(() => {
  const parsed = parsedTicketResponse.value;
  if (Array.isArray(parsed)) return { items: parsed };
  return parsed && typeof parsed === 'object' ? parsed as Record<string, unknown> : null;
});

const highlightedBodyHtml = computed(() => highlightJsonHtml(formattedBody.value));

const statusBadgeClass = computed(() => {
  const rec = store.lastRun;
  if (!rec) return '';
  if (rec.error || rec.statusCode >= 500 || rec.statusCode === 0) return 'lp-badge-error';
  if (rec.statusCode >= 400) return 'lp-badge-warning';
  return 'lp-badge-success';
});

// flattenObjectToResponseFields auto-generates read-only ticket fields when no custom definition exists yet.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function flattenObjectToResponseFields(obj: Record<string, unknown>): ResponseFieldDef[] {
  const out: ResponseFieldDef[] = [];
  const walk = (node: Record<string, unknown>, prefix = '') => {
    for (const [k, v] of Object.entries(node)) {
      const fullPath = prefix ? `${prefix}.${k}` : k;
      if (v && typeof v === 'object' && !Array.isArray(v)) {
        walk(v as Record<string, unknown>, fullPath);
      } else {
        out.push({
          path: fullPath,
          label: k,
          section: prefix || t('ticket.defaultSection'),
          format: /amount|total|importe|monto/i.test(k)
            ? 'currency'
            : /status|code|resp|result/i.test(k)
              ? 'badge'
              : /rrn|auth|aid|arqc|serial|id|token/i.test(k)
                ? 'mono'
                : 'text',
          highlight: /status|code|amount|total|auth|approved|aprob/i.test(k),
          collapsible: Boolean(prefix),
        });
      }
    }
  };
  walk(obj);
  return out;
}

const effectiveTicketView = computed<ResponseViewDef>(() => {
  const custom = store.activeApi?.responseView;
  if (custom && custom.fields && custom.fields.length > 0) {
    return custom;
  }
  const autoFields = parsedResponseObj.value ? flattenObjectToResponseFields(parsedResponseObj.value) : [];
  return {
    title: store.activeApi?.name || t('ticket.defaultTitle'),
    subtitle: t('ticket.autoSubtitle'),
    fields: autoFields,
  };
});

// Initialize default collapsed sections whenever the ticket definition changes.
watch(
  () => effectiveTicketView.value.fields,
  (fields) => {
    const next: Record<string, boolean> = { ...collapsedSections.value };
    for (const f of fields) {
      const sec = (f.section || t('ticket.defaultSection')).trim();
      if (!(sec in next) && f.collapsible) {
        next[sec] = true;
      }
    }
    collapsedSections.value = next;
  },
  { immediate: true },
);

// formatTicketValue renders a response value cleanly according to its declared software format rule.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatTicketValue(rawVal: unknown, format?: string): string {
  if (rawVal === undefined || rawVal === null || rawVal === '') return '—';
  const str = typeof rawVal === 'object' ? JSON.stringify(rawVal) : String(rawVal);
  switch ((format || 'text').toLowerCase()) {
    case 'currency': {
      const num = Number(str.replace(/[^0-9.-]/g, ''));
      if (!Number.isNaN(num) && str.trim() !== '') {
        return new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' }).format(num);
      }
      return str;
    }
    case 'masked': {
      if (str.length <= 6) return '••••';
      return `${str.slice(0, 4)} •••• ${str.slice(-4)}`;
    }
    case 'date': {
      const d = new Date(str);
      return Number.isNaN(d.getTime()) ? str : d.toLocaleString();
    }
    default:
      return str;
  }
}

// badgeToneClass selects green/red/accent tone for badge-formatted ticket labels.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function badgeToneClass(val: string): string {
  const up = val.toUpperCase();
  if (/^(00|OK|200|201|TRUE|APPROVED|APROB|SUCCESS|EXITOS)/.test(up)) return 'lp-badge-success';
  if (/(ERR|FAIL|DECLIN|RECHAZ|DENIED|FALSE|NULL|4\d\d|5\d\d)/.test(up)) return 'lp-badge-error';
  return '';
}

const groupedTicketSections = computed(() => {
  const q = ticketSearch.value.trim().toLowerCase();
  const map = new Map<string, { field: ResponseFieldDef; value: string }[]>();
  const order: string[] = [];

  for (const field of effectiveTicketView.value.fields) {
    const rawVal = readTicketValue(parsedTicketResponse.value, field.path);
    const displayVal = formatTicketValue(rawVal, field.format);
    if (q) {
      const hay = `${field.label} ${field.path} ${field.section || ''} ${displayVal}`.toLowerCase();
      if (!hay.includes(q)) continue;
    }
    const sec = (field.section || t('ticket.defaultSection')).trim();
    if (!map.has(sec)) {
      map.set(sec, []);
      order.push(sec);
    }
    map.get(sec)!.push({ field, value: displayVal });
  }

  return order.map((sec) => ({
    name: sec,
    rows: map.get(sec)!,
  }));
});

function isSectionCollapsed(name: string): boolean {
  if (ticketSearch.value.trim()) return false;
  return Boolean(collapsedSections.value[name]);
}

function toggleSection(name: string): void {
  collapsedSections.value[name] = !collapsedSections.value[name];
  midiSound.play('click');
}

// ensureEditableResponseView initializes store.activeApi.responseView when opening the Ticket Designer.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function ensureEditableResponseView(): ResponseViewDef | null {
  if (!store.activeApi) return null;
  if (!store.activeApi.responseView) {
    store.activeApi.responseView = {
      title: store.activeApi.name || t('ticket.defaultTitle'),
      subtitle: t('ticket.defaultSubtitle'),
      fields: parsedResponseObj.value ? flattenObjectToResponseFields(parsedResponseObj.value) : [],
    };
  }
  return store.activeApi.responseView;
}

// openTicketDesigner switches to design mode and seeds fields from response if still empty.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openTicketDesigner(): void {
  ensureEditableResponseView();
  ticketMode.value = ticketMode.value === 'design' ? 'view' : 'design';
  midiSound.play('click');
}

// inferTicketFromResponse overwrites/populates the active API's Ticket definition from the latest JSON response.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function inferTicketFromResponse(): void {
  if (!store.activeApi) return;
  if (!parsedResponseObj.value) {
    store.showError(t('dialog.validationTitle'), t('ticket.noJsonToInfer'));
    return;
  }
  store.activeApi.responseView = {
    title: store.activeApi.responseView?.title || store.activeApi.name || t('ticket.defaultTitle'),
    subtitle: store.activeApi.responseView?.subtitle || t('ticket.defaultSubtitle'),
    fields: flattenObjectToResponseFields(parsedResponseObj.value),
  };
  midiSound.play('save');
}

// addTicketField appends an empty field row to the Ticket Definition Designer.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function addTicketField(): void {
  const rv = ensureEditableResponseView();
  if (!rv) return;
  rv.fields.push({
    path: '',
    label: '',
    section: t('ticket.defaultSection'),
    labelColor: '',
    format: 'text',
    highlight: false,
    collapsible: false,
  });
}

// randomizeTicketColors assigns shuffled high-contrast colors across designed ticket labels.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function randomizeTicketColors(): void {
  const rv = ensureEditableResponseView();
  if (!rv || rv.fields.length === 0) return;
  let last = '';
  for (const field of rv.fields) {
    const candidates = ticketColorPalette.filter((c) => c !== last);
    const picked = candidates[Math.floor(Math.random() * candidates.length)] || ticketColorPalette[0];
    field.labelColor = picked;
    last = picked;
  }
  midiSound.play('toggle');
}

// applyImportedTicketView stores a validated lpost.response.view definition onto store.activeApi.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function applyImportedTicketView(view: ResponseViewDef): void {
  if (!store.activeApi) return;
  store.activeApi.responseView = view;
  collapsedSections.value = {};
  ticketMode.value = 'view';
  activeTab.value = 'ticket';
}

// copyTicketText copies a formatted plain-text voucher/receipt summary to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyTicketText(): Promise<void> {
  const lines: string[] = [
    `================================`,
    `  ${effectiveTicketView.value.title || 'LPOST TICKET'}`,
    effectiveTicketView.value.subtitle ? `  ${effectiveTicketView.value.subtitle}` : '',
    `  HTTP ${store.lastRun?.statusCode ?? '-'} · ${store.lastRun?.latencyMs ?? 0}ms`,
    `================================`,
  ];
  for (const sec of groupedTicketSections.value) {
    lines.push(`\n[ ${sec.name.toUpperCase()} ]`);
    for (const row of sec.rows) {
      lines.push(`${row.field.label}: ${row.value}`);
    }
  }
  await navigator.clipboard.writeText(lines.filter((l) => l !== '').join('\n'));
  midiSound.play('save');
  copiedTicketNotice.value = true;
  setTimeout(() => {
    copiedTicketNotice.value = false;
  }, 1500);
}

// copyResponseBody copies formatted response text to clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copySelectedResponse(): Promise<void> {
  try {
    await navigator.clipboard.writeText(selectedBodySnippet.value);
  } catch {
    document.execCommand('copy');
  }
}

async function copyResponseBody(): Promise<void> {
  if (!formattedBody.value) return;
  await navigator.clipboard.writeText(formattedBody.value);
  copiedNotice.value = true;
  setTimeout(() => {
    copiedNotice.value = false;
  }, 1500);
}

// downloadRunSnapshot exports an execution history record as a shareable lpost.run v1 JSON file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function downloadRunSnapshot(recordId: string): Promise<void> {
  const raw = await store.exportRunSnapshot(recordId);
  const blob = new Blob([raw], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `${recordId}.lpost.run.json`;
  a.click();
  URL.revokeObjectURL(url);
}

// handleRestore loads a past execution snapshot back into the active Request & Response workspace.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleRestore(rec: ExecutionRecord): Promise<void> {
  await store.restoreHistoryRun(rec);
  activeTab.value = 'body';
  restoredNotice.value = true;
  setTimeout(() => {
    restoredNotice.value = false;
  }, 1800);
}

// confirmClearHistory asks for explicit confirmation before deleting execution history strictly for the active scope (never wiping other variants).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const historyScope = ref<'api' | 'variant' | 'project'>('api');

const apiVariantLookup = computed<Record<string, string>>(() => {
  const map: Record<string, string> = {};
  for (const a of store.apiSummaries) {
    map[a.id] = (a.variant ?? '').trim();
  }
  return map;
});

const scopedHistory = computed<ExecutionRecord[]>(() => {
  const all = store.executionHistory;
  if (historyScope.value === 'api' && store.activeApi) {
    return all.filter((r) => r.apiId === store.activeApi?.id);
  }
  if (historyScope.value === 'variant' && store.activeVariantId) {
    const sel = store.activeVariantId;
    if (sel === '__general__') {
      return all.filter((r) => !(apiVariantLookup.value[r.apiId] ?? ''));
    }
    return all.filter((r) => (apiVariantLookup.value[r.apiId] ?? '') === sel);
  }
  return all;
});

async function confirmClearHistory(recordId = ''): Promise<void> {
  if (recordId) {
    await store.clearHistory(recordId);
    return;
  }
  let confirmMsg = t('dialog.confirmClearHistory');
  let targetApiId = '';
  let targetVariantId = '';
  if (historyScope.value === 'api' && store.activeApi) {
    targetApiId = store.activeApi.id;
    confirmMsg = t('resp.confirmClearApiHistory', { name: store.activeApi.name });
  } else if (historyScope.value === 'variant' && store.activeVariantId) {
    targetVariantId = store.activeVariantId;
    const varName =
      targetVariantId === '__general__'
        ? t('variants.general')
        : store.getVariantById(targetVariantId)?.name ?? targetVariantId;
    confirmMsg = t('resp.confirmClearVariantHistory', { name: varName });
  }
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    confirmMsg,
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.clearHistoryByScope(targetApiId, targetVariantId);
  }
}

// Smart Assertion Picker from selected Response JSON text.
interface FlatJsonCandidate {
  path: string;
  key: string;
  valueStr: string;
}

const bodyPreRef = ref<HTMLElement | null>(null);
const selectedBodySnippet = ref('');
const selectedBodyLineContext = ref('');
const assertionAddedFlash = ref(false);

interface ResponseField {
  path: string;
  pointer: string;
  line: number;
  endLine: number;
}

const responseFields = computed(() => {
  const fields: ResponseField[] = [];
  if (!formattedBody.value) return fields;

  // Traverse in the same order as the pretty-printed JSON. This distinguishes
  // equal values on different lines and works with arrays and escaped keys.
  let line = 0;
  function visit(value: unknown, path: string, pointer: string): void {
    const field = { path, pointer, line, endLine: line };
    fields.push(field);
    if (value === null || typeof value !== 'object') return;

    const entries = Object.entries(value);
    for (const [key, child] of entries) {
      line++;
      const childPath = Array.isArray(value) ? `${path}[${key}]` : `${path}[${JSON.stringify(key)}]`;
      visit(child, childPath, `${pointer}/${key.replaceAll('~', '~0').replaceAll('/', '~1')}`);
    }
    if (entries.length > 0) field.endLine = ++line;
  }

  try {
    visit(JSON.parse(formattedBody.value), '$', '');
  } catch {
    // Extraction is available for JSON responses only.
  }
  return fields;
});

const responseMenu = ref<{ x: number; y: number; field: ResponseField } | null>(null);
const responseMenuRef = ref<HTMLElement | null>(null);
const ticketOwnsResponse = computed(() => Boolean(store.activeApi && store.lastRun &&
  store.activeApi.id === store.lastRun.apiId && store.activeApi.projectId === store.lastRun.projectId));
const extractor = ref<{
  projectId: string;
  sourceId: string;
  sourceName: string;
  targetId: string;
  pointer: string;
  placement: 'header' | 'query' | 'copy';
  name: string;
} | null>(null);
const extractorBusy = ref(false);
const pinnedTarget = computed(() => requestPin.value?.projectId === store.activeProject?.id ? requestPin.value : null);
const extractorError = ref('');
const extractorNotice = ref('');
const extractorExpression = computed(() => {
  const draft = extractor.value;
  if (!draft) return '';
  return responseReference(draft.sourceId, draft.targetId, draft.pointer);
});

watch([activeTab, () => store.activeApi?.id, () => store.lastRun?.id], () => {
  responseMenu.value = null;
  selectedBodySnippet.value = '';
  selectedBodyLineContext.value = '';
  if (!extractorBusy.value) extractor.value = null;
});

function openResponseMenu(event: MouseEvent): void {
  const pre = bodyPreRef.value;
  if (!pre || !store.activeApi || !store.lastRun || !responseFields.value.length) return;

  captureBodySelection();
  const selection = window.getSelection();
  let point = document.caretRangeFromPoint(event.clientX, event.clientY);
  if (!point || !pre.contains(point.startContainer)) {
    point = selection?.rangeCount ? selection.getRangeAt(0) : null;
  }
  let line = 0;
  if (point && pre.contains(point.startContainer)) {
    const preceding = document.createRange();
    preceding.setStart(pre, 0);
    preceding.setEnd(point.startContainer, point.startOffset);
    line = preceding.toString().split('\n').length - 1;
  }
  const field = responseFields.value.reduce<ResponseField | undefined>(
    (match, item) => item.line <= line && line <= item.endLine ? item : match, undefined,
  );
  if (!field) return;

  event.preventDefault();
  const bounds = pre.getBoundingClientRect();
  const x = event.clientX || bounds.left + 8;
  const y = event.clientY || bounds.top + 8;
  responseMenu.value = {
    x: Math.max(8, Math.min(x, window.innerWidth - Math.min(272, window.innerWidth - 8) - 8)),
    y: Math.max(8, Math.min(y, window.innerHeight - (pinnedTarget.value ? 196 : 152) - (ticketOwnsResponse.value ? 37 : 0))),
    field,
  };
  void nextTick(() => responseMenuRef.value?.querySelector('button')?.focus());
}

function addResponseFieldToTicket(): void {
  const field = responseMenu.value?.field;
  const api = store.activeApi;
  responseMenu.value = null;
  if (!field || !api || !ticketOwnsResponse.value) return;

  if (!api.responseView) {
    api.responseView = {
      title: api.name || t('ticket.defaultTitle'),
      subtitle: t('ticket.defaultSubtitle'),
      fields: [],
    };
  }
  const fields = api.responseView.fields;
  const parts = ticketPathParts(field.path) ?? [];
  const aliases = Array.isArray(parsedTicketResponse.value)
    ? [parts, ['items', ...parts]]
    : [parts];
  const existing = fields.findIndex((item) => {
    const current = ticketPathParts(item.path);
    return current && aliases.some((path) =>
      path.length === current.length && path.every((part, index) => part === current[index]));
  });
  if (existing !== -1) {
    ticketSelection.value = { index: existing, added: false };
    return;
  }

  const raw = readTicketValue(parsedTicketResponse.value, field.path);
  const label = parts.at(-1) ?? t('ticket.rootField');
  const inferred = flattenObjectToResponseFields({ [label]: raw })[0];
  fields.push({
    path: field.path,
    label,
    section: t('ticket.defaultSection'),
    format: raw !== null && typeof raw === 'object' ? 'mono' : inferred?.format ?? 'text',
    highlight: inferred?.highlight ?? false,
    collapsible: false,
  });
  ticketSelection.value = { index: fields.length - 1, added: true };
  midiSound.play('save');
}

async function editAddedTicketField(): Promise<void> {
  if (!ticketSelection.value) return;
  highlightedTicketRow.value = ticketSelection.value.index;
  ticketMode.value = 'design';
  await store.setResponseTab('ticket');
  await nextTick();
  const row = ticketDesignerRef.value?.querySelector<HTMLElement>('.ticket-row-selected');
  row?.scrollIntoView({ block: 'nearest' });
  row?.querySelector<HTMLInputElement>('.ticket-field-label')?.focus({ preventScroll: true });
}

function openExtractor(): void {
  const field = responseMenu.value?.field;
  const run = store.lastRun;
  responseMenu.value = null;
  if (!field || !run || !run.apiId) return;
  extractorError.value = '';
  extractorNotice.value = '';
  extractor.value = {
    projectId: run.projectId,
    sourceId: run.apiId,
    sourceName: run.apiName || run.apiId,
    targetId: store.activeApi?.id ?? run.apiId,
    pointer: field.pointer,
    placement: 'header',
    name: '',
  };
}

async function selectExtractorTarget(projectId: string, apiId: string): Promise<void> {
  if (store.activeProject?.id !== projectId) throw new Error(t('extract.targetUnavailable'));
  if (!store.filteredApiSummaries.some((api) => api.id === apiId)) {
    const summary = store.apiSummaries.find((api) => api.id === apiId);
    if (summary) await store.selectVariant(summary.variant || '__general__');
  }
  if (store.activeApi?.id !== apiId) await store.selectApi(apiId);
  if (store.activeApi?.id !== apiId || store.activeApi.projectId !== projectId) {
    throw new Error(t('extract.targetUnavailable'));
  }
}

async function sendToPin(): Promise<void> {
  const pin = pinnedTarget.value;
  const field = responseMenu.value?.field;
  const run = store.lastRun;
  responseMenu.value = null;
  if (!pin || !field || !run || run.projectId !== pin.projectId || extractorBusy.value) return;

  extractorBusy.value = true;
  let stage = 'targetUnavailable';
  function report(code: string): void {
    const message = t('extract.pin.' + code);
    store.logExtractorError({
      sourceApi: run!.apiId,
      sourcePath: field!.path,
      targetApi: pin!.apiId,
      targetField: pin!.field + (pin!.key ? ' · ' + pin!.key : ''),
      location: pinLocation(pin!),
      code,
      message,
    });
    store.showError(t('extract.pinAction'), message + '\n\n' + t('extract.pin.logHint'));
  }
  try {
    await selectExtractorTarget(pin.projectId, pin.apiId);
    stage = 'applyFailed';
    if (!store.activeApi) return;
    const expression = responseReference(run.apiId, pin.apiId, field.pointer);
    const result = applyRequestPin(store.activeApi, pin, expression);
    if (result !== 'ok') {
      report(result);
      return;
    }
    stage = 'saveFailed';
    await store.saveActiveApi();
    if (requestPin.value === pin) requestPin.value = null;
    if (pin.field === 'body') await store.setRequestTab('raw');
    else if (pin.field === 'token' || pin.field === 'apiKey') await store.setRequestTab('auth');
    else await store.setRequestTab('form');
    extractorNotice.value = t('extract.pinSaved', { api: pin.apiName });
  } catch (error) {
    report(stage);
  } finally {
    extractorBusy.value = false;
  }
}

async function applyExtractor(): Promise<void> {
  const draft = extractor.value;
  if (!draft || extractorBusy.value || store.activeProject?.id !== draft.projectId) return;
  const reference = extractorExpression.value;
  const name = draft.name.trim();
  extractorError.value = '';
  if (draft.placement === 'header' && !/^[!#$%&'*+.^_`|~0-9A-Za-z-]+$/.test(name)) {
    extractorError.value = t('extract.invalidHeader');
    return;
  }
  if (draft.placement === 'query' && !name) return;

  extractorBusy.value = true;
  try {
    if (draft.placement === 'copy') {
      await navigator.clipboard.writeText(reference);
    }
    await selectExtractorTarget(draft.projectId, draft.targetId);
    const target = store.activeApi;
    if (!target) return;

    if (draft.placement !== 'copy') {
      const isHeader = draft.placement === 'header';
      const items = isHeader ? target.headers : target.queryParams;
      const index = items.findIndex((item) => isHeader ? item.key.toLowerCase() === name.toLowerCase() : item.key === name);
      const item = { key: name, value: reference, enabled: true };
      if (index === -1) items.push(item);
      else items.splice(index, 1, item);
      await store.saveActiveApi();
      await store.setRequestTab('form');
    }
    extractor.value = null;
    extractorNotice.value = t(draft.placement === 'copy' ? 'extract.copied' : 'extract.saved');
  } catch (error) {
    extractorError.value = error instanceof Error ? error.message : String(error);
  } finally {
    extractorBusy.value = false;
  }
}

const smartAssertModal = ref<{
  open: boolean;
  type: 'status' | 'json_exists' | 'json_not_empty' | 'json_equals' | 'json_contains';
  path: string;
  expected: string;
  actualValue: string;
  candidates: FlatJsonCandidate[];
}>({
  open: false,
  type: 'json_equals',
  path: '',
  expected: '',
  actualValue: '',
  candidates: [],
});

// flattenJsonForAssertions recursively extracts leaf JSONPath candidates (e.g. $.data.code, $.items[0].id).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function flattenJsonForAssertions(node: unknown, prefix = '$', out: FlatJsonCandidate[] = []): FlatJsonCandidate[] {
  if (node === null || node === undefined) return out;
  if (Array.isArray(node)) {
    node.forEach((item, idx) => {
      const p = `${prefix}[${idx}]`;
      if (item !== null && typeof item === 'object') {
        flattenJsonForAssertions(item, p, out);
      } else {
        out.push({ path: p, key: `[${idx}]`, valueStr: String(item ?? '') });
      }
    });
    return out;
  }
  if (typeof node === 'object') {
    for (const [k, v] of Object.entries(node as Record<string, unknown>)) {
      const p = `${prefix}.${k}`;
      if (v !== null && typeof v === 'object') {
        flattenJsonForAssertions(v, p, out);
      } else {
        out.push({ path: p, key: k, valueStr: v === null ? 'null' : String(v) });
      }
    }
  }
  return out;
}

// captureBodySelection stores the user's text selection inside the formatted Response JSON pane.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function captureBodySelection(): void {
  const sel = window.getSelection();
  if (!sel || sel.isCollapsed || !bodyPreRef.value) {
    selectedBodySnippet.value = '';
    selectedBodyLineContext.value = '';
    return;
  }
  if (!bodyPreRef.value.contains(sel.anchorNode) && !bodyPreRef.value.contains(sel.focusNode)) {
    return;
  }
  const text = sel.toString().trim();
  selectedBodySnippet.value = text;

  // Capture the surrounding formatted JSON line so duplicate values still resolve to the right JSON key.
  const fullText = bodyPreRef.value.textContent ?? '';
  const anchorText = sel.anchorNode?.textContent ?? '';
  const idx = text ? fullText.indexOf(text) : -1;
  if (idx >= 0) {
    const lineStart = fullText.lastIndexOf('\n', idx) + 1;
    const lineEnd = fullText.indexOf('\n', idx + text.length);
    selectedBodyLineContext.value = fullText.slice(lineStart, lineEnd === -1 ? fullText.length : lineEnd).trim();
  } else {
    selectedBodyLineContext.value = anchorText.trim();
  }
}

// openSmartAssertionModal intelligently maps the highlighted JSON fragment into a pre-filled AssertionRule pop-up.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openSmartAssertionModal(): void {
  if (!store.activeApi || !store.lastRun) return;
  const candidates = parsedResponseObj.value ? flattenJsonForAssertions(parsedResponseObj.value) : [];
  const rawSel = selectedBodySnippet.value.trim();
  const lineCtx = selectedBodyLineContext.value.trim();

  let picked: FlatJsonCandidate | null = null;

  // 1. Check if selection or surrounding line has `"key": value` format.
  const kvRegex = /"([^"]+)"\s*:\s*("(?:\\.|[^"])*"|-?\d+(?:\.\d+)?|true|false|null)/;
  const selKv = rawSel.match(kvRegex);
  const lineKv = lineCtx.match(kvRegex);
  const matchedKv = selKv || lineKv;

  const stripQuotes = (s: string): string => s.replace(/^"(.*)"$/, '$1').trim();

  if (matchedKv) {
    const key = matchedKv[1];
    const val = stripQuotes(matchedKv[2]);
    picked =
      candidates.find((c) => c.key === key && c.valueStr === val) ??
      candidates.find((c) => c.key === key) ??
      null;
  }

  // 2. Fall back to direct value or key match on cleaned selection.
  if (!picked && rawSel) {
    const cleanSel = stripQuotes(rawSel.replace(/,$/, '').trim());
    picked =
      candidates.find((c) => c.key === cleanSel) ??
      candidates.find((c) => c.valueStr === cleanSel) ??
      candidates.find((c) => c.valueStr.toLowerCase().includes(cleanSel.toLowerCase())) ??
      null;
  }

  // 3. Default to first JSON candidate or HTTP status if response is non-JSON.
  if (!picked && candidates.length > 0) {
    picked = candidates[0];
  }

  midiSound.play('click');
  if (picked) {
    smartAssertModal.value = {
      open: true,
      type: 'json_equals',
      path: picked.path,
      expected: picked.valueStr,
      actualValue: picked.valueStr,
      candidates,
    };
  } else {
    smartAssertModal.value = {
      open: true,
      type: 'status',
      path: '',
      expected: String(store.lastRun.statusCode || 200),
      actualValue: String(store.lastRun.statusCode || 200),
      candidates,
    };
  }
}

function onPickSmartCandidate(event: Event): void {
  const path = (event.target as HTMLSelectElement).value;
  const found = smartAssertModal.value.candidates.find((c) => c.path === path);
  if (found) {
    smartAssertModal.value.path = found.path;
    smartAssertModal.value.expected = found.valueStr;
    smartAssertModal.value.actualValue = found.valueStr;
    if (smartAssertModal.value.type === 'status') {
      smartAssertModal.value.type = 'json_equals';
    }
  }
}

const smartAssertLiveMatch = computed<boolean>(() => {
  const m = smartAssertModal.value;
  if (!m.open) return false;
  if (m.type === 'status') {
    return String(store.lastRun?.statusCode ?? '') === m.expected.trim();
  }
  const actual = m.candidates.find((c) => c.path === m.path)?.valueStr ?? m.actualValue;
  if (m.type === 'json_exists') return m.candidates.some((c) => c.path === m.path);
  if (m.type === 'json_not_empty') return actual.trim().length > 0;
  if (m.type === 'json_contains') return actual.includes(m.expected);
  return actual === m.expected;
});

function saveSmartAssertion(): void {
  if (!store.activeApi) return;
  const m = smartAssertModal.value;
  const newRule = {
    id: `assert-${Date.now()}`,
    type: m.type,
    path: m.type === 'status' ? '' : m.path.trim(),
    expected: m.type === 'json_exists' || m.type === 'json_not_empty' ? '' : m.expected,
    enabled: true,
  };
  store.activeApi.assertions.push(newRule);
  smartAssertModal.value.open = false;
  selectedBodySnippet.value = '';
  midiSound.play('save');
  assertionAddedFlash.value = true;
  setTimeout(() => {
    assertionAddedFlash.value = false;
  }, 2000);
}

// formatBytes formats response byte size compactly.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  return `${(n / 1024).toFixed(1)} KB`;
}
</script>

<template>
  <section class="resp-panel lp-card" data-find-panel="response" @find-panel="responseFind?.show()">
    <div class="resp-header">
      <span class="lp-section-header">{{ t('resp.section') }}</span>

      <div v-if="store.lastRun" class="metrics-row">
        <span class="lp-badge" :class="statusBadgeClass">
          {{ store.lastRun.statusCode || 'ERR' }}
        </span>
        <span class="lp-badge">{{ store.lastRun.latencyMs }} ms</span>
        <span class="lp-badge">{{ formatBytes(store.lastRun.responseSize) }}</span>
        <span
          v-if="store.lastRun.assertions.length > 0"
          class="lp-badge"
          :class="store.lastRun.assertionsPass ? 'lp-badge-success' : 'lp-badge-error'"
        >
          {{ store.lastRun.assertionsPass ? t('assert.passBadge') : t('assert.failBadge') }}
        </span>
        <button class="lp-btn tiny-btn" @click="downloadRunSnapshot(store.lastRun.id)">
          {{ t('resp.exportRun') }}
        </button>
      </div>
    </div>

    <div v-if="restoredNotice" class="restored-bar lp-mono">
      {{ t('resp.restoredNotice') }}
    </div>

    <div class="resp-tabs">
      <button class="mode-tab lp-mono" :class="{ active: activeTab === 'body' }" @click="activeTab = 'body'">
        <span>{{ t('resp.tabBody') }}</span>
      </button>
      <button class="mode-tab lp-mono" :class="{ active: activeTab === 'ticket' }" @click="activeTab = 'ticket'">
        🧾 <span>{{ t('resp.tabTicket') }}</span>
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'assertions' }"
        @click="activeTab = 'assertions'"
      >
        <span>{{ t('resp.tabAssertions') }}</span> ({{ store.lastRun?.assertions.length ?? 0 }})
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'headers' }"
        @click="activeTab = 'headers'"
      >
        <span>{{ t('resp.tabHeaders') }}</span>
      </button>
      <button
        class="mode-tab lp-mono"
        :class="{ active: activeTab === 'history' }"
        @click="activeTab = 'history'"
      >
        <span>{{ t('resp.tabHistory') }}</span> ({{ scopedHistory.length }})
      </button>
      <button
        type="button"
        class="mode-tab lp-mono resp-find-trigger"
        :title="t('find.panel') + ' (Ctrl+F)'"
        :aria-label="t('find.panel')"
        @click="responseFind?.show()"
      >
        🔍
      </button>
    </div>

    <div v-if="extractorNotice" class="lp-badge lp-badge-success" role="status">{{ extractorNotice }}</div>
    <PanelFind ref="responseFind" :target="responseFindTarget" />
    <div :key="activeTab" ref="responseFindTarget" class="resp-body">
      <!-- BODY TAB -->
      <template v-if="activeTab === 'body'">
        <div v-if="!store.lastRun" class="empty-resp lp-mono">
          {{ t('resp.empty') }}
        </div>
        <div v-else class="body-wrap">
          <div v-if="store.lastRun.error" class="err-card lp-mono">
            {{ store.lastRun.error }}
          </div>
          <div class="body-toolbar">
            <span class="lp-mono resolved-mini">{{ store.lastRun.method }} {{ store.lastRun.resolvedUrl }}</span>
            <div class="body-toolbar-acts">
              <span v-if="ticketSelection" class="lp-badge lp-badge-success" role="status">
                {{ t(ticketSelection.added ? 'ticket.fieldAdded' : 'ticket.fieldAlreadyAdded') }}
              </span>
              <button v-if="ticketSelection" type="button" class="lp-btn tiny-btn" @click="editAddedTicketField">
                {{ t('ticket.editAddedField') }}
              </button>
              <span v-if="assertionAddedFlash" class="lp-badge lp-badge-success">
                ✓ {{ t('smartAssert.addedFlash') }}
              </span>
              <button
                v-if="store.activeApi && parsedResponseObj"
                type="button"
                class="lp-btn tiny-btn"
                :class="selectedBodySnippet ? 'lp-btn-primary' : ''"
                :title="t('smartAssert.btnTooltip')"
                @click="openSmartAssertionModal"
              >
                ✓ {{ selectedBodySnippet ? t('smartAssert.fromSelectionBtn') : t('smartAssert.quickBtn') }}
              </button>
              <button class="lp-btn tiny-btn" @click="copyResponseBody">
                {{ copiedNotice ? t('portability.copied') : t('resp.copyBody') }}
              </button>
            </div>
          </div>
          <pre
            ref="bodyPreRef"
            class="code-out lp-mono"
            data-matrix-json="response"
            @mouseup="captureBodySelection"
            @keyup="captureBodySelection"
            @contextmenu="openResponseMenu"
            v-html="highlightedBodyHtml"
          />
        </div>
      </template>

      <!-- TICKET / VOUCHER READ-ONLY VIEW + DESIGNER -->
      <template v-else-if="activeTab === 'ticket'">
        <div class="ticket-wrap">
          <div class="ticket-toolbar">
            <button
              type="button"
              class="lp-btn tiny-btn"
              :class="ticketMode === 'design' ? 'lp-btn-selected' : ''"
              :disabled="!store.activeApi"
              @click="openTicketDesigner"
            >
              {{ ticketMode === 'design' ? `🧾 ${t('ticket.viewModeBtn')}` : `⚙ ${t('ticket.designModeBtn')}` }}
            </button>
            <button
              type="button"
              class="lp-btn tiny-btn"
              :disabled="!store.activeApi"
              @click="showTicketModal = true"
            >
              🤖 {{ t('ticket.aiPromptBtn') }}
            </button>
            <button
              v-if="parsedResponseObj && store.activeApi"
              type="button"
              class="lp-btn tiny-btn"
              @click="inferTicketFromResponse"
            >
              ✨ {{ t('ticket.inferBtn') }}
            </button>
            <button
              v-if="ticketMode === 'view' && groupedTicketSections.length > 0"
              type="button"
              class="lp-btn tiny-btn"
              @click="copyTicketText"
            >
              {{ copiedTicketNotice ? t('portability.copied') : `📋 ${t('ticket.copyBtn')}` }}
            </button>
          </div>

          <!-- SUB-MODE A: READ-ONLY TICKET / VOUCHER -->
          <template v-if="ticketMode === 'view'">
            <div v-if="!store.lastRun" class="empty-resp lp-mono">
              {{ t('ticket.emptyRun') }}
            </div>
            <div v-else-if="!parsedResponseObj" class="empty-resp lp-mono">
              {{ t('ticket.nonJsonNotice') }}
            </div>
            <div v-else class="voucher-card">
              <div class="voucher-head">
                <div>
                  <div class="voucher-title lp-mono">{{ effectiveTicketView.title || store.activeApi?.name }}</div>
                  <div v-if="effectiveTicketView.subtitle" class="voucher-sub lp-mono">
                    {{ effectiveTicketView.subtitle }}
                  </div>
                </div>
                <span class="lp-badge" :class="statusBadgeClass">
                  HTTP {{ store.lastRun.statusCode || 'ERR' }}
                </span>
              </div>

              <input
                v-model="ticketSearch"
                class="lp-input ticket-search"
                :placeholder="t('ticket.searchPlaceholder')"
              />

              <div v-if="groupedTicketSections.length === 0" class="empty-resp lp-mono">
                {{ t('req.searchNoMatches') }}
              </div>

              <div
                v-for="sec in groupedTicketSections"
                :key="sec.name"
                class="voucher-section"
              >
                <button
                  type="button"
                  class="voucher-sec-head lp-mono"
                  @click="toggleSection(sec.name)"
                >
                  <span>
                    <span class="sec-chev">{{ isSectionCollapsed(sec.name) ? '▸' : '▾' }}</span>
                    {{ sec.name }}
                  </span>
                  <span class="lp-badge sec-count">{{ sec.rows.length }}</span>
                </button>

                <div v-if="!isSectionCollapsed(sec.name)" class="voucher-rows">
                  <div
                    v-for="(row, rIdx) in sec.rows"
                    :key="row.field.path + rIdx"
                    class="voucher-row"
                    :class="{ highlighted: row.field.highlight }"
                    :style="row.field.labelColor ? { borderLeftColor: row.field.labelColor } : undefined"
                  >
                    <span
                      class="voucher-lbl lp-mono"
                      :style="row.field.labelColor ? { color: row.field.labelColor } : undefined"
                      :title="row.field.path"
                    >
                      {{ row.field.label || row.field.path }}
                    </span>

                    <span
                      v-if="row.field.format === 'badge'"
                      class="lp-badge voucher-val-badge"
                      :class="badgeToneClass(row.value)"
                    >
                      {{ row.value }}
                    </span>
                    <span
                      v-else
                      class="voucher-val"
                      :class="{
                        'lp-mono': row.field.format === 'mono' || row.field.format === 'currency' || row.field.format === 'masked',
                        'val-bold': row.field.highlight || row.field.format === 'currency',
                      }"
                    >
                      {{ row.value }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </template>

          <!-- SUB-MODE B: SIMPLE TICKET DEFINITION DESIGNER -->
          <template v-else-if="store.activeApi?.responseView">
            <div class="designer-box lp-card-muted">
              <div class="designer-meta">
                <div>
                  <label class="lp-label">{{ t('ticket.titleLabel') }}</label>
                  <input
                    v-model="store.activeApi.responseView.title"
                    class="lp-input"
                    :placeholder="t('ticket.defaultTitle')"
                  />
                </div>
                <div>
                  <label class="lp-label">{{ t('ticket.subtitleLabel') }}</label>
                  <input
                    v-model="store.activeApi.responseView.subtitle"
                    class="lp-input"
                    :placeholder="t('ticket.defaultSubtitle')"
                  />
                </div>
              </div>

              <div class="designer-actions">
                <button type="button" class="lp-btn lp-btn-primary tiny-btn" @click="addTicketField">
                  + {{ t('ticket.addFieldBtn') }}
                </button>
                <button type="button" class="lp-btn tiny-btn" @click="randomizeTicketColors">
                  🎲 {{ t('req.schemaColorRandomizeShort') }}
                </button>
              </div>

              <div ref="ticketDesignerRef" class="designer-rows">
                <div
                  v-for="(f, fIdx) in store.activeApi.responseView.fields"
                  :key="fIdx"
                  class="design-row lp-card"
                  :class="{ 'ticket-row-selected': fIdx === highlightedTicketRow }"
                >
                  <div class="design-grid-top">
                    <input v-model="f.path" class="lp-input" :placeholder="t('req.schemaPath')" />
                    <input
                      v-model="f.label"
                      class="lp-input ticket-field-label"
                      :style="f.labelColor ? { color: f.labelColor, borderLeft: `3px solid ${f.labelColor}` } : undefined"
                      :placeholder="t('req.schemaLabel')"
                    />
                    <input v-model="f.section" class="lp-input" :placeholder="t('ticket.sectionPlaceholder')" />
                  </div>
                  <div class="design-grid-bot">
                    <select v-model="f.format" class="lp-select fmt-sel">
                      <option value="text">text</option>
                      <option value="currency">currency</option>
                      <option value="badge">badge</option>
                      <option value="mono">mono</option>
                      <option value="date">date</option>
                      <option value="masked">masked</option>
                    </select>
                    <input
                      type="color"
                      class="mini-color"
                      :value="f.labelColor || '#A90B6A'"
                      @input="f.labelColor = ($event.target as HTMLInputElement).value"
                    />
                    <label class="mini-chk lp-mono">
                      <input v-model="f.highlight" type="checkbox" />
                      <span>★</span>
                    </label>
                    <label class="mini-chk lp-mono" :title="t('ticket.collapsibleHint')">
                      <input v-model="f.collapsible" type="checkbox" />
                      <span>▸</span>
                    </label>
                    <button
                      type="button"
                      class="lp-btn tiny-btn"
                      @click="store.activeApi.responseView.fields.splice(fIdx, 1)"
                    >
                      ×
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </div>
      </template>

      <!-- ASSERTIONS TAB -->
      <template v-else-if="activeTab === 'assertions'">
        <div v-if="!store.lastRun || store.lastRun.assertions.length === 0" class="empty-resp lp-mono">
          {{ t('assert.noneDefined') }}
        </div>
        <div v-else class="assert-list">
          <div
            v-for="(item, idx) in store.lastRun.assertions"
            :key="idx"
            class="assert-card lp-card-muted"
          >
            <div class="assert-card-top">
              <span class="lp-badge" :class="item.passed ? 'lp-badge-success' : 'lp-badge-error'">
                {{ item.passed ? t('assert.passBadge') : t('assert.failBadge') }}
              </span>
              <span class="lp-mono assert-type">{{ item.type }} {{ item.path }}</span>
            </div>
            <div class="lp-mono assert-msg">{{ item.message }}</div>
          </div>
        </div>
      </template>

      <!-- HEADERS TAB -->
      <template v-else-if="activeTab === 'headers'">
        <div v-if="!store.lastRun" class="empty-resp lp-mono">
          {{ t('resp.empty') }}
        </div>
        <div v-else class="headers-table lp-mono">
          <div v-for="(val, key) in store.lastRun.responseHeaders" :key="key" class="hdr-row">
            <span class="hdr-key">{{ key }}</span>
            <span class="hdr-val">{{ val }}</span>
          </div>
        </div>
      </template>

      <!-- HISTORY TAB (Scoped safely per API / Variant so clearing never wipes other variants) -->
      <template v-else>
        <div class="hist-top">
          <div class="hist-scope-pills">
            <button
              type="button"
              class="lp-btn tiny-btn"
              :class="historyScope === 'api' ? 'lp-btn-primary' : ''"
              @click="historyScope = 'api'"
            >
              {{ t('resp.histScopeApi') }}
            </button>
            <button
              v-if="store.activeVariantId"
              type="button"
              class="lp-btn tiny-btn"
              :class="historyScope === 'variant' ? 'lp-btn-primary' : ''"
              @click="historyScope = 'variant'"
            >
              {{ t('resp.histScopeVariant') }}
            </button>
            <button
              type="button"
              class="lp-btn tiny-btn"
              :class="historyScope === 'project' ? 'lp-btn-primary' : ''"
              @click="historyScope = 'project'"
            >
              {{ t('resp.histScopeAll') }}
            </button>
          </div>
          <button
            v-if="scopedHistory.length > 0"
            class="lp-btn lp-btn-danger tiny-btn"
            @click="confirmClearHistory('')"
          >
            {{ t('resp.clearHistory') }}
          </button>
        </div>
        <div v-if="scopedHistory.length === 0" class="empty-resp lp-mono">
          {{ t('resp.historyEmpty') }}
        </div>
        <div v-else class="hist-list">
          <div v-for="rec in scopedHistory" :key="rec.id" class="hist-card lp-card-muted">
            <div class="hist-row-top">
              <div class="hist-left">
                <span class="lp-badge" :class="rec.statusCode >= 200 && rec.statusCode < 300 ? 'lp-badge-success' : 'lp-badge-error'">
                  {{ rec.statusCode || 'ERR' }}
                </span>
                <span class="lp-mono hist-method">{{ rec.method }}</span>
                <span class="lp-mono hist-name">{{ rec.apiName || rec.apiId }}</span>
                <span
                  v-if="apiVariantLookup[rec.apiId] && store.getVariantById(apiVariantLookup[rec.apiId])"
                  class="lp-badge hist-var-badge"
                >
                  {{ store.getVariantById(apiVariantLookup[rec.apiId])?.name }}
                </span>
              </div>
              <span class="lp-mono hist-lat">{{ rec.latencyMs }}ms</span>
            </div>
            <div class="lp-mono hist-url">{{ rec.resolvedUrl }}</div>
            <div class="hist-actions">
              <button class="lp-btn lp-btn-primary tiny-btn" @click="handleRestore(rec)">
                {{ t('resp.restore') }}
              </button>
              <button class="lp-btn tiny-btn" @click="downloadRunSnapshot(rec.id)">
                {{ t('resp.exportRun') }}
              </button>
              <button class="lp-btn tiny-btn" @click="store.clearHistory(rec.id)">×</button>
            </div>
          </div>
        </div>
      </template>
    </div>

    <Teleport to="body">
      <div v-if="responseMenu" class="response-menu-cover" @mousedown.self="responseMenu = null"
        @contextmenu.self.prevent="responseMenu = null" @keydown.esc.stop="responseMenu = null">
        <div ref="responseMenuRef" class="ctx-menu response-menu lp-card"
          :style="{ left: responseMenu.x + 'px', top: responseMenu.y + 'px' }">
          <button v-if="pinnedTarget" type="button" class="lp-btn lp-btn-primary" :disabled="extractorBusy" @click="sendToPin">
            📌 {{ t('extract.sendToPin') }}
          </button>
          <button v-if="ticketOwnsResponse" type="button" class="lp-btn" @click="addResponseFieldToTicket">
            {{ t('ticket.addFromResponse') }}
          </button>
          <button type="button" class="lp-btn" @click="openExtractor">{{ t('extract.action') }}</button>
          <button type="button" class="lp-btn" @click="responseMenu = null; openSmartAssertionModal()">
            {{ t('smartAssert.quickBtn') }}
          </button>
          <button v-if="selectedBodySnippet" type="button" class="lp-btn"
            @click="responseMenu = null; copySelectedResponse()">{{ t('extract.copySelection') }}</button>
        </div>
      </div>
      <Transition name="lp-dialog">
        <div v-if="extractor" class="lp-modal-backdrop" @click.self="!extractorBusy && (extractor = null)">
          <form class="lp-modal extract-modal" role="dialog" aria-modal="true" aria-labelledby="extract-title"
            @submit.prevent="applyExtractor" @keydown.esc.stop="!extractorBusy && (extractor = null)">
            <div class="sa-head">
              <span id="extract-title" class="lp-section-header">{{ t('extract.action') }}</span>
              <button type="button" class="lp-btn" :disabled="extractorBusy" @click="extractor = null">{{ t('tabs.cancel') }}</button>
            </div>
            <p class="sa-desc">{{ t('extract.hint', { source: extractor.sourceName }) }}</p>
            <label class="sa-field">
              <span class="lp-label">{{ t('extract.field') }}</span>
              <select v-model="extractor.pointer" class="lp-select" :disabled="extractorBusy">
                <option v-for="field in responseFields" :key="field.pointer" :value="field.pointer">{{ field.path }}</option>
              </select>
            </label>
            <div class="sa-field">
              <span class="lp-label">{{ t('extract.target') }}</span>
              <ApiCombobox
                v-model="extractor.targetId"
                :apis="store.apiSummaries"
                :label="t('extract.target')"
                :same-api-id="extractor.sourceId"
                :disabled="extractorBusy"
              />
            </div>
            <label class="sa-field">
              <span class="lp-label">{{ t('extract.placement') }}</span>
              <select v-model="extractor.placement" class="lp-select" :disabled="extractorBusy">
                <option value="header">{{ t('extract.header') }}</option>
                <option value="query">{{ t('extract.query') }}</option>
                <option value="copy">{{ t('extract.copyReference') }}</option>
              </select>
            </label>
            <label v-if="extractor.placement !== 'copy'" class="sa-field">
              <span class="lp-label">{{ t('extract.name') }}</span>
              <input v-model="extractor.name" class="lp-input" :disabled="extractorBusy" required />
            </label>
            <label class="sa-field">
              <span class="lp-label">{{ t('extract.reference') }}</span>
              <input :value="extractorExpression" class="lp-input lp-mono" readonly />
            </label>
            <p v-if="extractorError" class="err-card" role="alert">{{ extractorError }}</p>
            <div class="sa-actions">
              <button type="submit" class="lp-btn lp-btn-primary" :disabled="extractorBusy">
                {{ t(extractor.placement === 'copy' ? 'extract.copyOpen' : 'extract.save') }}
              </button>
            </div>
          </form>
        </div>
      </Transition>
    </Teleport>

    <!-- Smart Assertion Preview Pop-up Modal -->
    <Teleport to="body">
      <div
        v-if="smartAssertModal.open"
        class="lp-modal-backdrop"
        @click.self="smartAssertModal.open = false"
      >
        <div class="lp-modal smart-assert-modal">
          <div class="sa-head">
            <span class="lp-section-header">{{ t('smartAssert.modalTitle') }}</span>
            <button type="button" class="lp-btn tiny-btn" @click="smartAssertModal.open = false">✕</button>
          </div>
          <p class="sa-desc">{{ t('smartAssert.modalDesc') }}</p>

          <div v-if="smartAssertModal.candidates.length > 0" class="sa-field">
            <label class="lp-label">{{ t('smartAssert.detectedPathsLabel') }}</label>
            <select
              class="lp-select"
              :value="smartAssertModal.path"
              @change="onPickSmartCandidate"
            >
              <option v-for="c in smartAssertModal.candidates" :key="c.path" :value="c.path">
                {{ c.path }} = {{ c.valueStr.slice(0, 60) }}
              </option>
            </select>
          </div>

          <div class="sa-grid">
            <div class="sa-field">
              <label class="lp-label">{{ t('smartAssert.ruleTypeLabel') }}</label>
              <select v-model="smartAssertModal.type" class="lp-select">
                <option value="json_equals">{{ t('assert.typeEquals') }}</option>
                <option value="json_contains">{{ t('assert.typeContains') }}</option>
                <option value="json_exists">{{ t('assert.typeExists') }}</option>
                <option value="json_not_empty">{{ t('assert.typeNotEmpty') }}</option>
                <option value="status">{{ t('assert.typeStatus') }}</option>
              </select>
            </div>
            <div v-if="smartAssertModal.type !== 'status'" class="sa-field">
              <label class="lp-label">{{ t('smartAssert.jsonPathLabel') }}</label>
              <input v-model="smartAssertModal.path" class="lp-input" placeholder="$.data.code" />
            </div>
          </div>

          <div
            v-if="smartAssertModal.type !== 'json_exists' && smartAssertModal.type !== 'json_not_empty'"
            class="sa-field"
          >
            <label class="lp-label">{{ t('smartAssert.expectedValueLabel') }}</label>
            <input v-model="smartAssertModal.expected" class="lp-input" />
          </div>

          <!-- Live Rule Evaluation Preview Box -->
          <div class="sa-preview lp-card-muted lp-mono">
            <div class="sa-preview-top">
              <span>{{ t('smartAssert.previewLabel') }}</span>
              <span class="lp-badge" :class="smartAssertLiveMatch ? 'lp-badge-success' : 'lp-badge-error'">
                {{ smartAssertLiveMatch ? t('smartAssert.previewPass') : t('smartAssert.previewFail') }}
              </span>
            </div>
            <div class="sa-preview-rule">
              {{ smartAssertModal.type.toUpperCase() }}
              <template v-if="smartAssertModal.type !== 'status'"> {{ smartAssertModal.path }}</template>
              <template
                v-if="smartAssertModal.type !== 'json_exists' && smartAssertModal.type !== 'json_not_empty'"
              >
                → "{{ smartAssertModal.expected }}"
              </template>
            </div>
          </div>

          <div class="sa-actions">
            <button type="button" class="lp-btn" @click="smartAssertModal.open = false">
              {{ t('tabs.cancel') }}
            </button>
            <button type="button" class="lp-btn lp-btn-primary" @click="saveSmartAssertion">
              ✓ {{ t('smartAssert.saveBtn') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <ResponseTicketModal
      v-if="showTicketModal"
      @close="showTicketModal = false"
      @applied="applyImportedTicketView"
    />
  </section>
</template>

<style scoped>
.ticket-row-selected {
  border-color: var(--lp-accent);
}

.response-menu-cover {
  position: fixed;
  inset: 0;
  z-index: 210;
}

.response-menu {
  position: absolute;
  display: grid;
  gap: 4px;
  padding: 5px;
  width: min(272px, calc(100vw - 16px));
}

.response-menu .lp-btn {
  text-align: left;
}

.extract-modal {
  display: grid;
  gap: 10px;
  max-width: 490px;
}

.resp-panel {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
  min-height: 0;
  overflow: hidden;
}

.resp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.metrics-row {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
}

.tiny-btn {
  padding: 3px 7px;
  font-size: 10px;
}

.restored-bar {
  font-size: 11px;
  color: var(--lp-success);
  font-weight: 700;
}

.resp-tabs {
  display: flex;
  gap: 4px;
  border-bottom: 1px solid var(--lp-border);
  padding-bottom: 4px;
  flex-wrap: nowrap;
  overflow-x: auto;
  flex-shrink: 0;
}

.mode-tab {
  border: 1px solid var(--lp-border);
  background: var(--lp-canvas);
  color: var(--lp-text-muted);
  font-size: 10.5px;
  font-weight: 700;
  padding: 4px 8px;
  border-radius: var(--lp-radius-sm);
  white-space: nowrap;
  cursor: pointer;
}

.mode-tab.active {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: #FFFFFF;
}

.resp-find-trigger {
  margin-left: auto;
  padding: 4px 7px;
}

.resp-body {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.empty-resp {
  padding: 28px 12px;
  text-align: center;
  color: var(--lp-text-muted);
  font-size: 11.5px;
}

.body-wrap,
.ticket-wrap {
  display: flex;
  flex-direction: column;
  gap: 7px;
  height: 100%;
}

.body-toolbar,
.ticket-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 5px;
  flex-wrap: wrap;
}

.ticket-toolbar {
  justify-content: flex-start;
}

.resolved-mini {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.err-card {
  padding: 8px 10px;
  border-radius: var(--lp-radius-sm);
  border: 1px solid var(--lp-error);
  background: rgba(214, 54, 92, 0.1);
  color: var(--lp-error);
  font-size: 11.5px;
}

.code-out {
  margin: 0;
  flex: 1;
  padding: 10px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  font-size: 11.5px;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-y: auto;
}

/* Ticket / Voucher Receipt Card */
.voucher-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-radius: 6px;
  border: 1px dashed var(--lp-accent-muted);
  background: var(--lp-surface-elevated);
}

.voucher-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--lp-border);
}

.voucher-title {
  font-size: 13px;
  font-weight: 800;
  color: var(--lp-text);
}

.voucher-sub {
  font-size: 10.5px;
  color: var(--lp-text-muted);
}

.ticket-search {
  padding: 5px 8px;
  font-size: 11.5px;
}

.voucher-section {
  border: 1px solid var(--lp-border);
  border-radius: 5px;
  background: var(--lp-canvas);
  overflow: hidden;
}

.voucher-sec-head {
  width: 100%;
  border: none;
  background: var(--lp-surface);
  color: var(--lp-text);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 8px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  cursor: pointer;
}

.sec-chev {
  color: var(--lp-accent);
  margin-right: 4px;
}

.sec-count {
  font-size: 9.5px;
  padding: 1px 5px;
}

.voucher-rows {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 8px;
}

.voucher-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  padding: 4px 6px;
  border-left: 3px solid transparent;
  border-bottom: 1px dotted var(--lp-border);
  font-size: 11.5px;
}

.voucher-row:last-child {
  border-bottom: none;
}

.voucher-row.highlighted {
  background: var(--lp-accent-soft);
  border-radius: 3px;
}

.voucher-lbl {
  font-size: 11px;
  font-weight: 700;
  color: var(--lp-text-muted);
  flex-shrink: 0;
}

.voucher-val {
  text-align: right;
  color: var(--lp-text);
  word-break: break-word;
}

.val-bold {
  font-weight: 800;
  font-size: 12.5px;
}

.voucher-val-badge {
  font-size: 10.5px;
}

/* Ticket Designer */
.designer-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.designer-meta {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.designer-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.designer-rows {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.design-row {
  padding: 7px 8px;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.design-grid-top {
  display: grid;
  grid-template-columns: 1fr 1fr 0.9fr;
  gap: 5px;
}

.design-grid-bot {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.fmt-sel {
  width: 108px;
  padding: 4px 6px;
  font-size: 11px;
}

.mini-color {
  width: 30px;
  height: 24px;
  padding: 1px;
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  background: var(--lp-surface-elevated);
  cursor: pointer;
}

.mini-chk {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11px;
  cursor: pointer;
}

.assert-list,
.hist-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.assert-card,
.hist-card {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 10px;
}

.assert-card-top,
.hist-row-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.assert-type {
  font-size: 11px;
  font-weight: 700;
  color: var(--lp-accent-muted);
}

.assert-msg {
  font-size: 11.5px;
}

.headers-table {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 11.5px;
}

.hdr-row {
  display: grid;
  grid-template-columns: 160px 1fr;
  gap: 8px;
  padding: 5px 8px;
  background: var(--lp-surface);
  border-radius: 3px;
}

.hdr-key {
  font-weight: 700;
  color: var(--lp-accent-muted);
  word-break: break-word;
}

.hdr-val {
  word-break: break-all;
}

.hist-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}

.hist-scope-pills {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.hist-var-badge {
  font-size: 9px;
  padding: 1px 5px;
}

.body-toolbar-acts {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.smart-assert-modal {
  max-width: 540px;
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.sa-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.sa-desc {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.sa-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.sa-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.sa-preview {
  padding: 9px 11px;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 11px;
}

.sa-preview-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-weight: 700;
}

.sa-preview-rule {
  color: var(--lp-accent-muted);
  font-weight: 700;
  word-break: break-all;
}

.sa-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.hist-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.hist-method {
  font-size: 11px;
  font-weight: 800;
  color: var(--lp-accent-muted);
}

.hist-name {
  font-size: 12px;
  font-weight: 700;
}

.hist-lat {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.hist-url {
  font-size: 10.5px;
  color: var(--lp-text-muted);
  word-break: break-all;
}

.hist-actions {
  display: flex;
  gap: 6px;
}
</style>
