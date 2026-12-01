<template>
  <QuickstartLayout
    data-testid="byok-quickstart"
    :title="t('byokPublic.guideTitle')"
    :description="t('byokPublic.guideDescription')"
    :sections="sections"
  >
    <section id="prepare">
      <h2>{{ t('byokPublic.steps.prepare.title') }}</h2>
      <p>{{ t('byokPublic.steps.prepare.summary') }}</p>
      <dl class="byok-key-reference">
        <div>
          <dt>{{ t('byokPublic.vendorKey') }}</dt>
          <dd>{{ t('byokPublic.vendorKeyRole') }}</dd>
        </div>
        <div>
          <dt>{{ t('byokPublic.yuyiKey') }}</dt>
          <dd>{{ t('byokPublic.yuyiKeyRole') }}</dd>
        </div>
      </dl>
    </section>

    <section id="connect">
      <h2>{{ t('byokPublic.steps.connect.title') }}</h2>
      <ol class="byok-guide-steps">
        <li>{{ t('byokPublic.createKey') }}</li>
        <li>{{ t('byokPublic.saveProvider') }}</li>
        <li>{{ t('byokPublic.authorizeKey') }}</li>
      </ol>
      <RouterLink to="/keys" class="btn btn-primary">
        {{ t('byokPublic.openKeys') }}
        <Icon name="arrowRight" size="sm" aria-hidden="true" />
      </RouterLink>
    </section>

    <section id="first-request">
      <h2>{{ t('byokPublic.steps.request.title') }}</h2>
      <p>{{ t('byokPublic.listInstruction') }}</p>
      <BYOKCodeBlock label="GET /byok/v1/models" :command="listModels" />
      <p>{{ t('byokPublic.chatInstruction') }}</p>
      <BYOKCodeBlock label="POST /byok/v1/chat/completions" :command="chat" />
      <p class="byok-client-config">{{ t('byokPublic.clientBase') }} <code>{{ apiBase }}</code></p>
    </section>

    <section id="usage">
      <h2>{{ t('apiQuickstart.checkUsage') }}</h2>
      <p>{{ t('byokPublic.usageHint') }}</p>
    </section>

    <section id="troubleshooting">
      <h2>{{ t('byokPublic.troubleshooting') }}</h2>
      <dl class="byok-errors">
        <div v-for="status in ['401', '403', '404', '429']" :key="status">
          <dt><code>{{ status }}</code></dt>
          <dd>{{ t('byokPublic.errors.' + status) }}</dd>
        </div>
      </dl>
    </section>
  </QuickstartLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { buildBYOKBaseURL } from '@/api/url'
import { useAppStore } from '@/stores'
import BYOKCodeBlock from '@/components/public/BYOKCodeBlock.vue'
import QuickstartLayout from '@/components/public/QuickstartLayout.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const appStore = useAppStore()
const apiBase = computed(() => buildBYOKBaseURL(appStore.cachedPublicSettings?.api_base_url))
const sections = [
  { id: 'prepare', label: 'byokPublic.steps.prepare.title' },
  { id: 'connect', label: 'byokPublic.steps.connect.title' },
  { id: 'first-request', label: 'byokPublic.steps.request.title' },
  { id: 'usage', label: 'apiQuickstart.checkUsage' },
  { id: 'troubleshooting', label: 'byokPublic.troubleshooting' },
]

const shellBase = computed(() => apiBase.value.replace(/'/g, "%27"))
const authorization = '-H "Authorization: Bearer $YUYI_API_KEY"'
const joinShellLines = (lines: string[]) => lines.join(' \\\n  ')
const listModels = computed(() => [
  "export YUYI_API_KEY='YOUR_YUYI_KEY'",
  joinShellLines(["curl -sS '" + shellBase.value + "/models'", authorization]),
].join('\n\n'))
const chat = computed(() => joinShellLines([
  "curl -sS '" + shellBase.value + "/chat/completions'",
  authorization,
  "-H 'Content-Type: application/json'",
  "-d '{\n    \"model\": \"PROVIDER/MODEL_ID\",\n    \"messages\": [{\"role\": \"user\", \"content\": \"Hello!\"}]\n  }'",
]))
</script>
