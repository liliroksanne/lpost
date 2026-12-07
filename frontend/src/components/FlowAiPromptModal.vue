<!--
  AI Agent Prompt Generator specifically for QA Automated Flows: packages real project ID, Base URL, selected API catalog, and exact lpost.flow v1 schema instructions so any AI Agent outputs an import-ready .lpost.flow.json file.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { filterApis } from '@/services/apiSearch';
import { computed, onMounted, ref } from 'vue';
import type { APIDefinition } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { wailsBridge } from '@/services/wailsBridge';
import { midiSound } from '@/services/midiSoundService';
import HelpTipButton from '@/components/HelpTipButton.vue';

const emit = defineEmits<{
  close: [];
}>();

const store = useWorkspaceStore();
const { t } = useI18n();
const apiSearch = ref('');
const matchingApis = computed(() => filterApis(availableApis.value, apiSearch.value,
  (id) => store.getVariantById(id)?.name ?? id));

const selectedApiIds = ref<string[]>([]);
const scenarioGoal = ref('');
const targetFileName = ref('');
const includeBatch = ref(true);
const generatedPrompt = ref('');
const generating = ref(false);
const copied = ref(false);

const availableApis = computed(() =>
  store.activeVariantId ? store.filteredApiSummaries : store.apiSummaries,
);

const allSelected = computed(
  () => availableApis.value.length > 0 && selectedApiIds.value.length === availableApis.value.length,
);

// toggleSelectAll switches all visible (variant-scoped) project APIs in or out of the AI Agent context.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleSelectAll(): void {
  if (allSelected.value) {
    selectedApiIds.value = [];
  } else {
    selectedApiIds.value = availableApis.value.map((a) => a.id);
  }
}

