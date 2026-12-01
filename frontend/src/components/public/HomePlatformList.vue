<template>
  <section class="provider-catalog" aria-labelledby="home-platforms-title">
    <h2 id="home-platforms-title">{{ t('home.supportedPlatforms.title') }}</h2>
    <p class="provider-description">{{ t('home.supportedPlatforms.description') }}</p>
    <ul class="platform-list" :class="{ 'platform-list--zh': showProductNames }" data-testid="home-supported-platforms">
      <li v-for="platform in supportedPlatforms" :key="platform.id">
        <span class="provider-icon" aria-hidden="true">
          <ModelIcon :model="platform.id === 'anthropic' ? 'claude' : platform.id" size="22px" />
        </span>
        <span v-if="showProductNames" class="provider-label">
          <span class="provider-name">{{ platform.product }}</span>
          <span class="provider-company">{{ platform.company }}</span>
        </span>
        <span v-else class="provider-name">{{ platform.display_name }}</span>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { listPlatforms } from '@/constants/platformCatalog'

const { t, locale } = useI18n()
const showProductNames = computed(() => locale.value === 'zh')
const featuredPlatformLabels = new Map([
  ['anthropic', { product: 'Claude', company: 'Anthropic' }],
  ['openai', { product: 'ChatGPT', company: 'OpenAI' }],
  ['gemini', { product: 'Gemini', company: 'Google' }],
  ['grok', { product: 'Grok', company: 'xAI' }],
  ['kimi', { product: 'Kimi', company: '月之暗面' }],
  ['zhipu', { product: 'GLM', company: '智谱 AI' }],
  ['deepseek', { product: 'DeepSeek', company: '深度求索' }],
  ['minimax', { product: 'MiniMax', company: '稀宇科技' }],
])
const supportedPlatforms = computed(() =>
  listPlatforms().flatMap(platform => {
    const label = featuredPlatformLabels.get(platform.id)
    return label ? [{ ...platform, ...label }] : []
  }),
)
</script>

<style scoped>
.provider-catalog {
  min-width: 0;
}

.provider-catalog h2 {
  font-size: clamp(1.5rem, 3vw, 2.125rem);
  font-weight: 680;
  letter-spacing: -.045em;
}

.provider-description {
  margin: .5rem 0 1.375rem;
  color: rgb(var(--ui-muted));
  font-size: .875rem;
}

.platform-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 9.5rem), 1fr));
  gap: .625rem;
}

.platform-list li {
  display: flex;
  align-items: center;
  gap: .625rem;
  min-width: 0;
  padding: .625rem;
  border: 1px solid rgb(var(--ui-border));
  border-radius: var(--ui-radius-panel);
  background: rgb(var(--ui-surface));
}

.provider-icon {
  display: grid;
  place-items: center;
  width: 2.5rem;
  height: 2.5rem;
  flex: none;
  border-radius: var(--ui-radius-control);
  border: 1px solid rgb(var(--ui-border));
  background: rgb(var(--ui-logo-tile));
}

.provider-name {
  min-width: 0;
  overflow-wrap: anywhere;
  font-size: .9375rem;
  font-weight: 650;
}

.platform-list--zh {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.platform-list--zh li {
  min-height: 4.25rem;
  padding: .75rem;
}

.provider-label {
  display: grid;
  gap: .2rem;
  min-width: 0;
  line-height: 1.25;
}

.provider-company {
  color: rgb(var(--ui-muted));
  font-size: .75rem;
  overflow-wrap: anywhere;
}

@media (max-width: 42rem) {
  .platform-list--zh {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .platform-list--zh li {
    padding: .625rem;
  }

  .platform-list--zh .provider-icon {
    width: 2rem;
    height: 2rem;
  }
}
</style>
