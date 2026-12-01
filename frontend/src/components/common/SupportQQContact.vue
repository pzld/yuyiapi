<template>
  <div class="space-y-3 text-center">
    <p class="select-all text-lg font-semibold tabular-nums text-ui-foreground">QQ: {{ supportQQ }}</p>
    <button type="button" class="btn btn-secondary btn-sm" @click="copyToClipboard(supportQQ)">
      <Icon :name="copied ? 'check' : 'copy'" size="sm" class="mr-1.5" aria-hidden="true" />
      {{ copied ? t('common.copied') : t('common.copy') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'

const supportQQ = '2604168180'
const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()
</script>
