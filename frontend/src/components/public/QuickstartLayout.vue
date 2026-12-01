<template>
  <BYOKPublicLayout>
    <main class="byok-container byok-guide">
      <aside class="byok-guide-rail">
        <nav :aria-label="t('byokPublic.onThisPage')">
          <p>{{ t('byokPublic.onThisPage') }}</p>
          <ol>
            <li v-for="section in sections" :key="section.id">
              <a :href="'#' + section.id">{{ t(section.label) }}</a>
            </li>
          </ol>
        </nav>
      </aside>

      <article class="byok-guide-article">
        <header>
          <h1>{{ title }}</h1>
          <p class="byok-lead mt-4">{{ description }}</p>
        </header>
        <slot />
      </article>
    </main>
  </BYOKPublicLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BYOKPublicLayout from '@/components/public/BYOKPublicLayout.vue'

defineProps<{
  title: string
  description: string
  sections: readonly { id: string; label: string }[]
}>()

const { t } = useI18n()
</script>
