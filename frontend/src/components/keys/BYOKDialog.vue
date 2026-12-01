<template>
  <BaseDialog
    :show="show"
    :title="t('keys.byok.title')"
    :close-on-escape="!busy"
    :show-close-button="!busy"
    width="wide"
    @close="emit('close')"
  >
    <div class="space-y-5">
      <dl>
        <div class="rounded-lg border border-gray-200 p-3 dark:border-dark-600">
          <dt class="font-medium">{{ t('keys.byok.title') }}</dt>
          <dd class="mt-1 text-sm text-gray-500">{{ t('keys.byok.description') }}</dd>
          <dd class="mt-2 flex flex-wrap items-center gap-2">
            <code class="break-all text-xs">{{ byokURL }}</code>
            <button type="button" class="btn btn-secondary btn-sm" @click="copyToClipboard(byokURL)">{{ t('common.copy') }}</button>
          </dd>
        </div>
      </dl>
      <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-if="loading" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
      <template v-else-if="settings">
        <div v-if="apiKey" class="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
          <div>
            <p class="font-medium">{{ apiKey.name }}</p>
            <p class="text-sm text-gray-500">{{ t(enabled ? 'keys.byok.enabled' : 'keys.byok.disabled') }}</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <button
              v-if="showCcsImport && enabled && apiKey.status === 'active' && settings.credentials.some(item => item.models.length)"
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="busy"
              @click="emit('importCcs')"
            >
              <Icon name="upload" size="sm" />
              {{ t('keys.importToCcSwitch') }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="toggleKey">
              {{ t(enabled ? 'keys.byok.revoke' : 'keys.byok.enable') }}
            </button>
          </div>
        </div>
        <p v-else class="text-sm text-gray-500">{{ t('keys.byok.selectKey') }}</p>
        <form class="space-y-3" @submit.prevent="saveCredential">
          <label class="block">
            <span class="input-label">{{ t('keys.byok.provider') }}</span>
            <select v-model="providerID" class="input" :disabled="busy">
              <option v-for="provider in settings.providers" :key="provider.id" :value="provider.id">
                {{ provider.name }} · {{ t(settings.credentials.some(item => item.provider === provider.id) ? 'keys.byok.connected' : 'keys.byok.unconfigured') }}
              </option>
            </select>
          </label>
          <p v-if="providerID === 'anthropic'" class="text-sm text-gray-500">
            {{ t('keys.byok.anthropicKeyHint') }}
          </p>
          <label class="block">
            <span class="input-label">{{ t('keys.byok.vendorKey') }}</span>
            <input v-model.trim="vendorKey" class="input" type="password" autocomplete="new-password"
              maxlength="2048" :required="!credential" :disabled="busy" :placeholder="credential ? t('keys.byok.keepKey') : undefined" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('keys.byok.models') }}</span>
            <textarea v-model="modelText" class="input" rows="3" maxlength="6500" required :disabled="busy" />
          </label>
          <p v-if="firstModel" class="text-sm text-gray-500">
            {{ t('keys.byok.clientModel') }} <code class="break-all">{{ providerID }}/{{ firstModel }}</code>
          </p>
          <div class="flex flex-wrap gap-2">
            <button type="submit" class="btn btn-primary" :disabled="busy">{{ t('common.save') }}</button>
            <button v-if="credential" type="button" class="btn btn-secondary" :disabled="busy" @click="removeCredential">
              {{ t('keys.byok.remove') }}
            </button>
          </div>
        </form>
        <section class="border-t border-gray-200 pt-4 dark:border-dark-600">
          <h4 class="mb-2 font-medium">{{ t('keys.byok.usage') }}</h4>
          <dl class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
            <div v-for="stat in usageStats" :key="stat.label">
              <dt class="text-gray-500">{{ t(stat.label) }}</dt>
              <dd class="font-medium">{{ stat.value }}</dd>
            </div>
          </dl>
          <p class="mt-3 text-xs text-gray-500">
            {{ t('keys.byok.coverage', { metered: settings.usage.metered_requests, total: settings.usage.requests }) }}
          </p>
        </section>
      </template>
      <button v-else type="button" class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import { BYOK_SETTINGS_PATH as endpoint, getBYOKSettings, type BYOKSettings } from '@/api/byok'
import { buildBYOKBaseURL } from '@/api/url'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import type { ApiKey } from '@/types'

const props = defineProps<{ show: boolean; apiKey: ApiKey | null; apiBaseUrl: string; showCcsImport: boolean }>()
const emit = defineEmits<{ close: []; importCcs: [] }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const settings = ref<BYOKSettings | null>(null)
const providerID = ref('')
const vendorKey = ref('')
const modelText = ref('')
const error = ref('')
const busy = ref(false)
const loading = ref(false)
let loadVersion = 0

const byokURL = computed(() => buildBYOKBaseURL(props.apiBaseUrl))
const credential = computed(() => settings.value?.credentials.find(item => item.provider === providerID.value))
const enabled = computed(() => !!props.apiKey && !!settings.value?.enabled_key_ids.includes(props.apiKey.id))
const models = computed(() => modelText.value.split(/[\s,，]+/).filter(Boolean))
const firstModel = computed(() => models.value[0])
const usageStats = computed(() => {
  const usage = settings.value?.usage
  if (!usage) return []
  const cacheRate = usage.cache_reported_input_tokens > 0
    ? `${(100 * usage.cache_read_tokens / usage.cache_reported_input_tokens).toFixed(1)}%`
    : '—'
  return [
    { label: 'keys.byok.requests', value: usage.requests.toLocaleString() },
    { label: 'keys.byok.inputTokens', value: usage.input_tokens.toLocaleString() },
    { label: 'keys.byok.outputTokens', value: usage.output_tokens.toLocaleString() },
    { label: 'keys.byok.cacheRate', value: cacheRate }
  ]
})

async function load() {
  const version = ++loadVersion
  loading.value = true
  error.value = ''
  try {
    const data = await getBYOKSettings()
    if (version !== loadVersion) return
    settings.value = data
    providerID.value = data.providers[0]?.id ?? ''
  } catch {
    if (version === loadVersion) error.value = t('keys.byok.loadFailed')
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

watch(() => props.show, show => {
  if (show) void load()
  else {
    ++loadVersion
    settings.value = null
    providerID.value = ''
    vendorKey.value = ''
    modelText.value = ''
  }
})
watch(providerID, () => {
  vendorKey.value = ''
  modelText.value = credential.value?.models.join('\n') ?? ''
})

async function update(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
    vendorKey.value = ''
    settings.value = await getBYOKSettings()
  } catch {
    error.value = t('keys.byok.updateFailed')
  } finally {
    busy.value = false
  }
}

async function saveCredential() {
  if (!providerID.value || !models.value.length) return
  await update(() => apiClient.put(`${endpoint}/credentials/${providerID.value}`, {
    api_key: vendorKey.value,
    models: models.value
  }))
}

async function removeCredential() {
  await update(() => apiClient.delete(`${endpoint}/credentials/${providerID.value}`))
  if (!credential.value) modelText.value = ''
}

async function toggleKey() {
  if (props.apiKey) {
    const id = props.apiKey.id
    await update(() => apiClient.put(`${endpoint}/keys/${id}`, { enabled: !enabled.value }))
  }
}
</script>
