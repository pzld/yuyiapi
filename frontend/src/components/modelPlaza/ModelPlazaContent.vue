<template>
  <div class="plaza">
    <template v-if="activeModel">
      <RouterLink :to="listLink" class="mb-6 inline-flex items-center gap-2 text-sm font-medium text-primary-600 dark:text-primary-300">
        <Icon name="arrowLeft" size="sm" />
        {{ t('modelPlaza.catalog.back') }}
      </RouterLink>
      <header class="flex items-center gap-4">
        <span class="model-mark"><ModelIcon :model="activeModel.id" size="26px" /></span>
        <div class="min-w-0">
          <h1 class="break-words text-2xl font-bold sm:text-3xl">{{ activeModel.displayName }}</h1>
          <p class="plaza-muted mt-1 break-words font-mono text-sm">{{ activeModel.id }}</p>
        </div>
      </header>
      <PlazaReferenceDetail
        :model="activeModel"
        :health="modelHealth(activeModel)"
        :market-usd-to-cny="exchangeRate?.usd_to_cny"
        :exchange-description="exchangeDescription"
        class="mt-6"
      />
    </template>

    <template v-else>
      <header class="plaza-intro">
        <h1 class="plaza-title">{{ t('modelPlaza.title') }}</h1>
        <p class="plaza-muted mt-2 text-sm">{{ t('modelPlaza.description') }}</p>
      </header>
      <div class="plaza-catalog">
        <PlazaFilterBar
          :platforms="platformOptions"
          :total="catalog.length"
          :platform="selectedPlatform"
          :active="hasFilters"
          @update:platform="selectedPlatform = $event"
          @reset="resetFilters"
        />

        <section class="min-w-0" :aria-label="t('modelPlaza.catalog.browse')">
          <div class="plaza-toolbar">
            <div>
              <p class="text-sm font-semibold" aria-live="polite">
                {{ t('modelPlaza.catalog.results', { count: visibleModels.length, total: catalog.length }) }}
              </p>
              <p class="plaza-muted mt-1 text-xs">
                {{ exchangeDescription }}
              </p>
            </div>
            <div class="plaza-search">
              <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchQuery"
                type="search"
                class="input h-10 w-full pl-9"
                :aria-label="t('modelPlaza.filters.searchPlaceholder')"
                :placeholder="t('modelPlaza.filters.searchPlaceholder')"
              />
            </div>
          </div>

          <p v-if="route.query.model" class="plaza-muted mb-4 text-sm">{{ t('modelPlaza.catalog.unavailable') }}</p>
          <ul v-if="visibleModels.length" class="plaza-list">
            <PlazaModelCard
              v-for="model in visibleModels"
              :key="model.platform + '/' + model.id"
              :health="modelHealth(model)"
              :market-usd-to-cny="exchangeRate?.usd_to_cny"
              :model="model"
              :to="{ query: { ...listLink.query, model: model.id, platform: model.platform } }"
            />
          </ul>
          <div v-else class="plaza-state">
            {{ t('modelPlaza.noSearchResult') }}
            <button type="button" class="font-medium text-primary-600 hover:underline dark:text-primary-300" @click="resetFilters">
              {{ t('modelPlaza.catalog.reset') }}
            </button>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaModelCard from './PlazaModelCard.vue'
import PlazaReferenceDetail from './PlazaReferenceDetail.vue'
import { getPlazaExchangeRate, getPlazaHealth, type PlazaExchangeRate, type PlazaHealth } from '@/api/modelPlaza'
import { plazaPlatformLabel, referenceCatalog, type ReferenceModel } from './referenceCatalog'

const { t, d, n } = useI18n()
const route = useRoute()
const selectedPlatform = ref('')
const searchQuery = ref('')
const health = ref(new Map<string, PlazaHealth>())
const exchangeRate = ref<PlazaExchangeRate | null>(null)
let plazaRequest: AbortController | undefined
let exchangeTimer: ReturnType<typeof setInterval> | undefined

const exchangeDescription = computed(() => {
  const retail = t('modelPlaza.reference.exchange', { rate: referenceCatalog.yuanPerBillingDollar })
  const market = exchangeRate.value
  if (!market) return retail
  return retail + ' · ' + t('modelPlaza.reference.marketExchange', {
    rate: n(market.usd_to_cny, { maximumFractionDigits: 5 }),
    time: d(new Date(market.published_at), {
      timeZone: 'Asia/Shanghai', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit'
    })
  })
})

