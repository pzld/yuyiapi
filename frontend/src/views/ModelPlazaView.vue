<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <ModelPlazaContent />
  </AppLayout>

  <!-- 独立形态:自带导航条(logo/站名 + 登录/回后台) -->
  <div v-else class="plaza-page min-h-screen">
    <PlazaNavBar />
    <main class="mx-auto max-w-[90rem] px-4 pb-10 pt-6 sm:px-6 lg:px-8 lg:pt-8">
      <ModelPlazaContent />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

// embedded=1 但未登录(如转发的链接)自动降级为独立形态。
const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)

onMounted(() => {
  void appStore.fetchPublicSettings()
})
</script>

<style scoped>
.plaza-page {
  background: radial-gradient(ellipse at 50% 0%, rgb(var(--theme-primary-500) / .105), transparent 31rem), rgb(var(--ui-canvas));
}
</style>
