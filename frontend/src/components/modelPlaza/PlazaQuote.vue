<template>
  <div class="quote">
    <div v-for="{ currency, sale, base } in quotes" :key="currency" class="quote-line" :class="'quote-' + currency">
      <strong class="quote-current">
        <span class="sr-only">{{ t('modelPlaza.reference.retailPrice') + ' · ' + t('modelPlaza.reference.currency.' + currency) }} </span>
        {{ formatQuote(sale, currency) }}
      </strong>
      <s v-if="showOriginal && base !== undefined && sale < base" class="quote-original">
        <span class="sr-only">{{ t(currency === 'cny' ? 'modelPlaza.reference.marketBasePrice' : 'modelPlaza.reference.basePrice') }} </span>
        {{ formatQuote(base, currency) }}
      </s>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatQuote, type QuoteCurrency, type ReferenceCharge } from './referenceCatalog'

const props = defineProps<{ charge: ReferenceCharge; marketUsdToCny?: number }>()
const { t } = useI18n()
const showOriginal = computed(() => props.charge.billing.sale < props.charge.billing.base)
const quotes = computed<Array<{ currency: QuoteCurrency; sale: number; base?: number }>>(() => [
  { currency: 'billing', ...props.charge.billing },
  {
    currency: 'cny',
    sale: props.charge.cny.sale,
    base: props.marketUsdToCny === undefined ? undefined : props.charge.billing.base * props.marketUsdToCny
  }
])
</script>

<style scoped>
.quote {
  display: grid;
  gap: .16rem;
  font-variant-numeric: tabular-nums;
}
.quote-line {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  column-gap: .45rem;
}
.quote-current { color: rgb(var(--ui-foreground)); font-weight: 700; }
.quote-billing .quote-current { color: rgb(var(--ui-link)); font-size: var(--plaza-price-size, 1rem); }
.quote-cny .quote-current { font-size: .75rem; }
.quote-original { color: rgb(var(--ui-muted)); font-size: .6875rem; white-space: nowrap; }
</style>
