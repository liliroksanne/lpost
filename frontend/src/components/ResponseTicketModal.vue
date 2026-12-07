<!--
  Strict Rule-Bound AI Prompt Generator & JSON Loader for Response Ticket / Voucher Definitions (lpost.response.view v1).
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import type { ResponseFieldDef, ResponseViewDef } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';
import HelpTipButton from '@/components/HelpTipButton.vue';

const emit = defineEmits<{
  close: [];
  applied: [view: ResponseViewDef];
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

const activeTab = ref<'prompt' | 'load'>('prompt');
const sampleResponse = ref('');
const userInstructions = ref('');
const generatedPrompt = ref('');
const copied = ref(false);

const loadJsonText = ref('');
const loadError = ref('');
const loadedFileName = ref('');

const allowedFormats = ['text', 'currency', 'badge', 'mono', 'date', 'masked'];

// parsedPreview validates pasted/uploaded lpost.response.view JSON strictly under LPost rules.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const parsedPreview = computed(() => {
  const txt = loadJsonText.value.trim();
  if (!txt) return null;
  try {
    const obj = JSON.parse(txt);
    if (obj?.kind !== 'lpost.response.view') {
      return { valid: false, message: t('ticket.invalidKind') };
    }
    if (!Array.isArray(obj.fields) || obj.fields.length === 0) {
      return { valid: false, message: t('ticket.emptyFieldsError') };
    }
    const sections = new Set(obj.fields.map((f: ResponseFieldDef) => (f.section || 'General').trim()));
    return {
      valid: true,
      title: String(obj.title || 'Ticket / Voucher'),
      fieldCount: obj.fields.length,
      sectionCount: sections.size,
    };
  } catch (err) {
    return { valid: false, message: err instanceof Error ? err.message : String(err) };
  }
});

// generateTicketPrompt compiles a strict AI prompt using the sample response JSON and LPost's lpost.response.view v1 rules.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function generateTicketPrompt(): void {
  const sample = sampleResponse.value.trim();
  if (!sample) {
    store.showError(t('dialog.validationTitle'), t('ticket.missingSampleError'));
    return;
  }
  const apiName = store.activeApi?.name || 'API';
  const prefs =
    userInstructions.value.trim() ||
    'Diseña un ticket/voucher claro y ordenado: pon los datos clave (estatus, código de autorización, importe/total) destacados arriba, datos generales/tarjeta en una sección intermedia y los campos técnicos o anidados largos en secciones colapsables (collapsible: true).';

  generatedPrompt.value = [
    '# INSTRUCCIONES PARA IA — GENERADOR DE DEFINICIÓN DE TICKET / VOUCHER (LPost `lpost.response.view` v1)',
    '',
    'Actúa como diseñador de vistas de respuesta QA para **LPost**.',
    'Tu tarea es transformar el **JSON de respuesta de ejemplo** en una definición JSON estricta con formato **`lpost.response.view` v1** para renderizar un **Ticket / Voucher de solo lectura** (con etiquetas, colores y secciones colapsables).',
    '',
    '## 1. PREFERENCIAS DEL USUARIO',
    prefs,
    '',
    '## 2. API Y EJEMPLO REAL DE RESPUESTA JSON',
    `- API: "${apiName}"`,
    '```json',
    sample,
    '```',
    '',
    '## 3. REGLAS ESTRICTAS DEL SOFTWARE (NO INVENTAR PROPIEDADES FUERA DE ESTE CONTRATO)',
    '1. Devuelve **ÚNICAMENTE** un objeto JSON válido (sin comentarios ni texto extra fuera del bloque JSON).',
    '2. Debe incluir exactamente `"kind": "lpost.response.view"` y `"schemaVersion": 1`.',
    '3. Solo usa rutas `"path"` que **existan realmente** en el JSON de ejemplo (notación con puntos para objetos anidados, ej. `"data.authCode"` o `"emv.aid"`).',
    '4. Campos permitidos dentro de cada elemento de `"fields"`:',
    '   - `"path"` (string obligatorio): ruta JSON del valor.',
    '   - `"label"` (string obligatorio): etiqueta humana corta para mostrar en el ticket.',
    '   - `"section"` (string opcional): nombre de la sección colapsable (ej. `"Resumen"`, `"Operación"`, `"Tarjeta / EMV"`).',
    '   - `"labelColor"` (string hex opcional): color legible (ej. `"#A90B6A"`, `"#15803D"`, `"#2563EB"`, `"#7C3AED"`, `"#B45309"`).',
    '   - `"format"` (string opcional — SOLO uno de estos 6 valores): `"text"` | `"currency"` | `"badge"` | `"mono"` | `"date"` | `"masked"`.',
    '   - `"highlight"` (boolean opcional): `true` para destacar líneas clave del voucher (ej. Total, Estatus, Autorización).',
    '   - `"collapsible"` (boolean opcional): `true` si deseas que esa sección inicie colapsada por defecto (ideal para bloques técnicos o anidados grandes).',
    '5. Mantén el ticket limpio y práctico (sin sobrecomplicar).',
    '',
    '## 4. ESQUEMA EXACTO ESPERADO POR LPOST',
    '```json',
    JSON.stringify(
      {
        kind: 'lpost.response.view',
        schemaVersion: 1,
        title: `Voucher — ${apiName}`,
        subtitle: 'Comprobante de Respuesta',
        fields: [
          {
            path: 'responseCode',
            label: 'Código Respuesta',
            section: 'Resumen',
            labelColor: '#15803D',
            format: 'badge',
            highlight: true,
            collapsible: false,
          },
          {
            path: 'amount',
            label: 'Importe',
            section: 'Resumen',
            labelColor: '#A90B6A',
            format: 'currency',
            highlight: true,
            collapsible: false,
          },
          {
            path: 'emvData.aid',
            label: 'AID',
            section: 'Detalle Técnico / EMV',
            labelColor: '#2563EB',
            format: 'mono',
            highlight: false,
            collapsible: true,
          },
        ],
      },
      null,
      2,
    ),
    '```',
  ].join('\n');
  midiSound.play('success');
}

