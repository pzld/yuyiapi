<template>
  <BaseDialog :show="true" :title="t('keys.importToCcSwitch')" width="narrow" @close="emit('close')">
    <div class="space-y-4">
      <p v-if="apiKey.status !== 'active'" class="text-sm text-gray-600 dark:text-gray-400">
        {{ t('keys.byok.ccsInactiveKey') }}
      </p>
      <p v-else-if="loading" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
      <div v-else-if="failed" class="space-y-3">
        <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ t('keys.byok.loadFailed') }}</p>
        <button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('common.refresh') }}</button>
      </div>
      <template v-else-if="!enabled || !modelOptions.length">
        <p class="text-sm text-gray-600 dark:text-gray-400">
          {{ t(enabled ? 'keys.byok.ccsNoModels' : 'keys.byok.disabled') }}
        </p>
        <button type="button" class="btn btn-secondary btn-sm" @click="emit('configure')">
          {{ t('keys.byok.title') }}
        </button>
      </template>
      <template v-else>
        <label class="block">
          <span class="input-label">{{ t('keys.ccsClientSelect.title') }}</span>
          <select v-model="clientType" class="input">
            <option value="claude">Claude Code</option>
            <option value="codex">Codex</option>
          </select>
        </label>
        <label class="block">
          <span class="input-label">{{ t('keys.byok.ccsModel') }}</span>
          <select v-model="model" class="input">
            <option v-for="option in modelOptions" :key="option" :value="option">{{ option }}</option>
          </select>
        </label>
        <p class="text-sm text-gray-600 dark:text-gray-400">{{ t('keys.byok.ccsRoutingHint') }}</p>
      </template>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button v-if="apiKey.status === 'active' && enabled && model && !loading" type="button" class="btn btn-primary" @click="importProvider">
          <Icon name="upload" size="sm" />
          {{ t('keys.importToCcSwitch') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getBYOKSettings } from '@/api/byok'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import type { ApiKey } from '@/types'
import { buildBYOKCcSwitchImportDeeplink, type BYOKCcSwitchClientType } from '@/utils/ccswitchImport'

const props = defineProps<{ apiKey: ApiKey; apiBaseUrl: string; siteName: string }>()
const emit = defineEmits<{ close: []; configure: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(true)
const failed = ref(false)
const enabled = ref(false)
const modelOptions = ref<string[]>([])
const model = ref('')
const clientType = ref<BYOKCcSwitchClientType>('claude')

async function load() {
  loading.value = true
  failed.value = false
  try {
    const settings = await getBYOKSettings()
    enabled.value = settings.enabled_key_ids.includes(props.apiKey.id)
    modelOptions.value = settings.credentials.flatMap(credential =>
      credential.models.map(id => `${credential.provider}/${id}`)
    )
    model.value = modelOptions.value[0] ?? ''
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

function importProvider() {
  const deeplink = buildBYOKCcSwitchImportDeeplink({
    baseUrl: props.apiBaseUrl,
    providerName: props.siteName,
    apiKey: props.apiKey.key,
    model: model.value,
    clientType: clientType.value
  })
  try {
    window.open(deeplink, '_self')
  } catch {
    appStore.showError(t('keys.ccSwitchNotInstalled'))
  }
}

onMounted(() => {
  if (props.apiKey.status === 'active') void load()
})
</script>
