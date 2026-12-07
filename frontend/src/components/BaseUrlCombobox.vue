<!--
  User-Defined Environments & Base URL Combobox backed directly by SQLite (create, rename, edit URL, switch, delete).
  Owner: Liliana Roksanne Diaz Maldonado
  Modified: 2026-12-01
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { AuthConfig, ProjectEnvironment } from '@/models/workspace';
import { useWorkspaceStore } from '@/controllers/workspaceStore';
import { useI18n } from '@/services/i18nService';
import { midiSound } from '@/services/midiSoundService';
import { wailsBridge } from '@/services/wailsBridge';

const store = useWorkspaceStore();
const { t } = useI18n();

const urlInput = ref('');
const showEditor = ref(false);
const showGlobalAuth = ref(false);
const showEnvPills = ref(false);
const editingEnvId = ref<string | null>(null);
const formEnvName = ref('');
const formEnvUrl = ref('');
const globalAuthDraft = ref<AuthConfig>({ type: 'none' });
const globalAuthSavedFlash = ref(false);
const globalCacheCleared = ref(false);

async function clearGlobalAuthCache(): Promise<void> {
  await wailsBridge.clearAuthTokenCache();
  midiSound.play('click');
  globalCacheCleared.value = true;
  setTimeout(() => {
    globalCacheCleared.value = false;
  }, 1600);
}

const hasGlobalAuth = computed(() => {
  const kind = (store.activeProject?.globalAuth?.type || 'none').toLowerCase();
  return kind !== '' && kind !== 'none';
});
const activeGlobalAuthLabel = computed(() => (store.activeProject?.globalAuth?.type || 'none').toUpperCase());

const hasEnvs = computed(() => (store.activeProject?.environments.length ?? 0) > 0);
const activeEnvObj = computed(() =>
  store.activeProject?.environments.find((e) => e.id === store.activeProject?.activeEnvId) ??
  store.activeProject?.environments[0] ??
  null,
);

// isValidHttpUrl ensures Base URLs begin with http:// or https://.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function isValidHttpUrl(raw: string): boolean {
  return /^https?:\/\/.+/i.test(raw.trim());
}

watch(
  () => store.effectiveBaseUrl,
  (val) => {
    urlInput.value = val;
  },
  { immediate: true },
);

watch(
  () => store.activeProject?.id,
  () => {
    editingEnvId.value = null;
    showGlobalAuth.value = false;
    globalAuthDraft.value = {
      type: 'none',
      ...(store.activeProject?.globalAuth ?? {}),
    };
    // Open the add-environment form automatically when a project has no saved SQLite environments yet.
    showEditor.value = !hasEnvs.value;
    if (!hasEnvs.value) {
      formEnvName.value = '';
      formEnvUrl.value = '';
    }
  },
  { immediate: true },
);

// toggleGlobalAuthPanel opens or closes the project-wide API authentication drawer.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function toggleGlobalAuthPanel(): void {
  midiSound.play('click');
  if (!showGlobalAuth.value) {
    globalAuthDraft.value = {
      type: 'none',
      ...(store.activeProject?.globalAuth ?? {}),
    };
  }
  showGlobalAuth.value = !showGlobalAuth.value;
}

// saveGlobalAuth persists project-wide authentication settings for all APIs in activeProject.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function saveGlobalAuth(): Promise<void> {
  await store.saveProjectGlobalAuth({ ...globalAuthDraft.value });
  globalAuthSavedFlash.value = true;
  setTimeout(() => {
    globalAuthSavedFlash.value = false;
  }, 1600);
}

// onSelectEnvironment switches directly to a saved SQLite environment and clears any temp override.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function onSelectEnvironment(event: Event): Promise<void> {
  const select = event.target as HTMLSelectElement;
  await store.selectBaseUrl(select.value, '');
}

// applyInlineUrl validates and sets a temporary inline Base URL override without mutating saved SQLite profiles.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function applyInlineUrl(): Promise<void> {
  if (!store.activeProject) return;
  const typed = urlInput.value.trim();
  if (!isValidHttpUrl(typed)) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingTempUrl'));
    return;
  }
  const activeProfile = store.activeProject.environments.find(
    (e) => e.id === store.activeProject?.activeEnvId,
  );
  if (activeProfile && activeProfile.baseUrl === typed) {
    await store.selectBaseUrl(activeProfile.id, '');
    return;
  }
  await store.selectBaseUrl(store.activeProject.activeEnvId, typed);
}