// copyPrompt copies the generated strict ticket prompt to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyPrompt(): Promise<void> {
  if (!generatedPrompt.value) return;
  await navigator.clipboard.writeText(generatedPrompt.value);
  midiSound.play('save');
  copied.value = true;
  setTimeout(() => {
    copied.value = false;
  }, 1500);
}

// downloadPrompt saves the generated ticket prompt as a Markdown file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function downloadPrompt(): void {
  if (!generatedPrompt.value) return;
  const slug = store.activeApi?.id || 'ticket';
  const blob = new Blob([generatedPrompt.value], { type: 'text/markdown;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `prompt-ia-ticket-${slug}.md`;
  a.click();
  URL.revokeObjectURL(url);
  midiSound.play('save');
}

// handleFilePick loads a .json lpost.response.view file from disk.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleFilePick(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  loadedFileName.value = file.name;
  loadError.value = '';
  try {
    loadJsonText.value = await file.text();
    midiSound.play('click');
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : String(err);
  }
}

// loadSampleTicket pre-fills a valid lpost.response.view JSON example using the active response if available.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function loadSampleTicket(): void {
  midiSound.play('click');
  const fields: ResponseFieldDef[] = [];
  const raw = sampleResponse.value.trim();
  if (raw) {
    try {
      const parsed = JSON.parse(raw);
      const walk = (obj: Record<string, unknown>, prefix = '') => {
        for (const [k, v] of Object.entries(obj)) {
          const p = prefix ? `${prefix}.${k}` : k;
          if (v && typeof v === 'object' && !Array.isArray(v)) {
            walk(v as Record<string, unknown>, p);
          } else {
            const sec = prefix || 'Resumen';
            fields.push({
              path: p,
              label: k,
              section: sec,
              labelColor: prefix ? '#2563EB' : '#A90B6A',
              format: /amount|total|importe/i.test(k) ? 'currency' : /status|code|resp/i.test(k) ? 'badge' : 'text',
              highlight: /status|code|amount|total|auth/i.test(k),
              collapsible: Boolean(prefix),
            });
          }
        }
      };
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        walk(parsed as Record<string, unknown>);
      }
    } catch {
      // Fallback below.
    }
  }
  const sample = {
    kind: 'lpost.response.view',
    schemaVersion: 1,
    title: `Voucher — ${store.activeApi?.name || 'Transacción'}`,
    subtitle: 'Comprobante de Operación',
    fields:
      fields.length > 0
        ? fields.slice(0, 20)
        : [
            { path: 'status', label: 'Estatus', section: 'Resumen', labelColor: '#15803D', format: 'badge', highlight: true, collapsible: false },
            { path: 'amount', label: 'Importe', section: 'Resumen', labelColor: '#A90B6A', format: 'currency', highlight: true, collapsible: false },
            { path: 'authorizationCode', label: 'Autorización', section: 'Operación', labelColor: '#2563EB', format: 'mono', highlight: false, collapsible: false },
          ],
  };
  loadJsonText.value = JSON.stringify(sample, null, 2);
  loadError.value = '';
}

