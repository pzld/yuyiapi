<template>
  <aside class="plaza-filters" :aria-label="t('modelPlaza.catalog.filters')">
    <h2 class="text-sm font-semibold">{{ t('modelPlaza.filters.platformLabel') }}</h2>
    <div class="relative plaza-filter-select">
      <select
        id="plaza-platform"
        class="input plaza-select w-full"
        :value="platform"
        :aria-label="t('modelPlaza.filters.platformLabel')"
        @change="$emit('update:platform', ($event.target as HTMLSelectElement).value)"
      >
        <option value="">{{ t('modelPlaza.filters.all') }}</option>
        <option v-for="item in platforms" :key="item.id" :value="item.id">
          {{ plazaPlatformLabel(item.id) }} ({{ item.count }})
        </option>
      </select>
      <Icon name="chevronDown" size="sm" class="plaza-chevron" aria-hidden="true" />
    </div>
    <ul class="plaza-filter-list" :aria-label="t('modelPlaza.filters.platformLabel')">
      <li v-for="item in options" :key="item.id">
        <button type="button" class="plaza-filter-option" :aria-pressed="platform === item.id"
          @click="$emit('update:platform', item.id)">
          <span>{{ item.id ? plazaPlatformLabel(item.id) : t('modelPlaza.filters.all') }}</span>
          <span class="plaza-filter-count">{{ item.count }}</span>
        </button>
      </li>
    </ul>
    <button v-if="active" type="button" class="justify-self-start text-sm text-primary-600 hover:underline dark:text-primary-300" @click="$emit('reset')">
      {{ t('modelPlaza.catalog.reset') }}
    </button>
  </aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { plazaPlatformLabel } from './referenceCatalog'

const props = defineProps<{
  platforms: Array<{ id: string; count: number }>
  platform: string
  active: boolean
  total: number
}>()
defineEmits<{
  'update:platform': [value: string]
  reset: []
}>()
const { t } = useI18n()
const options = computed(() => [{ id: '', count: props.total }, ...props.platforms])
</script>

<style scoped>
.plaza-filters {
  display: grid;
  gap: .75rem;
  min-width: 0;
  padding: 1rem;
  border: 1px solid rgb(var(--ui-border));
  border-radius: var(--ui-radius-panel);
  background: rgb(var(--ui-surface));
}
.plaza-select {
  appearance: none;
  min-height: 2.625rem;
  padding-inline: .75rem 2.65rem;
  background-image: none;
}
.plaza-chevron {
  position: absolute;
  inset-inline-end: 1rem;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
  color: rgb(var(--ui-muted));
}
.plaza-filter-list { display: none; }
.plaza-filter-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: .5rem;
  padding: .4rem .65rem;
  border-radius: .5rem;
  text-align: start;
  font-size: .8125rem;
  color: rgb(var(--ui-muted));
}
.plaza-filter-option:hover { background: rgb(var(--ui-hover)); }
.plaza-filter-option[aria-pressed="true"] { background: rgb(var(--ui-selected)); color: rgb(var(--ui-link)); font-weight: 650; }
.plaza-filter-count { font-size: .72rem; opacity: .85; font-variant-numeric: tabular-nums; }
@media (min-width: 1024px) {
  .plaza-filters { position: sticky; top: 5.25rem; }
  .plaza-filter-select { display: none; }
  .plaza-filter-list { display: grid; gap: .18rem; }
}
</style>
