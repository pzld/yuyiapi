<template>
  <details class="rounded-lg border border-gray-200 p-3 dark:border-dark-600" @toggle="loadOnOpen">
    <summary class="cursor-pointer text-sm font-medium text-gray-900 dark:text-white">
      {{ t('admin.accounts.wandCatalog.title') }}
    </summary>
    <div class="mt-3 space-y-2 text-sm text-gray-600 dark:text-gray-300" :aria-busy="loading">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load(true)">
        {{ t(loading ? 'admin.accounts.syncUpstreamModelsLoading' : 'admin.accounts.wandCatalog.refresh') }}
      </button>
      <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
      <template v-if="catalog">
        <p>{{ t('admin.accounts.wandCatalog.updated', { count: catalog.models.length, time: formatDateTime(catalog.synced_at) }) }}</p>
        <p v-if="missing.size">{{ t('admin.accounts.wandCatalog.missingTotal', { count: missing.size }) }}</p>
        <ul class="max-h-56 space-y-1 overflow-y-auto break-all" :aria-label="t('admin.accounts.wandCatalog.title')">
          <li v-for="model in catalog.models" :key="model" class="flex flex-wrap items-baseline gap-x-2">
            <code>{{ model }}</code>
            <span v-if="missing.has(model)" class="text-xs text-amber-700 dark:text-amber-400">
              {{ t('admin.accounts.wandCatalog.missingPrice') }}
            </span>
          </li>
        </ul>
      </template>
      <p v-else-if="loaded && !error">{{ t('admin.accounts.wandCatalog.empty') }}</p>
    </div>
  </details>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getWandModelCatalog, refreshWandModelCatalog, type WandModelCatalog } from '@/api/admin/accounts'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ accountId: number }>()
const { t } = useI18n()
const catalog = ref<WandModelCatalog | null>(null)
const missing = computed(() => new Set(catalog.value?.missing_from_pricing_catalog))
const error = ref('')
const loading = ref(false)
const loaded = ref(false)
let request: AbortController | undefined

onBeforeUnmount(() => request?.abort())

function loadOnOpen(event: Event) {
  if ((event.currentTarget as HTMLDetailsElement).open) void load(false)
}

async function load(refresh: boolean) {
  if (loading.value) return
  const controller = new AbortController()
  request = controller
  loading.value = true
  error.value = ''
  try {
    catalog.value = await (refresh ? refreshWandModelCatalog : getWandModelCatalog)(props.accountId, controller.signal)
    loaded.value = true
  } catch (cause) {
    if (!controller.signal.aborted) {
      error.value = extractApiErrorMessage(cause, t('admin.accounts.syncUpstreamModelsFailed'))
    }
  } finally {
    request = undefined
    loading.value = false
  }
}
</script>
