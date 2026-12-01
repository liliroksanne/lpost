<!--
  Dedicated QA Automated Flow JSON Importer Modal supporting file upload (.lpost.flow.json) or direct paste with live validation preview and sample template.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { ImportMode } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';
import HelpTipButton from '@/components/HelpTipButton.vue';

const emit = defineEmits<{
  close: [];
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

const rawJson = ref('');
const importMode = ref<ImportMode>('upsert');
const fileName = ref('');
const busy = ref(false);
const errorText = ref('');

// parsedPreview validates the pasted/loaded lpost.flow JSON live before importing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
const parsedPreview = computed(() => {
  const txt = rawJson.value.trim();
  if (!txt) return null;
  try {
    const obj = JSON.parse(txt);
    if (obj?.kind !== 'lpost.flow') {
      return { valid: false, message: t('flows.importInvalidKind') };
    }
    const flow = obj.flow ?? {};
    const blocksCount = Array.isArray(flow.blocks) ? flow.blocks.length : 0;
    const embeddedCount = Array.isArray(obj.embeddedApis) ? obj.embeddedApis.length : 0;
    const batchCount = Array.isArray(flow.batchScenarios) ? flow.batchScenarios.length : 0;
    return {
      valid: true,
      name: String(flow.name || flow.id || 'Unnamed Flow'),
      blocksCount,
      embeddedCount,
      batchCount,
    };
  } catch (err) {
    return { valid: false, message: err instanceof Error ? err.message : String(err) };
  }
});

// handleFilePick loads a .json / .lpost.flow.json file selected from disk into the editor.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleFilePick(e: Event): Promise<void> {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  fileName.value = file.name;
  errorText.value = '';
  try {
    rawJson.value = await file.text();
    midiSound.play('click');
  } catch (err) {
    errorText.value = err instanceof Error ? err.message : String(err);
  }
}

// loadSampleFlow builds a ready-to-import lpost.flow v1 example referencing the active project's real APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function loadSampleFlow(): void {
  midiSound.play('click');
  const firstApi = store.apiSummaries[0];
  const secondApi = store.apiSummaries[1] ?? firstApi;
  const projId = store.activeProject?.id ?? 'mi-proyecto';
  const sample = {
    kind: 'lpost.flow',
    schemaVersion: 1,
    exportedAt: new Date().toISOString(),
    attribution: 'LPost by Liliana Roksanne Diaz Maldonado',
    flow: {
      id: 'flujo-qa-ejemplo',
      projectId: projId,
      name: 'Flujo QA Ejemplo',
      description: 'Secuencia QA de ejemplo con extracción de variable y validación IF/ELSE.',
      inputParams: [
        { name: 'monto', defaultValue: '150.00', description: 'Monto de prueba' },
      ],
      blocks: [
        {
          id: 'blk-1',
          type: 'api',
          label: firstApi ? firstApi.name : 'Paso 1: Petición Inicial',
          enabled: true,
          apiId: firstApi ? firstApi.id : 'mi-api-1',
          bodyOverrides: { amount: '{{monto}}' },
          extractors: [{ variableName: 'token', jsonPath: '$.data.token' }],
        },
        {
          id: 'cond-1',
          type: 'condition',
          label: 'Validar HTTP 200',
          enabled: true,
          condition: {
            leftOperand: 'status',
            operator: 'eq',
            rightValue: '200',
            onTrue: 'continue',
            onFalse: 'stop_fail',
          },
        },
        ...(secondApi
          ? [
              {
                id: 'blk-2',
                type: 'api',
                label: secondApi.name,
                enabled: true,
                apiId: secondApi.id,
                headerOverrides: { Authorization: 'Bearer {{token}}' },
                extractors: [],
              },
            ]
          : []),
      ],
      batchScenarios: [
        { name: 'Caso Base', variables: { monto: '100.00' }, enabled: true },
        { name: 'Caso Alto', variables: { monto: '999.50' }, enabled: true },
      ],
    },
    embeddedApis: [],
  };
  rawJson.value = JSON.stringify(sample, null, 2);
  errorText.value = '';
}

