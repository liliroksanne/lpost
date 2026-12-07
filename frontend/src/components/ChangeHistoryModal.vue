<!--
  Reversible Workspace Change History Drawer/Modal allowing users to inspect and undo edits, creates, deletes, renames, and moves per section.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { ChangeActionKind, ChangeSection } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const store = useWorkspaceStore();
const { t } = useI18n();

const filterSection = ref<'all' | ChangeSection>('all');
const busyId = ref<string | null>(null);

const filteredEntries = computed(() => {
  const all = store.activeProjectChangeHistory;
  if (filterSection.value === 'all') return all;
  return all.filter((e) => e.section === filterSection.value);
});

function formatTime(iso: string): string {
  try {
    return new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  } catch {
    return iso;
  }
}

function kindBadgeClass(kind: ChangeActionKind): string {
  switch (kind) {
    case 'create':
      return 'lp-badge-success';
    case 'delete':
      return 'lp-badge-error';
    case 'edit':
      return 'lp-badge-warning';
    default:
      return '';
  }
}

function kindLabel(kind: ChangeActionKind): string {
  return t(`history.kind.${kind}`);
}

function sectionLabel(sec: ChangeSection): string {
  return t(`history.section.${sec}`);
}

async function handleUndo(entryId: string): Promise<void> {
  busyId.value = entryId;
  try {
    await store.undoChangeById(entryId);
  } finally {
    busyId.value = null;
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="store.showChangeHistoryModal"
      class="lp-modal-backdrop"
      @click.self="store.showChangeHistoryModal = false"
    >
      <div class="lp-modal history-modal">
        <div class="hist-head">
          <div class="hist-title-group">
            <span class="lp-section-header">{{ t('history.title') }}</span>
            <span class="lp-badge">{{ store.undoableChangeCount }}</span>
          </div>
          <div class="hist-head-acts">
            <button
              v-if="store.activeProjectChangeHistory.length > 0"
              type="button"
              class="lp-btn sm-btn"
              @click="store.clearChangeHistory()"
            >
              {{ t('history.clearBtn') }}
            </button>
            <button
              type="button"
              class="lp-btn sm-btn"
              @click="store.showChangeHistoryModal = false"
            >
              ✕
            </button>
          </div>
        </div>

        <p class="hist-hint">{{ t('history.hint') }}</p>

        <div class="hist-filters">
          <button
            v-for="sec in (['all', 'apis', 'flows', 'stress', 'variants'] as const)"
            :key="sec"
            type="button"
            class="lp-btn sm-btn"
            :class="filterSection === sec ? 'lp-btn-primary' : ''"
            @click="filterSection = sec"
          >
            {{ sec === 'all' ? t('history.filterAll') : sectionLabel(sec) }}
          </button>
        </div>

        <div class="hist-list">
          <div v-if="filteredEntries.length === 0" class="hist-empty lp-mono">
            {{ t('history.empty') }}
          </div>

          <div
            v-for="item in filteredEntries"
            :key="item.id"
            class="hist-row lp-card-muted"
            :class="{ 'is-undone': item.undone }"
          >
            <div class="hist-meta">
              <div class="hist-badges">
                <span class="lp-badge" :class="kindBadgeClass(item.kind)">
                  {{ kindLabel(item.kind) }}
                </span>
                <span class="lp-badge">{{ sectionLabel(item.section) }}</span>
                <span class="hist-time lp-mono">{{ formatTime(item.timestamp) }}</span>
              </div>
              <div class="hist-summary lp-mono">{{ item.summary }}</div>
            </div>

            <div class="hist-action">
              <span v-if="item.undone" class="lp-badge lp-badge-success">
                ✓ {{ t('history.undoneTag') }}
              </span>
              <button
                v-else
                type="button"
                class="lp-btn lp-btn-primary sm-btn"
                :disabled="busyId === item.id"
                @click="handleUndo(item.id)"
              >
                ↶ {{ t('history.undoBtn') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.history-modal {
  max-width: 680px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hist-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.hist-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hist-head-acts {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sm-btn {
  padding: 4px 9px;
  font-size: 10.5px;
}

.hist-hint {
  margin: 0;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.hist-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.hist-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 55vh;
  overflow-y: auto;
  padding-right: 2px;
}

.hist-empty {
  padding: 20px 10px;
  text-align: center;
  font-size: 12px;
  color: var(--lp-text-muted);
}

.hist-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 10px;
}

.hist-row.is-undone {
  opacity: 0.6;
}

.hist-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  flex: 1;
}

.hist-badges {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
}

.hist-time {
  font-size: 10px;
  color: var(--lp-text-muted);
}

.hist-summary {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--lp-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hist-action {
  flex-shrink: 0;
}
</style>
