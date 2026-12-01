<template>
  <div v-if="health" class="model-health" :title="asOf">
    <span class="health-rate" :aria-label="t('modelPlaza.reference.successRate') + ' ' + successRate">
      <span class="health-dot" :class="health.state" aria-hidden="true"></span>
      {{ t('modelPlaza.reference.successRate') }} <strong>{{ successRate }}</strong>
    </span>
    <span v-if="health.ttft_p50_ms != null">
      {{ t('modelPlaza.reference.ttft') }} <strong>{{ latency }}</strong>
    </span>
    <span v-if="showDate">{{ asOf }}</span>
  </div>
  <span v-else class="model-health">{{ t('modelPlaza.reference.healthPending') }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PlazaHealth } from '@/api/modelPlaza'

const props = defineProps<{ health?: PlazaHealth; showDate?: boolean }>()
const { t, n, d } = useI18n()
const successRate = computed(() => props.health
  ? n(props.health.success_rate, { style: 'percent', maximumFractionDigits: 2 })
  : '')
const latency = computed(() => {
  const ms = props.health?.ttft_p50_ms
  if (ms == null) return ''
  return ms >= 1000 ? `${n(ms / 1000, { maximumFractionDigits: 2 })} s` : `${n(ms)} ms`
})
const asOf = computed(() => props.health
  ? t('modelPlaza.reference.healthAsOf', { time: d(new Date(props.health.data_through), { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }) })
  : '')
</script>

<style scoped>
.model-health { display: flex; flex-wrap: wrap; align-items: center; gap: .2rem .6rem; color: rgb(var(--ui-muted)); }
.model-health strong { color: rgb(var(--ui-foreground)); font-variant-numeric: tabular-nums; }
.health-rate { display: inline-flex; align-items: center; gap: .25rem; }
.health-dot { width: .375rem; height: .375rem; border-radius: 50%; background: rgb(var(--ui-muted)); }
.health-dot.healthy { background: #22a06b; }
.health-dot.warning { background: #d69224; }
.health-dot.critical { background: #dc5151; }
</style>