// clearOverride reverts to the active saved SQLite environment's Base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function clearOverride(): Promise<void> {
  if (!store.activeProject) return;
  await store.selectBaseUrl(store.activeProject.activeEnvId, '');
}

// openCreateForm opens the SQLite environment creator pre-filled with any typed custom URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openCreateForm(): void {
  editingEnvId.value = null;
  formEnvName.value = '';
  formEnvUrl.value = store.activeProject?.customBaseUrl || '';
  showEditor.value = true;
}

// openEditForm loads an existing SQLite environment into the inline editor so the user can change its name or Base URL.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function openEditForm(env: ProjectEnvironment): void {
  editingEnvId.value = env.id;
  formEnvName.value = env.name;
  formEnvUrl.value = env.baseUrl;
  showEditor.value = true;
}

// submitEnvironment validates required fields, shows a clear pop-up if incomplete, and saves directly into SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function submitEnvironment(): Promise<void> {
  const name = formEnvName.value.trim();
  const baseUrl = formEnvUrl.value.trim();
  if (!name || !baseUrl) {
    store.showError(t('dialog.validationTitle'), t('dialog.missingEnvFields'));
    return;
  }
  if (!isValidHttpUrl(baseUrl)) {
    store.showError(t('dialog.validationTitle'), t('dialog.invalidBaseUrl'));
    return;
  }
  try {
    if (editingEnvId.value) {
      await store.renameEnvironment(editingEnvId.value, name, baseUrl);
    } else {
      await store.saveEnvironment(name, baseUrl, true);
    }
    editingEnvId.value = null;
    formEnvName.value = '';
    formEnvUrl.value = '';
    showEditor.value = false;
  } catch {
    // Error pop-up is surfaced through store.
  }
}

// confirmDeleteEnvironment asks for user confirmation before deleting an environment from SQLite.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
async function confirmDeleteEnvironment(env: ProjectEnvironment): Promise<void> {
  const ok = await store.askConfirm(
    t('dialog.confirmDeleteTitle'),
    t('dialog.confirmDeleteEnv', { name: env.name, url: env.baseUrl }),
    t('dialog.deleteConfirmBtn'),
  );
  if (ok) {
    await store.removeEnvironment(env.id);
  }
}

// cancelEditor closes the environment form.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function cancelEditor(): void {
  editingEnvId.value = null;
  showEditor.value = false;
}
</script>