// buildPrompt hydrates the selected project APIs and compiles an exact AI Agent prompt with project ID, routes, schema, and output file instructions.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function buildPrompt(): Promise<void> {
  if (!store.activeProject) return;
  generating.value = true;
  midiSound.play('click');
  try {
    const proj = store.activeProject;
    const loadedApis: APIDefinition[] = [];
    for (const id of selectedApiIds.value) {
      try {
        const def = await wailsBridge.getAPI(proj.id, id);
        loadedApis.push(def);
      } catch {
        // Skip API if unreadable.
      }
    }

    const outFile = targetFileName.value.trim() || `${proj.id}-qa-flow.lpost.flow.json`;
    const envsText =
      proj.environments.length > 0
        ? proj.environments.map((e) => `  - ${e.name} (id: "${e.id}"): ${e.baseUrl}`).join('\n')
        : '  - (Sin ambientes guardados)';

    const apisCatalog =
      loadedApis.length > 0
        ? loadedApis
            .map((a) => {
              const fields = (a.schema ?? [])
                .map((f) => `${f.path}:${f.type}${f.required ? '*' : ''}`)
                .join(', ');
              const bodyPreview = (a.rawBody || '').trim().slice(0, 500);
              return [
                `- apiId: "${a.id}"`,
                `  name: "${a.name}"`,
                `  folder: "${a.folder || 'ROOT'}"`,
                `  method: "${a.method}"`,
                `  path: "${a.path}"`,
                fields ? `  schemaFields: [${fields}]` : '',
                bodyPreview ? `  sampleBody: ${bodyPreview}` : '',
              ]
                .filter(Boolean)
                .join('\n');
            })
            .join('\n\n')
        : '(No se seleccionaron APIs existentes; si necesitas endpoints nuevos, inclúyelos dentro de "embeddedApis".)';

    const goal =
      scenarioGoal.value.trim() ||
      'Crear un flujo QA automatizado de extremo a extremo encadenando las APIs del proyecto, extrayendo variables clave de las respuestas, validando códigos HTTP/campos con bloques IF/ELSE y agregando escenarios de prueba.';

    generatedPrompt.value = [
      '# INSTRUCCIONES PARA AGENTE IA — GENERADOR DE FLUJO AUTOMATIZADO QA (LPost `lpost.flow` v1)',
      '',
      'Actúa como un Ingeniero QA Automation Senior experto en **LPost**.',
      'Tu tarea es generar un archivo JSON válido con contrato **`lpost.flow` v1** listo para importarse directamente en **LPost → FLUJO AUTOMATIZADO QA → IMPORTAR JSON QA**.',
      '',
      '## 1. OBJETIVO DEL FLUJO QA SOLICITADO',
      goal,
      '',
      '## 2. CONTEXTO REAL DEL PROYECTO EN LPOST (RESPETAR IDs Y RUTAS EXACTAS)',
      `- projectId: "${proj.id}"`,
      `- projectName: "${proj.name}"`,
      `- activeBaseUrl: "${store.effectiveBaseUrl || '(sin configurar)'}"`,
      '- Ambientes registrados:',
      envsText,
      '',
      '## 3. CATÁLOGO DE APIS EXISTENTES EN ESTE PROYECTO (USAR ESTOS `apiId` EXACTOS)',
      apisCatalog,
      '',
      '## 4. REGLAS ESTRICTAS DEL ARCHIVO A GENERAR',
      `1. **Archivo de salida recomendado**: guarda el resultado como \`${outFile}\` en la carpeta del proyecto (o devuelve ÚNICAMENTE el JSON válido listo para copiar/pegar en LPost).`,
      '2. **Ubicación de importación en LPost**: el usuario cargará este archivo en **LPost → Pestaña del proyecto `' + proj.name + '` → `FLUJO AUTOMATIZADO QA` → botón `📥 IMPORTAR JSON QA`**.',
      '3. **Reutilización de APIs**: en cada bloque `"type": "api"`, usa el **`apiId` exacto** de la sección 3 cuando la API ya exista. Solo agrega definiciones en `"embeddedApis"` si necesitas crear una API nueva que no existe en el catálogo.',
      '4. **Variables dinámicas**: usa sintaxis `{{nombreVariable}}` en `bodyOverrides`, `headerOverrides`, `queryOverrides` y condiciones.',
      '5. **Extractores JSONPath**: extrae valores de respuestas con rutas como `$.data.token` o `$.id` dentro de `extractors: [{ "variableName": "token", "jsonPath": "$.data.token" }]`.',
      '6. **Bloques condicionales IF/ELSE**:',
      '   - `leftOperand`: `"status"` (código HTTP del paso anterior), `"{{variable}}"` o `"$.ruta.json"` de la respuesta anterior.',
      '   - `operator`: `"eq"` | `"neq"` | `"contains"` | `"not_empty"` | `"empty"` | `"gt"` | `"lt"`.',
      '   - `onTrue` / `onFalse`: `"continue"` | `"stop_success"` | `"stop_fail"` | `"jump:<blockId>"`.',
      includeBatch.value
        ? '7. **Escenarios por Lote (`batchScenarios`)**: incluye al menos 3 escenarios realistas (caso feliz, caso límite y caso negativo) usando los nombres de `inputParams`.'
        : '7. **Escenarios por Lote (`batchScenarios`)**: deja `"batchScenarios": []`.',
      '',
      '## 5. ESQUEMA JSON EXACTO (`lpost.flow` v1)',
      '```json',
      JSON.stringify(
        {
          kind: 'lpost.flow',
          schemaVersion: 1,
          exportedAt: new Date().toISOString(),
          attribution: 'LPost by Liliana Roksanne Diaz Maldonado',
          flow: {
            id: 'mi-flujo-qa',
            projectId: proj.id,
            variant: store.activeVariant?.id || '',
            name: store.activeVariant ? `Flujo QA ${store.activeVariant.name}` : 'Nombre Claro del Flujo QA',
            description: store.activeVariant?.notes
              ? `Variante ${store.activeVariant.name} — ${store.activeVariant.notes.slice(0, 140)}`
              : 'Descripción breve del objetivo QA',
            inputParams: [
              { name: 'variableEntrada', defaultValue: 'valorInicial', description: 'Para qué sirve' },
            ],
            blocks: [
              {
                id: 'blk-1',
                type: 'api',
                label: 'Paso 1: Llamada API',
                enabled: true,
                apiId: loadedApis[0]?.id || 'api-id-del-proyecto',
                bodyOverrides: { campo: '{{variableEntrada}}' },
                headerOverrides: {},
                queryOverrides: {},
                extractors: [{ variableName: 'token', jsonPath: '$.data.token' }],
              },
              {
                id: 'cond-1',
                type: 'condition',
                label: 'Verificar HTTP 200',
                enabled: true,
                condition: {
                  leftOperand: 'status',
                  operator: 'eq',
                  rightValue: '200',
                  onTrue: 'continue',
                  onFalse: 'stop_fail',
                },
              },
            ],
            batchScenarios: includeBatch.value
              ? [{ name: 'Caso 1 - Exitoso', variables: { variableEntrada: 'valor1' }, enabled: true }]
              : [],
          },
          embeddedApis: [],
        },
        null,
        2,
      ),
      '```',
      '',
      'Genera ahora el archivo JSON completo sin comentarios dentro del JSON y validando que todos los `apiId` y `jump:<blockId>` existan.',
    ].join('\n');

    midiSound.play('success');
  } finally {
    generating.value = false;
  }
}

// copyPrompt copies the generated AI Agent prompt to the clipboard.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function copyPrompt(): Promise<void> {
  if (!generatedPrompt.value) return;
  await navigator.clipboard.writeText(generatedPrompt.value);
  midiSound.play('save');
  copied.value = true;
  setTimeout(() => {
    copied.value = false;
  }, 1600);
}

