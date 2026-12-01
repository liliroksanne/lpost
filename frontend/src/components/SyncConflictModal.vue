<!--
  Cloud Sync Conflict Resolution Modal displayed ONLY when both local SQLite and Cloud Drive (e.g. Android/another PC) diverged on the same project.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { reactive, watch } from 'vue';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const store = useWorkspaceStore();
const { t } = useI18n();

const choices = reactive<Record<string, 'local' | 'remote'>>({});

// syncDefaults initializes every newly detected conflict to "remote" (download cloud) safely until user picks.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
watch(
  () => store.pendingSyncConflicts,
  (list) => {
    for (const key of Object.keys(choices)) {
      delete choices[key];
    }
    for (const item of list) {
      choices[item.projectId] = 'remote';
    }
  },
  { immediate: true },
);

// setAllChoices sets every conflicting project to either "remote" (download) or "local" (upload).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function setAllChoices(mode: 'local' | 'remote'): void {
  midiSound.play('click');
  for (const item of store.pendingSyncConflicts) {
    choices[item.projectId] = mode;
  }
}

// reasonLabel translates backend conflict reason keys to concise user-readable badges.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function reasonLabel(reason: string): string {
  switch (reason) {
    case 'local_modified_remote_deleted':
      return t('syncConflict.reasonRemoteDeleted');
    case 'remote_modified_local_deleted':
      return t('syncConflict.reasonLocalDeleted');
    default:
      return t('syncConflict.reasonBothModified');
  }
}

// applyResolution executes the user's explicit cloud vs local choices and refreshes workspace state.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function applyResolution(): Promise<void> {
  midiSound.play('send');
  try {
    const payload: Record<string, 'local' | 'remote' | 'skip'> = {};
    for (const item of store.pendingSyncConflicts) {
      payload[item.projectId] = choices[item.projectId] ?? 'remote';
    }
    const res = await store.resolveSyncConflicts(payload);
    midiSound.play('success');
    store.showInfo(t('syncConflict.resolvedTitle'), res.message);
  } catch (err) {
    midiSound.play('error');
    store.showError(t('dialog.errorTitle'), err instanceof Error ? err.message : String(err));
  }
}
</script>

<template>
  <div v-if="store.pendingSyncConflicts.length > 0" class="lp-modal-backdrop conflict-backdrop">
    <div class="lp-modal conflict-modal" role="dialog" aria-modal="true">
      <div class="conflict-top">
        <span class="lp-section-header">{{ t('syncConflict.title') }}</span>
        <span class="lp-badge lp-badge-warning">
          {{ t('syncConflict.countBadge', { count: store.pendingSyncConflicts.length }) }}
        </span>
      </div>

      <p class="conflict-intro">{{ t('syncConflict.description') }}</p>

      <div class="bulk-bar">
        <button type="button" class="lp-btn sm-btn" @click="setAllChoices('remote')">
          ⬇ {{ t('syncConflict.allRemoteBtn') }}
        </button>
        <button type="button" class="lp-btn sm-btn" @click="setAllChoices('local')">
          ⬆ {{ t('syncConflict.allLocalBtn') }}
        </button>
      </div>

      <div class="conflict-list">
        <div
          v-for="item in store.pendingSyncConflicts"
          :key="item.projectId"
          class="conflict-row lp-card-muted"
        >
          <div class="conflict-meta">
            <div class="proj-head">
              <strong class="lp-mono">{{ item.projectName }}</strong>
              <span class="lp-badge lp-badge-warning">{{ reasonLabel(item.reason) }}</span>
            </div>
            <div class="timestamps lp-mono">
              <span>💻 {{ t('syncConflict.localTime') }}: {{ item.localUpdatedAt || '-' }}</span>
              <span>☁️ {{ t('syncConflict.remoteTime') }}: {{ item.remoteUpdatedAt || '-' }}</span>
            </div>
          </div>

          <div class="choice-pair">
            <button
              type="button"
              class="lp-btn sm-btn"
              :class="choices[item.projectId] === 'remote' ? 'lp-btn-primary' : ''"
              @click="choices[item.projectId] = 'remote'; midiSound.play('click')"
            >
              ⬇ {{ t('syncConflict.useRemote') }}
            </button>
            <button
              type="button"
              class="lp-btn sm-btn"
              :class="choices[item.projectId] === 'local' ? 'lp-btn-primary' : ''"
              @click="choices[item.projectId] = 'local'; midiSound.play('click')"
            >
              ⬆ {{ t('syncConflict.useLocal') }}
            </button>
          </div>
        </div>
      </div>

      <div class="conflict-actions">
        <button type="button" class="lp-btn" :disabled="store.syncingDrive" @click="store.dismissSyncConflicts()">
          {{ t('tabs.cancel') }}
        </button>
        <button
          type="button"
          class="lp-btn lp-btn-primary"
          :disabled="store.syncingDrive"
          @click="applyResolution"
        >
          {{ store.syncingDrive ? t('drive.syncing') : t('syncConflict.applyBtn') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.conflict-backdrop {
  z-index: 190;
}

.conflict-modal {
  max-width: 680px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.conflict-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.conflict-intro {
  margin: 0;
  font-size: 13px;
  color: var(--lp-text);
  line-height: 1.5;
}

.bulk-bar {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.conflict-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 320px;
  overflow-y: auto;
}

.conflict-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  border-left: 3px solid var(--lp-warning);
}

.proj-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.timestamps {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 4px;
  font-size: 11px;
  color: var(--lp-text-muted);
}

.choice-pair {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.sm-btn {
  padding: 5px 10px;
  font-size: 11px;
}

.conflict-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  border-top: 1px solid var(--lp-border);
  padding-top: 10px;
}
</style>
