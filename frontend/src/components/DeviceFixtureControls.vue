<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from '@/services/i18nService';
import { syntheticDevice, validDeviceBodyPath, validDeviceVariable, type DevicePlatform } from '@/services/syntheticDevices';

const props = defineProps<{ multiple?: boolean; allowBodyPath?: boolean }>();
const emit = defineEmits<{
  generate: [variable: string, path: string, rows: ReturnType<typeof syntheticDevice>[]];
}>();
const { t } = useI18n();
const variable = ref('terminalSerialNumber');
const bodyPath = ref('');
const platform = ref<DevicePlatform>('mixed');
const count = ref(10);
const error = ref('');
let nextDeviceIndex = 0;

function generate(): void {
  const name = variable.value.trim();
  const path = props.allowBodyPath ? bodyPath.value.trim() : '';
  if (!validDeviceVariable(name) || (path && !validDeviceBodyPath(path))) {
    error.value = t('fixtures.invalidMapping');
    return;
  }
  error.value = '';
  const length = props.multiple ? Math.max(1, Math.min(100, Math.floor(Number(count.value) || 1))) : 1;
  emit('generate', name, path, Array.from({ length }, () => syntheticDevice(platform.value, nextDeviceIndex++)));
}
</script>

<template>
  <div class="fixture-controls">
    <label>
      <span class="lp-label">{{ t('fixtures.platform') }}</span>
      <select v-model="platform" class="lp-select">
        <option value="mixed">{{ t('fixtures.mixed') }}</option>
        <option value="android">Android</option>
        <option value="ios">iOS</option>
        <option value="pc">PC</option>
      </select>
    </label>
    <label>
      <span class="lp-label">{{ t('fixtures.serialVariable') }}</span>
      <input v-model="variable" class="lp-input" placeholder="terminalSerialNumber" />
    </label>
    <label v-if="allowBodyPath">
      <span class="lp-label">{{ t('fixtures.bodyPath') }}</span>
      <input v-model="bodyPath" class="lp-input" placeholder="dispositivo.serial" />
    </label>
    <label v-if="multiple">
      <span class="lp-label">{{ t('fixtures.count') }}</span>
      <input v-model.number="count" class="lp-input" type="number" min="1" max="100" />
    </label>
    <button type="button" class="lp-btn tiny-btn" @click="generate">
      {{ t(multiple ? 'fixtures.addDevices' : 'fixtures.useSerial') }}
    </button>
    <small v-if="error" class="lp-badge lp-badge-error" role="alert">{{ error }}</small>
  </div>
</template>

<style scoped>
.fixture-controls { display: grid; grid-template-columns: repeat(auto-fit, minmax(130px, 1fr)); gap: 7px; align-items: end; }
.fixture-controls .lp-btn { align-self: end; }
</style>
