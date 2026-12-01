<template>
  <BYOKPublicLayout>
    <main data-testid="byok-home">
      <section class="byok-hero">
        <div class="byok-container byok-hero-layout">
          <div class="byok-hero-copy">
            <p class="byok-product-label">{{ t('byokPublic.productName', { siteName }) }}</p>
            <h1 class="byok-display">
              {{ t('byokPublic.homeTitle') }}
              <span>{{ t('byokPublic.homeTitleAccent') }}</span>
            </h1>
            <p class="byok-lead">{{ t('byokPublic.homeDescription') }}</p>
            <div class="byok-hero-actions">
              <RouterLink :to="startPath" class="btn btn-primary">
                {{ t('home.byokStart') }}
                <Icon name="arrowRight" size="sm" aria-hidden="true" />
              </RouterLink>
              <RouterLink to="/quickstart" class="btn btn-secondary">{{ t('byokPublic.guide') }}</RouterLink>
            </div>
          </div>

          <figure class="byok-terminal">
            <figcaption class="byok-terminal-header">
              <Icon name="terminal" size="sm" aria-hidden="true" />
              {{ t('byokPublic.requestExample') }}
            </figcaption>
            <div class="byok-terminal-body">
              <div class="byok-terminal-endpoint">
                <span>POST</span>
                <code>/byok/v1/chat/completions</code>
              </div>
              <pre><code><span class="byok-code-muted">Authorization:</span> Bearer $YUYI_API_KEY

{
  <span class="byok-code-muted">"model":</span> <span class="byok-code-value">"deepseek/deepseek-chat"</span>,
  <span class="byok-code-muted">"messages":</span> [
    { "role": "user", "content": "Hello!" }
  ]
}</code></pre>
            </div>
            <div class="byok-terminal-footer">
              <RouterLink to="/quickstart#first-request" class="byok-terminal-link">
                {{ t('byokPublic.sendFirstRequest') }}
                <Icon name="arrowRight" size="sm" aria-hidden="true" />
              </RouterLink>
            </div>
          </figure>
        </div>
      </section>

      <section v-if="providers.length" class="byok-provider-section">
        <div class="byok-container byok-provider-layout">
          <div>
            <h2 class="byok-section-title">{{ t('byokPublic.providersTitle') }}</h2>
            <p class="byok-lead">{{ t('byokPublic.providersDescription') }}</p>
          </div>
          <ul class="byok-provider-list" data-testid="byok-provider-list">
            <li v-for="provider in providers" :key="provider.id" class="byok-provider-card">
              <span class="byok-provider-icon" aria-hidden="true">
                <ModelIcon :model="providerIconNames[provider.id] ?? provider.id" size="1.375rem" />
              </span>
              <span>{{ provider.name }}</span>
            </li>
          </ul>
        </div>
      </section>

      <section class="byok-container byok-home-workflow">
        <h2 class="byok-section-title">{{ t('byokPublic.workflowTitle') }}</h2>
        <ol class="byok-workflow">
          <li v-for="(step, index) in steps" :key="step">
            <span class="byok-step-number" aria-hidden="true">{{ index + 1 }}</span>
            <h3>{{ t('byokPublic.steps.' + step + '.title') }}</h3>
            <p>{{ t('byokPublic.steps.' + step + '.summary') }}</p>
          </li>
        </ol>
        <RouterLink to="/quickstart" class="btn btn-secondary">
          {{ t('byokPublic.guide') }}
          <Icon name="arrowRight" size="sm" aria-hidden="true" />
        </RouterLink>
      </section>
    </main>
  </BYOKPublicLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import ModelIcon from '@/components/common/ModelIcon.vue'
import BYOKPublicLayout from '@/components/public/BYOKPublicLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import '@/styles/byok-home.css'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => appStore.siteName || 'YuYiAPI')
const providers = computed(() => appStore.cachedPublicSettings?.byok_providers ?? [])
const steps = ['prepare', 'connect', 'request']
const providerIconNames: Record<string, string> = {
  anthropic: 'claude',
  ark: 'doubao',
  siliconflow: 'siliconcloud',
}

const startPath = computed(() => {
  if (authStore.isAuthenticated) return '/keys'
  return appStore.cachedPublicSettings?.registration_enabled && !appStore.backendModeEnabled ? '/register' : '/login'
})
</script>
