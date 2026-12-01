<template>
  <li class="model-card">
    <article>
      <header class="model-header">
        <span class="model-mark"><ModelIcon :model="model.id" size="25px" /></span>
        <div class="min-w-0 flex-1">
          <h2 class="model-name"><RouterLink :to="to">{{ model.displayName }}</RouterLink></h2>
          <p class="model-muted text-xs">
            {{ plazaPlatformLabel(model.platform) }}
            <template v-if="model.contextWindow">
              <span aria-hidden="true"> · </span>
              {{ t('modelPlaza.reference.contextShort', { count: compact.format(model.contextWindow) }) }}
            </template>
          </p>
        </div>
        <span v-if="model.discountPercent > 0" class="plaza-discount">{{ t('modelPlaza.reference.discount', {
          fold: (100 - model.discountPercent) / 10,
          percent: model.discountPercent
        }) }}</span>
      </header>

      <button type="button" class="model-id"
        :aria-label="t('modelPlaza.table.copyModelId', { model: model.id })"
        :title="t('modelPlaza.table.copyModelId', { model: model.id })"
        @click="copyToClipboard(model.id)">
        <code>{{ model.id }}</code>
        <Icon :name="copied ? 'check' : 'copy'" size="xs" class="shrink-0" />
      </button>

      <dl class="model-prices">
        <div v-for="charge in primaryCharges" :key="charge.type" class="model-price">
          <dt>
            {{ t(referenceChargeKey(charge.type)) }}
            <span>{{ t(referenceUnitKey(charge.unit)) }}</span>
          </dt>
          <dd><PlazaQuote :charge="charge" :market-usd-to-cny="marketUsdToCny" /></dd>
        </div>
      </dl>

      <dl v-if="secondaryCharges.length" class="model-prices model-extras">
        <div v-for="charge in secondaryCharges" :key="charge.type" class="model-price">
          <dt>
            {{ t(referenceChargeKey(charge.type)) }}
            <span>{{ t(referenceUnitKey(charge.unit)) }}</span>
          </dt>
          <dd><PlazaQuote :charge="charge" :market-usd-to-cny="marketUsdToCny" /></dd>
        </div>
      </dl>

      <footer class="model-footer">
        <PlazaModelHealth :health="health" />
        <RouterLink :to="to" class="model-detail"
          :aria-label="t('modelPlaza.catalog.modelPrice', { model: model.displayName })">
          {{ t('modelPlaza.reference.allCharges', { count: model.charges.length }) }}
          <Icon name="arrowRight" size="xs" />
        </RouterLink>
      </footer>
    </article>
  </li>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { useClipboard } from '@/composables/useClipboard'
import type { PlazaHealth } from '@/api/modelPlaza'
import PlazaModelHealth from './PlazaModelHealth.vue'
import PlazaQuote from './PlazaQuote.vue'
import { plazaPlatformLabel, referenceChargeKey, referenceUnitKey, type ReferenceModel } from './referenceCatalog'

const props = defineProps<{ model: ReferenceModel; to: RouteLocationRaw; health?: PlazaHealth; marketUsdToCny?: number }>()
const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()
const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 2 })
const primaryCharges = computed(() => props.model.charges.slice(0, 2))
const secondaryCharges = computed(() => props.model.charges.slice(2, 4))
</script>

<style scoped>
.model-card {
  display: flex;
  min-width: 0;
  border: 1px solid rgb(var(--ui-border));
  border-radius: var(--ui-radius-panel);
  background: rgb(var(--ui-surface));
  box-shadow: var(--ui-shadow-panel);
  transition: border-color .2s, box-shadow .2s;
}
.model-card:hover, .model-card:focus-within {
  border-color: rgb(var(--theme-primary-400) / .65);
  box-shadow: var(--ui-shadow-panel-hover);
}
article { display: flex; flex: 1; min-width: 0; flex-direction: column; padding: 1rem; }
.model-header { display: flex; align-items: flex-start; gap: .65rem; }
.model-mark {
  display: grid;
  place-items: center;
  flex: none;
  width: 2.5rem;
  height: 2.5rem;
  border-radius: var(--ui-radius-control);
  background: rgb(var(--ui-logo-tile));
  border: 1px solid rgb(var(--ui-border));
}
.model-name { font-size: .975rem; font-weight: 750; line-height: 1.25; overflow-wrap: anywhere; margin-bottom: .24rem; }
.model-name a:hover { color: rgb(var(--ui-link)); }
.model-muted { color: rgb(var(--ui-muted)); }
.model-id {
  display: inline-flex;
  align-self: flex-start;
  align-items: center;
  max-width: 100%;
  gap: .5rem;
  margin: .75rem 0;
  padding: .24rem .45rem;
  border-radius: .35rem;
  background: rgb(var(--ui-canvas));
  color: rgb(var(--ui-muted));
  font-size: .69rem;
  text-align: start;
}
.model-id code { overflow-wrap: anywhere; }
.model-id:hover { color: rgb(var(--ui-link)); background: rgb(var(--ui-selected)); }
.model-prices { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .5rem; }
.model-price { padding: .55rem .6rem; background: rgb(var(--ui-canvas)); border-radius: .55rem; }
.model-price dt { display: flex; flex-wrap: wrap; gap: .1rem .3rem; margin-bottom: .3rem; font-size: .72rem; font-weight: 650; }
.model-price dt span { color: rgb(var(--ui-muted)); font-size: .65rem; font-weight: 400; }
.model-extras { --plaza-price-size: .82rem; padding-block: .4rem .55rem; }
.model-extras .model-price { background: transparent; }
.model-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: .45rem;
  margin-top: auto;
  padding-top: .7rem;
  border-top: 1px solid rgb(var(--ui-border));
  font-size: .69rem;
}
.model-prices + .model-footer { margin-top: auto; }
.model-prices:last-of-type { margin-bottom: .65rem; }
.model-detail { display: inline-flex; align-items: center; gap: .25rem; margin-inline-start: auto; color: rgb(var(--ui-link)); font-weight: 650; }
.model-detail:hover { text-decoration: underline; text-underline-offset: 3px; }
</style>
