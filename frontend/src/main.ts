// Vue 3 + Pinia application bootstrap importing canonical Light Cyberpunk Console tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from '@/App.vue';
import '@/styles/theme.css';
import '@/styles/motion.css';

const device = navigator as Navigator & { deviceMemory?: number };
// WebView may omit memory information. Only use the hints it actually exposes.
const limitedCpu = device.hardwareConcurrency > 0 && device.hardwareConcurrency <= 4;
const limitedMemory = device.deviceMemory !== undefined && device.deviceMemory <= 4;
if (limitedCpu || limitedMemory) {
  document.documentElement.dataset.motion = 'light';
}

const app = createApp(App);
app.use(createPinia());
app.mount('#app');
