<template>
  <BaseDialog :show="true" :title="t('keys.importToCcSwitch')" width="wide" @close="emit('close')">
    <div class="space-y-5">
      <div class="flex items-center justify-between gap-3 rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
        <div class="min-w-0">
          <p class="truncate font-semibold text-gray-900 dark:text-white">{{ apiKey.name }}</p>
          <p class="truncate text-sm text-gray-500 dark:text-gray-400">{{ apiKey.group?.name || t('keys.noGroup') }}</p>
        </div>
        <code class="shrink-0 text-xs text-gray-500 dark:text-gray-400">{{ maskApiKey(apiKey.key) }}</code>
      </div>
      <p v-if="unavailable" role="status" class="text-sm text-gray-600 dark:text-gray-300">{{ unavailable }}</p>
      <template v-else>
        <section class="space-y-3">
          <h4 class="font-semibold text-gray-900 dark:text-white">{{ t('keys.ccsClientSelect.title') }}</h4>
          <div class="grid gap-2 sm:grid-cols-2">
            <button
              v-for="client in clients"
              :key="client"
              type="button"
              :aria-pressed="selectedClient === client"
              class="flex items-center gap-3 rounded-xl border px-4 py-3 text-left text-sm font-medium transition-colors"
              :class="selectedClient === client
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-950 dark:text-primary-300'
                : 'border-gray-200 text-gray-800 hover:border-primary-400 dark:border-dark-600 dark:text-gray-100'"
              @click="selectedClient = client"
            >
              <PlatformIcon :platform="clientDetails[client].icon" size="sm" aria-hidden="true" />
              {{ clientDetails[client].label }}
            </button>
          </div>
        </section>
        <section v-if="selectedClient" class="space-y-2">
          <label for="cc-switch-default-model" class="input-label">{{ t('keys.ccsClientSelect.defaultModel') }}</label>
          <p v-if="state === 'loading'" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
          <div v-else-if="state === 'error'" class="flex flex-wrap items-center gap-2">
            <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ t('keys.ccsClientSelect.loadError') }}</p>
            <button type="button" class="btn btn-secondary btn-sm" @click="loadModels">{{ t('common.refresh') }}</button>
          </div>
          <p v-else-if="!models.length" role="status" class="text-sm text-gray-500">{{ t('keys.ccsClientSelect.noModels') }}</p>
          <select v-else id="cc-switch-default-model" v-model="model" class="input">
            <option value="" disabled>{{ t('keys.ccsClientSelect.chooseModel') }}</option>
            <option v-for="id in models" :key="id" :value="id">{{ id }}</option>
          </select>
        </section>
        <p v-if="selectedClient && model" class="break-words text-sm text-gray-600 dark:text-gray-300">
          {{ t('keys.ccsClientSelect.confirmSummary', { client: clientDetails[selectedClient].label, model }) }}
        </p>
      </template>
      <p class="text-sm text-gray-500 dark:text-gray-400">
        {{ t('keys.ccsClientSelect.launchHint') }}
        <a href="https://ccswitch.io/download" target="_blank" rel="noopener noreferrer" class="font-medium text-primary-600 hover:underline dark:text-primary-400">{{ t('keys.ccsClientSelect.download') }}</a>
      </p>
    </div>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button type="button" class="btn btn-primary" :disabled="!selectedClient || !model" @click="confirmImport">
          {{ t('keys.ccsClientSelect.confirm') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchCodexModelsManifest } from '@/api/codex'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { useAppStore } from '@/stores/app'
import type { ApiKey, GroupPlatform } from '@/types'
import { buildCcSwitchImportDeeplink, ccSwitchClientEndpoint, CC_SWITCH_USAGE_SCRIPT, type CcSwitchClientType } from '@/utils/ccswitchImport'
import { parseCodexCatalogModels } from '@/utils/codexCatalogConfig'
import { maskApiKey } from '@/utils/maskApiKey'

const props = defineProps<{ apiKey: ApiKey; apiBaseUrl: string; siteName: string }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const clientDetails: Record<CcSwitchClientType, { label: string; icon: GroupPlatform }> = {
  claude: { label: 'Claude Code', icon: 'anthropic' },
  codex: { label: 'Codex CLI / Desktop', icon: 'openai' },
  gemini: { label: 'Gemini CLI', icon: 'gemini' },
  grokbuild: { label: 'Grok Build', icon: 'grok' },
  opencode: { label: 'OpenCode', icon: 'opencode_go' }
}

const clients = computed<CcSwitchClientType[]>(() => {
  const group = props.apiKey.group
  if (!group || group.platform === 'typesafe') return []
  if (group.claude_code_only) return ['claude']
  switch (group.platform) {
    case 'openai':
      return group.allow_messages_dispatch ? ['codex', 'claude', 'opencode'] : ['codex', 'opencode']
    case 'gemini':
      return ['gemini', 'codex', 'opencode']
    case 'antigravity':
      return ['claude', 'gemini', 'codex']
    case 'grok':
      return ['grokbuild', 'codex', 'claude', 'opencode']
    case 'composite':
      return ['claude', 'codex', 'gemini', 'opencode']
    default:
      return ['claude', 'codex', 'opencode']
  }
})
const unavailable = computed(() => {
  if (props.apiKey.status !== 'active') return t('keys.ccsClientSelect.inactiveKey')
  if (!props.apiKey.group) return t('keys.useKeyModal.noGroupDescription')
  if (!clients.value.length) return t('keys.ccsClientSelect.noClients')
  return ''
})
const selectedClient = ref<CcSwitchClientType | null>(null)
const model = ref('')
const models = ref<string[]>([])
const state = ref<'loading' | 'ready' | 'error'>('loading')
let modelRequest: AbortController | null = null

async function loadModels() {
  const client = selectedClient.value
  const platform = props.apiKey.group?.platform
  if (unavailable.value || !client || !platform) return
  modelRequest?.abort()
  const request = new AbortController()
  modelRequest = request
  state.value = 'loading'
  models.value = []
  model.value = ''
  try {
    const base = props.apiBaseUrl.trim() || window.location.origin
    const endpoint = ccSwitchClientEndpoint(base, platform, client)
    let ids: string[]
    if (client === 'codex') {
      const manifest = await fetchCodexModelsManifest(endpoint, props.apiKey.key, request.signal)
      ids = parseCodexCatalogModels(manifest.content).map(item => item.slug)
    } else {
      const gemini = client === 'gemini'
      const root = endpoint.replace(/\/v1$/, '')
      const suffix = gemini ? '/v1beta/models' : '/v1/models'
      const protocol = platform === 'composite' && !gemini
        ? client === 'claude' ? '?protocol=messages' : '?protocol=chat_completions'
        : ''
      const response = await fetch(`${root}${suffix}${protocol}`, {
        headers: { Accept: 'application/json', Authorization: `Bearer ${props.apiKey.key}` },
        cache: 'no-store',
        signal: request.signal
      })
      if (!response.ok) throw new Error('Could not load models for CC Switch')
      const payload = await response.json()
      const items: unknown = gemini ? payload.models : payload.data
      if (!Array.isArray(items)) throw new Error('Unexpected model list')
      ids = items.flatMap(item => {
        if (!item || typeof item !== 'object') return []
        if (gemini && Array.isArray(item.supportedGenerationMethods) &&
          !item.supportedGenerationMethods.includes('generateContent')) return []
        const id: unknown = gemini ? item.name : item.id
        return typeof id === 'string' ? [gemini ? id.replace(/^models\//, '') : id] : []
      })
    }
    if (request.signal.aborted) return
    models.value = [...new Set(ids.map(id => id.trim()).filter(id => id && !id.includes('*')))]
    state.value = 'ready'
  } catch {
    if (!request.signal.aborted) state.value = 'error'
  }
}

function confirmImport() {
  const client = selectedClient.value
  if (unavailable.value || !client || !models.value.includes(model.value)) return
  const deeplink = buildCcSwitchImportDeeplink({
    baseUrl: props.apiBaseUrl.trim() || window.location.origin,
    platform: props.apiKey.group?.platform,
    clientType: client,
    providerName: `${props.siteName} · ${props.apiKey.name} · ${model.value}`,
    apiKey: props.apiKey.key,
    usageScript: CC_SWITCH_USAGE_SCRIPT,
    model: model.value
  })
  try {
    window.open(deeplink, '_self')
    emit('close')
  } catch {
    appStore.showError(t('keys.ccSwitchNotInstalled'))
  }
}

watch(selectedClient, loadModels)
onBeforeUnmount(() => modelRequest?.abort())
</script>