<template>
  <section v-if="store.activeProject" class="baseurl-bar lp-card">
    <div v-if="hasEnvs" class="combobox-row">
      <select
        class="lp-select env-select"
        :value="store.activeProject.activeEnvId"
        @change="onSelectEnvironment"
      >
        <option v-for="env in store.activeProject.environments" :key="env.id" :value="env.id">
          {{ env.name }}
        </option>
      </select>

      <input
        v-model="urlInput"
        class="lp-input url-input"
        :placeholder="t('baseUrl.customPlaceholder')"
        @keyup.enter="applyInlineUrl"
      />

      <button class="lp-btn mini-btn" @click="applyInlineUrl">
        {{ t('baseUrl.applyOverride') }}
      </button>

      <button v-if="store.activeProject.customBaseUrl" class="lp-btn mini-btn" @click="clearOverride">
        {{ t('baseUrl.clearOverride') }}
      </button>

      <button
        v-if="activeEnvObj"
        class="lp-btn mini-btn"
        :title="t('baseUrl.editEnv')"
        @click="openEditForm(activeEnvObj)"
      >
        ✎
      </button>

      <button
        class="lp-btn mini-btn"
        :class="showEnvPills ? 'lp-btn-selected' : ''"
        @click="showEnvPills = !showEnvPills"
      >
        {{ showEnvPills ? '▴' : '▾' }} {{ t('baseUrl.manageEnvs', { count: store.activeProject.environments.length }) }}
      </button>

      <button class="lp-btn lp-btn-primary mini-btn" @click="openCreateForm">
        {{ t('baseUrl.addEnv') }}
      </button>

      <button
        class="lp-btn mini-btn"
        :class="hasGlobalAuth || showGlobalAuth ? 'lp-btn-selected' : 'lp-btn-primary'"
        @click="toggleGlobalAuthPanel"
      >
        🔐 {{ hasGlobalAuth ? t('globalAuth.activeBadge', { type: activeGlobalAuthLabel }) : t('globalAuth.button') }}
      </button>
    </div>

    <div v-else class="combobox-row">
      <span class="empty-env-hint lp-mono">{{ t('baseUrl.noEnvs') }}</span>
      <button class="lp-btn lp-btn-primary mini-btn" @click="openCreateForm">
        {{ t('baseUrl.addEnv') }}
      </button>
      <button
        class="lp-btn mini-btn"
        :class="hasGlobalAuth || showGlobalAuth ? 'lp-btn-selected' : 'lp-btn-primary'"
        @click="toggleGlobalAuthPanel"
      >
        🔐 {{ hasGlobalAuth ? t('globalAuth.activeBadge', { type: activeGlobalAuthLabel }) : t('globalAuth.button') }}
      </button>
    </div>

    <div v-if="hasEnvs && showEnvPills" class="env-pills">
      <div
        v-for="env in store.activeProject.environments"
        :key="env.id"
        class="env-pill lp-mono"
        :class="{
          active: !store.activeProject.customBaseUrl && store.activeProject.activeEnvId === env.id,
        }"
        @click="store.selectBaseUrl(env.id, '')"
      >
        <span class="env-pill-name">{{ env.name }}</span>
        <span class="env-pill-url">{{ env.baseUrl }}</span>
        <button
          class="pill-icon-btn"
          :title="t('baseUrl.editEnv')"
          @click.stop="openEditForm(env)"
        >
          ✎
        </button>
        <button
          class="pill-icon-btn pill-del"
          :title="t('baseUrl.deleteEnv')"
          @click.stop="confirmDeleteEnvironment(env)"
        >
          ×
        </button>
      </div>
    </div>

    <div v-if="showEditor" class="add-env-form lp-card-muted">
      <div class="add-env-grid">
        <div>
          <label class="lp-label">{{ t('baseUrl.envNameLabel') }}</label>
          <input
            v-model="formEnvName"
            class="lp-input"
            :placeholder="t('baseUrl.envNamePlaceholder')"
            @keyup.enter="submitEnvironment"
          />
        </div>
        <div>
          <label class="lp-label">{{ t('baseUrl.envUrlLabel') }}</label>
          <input
            v-model="formEnvUrl"
            class="lp-input"
            :placeholder="t('baseUrl.envUrlPlaceholder')"
            @keyup.enter="submitEnvironment"
          />
        </div>
      </div>
      <div class="add-env-actions">
        <button class="lp-btn lp-btn-primary mini-btn" @click="submitEnvironment">
          {{ editingEnvId ? t('baseUrl.updateEnv') : t('baseUrl.saveEnv') }}
        </button>
        <button class="lp-btn mini-btn" @click="cancelEditor">
          {{ t('tabs.cancel') }}
        </button>
      </div>
    </div>

    <!-- Project-Wide Global API Authentication Drawer -->
    <div v-if="showGlobalAuth" class="global-auth-drawer lp-card-muted">
      <div class="ga-header">
        <div>
          <span class="lp-section-header">{{ t('globalAuth.title') }}</span>
          <p class="ga-hint">{{ t('globalAuth.hint') }}</p>
        </div>
        <button type="button" class="lp-btn mini-btn" @click="showGlobalAuth = false">
          ×
        </button>
      </div>

      <div class="ga-grid">
        <div>
          <label class="lp-label">{{ t('auth.typeLabel') }}</label>
          <select v-model="globalAuthDraft.type" class="lp-select">
            <option value="none">{{ t('auth.none') }}</option>
            <option value="bearer">{{ t('auth.bearer') }}</option>
            <option value="jwt">{{ t('auth.jwt') }}</option>
            <option value="oauth2">{{ t('auth.oauth2') }}</option>
            <option value="basic">{{ t('auth.basic') }}</option>
            <option value="apikey">{{ t('auth.apikey') }}</option>
          </select>
        </div>

        <div v-if="globalAuthDraft.type === 'bearer'">
          <label class="lp-label">{{ t('auth.tokenLabel') }}</label>
          <input v-model="globalAuthDraft.token" class="lp-input" type="password" placeholder="Bearer token..." />
        </div>

        <template v-else-if="globalAuthDraft.type === 'basic'">
          <div>
            <label class="lp-label">{{ t('auth.username') }}</label>
            <input v-model="globalAuthDraft.username" class="lp-input" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.password') }}</label>
            <input v-model="globalAuthDraft.password" class="lp-input" type="password" />
          </div>
        </template>

        <template v-else-if="globalAuthDraft.type === 'apikey'">
          <div>
            <label class="lp-label">{{ t('auth.apiKeyName') }}</label>
            <input v-model="globalAuthDraft.apiKeyName" class="lp-input" placeholder="X-API-Key" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.apiKeyValue') }}</label>
            <input v-model="globalAuthDraft.apiKeyValue" class="lp-input" type="password" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.apiKeyLocation') }}</label>
            <select v-model="globalAuthDraft.apiKeyLocation" class="lp-select">
              <option value="header">{{ t('auth.locHeader') }}</option>
              <option value="query">{{ t('auth.locQuery') }}</option>
            </select>
          </div>
        </template>

        <template v-else-if="globalAuthDraft.type === 'jwt'">
          <div>
            <label class="lp-label">{{ t('auth.jwtModeLabel') }}</label>
            <select v-model="globalAuthDraft.jwtMode" class="lp-select">
              <option value="static">{{ t('auth.jwtStatic') }}</option>
              <option value="hs256">{{ t('auth.jwtHs256') }}</option>
              <option value="login">{{ t('auth.jwtLogin') }}</option>
            </select>
          </div>
          <div v-if="(globalAuthDraft.jwtMode || 'static') === 'static'" class="ga-span">
            <label class="lp-label">{{ t('auth.tokenLabel') }}</label>
            <input v-model="globalAuthDraft.token" class="lp-input" type="password" />
          </div>
          <template v-else-if="globalAuthDraft.jwtMode === 'hs256'">
            <div>
              <label class="lp-label">{{ t('auth.jwtSecret') }}</label>
              <input v-model="globalAuthDraft.jwtSecret" class="lp-input" type="password" />
            </div>
            <div class="ga-span">
              <label class="lp-label">{{ t('auth.jwtClaims') }}</label>
              <input v-model="globalAuthDraft.jwtClaimsJson" class="lp-input" placeholder='{"sub":"user-1"}' />
            </div>
          </template>
          <template v-else>
            <div>
              <label class="lp-label">{{ t('auth.jwtLoginUrl') }}</label>
              <input v-model="globalAuthDraft.jwtLoginUrl" class="lp-input" placeholder="{{baseUrl}}/auth/login" />
            </div>
            <div>
              <label class="lp-label">{{ t('auth.jwtTokenPath') }}</label>
              <input v-model="globalAuthDraft.jwtTokenPath" class="lp-input" placeholder="$.access_token" />
            </div>
            <div class="ga-span">
              <label class="lp-label">{{ t('auth.jwtLoginBody') }}</label>
              <input v-model="globalAuthDraft.jwtLoginBody" class="lp-input" placeholder='{"username":"admin","password":"secret"}' />
            </div>
          </template>
        </template>

        <template v-else-if="globalAuthDraft.type === 'oauth2'">
          <div>
            <label class="lp-label">{{ t('auth.oauthGrant') }}</label>
            <select v-model="globalAuthDraft.oauth2GrantType" class="lp-select">
              <option value="client_credentials">client_credentials</option>
              <option value="password">password</option>
              <option value="refresh_token">refresh_token</option>
            </select>
          </div>
          <div class="ga-span">
            <label class="lp-label">{{ t('auth.oauthTokenUrl') }}</label>
            <input v-model="globalAuthDraft.oauth2TokenUrl" class="lp-input" placeholder="{{baseUrl}}/oauth/token" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.oauthClientId') }}</label>
            <input v-model="globalAuthDraft.oauth2ClientId" class="lp-input" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.oauthClientSecret') }}</label>
            <input v-model="globalAuthDraft.oauth2ClientSecret" class="lp-input" type="password" />
          </div>
          <div>
            <label class="lp-label">{{ t('auth.oauthScope') }}</label>
            <input v-model="globalAuthDraft.oauth2Scope" class="lp-input" placeholder="read write" />
          </div>
        </template>

        <template
          v-if="globalAuthDraft.type === 'oauth2' || (globalAuthDraft.type === 'jwt' && globalAuthDraft.jwtMode !== 'static')"
        >
          <div class="ga-span">
            <label class="lp-label">{{ t('auth.tokenTtlLabel') }}</label>
            <input
              v-model.number="globalAuthDraft.tokenTtlSeconds"
              type="number"
              min="0"
              step="60"
              class="lp-input lp-mono"
              :placeholder="t('auth.tokenTtlPlaceholder')"
            />
          </div>
        </template>
      </div>

      <div class="add-env-actions">
        <button type="button" class="lp-btn lp-btn-primary mini-btn" @click="saveGlobalAuth">
          {{ t('globalAuth.save') }}
        </button>
        <button
          v-if="globalAuthDraft.type === 'oauth2' || (globalAuthDraft.type === 'jwt' && globalAuthDraft.jwtMode !== 'static')"
          type="button"
          class="lp-btn mini-btn"
          @click="clearGlobalAuthCache"
        >
          🔄 {{ globalCacheCleared ? t('auth.tokenCacheCleared') : t('auth.clearTokenCacheBtn') }}
        </button>
        <span v-if="globalAuthSavedFlash" class="ga-ok lp-mono">{{ t('globalAuth.saved') }}</span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.baseurl-bar {
  padding: 6px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex-shrink: 0;
}