function healthKey(platform: string, model: string) {
  return platform.toLowerCase() + '/' + model.toLowerCase()
}

function modelHealth(model: ReferenceModel) {
  return health.value.get(healthKey(model.platform, model.id))
}

async function refreshExchangeRate(signal: AbortSignal) {
  try {
    exchangeRate.value = await getPlazaExchangeRate(signal)
  } catch {
    // Dollar prices and the RMB sale price can always be shown.
    exchangeRate.value = null
  }
}

onMounted(() => {
  plazaRequest = new AbortController()
  const { signal } = plazaRequest
  void getPlazaHealth(signal).then(items => {
    health.value = new Map(items.map(item => [healthKey(item.platform, item.model), item]))
  }).catch(() => {
    // Quotes remain usable when monitoring is unavailable or disabled.
  })
  void refreshExchangeRate(signal)
  exchangeTimer = setInterval(() => void refreshExchangeRate(signal), 5 * 60 * 1000)
})
onUnmounted(() => {
  plazaRequest?.abort()
  clearInterval(exchangeTimer)
})

const listLink = computed(() => ({ query: { embedded: route.query.embedded } }))
const hasFilters = computed(() => Boolean(selectedPlatform.value || searchQuery.value.trim()))

function platformPriority(platform: string) {
  return platform === 'openai' ? 0 : 1
}

const catalog = [...referenceCatalog.models].sort((a, b) =>
  platformPriority(a.platform) - platformPriority(b.platform)
  || a.displayName.localeCompare(b.displayName, undefined, { numeric: true })
)

const counts = new Map<string, number>()
for (const model of catalog) counts.set(model.platform, (counts.get(model.platform) ?? 0) + 1)
const platformOptions = [...counts].map(([id, count]) => ({ id, count }))
  .sort((a, b) =>
    platformPriority(a.id) - platformPriority(b.id)
    || plazaPlatformLabel(a.id).localeCompare(plazaPlatformLabel(b.id))
  )

const visibleModels = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return catalog.filter(model =>
    (!selectedPlatform.value || model.platform === selectedPlatform.value) &&
    [model.id, model.displayName, plazaPlatformLabel(model.platform)].some(value => value.toLowerCase().includes(query))
  )
})

const activeModel = computed(() => catalog.find(model =>
  model.id === route.query.model && model.platform === route.query.platform
))

function resetFilters() {
  selectedPlatform.value = ''
  searchQuery.value = ''
}
</script>

<style scoped>
.plaza { color: rgb(var(--ui-foreground)); }
.plaza-muted { color: rgb(var(--ui-muted)); }
.plaza-intro { padding: clamp(1.5rem, 5vw, 4.25rem) 0 clamp(1.8rem, 5vw, 4rem); text-align: center; }
.plaza-title { font-size: clamp(2rem, 5vw, 3.25rem); font-weight: 780; line-height: 1.15; letter-spacing: -.045em; }
.plaza-catalog { display: grid; gap: 1.25rem; }
section { container-type: inline-size; }
.plaza-toolbar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .75rem 1rem; margin-bottom: 1rem; }
.plaza-search { position: relative; width: min(100%, 19rem); color: rgb(var(--ui-muted)); }
.plaza-list { display: grid; grid-template-columns: minmax(0, 1fr); gap: .875rem; margin: 0; padding: 0; list-style: none; }
@container (min-width: 38rem) { .plaza-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@container (min-width: 62rem) { .plaza-list { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
.plaza :deep(.plaza-discount) {
  flex: none;
  padding: .22rem .48rem;
  border-radius: .375rem;
  background: rgb(var(--ui-selected));
  color: rgb(var(--ui-link));
  font-size: .72rem;
  font-weight: 750;
  white-space: nowrap;
}
.plaza-state { min-height: 10rem; display: grid; place-content: center; gap: .65rem; padding: 1.5rem; text-align: center; border: 1px dashed rgb(var(--ui-border-strong)); border-radius: var(--ui-radius-panel); color: rgb(var(--ui-muted)); }
.model-mark { display: grid; place-items: center; flex: none; width: 3rem; height: 3rem; border-radius: var(--ui-radius-control); border: 1px solid rgb(var(--ui-border)); background: rgb(var(--ui-logo-tile)); }
@media (min-width: 1024px) { .plaza-catalog { grid-template-columns: 12rem minmax(0, 1fr); align-items: start; gap: 1.25rem; } }
</style>