// downloadPrompt exports the generated AI Agent prompt as a portable Markdown file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function downloadPrompt(): void {
  if (!generatedPrompt.value) return;
  const projId = store.activeProject?.id || 'lpost';
  const blob = new Blob([generatedPrompt.value], { type: 'text/markdown;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `prompt-ia-flujo-qa-${projId}.md`;
  a.click();
  URL.revokeObjectURL(url);
  midiSound.play('save');
}

onMounted(() => {
  selectedApiIds.value = availableApis.value.map((a) => a.id);
  const projId = store.activeProject?.id || 'proyecto';
  const varSlug = store.activeVariant?.id ? `-${store.activeVariant.id}` : '';
  targetFileName.value = `${projId}${varSlug}-qa-flow.lpost.flow.json`;
});
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="emit('close')">
    <div class="lp-modal ai-prompt-modal">
      <div class="modal-top">
        <div class="title-with-help">
          <span class="lp-section-header">{{ t('flows.aiPromptTitle') }}</span>
          <HelpTipButton title-key="flows.help.aiPromptTitle" body-key="flows.help.aiPromptBody" />
        </div>
        <button type="button" class="lp-btn sm-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
      </div>

      <p class="modal-desc">{{ t('flows.aiPromptDesc') }}</p>

      <div class="field-group">
        <label class="lp-label">{{ t('flows.aiPromptGoalLabel') }}</label>
        <textarea
          v-model="scenarioGoal"
          class="lp-textarea"
          rows="3"
          :placeholder="t('flows.aiPromptGoalPlaceholder')"
        />
      </div>

      <div class="two-col">
        <div>
          <label class="lp-label">{{ t('flows.aiPromptFileLabel') }}</label>
          <input v-model="targetFileName" class="lp-input lp-mono" />
        </div>
        <label class="check-box lp-mono">
          <input v-model="includeBatch" type="checkbox" />
          <span>{{ t('flows.aiPromptIncludeBatch') }}</span>
        </label>
      </div>

      <div class="api-picker lp-card-muted">
        <div class="picker-top">
          <span class="lp-label">{{ t('flows.aiPromptApisLabel') }} ({{ selectedApiIds.length }}/{{ availableApis.length }})</span>
          <button type="button" class="lp-btn sm-btn" @click="toggleSelectAll">
            {{ allSelected ? t('flows.aiPromptClearAll') : t('dbPrompt.selectAll') }}
          </button>
        </div>
        <input v-model="apiSearch" type="search" class="lp-input api-search"
          :aria-label="t('apiSearch.placeholder')" :placeholder="t('apiSearch.placeholder')" />
        <div class="api-chips">
          <span v-if="apiSearch.trim() && !matchingApis.length" class="lp-mono" role="status">{{ t('apiSearch.empty') }}</span>
          <label v-for="api in matchingApis" :key="api.id" class="api-chip lp-mono">
            <input v-model="selectedApiIds" type="checkbox" :value="api.id" />
            <span>[{{ api.method }}] {{ api.name }}</span>
          </label>
          <span v-if="availableApis.length === 0" class="muted lp-mono">
            {{ t('sidebar.empty') }}
          </span>
        </div>
      </div>

      <div class="gen-row">
        <button
          type="button"
          class="lp-btn lp-btn-primary"
          :disabled="generating"
          @click="buildPrompt"
        >
          🤖 {{ generating ? t('status.loading') : t('flows.aiPromptGenerateBtn') }}
        </button>
        <button
          v-if="generatedPrompt"
          type="button"
          class="lp-btn"
          @click="copyPrompt"
        >
          📋 {{ copied ? t('portability.copied') : t('flows.aiPromptCopyBtn') }}
        </button>
        <button
          v-if="generatedPrompt"
          type="button"
          class="lp-btn"
          @click="downloadPrompt"
        >
          💾 {{ t('flows.aiPromptDownloadBtn') }}
        </button>
      </div>

      <textarea
        v-if="generatedPrompt"
        :value="generatedPrompt"
        readonly
        class="lp-textarea lp-mono output-area"
        rows="11"
      />
    </div>
  </div>
</template>

<style scoped>
.ai-prompt-modal {
  max-width: 780px;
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

.title-with-help {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.modal-desc {
  margin: 0;
  font-size: 12.5px;
  color: var(--lp-text-muted);
}

.field-group {
  display: flex;
  flex-direction: column;
}

.two-col {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 12px;
  align-items: end;
}

@media (max-width: 640px) {
  .two-col {
    grid-template-columns: 1fr;
  }
}

.check-box {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--lp-text);
  padding-bottom: 8px;
  cursor: pointer;
}

.api-picker {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.picker-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.api-search {
  margin: 6px 0;
}

.api-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 110px;
  overflow-y: auto;
}

.api-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  font-size: 11px;
  border: 1px solid var(--lp-border);
  border-radius: 4px;
  background: var(--lp-surface-elevated);
  cursor: pointer;
}

.muted {
  font-size: 11px;
  color: var(--lp-text-muted);
}

.gen-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.sm-btn {
  padding: 5px 9px;
  font-size: 11px;
}

.output-area {
  font-size: 11px;
  line-height: 1.45;
  background: var(--lp-surface);
}
</style>
