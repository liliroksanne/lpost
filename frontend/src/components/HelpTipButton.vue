<!--
  Compact Contextual '?' Help Button that opens an informative pop-up with explanation and concrete usage example.
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';

const props = defineProps<{
  titleKey: string;
  bodyKey: string;
}>();

const store = useWorkspaceStore();
const { t } = useI18n();

// openHelp surfaces the localized concept explanation and concrete example in LPost's modal dialog.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openHelp(): void {
  midiSound.play('click');
  store.showInfo(t(props.titleKey), t(props.bodyKey));
}
</script>

<template>
  <button
    type="button"
    class="help-tip-btn lp-mono"
    :title="t(props.titleKey)"
    :aria-label="t(props.titleKey)"
    @click.stop="openHelp"
  >
    ?
  </button>
</template>

<style scoped>
.help-tip-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  min-width: 18px;
  padding: 0;
  border-radius: 50%;
  border: 1px solid var(--lp-accent-muted);
  background: var(--lp-surface-elevated);
  color: var(--lp-accent-muted);
  font-size: 11px;
  font-weight: 800;
  line-height: 1;
  cursor: pointer;
  flex-shrink: 0;
  transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
}

.help-tip-btn:hover {
  background: var(--lp-accent);
  border-color: var(--lp-accent);
  color: #FFFFFF;
}
</style>
