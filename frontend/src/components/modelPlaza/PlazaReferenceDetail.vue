<template>
  <section class="detail">
    <div class="detail-header">
      <div>
        <h2 class="text-lg font-semibold">{{ t('modelPlaza.reference.quoteTitle') }}</h2>
        <p class="detail-muted mt-1 text-sm">{{ exchangeDescription }}</p>
      </div>
      <span v-if="discount" class="plaza-discount">{{ t('modelPlaza.reference.discount', discount) }}</span>
    </div>

    <dl v-if="model.contextWindow || model.maxOutputTokens" class="flex flex-wrap gap-x-8 gap-y-3 text-sm">
      <div v-if="model.contextWindow">
        <dt class="detail-muted">{{ t('modelPlaza.reference.context') }}</dt>
        <dd class="mt-1 font-semibold tabular-nums">{{ n(model.contextWindow) }}</dd>
      </div>
      <div v-if="model.maxOutputTokens">
        <dt class="detail-muted">{{ t('modelPlaza.reference.outputLimit') }}</dt>
        <dd class="mt-1 font-semibold tabular-nums">{{ n(model.maxOutputTokens) }}</dd>
      </div>
    </dl>

    <PlazaModelHealth v-if="health" :health="health" show-date />

    <table v-if="model.charges.length" class="detail-table">
      <thead>
        <tr>
          <th scope="col">{{ t('modelPlaza.reference.item') }}</th>
          <th scope="col">{{ t('modelPlaza.reference.priceLegend') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="charge in model.charges" :key="charge.type">
          <th scope="row">
            {{ t(referenceChargeKey(charge.type)) }}
            <span class="detail-muted block text-xs font-normal">{{ t(referenceUnitKey(charge.unit)) }}</span>
          </th>
          <td><PlazaQuote :charge="charge" :market-usd-to-cny="marketUsdToCny" /></td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PlazaHealth } from '@/api/modelPlaza'
import PlazaModelHealth from './PlazaModelHealth.vue'
import PlazaQuote from './PlazaQuote.vue'
import { modelCnyDiscount, referenceChargeKey, referenceUnitKey, type ReferenceModel } from './referenceCatalog'

const props = defineProps<{ model: ReferenceModel; health?: PlazaHealth; marketUsdToCny?: number; exchangeDescription: string }>()
const { t, n } = useI18n()
const discount = computed(() => modelCnyDiscount(props.model, props.marketUsdToCny))
</script>

<style scoped>
.detail {
  display: grid;
  gap: 1.25rem;
  padding: clamp(1rem, 3vw, 1.5rem);
  border: 1px solid rgb(var(--ui-border));
  border-radius: var(--ui-radius-panel);
  background: rgb(var(--ui-surface));
}
.detail-header { display: flex; align-items: flex-start; justify-content: space-between; gap: .75rem; }
.detail-muted { color: rgb(var(--ui-muted)); }
.detail-table { width: 100%; text-align: start; font-size: .875rem; }
.detail-table th, .detail-table td { padding: .65rem .5rem; text-align: start; }
.detail-table thead th { color: rgb(var(--ui-muted)); background: rgb(var(--ui-canvas)); font-weight: 600; }
.detail-table tbody tr + tr { border-top: 1px solid rgb(var(--ui-border)); }
.detail-table tbody th { font-weight: 600; }
</style>
