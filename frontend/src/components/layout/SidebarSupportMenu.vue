<template>
  <div ref="menuRoot" class="relative mb-2" @keydown.esc="closeWithKeyboard">
    <button
      ref="trigger"
      type="button"
      class="sidebar-link w-full"
      :class="{ 'sidebar-link-collapsed': collapsed }"
      :aria-label="t('common.contactSupport')"
      :aria-controls="panelId"
      :aria-expanded="menuOpen"
      :title="collapsed ? t('common.contactSupport') : undefined"
      @click="menuOpen = !menuOpen"
    >
      <Icon name="chat" size="md" class="shrink-0" aria-hidden="true" />
      <span v-if="!collapsed" class="min-w-0 flex-1 text-left">{{ t('common.contactSupport') }}</span>
      <Icon
        v-if="!collapsed"
        name="chevronUp"
        size="sm"
        class="shrink-0 transition-transform"
        :class="{ 'rotate-180': menuOpen }"
        aria-hidden="true"
      />
    </button>
    <div
      v-show="menuOpen"
      :id="panelId"
      class="absolute bottom-full left-0 z-10 mb-2 max-w-[calc(100vw-2rem)] rounded-control border border-ui-border bg-ui-surface p-1 shadow-lg"
      :class="collapsed ? 'w-56' : 'w-full'"
    >
      <button
        type="button"
        class="sidebar-link w-full"
        aria-haspopup="dialog"
        @click="openSupport"
      >
        <Icon name="chat" size="sm" class="shrink-0" aria-hidden="true" />
        {{ t('common.qqSupport') }}
      </button>
      <a
        v-if="inviteUrl"
        :href="inviteUrl"
        target="_blank"
        rel="noopener noreferrer"
        class="sidebar-link"
        @click="menuOpen = false"
      >
        <Icon name="users" size="sm" class="shrink-0" aria-hidden="true" />
        <span class="flex-1">{{ t('common.joinQQGroup') }}</span>
        <Icon name="externalLink" size="sm" class="shrink-0" aria-hidden="true" />
      </a>
      <RouterLink
        v-if="enterpriseEnabled"
        to="/enterprise"
        class="sidebar-link"
        @click="goToEnterprise"
      >
        <Icon name="document" size="sm" class="shrink-0" aria-hidden="true" />
        {{ t('enterprise.title') }}
      </RouterLink>
    </div>
  </div>

  <BaseDialog
    :show="showSupport"
    :title="t('common.qqSupport')"
    width="narrow"
    close-on-click-outside
    @close="closeSupport"
  >
    <SupportQQContact />
  </BaseDialog>
</template>

<script setup lang="ts">
import { onClickOutside } from '@vueuse/core'
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SupportQQContact from '@/components/common/SupportQQContact.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'

const props = defineProps<{
  collapsed: boolean
  mobileOpen: boolean
  enterpriseEnabled: boolean
  qqGroupUrl: string
}>()

const emit = defineEmits<{ navigate: [] }>()
const { t } = useI18n()
const route = useRoute()
const menuRoot = ref<HTMLElement | null>(null)
const trigger = ref<HTMLButtonElement | null>(null)
const menuOpen = ref(false)
const showSupport = ref(false)
const panelId = useId()
const inviteUrl = computed(() => sanitizeUrl(props.qqGroupUrl))

onClickOutside(menuRoot, () => { menuOpen.value = false })
watch([() => props.mobileOpen, () => route.path], () => { menuOpen.value = false })

function openSupport() {
  menuOpen.value = false
  showSupport.value = true
}

function closeSupport() {
  showSupport.value = false
  trigger.value?.focus()
}

function closeWithKeyboard(event: KeyboardEvent) {
  if (!menuOpen.value) return
  event.stopPropagation()
  menuOpen.value = false
  trigger.value?.focus()
}

function goToEnterprise() {
  menuOpen.value = false
  emit('navigate')
}
</script>
