// Vue 3 + Pinia application bootstrap importing canonical Light Cyberpunk Console tokens.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from '@/App.vue';
import '@/styles/theme.css';

const app = createApp(App);
app.use(createPinia());
app.mount('#app');
