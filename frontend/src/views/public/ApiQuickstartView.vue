<template>
  <QuickstartLayout
    :title="t('apiQuickstart.title')"
    :description="t('apiQuickstart.description')"
    :sections="sections"
  >
    <section id="create-key">
      <h2>{{ t('apiQuickstart.createKey') }}</h2>
      <ol class="byok-guide-steps">
        <li>{{ t('apiQuickstart.chooseGroup') }}</li>
        <li>{{ t('apiQuickstart.checkAccess') }}</li>
        <li>{{ t('apiQuickstart.copyKey') }}</li>
      </ol>
      <div class="flex flex-wrap gap-3">
        <RouterLink to="/keys" class="btn btn-primary">{{ t('byokPublic.openKeys') }}</RouterLink>
        <RouterLink v-if="showModelPlaza" to="/model-plaza" class="btn btn-secondary">
          {{ t('dashboard.gettingStarted.prices') }}
        </RouterLink>
        <RouterLink v-if="showPurchase" to="/purchase" class="btn btn-secondary">
          {{ t('apiQuickstart.openPurchase') }}
        </RouterLink>
      </div>
    </section>

    <section id="connect-client">
      <h2>{{ t('apiQuickstart.connectClient') }}</h2>
      <p>{{ t('apiQuickstart.clientSetup') }}</p>
      <p v-if="showCcSwitch" class="mt-3">{{ t('apiQuickstart.ccSwitch') }}</p>
    </section>

    <section id="first-request">
      <h2>{{ t('apiQuickstart.firstRequest') }}</h2>
      <p>{{ t('apiQuickstart.listInstruction') }}</p>
      <BYOKCodeBlock label="GET /v1/models" :command="listModels" />

      <p id="protocol-help">{{ t('apiQuickstart.requestInstruction') }}</p>
      <div class="mt-4 flex flex-wrap items-center gap-x-3 gap-y-2">
        <label for="guide-protocol" class="text-sm font-semibold">{{ t('apiQuickstart.protocol') }}</label>
        <select id="guide-protocol" v-model="protocol" class="input w-auto max-w-full" aria-describedby="protocol-help">
          <option v-for="option in protocolOptions" :key="option.id" :value="option.id">{{ option.label }}</option>
        </select>
      </div>
      <BYOKCodeBlock :key="protocol" :label="'POST /v1/' + request.endpoint" :command="sendRequest" />
      <p>{{ t('apiQuickstart.result') }}</p>
    </section>

    <section id="usage">
      <h2>{{ t('apiQuickstart.checkUsage') }}</h2>
      <p>{{ t('apiQuickstart.usageHint') }}</p>
      <RouterLink to="/usage" class="btn btn-secondary mt-4">{{ t('dashboard.viewUsage') }}</RouterLink>
    </section>

    <section id="troubleshooting">
      <h2>{{ t('apiQuickstart.troubleshooting') }}</h2>
      <dl class="byok-errors">
        <div v-for="status in ['401', '403', '404', '429', '503']" :key="status">
          <dt><code>{{ status }}</code></dt>
          <dd>{{ t('apiQuickstart.errors.' + status) }}</dd>
        </div>
      </dl>
    </section>
  </QuickstartLayout>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BYOKCodeBlock from '@/components/public/BYOKCodeBlock.vue'
import QuickstartLayout from '@/components/public/QuickstartLayout.vue'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()

const sections = [
  { id: 'create-key', label: 'apiQuickstart.createKey' },
  { id: 'connect-client', label: 'apiQuickstart.connectClient' },
  { id: 'first-request', label: 'apiQuickstart.firstRequest' },
  { id: 'usage', label: 'apiQuickstart.checkUsage' },
  { id: 'troubleshooting', label: 'apiQuickstart.troubleshooting' },
]

const protocolOptions = [
  { id: 'chat', label: 'OpenAI Chat Completions' },
  { id: 'responses', label: 'OpenAI Responses' },
  { id: 'messages', label: 'Anthropic Messages' },
] as const
const protocol = ref<(typeof protocolOptions)[number]['id']>('chat')

const settings = computed(() => appStore.cachedPublicSettings)
const showPurchase = computed(() => settings.value?.payment_enabled === true)
const showCcSwitch = computed(() => !!settings.value && !settings.value.hide_ccs_import_button)
const showModelPlaza = computed(() => !appStore.backendModeEnabled && isFeatureFlagEnabled(FeatureFlags.modelPlaza))

const shellBase = computed(() => {
  const configuredBase = sanitizeUrl(settings.value?.api_base_url ?? '')
  const base = (configuredBase || window.location.origin).replace(/\/+$/, '')
  return base.replace(/\/v1$/, '').replace(/'/g, '%27') + '/v1'
})

const bearerAuth = '-H "Authorization: Bearer $YUYI_API_KEY"'
const userMessage = { role: 'user', content: 'Hello!' }
const requests = {
  chat: {
    endpoint: 'chat/completions',
    headers: [bearerAuth],
    body: { model: 'YOUR_MODEL_ID', messages: [userMessage] },
  },
  responses: {
    endpoint: 'responses',
    headers: [bearerAuth],
    body: { model: 'YOUR_MODEL_ID', input: 'Hello!' },
  },
  messages: {
    endpoint: 'messages',
    headers: ['-H "x-api-key: $YUYI_API_KEY"', "-H 'anthropic-version: 2023-06-01'"],
    body: { model: 'YOUR_MODEL_ID', max_tokens: 128, messages: [userMessage] },
  },
}
const request = computed(() => requests[protocol.value])

const shellLines = (lines: string[]) => lines.join(' \\\n  ')
const listModels = computed(() => [
  "export YUYI_API_KEY='YOUR_YUYI_KEY'",
  '',
  shellLines(["curl -sS '" + shellBase.value + "/models'", bearerAuth]),
].join('\n'))
const sendRequest = computed(() => shellLines([
  "curl -sS '" + shellBase.value + '/' + request.value.endpoint + "'",
  ...request.value.headers,
  "-H 'Content-Type: application/json'",
  "-d '" + JSON.stringify(request.value.body) + "'",
]))
</script>