// applyLoadedDefinition validates strict software rules and emits the sanitized ResponseViewDef to the active API.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function applyLoadedDefinition(): void {
  loadError.value = '';
  const txt = loadJsonText.value.trim();
  if (!txt) {
    loadError.value = t('ticket.emptyJsonError');
    return;
  }
  try {
    const obj = JSON.parse(txt);
    if (obj?.kind !== 'lpost.response.view') {
      loadError.value = t('ticket.invalidKind');
      return;
    }
    if (!Array.isArray(obj.fields) || obj.fields.length === 0) {
      loadError.value = t('ticket.emptyFieldsError');
      return;
    }
    const cleanFields: ResponseFieldDef[] = obj.fields
      .filter((f: unknown) => f && typeof f === 'object' && typeof (f as ResponseFieldDef).path === 'string')
      .map((f: ResponseFieldDef) => {
        const fmt = allowedFormats.includes(String(f.format || '').toLowerCase())
          ? String(f.format).toLowerCase()
          : 'text';
        return {
          path: String(f.path).trim(),
          label: String(f.label || f.path).trim(),
          section: String(f.section || '').trim(),
          labelColor: String(f.labelColor || '').trim(),
          format: fmt,
          highlight: Boolean(f.highlight),
          collapsible: Boolean(f.collapsible),
        };
      })
      .filter((f: ResponseFieldDef) => f.path !== '');

    if (cleanFields.length === 0) {
      loadError.value = t('ticket.emptyFieldsError');
      return;
    }
    const nextView: ResponseViewDef = {
      title: String(obj.title || '').trim(),
      subtitle: String(obj.subtitle || '').trim(),
      fields: cleanFields,
    };
    midiSound.play('success');
    emit('applied', nextView);
    emit('close');
  } catch (err) {
    midiSound.play('error');
    loadError.value = err instanceof Error ? err.message : String(err);
  }
}

