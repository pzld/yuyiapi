<template>
  <div class="byok-code">
    <div class="byok-code-bar">
      <span><Icon name="terminal" size="sm" aria-hidden="true" /> {{ label }}</span>
      <button
        type="button"
        class="byok-copy"
        :aria-label="t('byokPublic.copyCommand', { label })"
        @click="copyToClipboard(command)"
      >
        <Icon :name="copied ? 'check' : 'clipboard'" size="sm" aria-hidden="true" />
        {{ t(copied ? 'keys.copied' : 'common.copy') }}
      </button>
    </div>
    <pre tabindex="0"><code>{{ command }}</code></pre>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ label: string; command: string }>()
const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()
</script>
