<template>
  <div class="byok-site min-h-screen">
    <header class="byok-header">
      <div class="byok-container flex min-h-16 flex-wrap items-center justify-between gap-x-5 gap-y-2 py-2">
        <RouterLink to="/home" class="byok-brand">
          <img
            v-if="showBrandWordmark"
            :src="brandWordmark"
            :alt="siteName"
            width="144"
            height="48"
            class="byok-brand-wordmark"
          />
          <template v-else>
            <img :src="siteLogo || '/brand/yuyiapi-icon.png'" alt="" width="32" height="32" class="rounded-md object-contain" />
            <span>{{ siteName }}</span>
          </template>
        </RouterLink>
        <nav class="flex flex-wrap items-center gap-2 sm:gap-4" :aria-label="t('byokPublic.navigation')">
          <RouterLink :to="guidePath" class="byok-nav-link">{{ guideLabel }}</RouterLink>
          <LocaleSwitcher />
          <button
            type="button"
            class="byok-icon-button"
            :aria-label="t(isDark ? 'home.switchToLight' : 'home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="sm" aria-hidden="true" />
          </button>
          <RouterLink :to="authStore.isAuthenticated ? '/keys' : '/login'" class="btn btn-secondary min-h-10 px-3 py-1.5">
            {{ t(authStore.isAuthenticated ? 'home.dashboard' : 'home.login') }}
          </RouterLink>
          <RouterLink v-if="showRegistration" to="/register" class="btn btn-primary min-h-10 px-3 py-1.5">
            {{ t('auth.signUp') }}
          </RouterLink>
        </nav>
      </div>
    </header>

    <slot />

    <footer class="byok-footer">
      <div class="byok-container flex flex-wrap items-center justify-between gap-3 py-6">
        <span>&copy; {{ year }} {{ siteName }}</span>
        <RouterLink :to="guidePath" class="byok-nav-link">{{ guideLabel }}</RouterLink>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import brandWordmark from '@/assets/brand/yuyiapi-wordmark.webp'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import '@/styles/byok-public.css'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => appStore.siteName || 'YuYiAPI')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo, { allowRelative: true, allowDataUrl: true }))
const showBrandWordmark = computed(() => siteName.value === 'YuYiAPI' && !siteLogo.value)
const guidePath = computed(() => appStore.byokOnly ? '/quickstart' : '/legal/api-quickstart')
const guideLabel = computed(() => t(appStore.byokOnly ? 'byokPublic.guide' : 'apiQuickstart.title'))
const showRegistration = computed(() =>
  !authStore.isAuthenticated && !appStore.backendModeEnabled && appStore.cachedPublicSettings?.registration_enabled === true
)
const year = new Date().getFullYear()
const isDark = ref(document.documentElement.classList.contains('dark'))

function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}
</script>