onMounted(() => {
  const raw = store.lastRun?.responseBody?.trim() || '';
  if (raw) {
    try {
      sampleResponse.value = JSON.stringify(JSON.parse(raw), null, 2);
    } catch {
      sampleResponse.value = raw;
    }
  }
});
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="emit('close')">
    <div class="lp-modal ticket-modal">
      <div class="modal-top">
        <div class="title-row">
          <span class="lp-section-header">{{ t('ticket.modalTitle') }}</span>
          <HelpTipButton title-key="ticket.helpTitle" body-key="ticket.helpBody" />
        </div>
        <button type="button" class="lp-btn sm-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
      </div>

      <div class="modal-tabs">
        <button
          type="button"
          class="lp-btn sm-btn"
          :class="activeTab === 'prompt' ? 'lp-btn-selected' : 'lp-btn-primary'"
          @click="activeTab = 'prompt'"
        >
          🤖 {{ t('ticket.tabAiPrompt') }}
        </button>
        <button
          type="button"
          class="lp-btn sm-btn"
          :class="activeTab === 'load' ? 'lp-btn-selected' : 'lp-btn-primary'"
          @click="activeTab = 'load'"
        >
          📥 {{ t('ticket.tabLoadJson') }}
        </button>
      </div>

      <!-- TAB 1: STRICT AI PROMPT GENERATOR -->
      <div v-if="activeTab === 'prompt'" class="pane-body">
        <p class="hint">{{ t('ticket.promptDesc') }}</p>

        <div>
          <label class="lp-label">{{ t('ticket.sampleRespLabel') }}</label>
          <textarea
            v-model="sampleResponse"
            class="lp-textarea lp-mono code-area"
            rows="6"
            :placeholder="t('ticket.sampleRespPlaceholder')"
          />
        </div>

        <div>
          <label class="lp-label">{{ t('ticket.userGoalLabel') }}</label>
          <textarea
            v-model="userInstructions"
            class="lp-textarea"
            rows="2"
            :placeholder="t('ticket.userGoalPlaceholder')"
          />
        </div>

        <div class="btn-bar">
          <button type="button" class="lp-btn lp-btn-primary sm-btn" @click="generateTicketPrompt">
            🤖 {{ t('ticket.generatePromptBtn') }}
          </button>
          <button v-if="generatedPrompt" type="button" class="lp-btn sm-btn" @click="copyPrompt">
            📋 {{ copied ? t('portability.copied') : t('flows.aiPromptCopyBtn') }}
          </button>
          <button v-if="generatedPrompt" type="button" class="lp-btn sm-btn" @click="downloadPrompt">
            💾 {{ t('flows.aiPromptDownloadBtn') }}
          </button>
          <button
            v-if="generatedPrompt"
            type="button"
            class="lp-btn sm-btn"
            @click="activeTab = 'load'"
          >
            📥 {{ t('ticket.goToLoadBtn') }} →
          </button>
        </div>

        <textarea
          v-if="generatedPrompt"
          :value="generatedPrompt"
          readonly
          class="lp-textarea lp-mono prompt-out"
          rows="9"
        />
      </div>

      <!-- TAB 2: LOAD TICKET / VOUCHER JSON DEFINITION -->
      <div v-else class="pane-body">
        <p class="hint">{{ t('ticket.loadDesc') }}</p>

        <div class="btn-bar">
          <label class="lp-btn lp-btn-primary sm-btn">
            📂 {{ t('flows.importPickFile') }}
            <input type="file" accept=".json" class="hidden-file" @change="handleFilePick" />
          </label>
          <button type="button" class="lp-btn sm-btn" @click="loadSampleTicket">
            ✨ {{ t('ticket.loadSampleBtn') }}
          </button>
          <span v-if="loadedFileName" class="lp-badge">{{ loadedFileName }}</span>
        </div>

        <textarea
          v-model="loadJsonText"
          class="lp-textarea lp-mono code-area"
          rows="12"
          :placeholder="t('ticket.loadJsonPlaceholder')"
        />

        <div v-if="parsedPreview" class="preview-pill lp-mono" :class="parsedPreview.valid ? 'ok' : 'err'">
          <template v-if="parsedPreview.valid">
            ✓ {{ parsedPreview.title }} · {{ parsedPreview.fieldCount }} etiqueta(s) · {{ parsedPreview.sectionCount }} sección(es)
          </template>
          <template v-else>
            ✕ {{ parsedPreview.message }}
          </template>
        </div>

        <p v-if="loadError" class="err-line lp-mono">{{ t('status.errorPrefix') }}{{ loadError }}</p>

        <div class="modal-actions">
          <button type="button" class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
          <button
            type="button"
            class="lp-btn lp-btn-primary"
            :disabled="!loadJsonText.trim()"
            @click="applyLoadedDefinition"
          >
            🧾 {{ t('ticket.applyDefBtn') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ticket-modal {
  max-width: 740px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.title-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.modal-tabs,
.btn-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pane-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hint {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.sm-btn {
  padding: 5px 10px;
  font-size: 11px;
}

.hidden-file {
  display: none;
}

.code-area,
.prompt-out {
  font-size: 11.5px;
  line-height: 1.45;
}

.prompt-out {
  background: var(--lp-surface);
}

.preview-pill {
  font-size: 11.5px;
  font-weight: 700;
  padding: 7px 10px;
  border-radius: 4px;
  border: 1px solid var(--lp-border);
  background: var(--lp-surface);
}

.preview-pill.ok {
  color: var(--lp-success);
  border-color: var(--lp-success);
}

.preview-pill.err {
  color: var(--lp-error);
  border-color: var(--lp-error);
}

.err-line {
  margin: 0;
  font-size: 11.5px;
  font-weight: 700;
  color: var(--lp-error);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  border-top: 1px solid var(--lp-border);
  padding-top: 10px;
}
</style>