// submitImport imports the validated lpost.flow JSON directly into activeProject and selects it.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitImport(): Promise<void> {
  const txt = rawJson.value.trim();
  if (!txt) {
    errorText.value = t('flows.importEmptyError');
    return;
  }
  busy.value = true;
  errorText.value = '';
  try {
    const res = await store.importFlow(txt, importMode.value);
    midiSound.play('success');
    store.showInfo(
      t('flows.importSuccessTitle'),
      t('flows.importSuccessMsg', {
        name: res.flow.name,
        action: res.action,
        apis: res.upsertedApiCount,
      }),
    );
    emit('close');
  } catch (err) {
    midiSound.play('error');
    errorText.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="lp-modal-backdrop" @click.self="emit('close')">
    <div class="lp-modal flow-import-modal">
      <div class="modal-top">
        <div class="title-with-help">
          <span class="lp-section-header">{{ t('flows.importModalTitle') }}</span>
          <HelpTipButton title-key="flows.help.importJsonTitle" body-key="flows.help.importJsonBody" />
        </div>
        <button type="button" class="lp-btn sm-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
      </div>

      <p class="modal-desc">{{ t('flows.importModalDesc') }}</p>

      <div class="toolbar-row">
        <label class="lp-btn lp-btn-primary sm-btn file-label">
          📂 {{ t('flows.importPickFile') }}
          <input type="file" accept=".json,.lpost.flow.json" class="hidden-file" @change="handleFilePick" />
        </label>
        <button type="button" class="lp-btn sm-btn" @click="loadSampleFlow">
          ✨ {{ t('flows.importLoadSample') }}
        </button>
        <span v-if="fileName" class="lp-badge">{{ fileName }}</span>
      </div>

      <div>
        <label class="lp-label">{{ t('portability.importModeLabel') }}</label>
        <select v-model="importMode" class="lp-select">
          <option value="upsert">{{ t('portability.modeUpsert') }}</option>
          <option value="copy">{{ t('portability.modeCopy') }}</option>
        </select>
      </div>

      <div>
        <label class="lp-label">{{ t('flows.importJsonLabel') }}</label>
        <textarea
          v-model="rawJson"
          class="lp-textarea lp-mono json-area"
          rows="13"
          :placeholder="t('flows.importJsonPlaceholder')"
        />
      </div>

      <div v-if="parsedPreview" class="preview-pill lp-mono" :class="parsedPreview.valid ? 'ok' : 'err'">
        <template v-if="parsedPreview.valid">
          ✓ {{ parsedPreview.name }} · {{ parsedPreview.blocksCount }} bloque(s) ·
          {{ parsedPreview.batchCount }} escenario(s) · {{ parsedPreview.embeddedCount }} API(s) embebidas
        </template>
        <template v-else>
          ✕ {{ parsedPreview.message }}
        </template>
      </div>

      <p v-if="errorText" class="err-msg lp-mono">{{ t('status.errorPrefix') }}{{ errorText }}</p>

      <div class="modal-actions">
        <button type="button" class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
        <button
          type="button"
          class="lp-btn lp-btn-primary"
          :disabled="busy || !rawJson.trim()"
          @click="submitImport"
        >
          {{ busy ? t('status.loading') : t('flows.importConfirmBtn') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.flow-import-modal {
  max-width: 720px;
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

.toolbar-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.file-label {
  position: relative;
  overflow: hidden;
}

.hidden-file {
  display: none;
}

.sm-btn {
  padding: 5px 10px;
  font-size: 11px;
}

.json-area {
  font-size: 11.5px;
  line-height: 1.45;
  resize: vertical;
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

.err-msg {
  margin: 0;
  font-size: 11.5px;
  color: var(--lp-error);
  font-weight: 700;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  border-top: 1px solid var(--lp-border);
  padding-top: 10px;
}
</style>