.baseurl-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.baseurl-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mini-btn {
  padding: 5px 10px;
  font-size: 11px;
}

.combobox-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.env-select {
  width: 170px;
  max-width: 100%;
  flex-shrink: 0;
  padding: 6px 8px;
}

.url-input {
  flex: 1;
  min-width: 180px;
  padding: 6px 8px;
}

@media (max-width: 720px) {
  .env-select {
    width: 100%;
  }
  .url-input {
    width: 100%;
    min-width: 0;
  }
}

.empty-env-hint {
  margin: 0;
  font-size: 12px;
  color: var(--lp-warning);
}

.env-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.env-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  background: var(--lp-surface);
  border: 1px solid var(--lp-border);
  border-radius: var(--lp-radius-sm);
  color: var(--lp-text);
  font-size: 11px;
  cursor: pointer;
}

.env-pill.active {
  border-color: var(--lp-accent);
  background: var(--lp-accent-soft);
}

.env-pill-name {
  font-weight: 700;
  color: var(--lp-accent-muted);
}

.env-pill-url {
  color: var(--lp-text-muted);
}

.pill-icon-btn {
  border: none;
  background: transparent;
  color: var(--lp-text-muted);
  cursor: pointer;
  padding: 0 3px;
  font-size: 12px;
  line-height: 1;
}

.pill-icon-btn:hover {
  color: var(--lp-accent-hover);
}

.pill-del:hover {
  color: var(--lp-error);
}

.add-env-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
}

.add-env-grid {
  display: grid;
  grid-template-columns: 1fr 2fr;
  gap: 10px;
}

@media (max-width: 720px) {
  .add-env-grid {
    grid-template-columns: 1fr;
  }
}

.add-env-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.top-right-btns {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.global-auth-drawer {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  border: 1px solid var(--lp-accent);
}

.ga-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.ga-hint {
  margin: 3px 0 0 0;
  font-size: 11.5px;
  color: var(--lp-text-muted);
}

.ga-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

.ga-span {
  grid-column: span 2;
}

@media (max-width: 900px) {
  .ga-grid {
    grid-template-columns: 1fr;
  }
  .ga-span {
    grid-column: span 1;
  }
}

.ga-ok {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--lp-success);
}
</style>
