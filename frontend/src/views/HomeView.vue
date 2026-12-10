<template>
  <BYOKHomeView v-if="appStore.byokOnly" />
  <div v-else-if="hasHomeContent" class="min-h-screen">
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- Custom HTML is configured by site administrators. -->
    <div v-else v-html="homeContent"></div>
  </div>

  <div v-else class="home" :class="{ 'home--compact': compactHomeEnabled }"
    :data-testid="compactHomeEnabled ? 'compact-home' : undefined">
    <header class="home-header">
      <nav class="home-wrap home-nav">
        <div class="home-brand">
          <img
            v-if="showBrandWordmark"
            :src="brandWordmark"
            :alt="siteName"
            class="home-brand-wordmark"
            width="156"
            height="52"
          />
          <template v-else>
            <img :src="siteLogo || '/brand/yuyiapi-favicon.png'" alt="" width="36" height="36" />
            <span>{{ siteName }}</span>
          </template>
        </div>

        <div class="home-nav-actions">
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="home-nav-link"
            :aria-label="t('dashboard.gettingStarted.prices')"
          >
            <Icon name="grid" size="sm" />
            <span>{{ t('dashboard.gettingStarted.prices') }}</span>
          </router-link>
          <RouterLink v-if="!appStore.backendModeEnabled" to="/enterprise" class="home-nav-link" :aria-label="t('enterprise.title')">
            <Icon name="users" size="sm" aria-hidden="true" />
            <span>{{ t('enterprise.title') }}</span>
          </RouterLink>
          <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="home-nav-link" :aria-label="t('home.viewDocs')">
            <Icon name="book" size="sm" />
            <span>{{ t('home.docs') }}</span>
          </a>
          <LocaleSwitcher />
          <button
            type="button"
            class="home-nav-link"
            :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="sm" />
          </button>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-nav-link home-nav-account">
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
          <router-link v-if="showRegistration" to="/register" class="btn btn-primary home-nav-account">
            {{ t('auth.signUp') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex-1">
      <section class="home-hero" aria-labelledby="home-title">
        <div class="home-wrap home-hero-inner">
          <div class="home-intro">
            <h1 id="home-title">
              <span>{{ t('home.heroSubtitle') }}</span>
              <span>{{ t('home.heroAccent') }}</span>
            </h1>
            <p class="home-intro-description">{{ siteSubtitle }}</p>
            <ul v-if="signupCredit || showOneClickSetup" class="home-benefits">
              <li v-if="signupCredit" class="home-benefit home-benefit--credit">
                <Icon name="gift" size="sm" aria-hidden="true" />
                <span>{{ t('home.signupCredit', { amount: signupCredit }) }}</span>
              </li>
              <li v-if="showOneClickSetup">
                <router-link to="/legal/api-quickstart#connect-client" class="home-benefit home-benefit--link">
                  <Icon name="bolt" size="sm" aria-hidden="true" />
                  <span>{{ t('home.oneClickSetup') }}</span>
                  <Icon name="arrowRight" size="sm" aria-hidden="true" />
                </router-link>
              </li>
            </ul>
            <div class="home-hero-actions">
              <router-link :to="entryPath" class="btn home-start">
                {{ t(entryLabel) }}
                <Icon name="arrowRight" size="sm" />
              </router-link>
              <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="btn home-docs">
                <Icon name="book" size="sm" />
                {{ t('home.viewDocs') }}
              </a>
            </div>
          </div>

          <figure v-if="!compactHomeEnabled" class="terminal-container">
            <figcaption class="terminal-heading">
              <span><Icon name="terminal" size="sm" /> {{ t('home.requestExample') }}</span>
              <span class="terminal-dots" aria-hidden="true"><i></i><i></i><i></i></span>
            </figcaption>
            <div class="terminal-body">
              <div class="terminal-endpoint"><span>GET</span><code>/v1/models</code></div>
              <pre><code><span class="terminal-accent">curl</span> "{{ apiOrigin }}/v1/models" \
  <span class="terminal-muted">-H</span> "Authorization: Bearer YOUR_API_KEY"</code></pre>
            </div>
          </figure>
        </div>
      </section>

      <div class="home-wrap home-details">
        <HomePlatformList v-if="!appStore.backendModeEnabled" />

        <ul v-if="!compactHomeEnabled" class="home-features">
          <li v-for="feature in features" :key="feature.title" class="home-feature">
            <span class="home-feature-icon" aria-hidden="true"><Icon :name="feature.icon" size="md" /></span>
            <div>
              <h2>{{ t(`home.features.${feature.title}`) }}</h2>
              <p>{{ t(`home.features.${feature.description}`) }}</p>
            </div>
          </li>
        </ul>
      </div>
    </main>

    <footer class="home-footer">
      <div class="home-wrap">
        <p>&copy; {{ currentYear }} {{ siteName }}</p>
        <a :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import brandWordmark from '@/assets/brand/yuyiapi-wordmark.webp'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import HomePlatformList from '@/components/public/HomePlatformList.vue'
import BYOKHomeView from '@/views/public/BYOKHomeView.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'YuYiAPI')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const showBrandWordmark = computed(() => siteName.value === 'YuYiAPI' && !siteLogo.value)
const siteSubtitle = computed(() => {
  const configuredSubtitle = appStore.cachedPublicSettings?.site_subtitle?.trim()
  if (!configuredSubtitle || configuredSubtitle === 'Subscription to API Conversion Platform') {
    return t('home.heroDescription')
  }
  return configuredSubtitle
})
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '') || '/legal/api-quickstart')
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// Theme
const isDark = ref(document.documentElement.classList.contains('dark'))

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const showRegistration = computed(() =>
  !isAuthenticated.value && !appStore.backendModeEnabled && appStore.cachedPublicSettings?.registration_enabled === true
)
const signupCredit = computed(() => {
  const amount = appStore.cachedPublicSettings?.email_signup_credit
  if (!showRegistration.value || amount === undefined || !Number.isFinite(amount) || amount <= 0) return ''
  return '$' + amount.toLocaleString('en-US', { useGrouping: false, maximumFractionDigits: 20 })
})
const showOneClickSetup = computed(
  () => !appStore.backendModeEnabled && appStore.cachedPublicSettings?.hide_ccs_import_button === false
)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const entryPath = computed(() => isAuthenticated.value ? dashboardPath.value : showRegistration.value ? '/register' : '/login')
const entryLabel = computed(() => {
  if (isAuthenticated.value) return 'home.goToDashboard'
  return showRegistration.value ? 'home.freeRegistration' : 'home.getStarted'
})

const features = [
  { icon: 'server', title: 'unifiedGateway', description: 'unifiedGatewayDesc' },
  { icon: 'swap', title: 'multiAccount', description: 'multiAccountDesc' },
  { icon: 'chart', title: 'balanceQuota', description: 'balanceQuotaDesc' },
] as const

// Current year for footer
const apiOrigin = window.location.origin
const currentYear = computed(() => new Date().getFullYear())

// Toggle theme
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

// Initialize theme
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  ) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

onMounted(() => {
  initTheme()

  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped src="./home.css"></style>
