<template>
  <div class="auth-shell">
    <aside class="auth-brand" :aria-label="siteName">
      <div v-if="settingsLoaded" class="auth-identity">
        <img v-if="showBrandWordmark" class="auth-wordmark" :src="brandWordmark" :alt="siteName" width="216" height="72" />
        <div v-else class="flex items-center gap-3">
          <img :src="siteLogo || '/brand/yuyiapi-icon.png'" alt="" width="40" height="40" class="shrink-0 rounded-control" />
          <span class="text-xl font-semibold">{{ siteName }}</span>
        </div>
        <p class="auth-description">{{ siteSubtitle }}</p>
      </div>
    </aside>
    <main class="auth-workspace">
      <div class="w-full max-w-md">
        <div class="auth-form card">
          <slot />
        </div>
        <div v-if="$slots.footer" class="mt-5 text-center text-sm">
          <slot name="footer" />
        </div>
        <div class="mt-7 text-center text-xs text-ui-muted">
          &copy; {{ currentYear }} {{ siteName }}
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import brandWordmark from '@/assets/brand/yuyiapi-wordmark.webp'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()
const { t } = useI18n()

const siteName = computed(() => appStore.siteName || 'YuYiAPI')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const showBrandWordmark = computed(() => siteName.value === 'YuYiAPI' && !siteLogo.value)
const siteSubtitle = computed(() => {
  const subtitle = appStore.cachedPublicSettings?.site_subtitle?.trim()
  return subtitle && subtitle !== 'Subscription to API Conversion Platform' ? subtitle : t('home.heroDescription')
})
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-shell {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  min-height: 100vh;
  background: rgb(var(--ui-canvas));
  color: rgb(var(--ui-foreground));
}

.auth-brand {
  position: relative;
  isolation: isolate;
  display: grid;
  place-items: center;
  padding: clamp(1.25rem, 5vw, 4rem);
  overflow: hidden;
  background:
    radial-gradient(ellipse at 18% 79%, rgb(var(--ui-code-signal) / .16), transparent 57%),
    radial-gradient(ellipse at 82% 15%, rgb(var(--ui-code-glow) / .33), transparent 62%),
    rgb(var(--ui-code-depth));
  color: rgb(var(--ui-code-text));
}

.auth-brand::before {
  position: absolute;
  z-index: -1;
  inset: 0;
  background: repeating-radial-gradient(ellipse at 28% 70%, transparent 0 30px, rgb(var(--ui-code-accent) / .14) 31px 32px, transparent 33px 55px);
  mask-image: linear-gradient(155deg, transparent 18%, #000);
  content: '';
}

.auth-identity {
  width: min(100%, 24rem);
  overflow-wrap: anywhere;
}

.auth-wordmark {
  width: min(100%, 15rem);
  height: auto;
}

.auth-description {
  margin-top: 1rem;
  color: rgb(var(--ui-code-muted));
  line-height: 1.75;
}

.auth-workspace {
  display: grid;
  align-items: center;
  justify-items: center;
  padding: clamp(1rem, 4vw, 3rem);
}

.auth-form {
  padding: clamp(1.25rem, 4vw, 2rem);
}

@media (max-width: 49rem) {
  .auth-shell {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
  }

  .auth-identity { width: min(100%, 28rem); }
  .auth-wordmark { width: min(100%, 10rem); }
  .auth-description { display: none; }
}
</style>
