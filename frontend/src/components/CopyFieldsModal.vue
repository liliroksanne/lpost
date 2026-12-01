<!--
  Modal to send one or more JSON Schema field definitions (including Advanced RRN/random/enum rules) to another API in the active project.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { SchemaFieldDef } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const props = defineProps<{
  fields: SchemaFieldDef[];
}>();

const emit = defineEmits<{
  (e: 'close'): void;
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

const otherApis = computed(() =>
  store.apiSummaries.filter((a) => a.id !== store.activeApi?.id),
);

const targetApiId = ref(otherApis.value[0]?.id ?? '');
const selectedPaths = ref<string[]>(props.fields.map((f) => f.path).filter(Boolean));

// togglePath toggles selection for one schema field path.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function togglePath(path: string): void {
  const idx = selectedPaths.value.indexOf(path);
  if (idx >= 0) {
    selectedPaths.value.splice(idx, 1);
  } else {
    selectedPaths.value.push(path);
  }
}

// handleCopy sends selected schema fields (with all advanced settings) to targetApiId.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function handleCopy(): Promise<void> {
  if (!targetApiId.value || selectedPaths.value.length === 0) return;
  const chosen = props.fields.filter((f) => selectedPaths.value.includes(f.path));
  const updated = await store.copySchemaFieldsToTarget(targetApiId.value, chosen);
  if (updated) {
    store.showInfo(
      t('copyFields.title'),
      t('copyFields.success', { count: chosen.length, target: updated.name }),
    );
    emit('close');
  }
}
</script>

<template>
  <div class="lp-modal-backdrop copy-backdrop" @click.self="emit('close')">
    <div class="lp-modal copy-modal">
      <div class="modal-top">
        <span class="lp-section-header">{{ t('copyFields.title') }}</span>
        <button class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
      </div>

      <p v-if="otherApis.length === 0" class="empty-msg lp-mono">
        {{ t('copyFields.noOtherApis') }}
      </p>

      <div v-else class="form-stack">
        <div>
          <label class="lp-label">{{ t('copyFields.targetApiLabel') }}</label>
          <select v-model="targetApiId" class="lp-select">
            <option v-for="api in otherApis" :key="api.id" :value="api.id">
              [{{ api.method }}] {{ api.name }} ({{ api.path }})
            </option>
          </select>
        </div>

        <div class="fields-box lp-card-muted">
          <label class="lp-label">{{ t('copyFields.fieldsLabel') }}</label>
          <div class="fields-list">
            <label v-for="f in fields" :key="f.path" class="field-item lp-mono">
              <input
                type="checkbox"
                :checked="selectedPaths.includes(f.path)"
                @change="togglePath(f.path)"
              />
              <span>{{ f.path }}</span>
              <span class="lp-badge">{{ f.type }}</span>
              <span v-if="f.advanced?.mode && f.advanced.mode !== 'none'" class="lp-badge lp-badge-success">
                {{ f.advanced.mode }}
              </span>
            </label>
          </div>
        </div>

        <div class="modal-actions">
          <button class="lp-btn" @click="emit('close')">{{ t('tabs.cancel') }}</button>
          <button
            class="lp-btn lp-btn-primary"
            :disabled="!targetApiId || selectedPaths.length === 0"
            @click="handleCopy"
          >
            {{ t('copyFields.confirm') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.copy-backdrop {
  z-index: 220;
}

.copy-modal {
  max-width: 520px;
}

.modal-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.form-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.fields-box {
  padding: 10px;
}

.fields-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 220px;
  overflow-y: auto;
}

.field-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.empty-msg {
  font-size: 12px;
  color: var(--lp-text-muted);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
