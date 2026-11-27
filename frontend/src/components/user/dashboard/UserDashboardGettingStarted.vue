<template>
  <section class="card px-5 py-5 sm:px-6" aria-labelledby="dashboard-getting-started">
    <h2 id="dashboard-getting-started" class="text-lg font-semibold text-gray-900 dark:text-white">
      {{ t('dashboard.gettingStarted.title') }}
    </h2>
    <ol class="mt-4 grid gap-3 md:grid-cols-3">
      <li v-if="canRecharge && balance <= 0" class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="font-medium text-gray-900 dark:text-white">{{ t('dashboard.gettingStarted.fund') }}</h3>
        <p class="mt-1 text-sm text-gray-600 dark:text-dark-300">{{ t('dashboard.gettingStarted.fundHint') }}</p>
        <RouterLink to="/purchase" class="btn btn-secondary mt-3">
          {{ t('dashboard.gettingStarted.topUp') }}
        </RouterLink>
      </li>
      <li class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="font-medium text-gray-900 dark:text-white">{{ t('dashboard.gettingStarted.key') }}</h3>
        <p class="mt-1 text-sm text-gray-600 dark:text-dark-300">{{ t('dashboard.gettingStarted.keyHint') }}</p>
        <RouterLink to="/keys" class="btn mt-3" :class="hasActiveKey ? 'btn-secondary' : 'btn-primary'">
          {{ t(hasActiveKey ? 'dashboard.gettingStarted.openKeys' : 'dashboard.createApiKey') }}
        </RouterLink>
      </li>
      <li class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
        <h3 class="font-medium text-gray-900 dark:text-white">{{ t('dashboard.gettingStarted.request') }}</h3>
        <p class="mt-1 text-sm text-gray-600 dark:text-dark-300">{{ t('dashboard.gettingStarted.requestHint') }}</p>
        <RouterLink to="/usage" class="btn btn-secondary mt-3">{{ t('dashboard.viewUsage') }}</RouterLink>
      </li>
    </ol>
    <div class="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm font-medium text-primary-700 dark:text-primary-300">
      <RouterLink to="/quickstart" class="hover:underline">{{ t('dashboard.gettingStarted.guide') }}</RouterLink>
      <RouterLink v-if="showModelPrices" to="/pricing" class="hover:underline">
        {{ t('dashboard.gettingStarted.prices') }}
      </RouterLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

defineProps<{ balance: number; hasActiveKey: boolean }>()

const { t } = useI18n()
const appStore = useAppStore()
const canRecharge = computed(() => {
  const settings = appStore.cachedPublicSettings
  return settings?.payment_enabled === true && resolveSiteBillingMode(settings) !== 'subscription_only'
})
const showModelPrices = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
</script>
