<!--
  Global Light Cyberpunk Console Alert & Confirmation Pop-Up Modal for form validation, runtime errors, and delete confirmations.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';

const store = useWorkspaceStore();
const { t } = useI18n();
</script>

<template>
  <div
    v-if="store.dialog.open"
    class="lp-modal-backdrop dialog-backdrop"
    @click.self="store.resolveDialog(false)"
  >
    <div class="lp-modal dialog-box" :class="'kind-' + store.dialog.kind">
      <div class="dialog-header">
        <span class="lp-section-header">
          {{ store.dialog.title }}
        </span>
        <span
          class="lp-badge"
          :class="
            store.dialog.kind === 'error'
              ? 'lp-badge-error'
              : store.dialog.kind === 'confirm'
                ? 'lp-badge-warning'
                : 'lp-badge-success'
          "
        >
          {{
            store.dialog.kind === 'error'
              ? t('dialog.badgeError')
              : store.dialog.kind === 'confirm'
                ? t('dialog.badgeConfirm')
                : t('dialog.badgeInfo')
          }}
        </span>
      </div>

      <p class="dialog-msg lp-mono">{{ store.dialog.message }}</p>

      <div class="dialog-actions">
        <button
          v-if="store.dialog.kind === 'confirm'"
          class="lp-btn"
          @click="store.resolveDialog(false)"
        >
          {{ store.dialog.cancelLabel || t('tabs.cancel') }}
        </button>
        <button
          class="lp-btn"
          :class="store.dialog.kind === 'confirm' ? 'lp-btn-danger' : 'lp-btn-primary'"
          @click="store.resolveDialog(true)"
        >
          {{ store.dialog.confirmLabel || t('dialog.ok') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dialog-backdrop {
  z-index: 250;
}

.dialog-box {
  max-width: 480px;
}

.dialog-box.kind-error {
  border-color: var(--lp-error);
}

.dialog-box.kind-confirm {
  border-color: var(--lp-warning);
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}

.dialog-msg {
  margin: 0 0 18px 0;
  font-size: 12.5px;
  white-space: pre-wrap;
  color: var(--lp-text);
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  padding: 12px;
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
