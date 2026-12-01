<template>
  <AppLayout>
    <section class="card p-5 sm:p-6">
      <p v-if="loading" role="status" class="text-sm text-ui-muted">{{ t('common.loading') }}</p>
      <div v-else-if="failed" role="alert" class="flex flex-wrap items-center gap-3">
        <span class="text-sm text-red-600 dark:text-red-400">{{ t('enterprise.loadError') }}</span>
        <button type="button" class="btn btn-secondary" @click="load(page)">{{ t('common.tryAgain') }}</button>
      </div>
      <p v-else-if="!items.length" class="text-sm text-ui-muted">{{ t('enterprise.empty') }}</p>
      <ul v-else class="divide-y divide-ui-border">
        <li v-for="item in items" :key="item.id" class="py-5 first:pt-0 last:pb-0">
          <div class="flex flex-wrap items-baseline justify-between gap-2">
            <h2 class="break-all font-semibold text-ui-foreground">{{ item.company_name }}</h2>
            <time :datetime="item.created_at" class="text-sm text-ui-muted">{{ formatDate(item.created_at) }}</time>
          </div>
          <dl class="mt-3 grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt class="text-ui-muted">{{ t('enterprise.contact_name') }}</dt>
              <dd class="mt-1 break-all text-ui-foreground">{{ item.contact_name }}</dd>
            </div>
            <div>
              <dt class="text-ui-muted">{{ t('enterprise.contact_method') }}</dt>
              <dd class="mt-1 break-all text-ui-foreground">{{ item.contact_method }}</dd>
            </div>
            <div v-if="item.requirements" class="sm:col-span-2">
              <dt class="text-ui-muted">{{ t('enterprise.requirements') }}</dt>
              <dd class="mt-1 whitespace-pre-wrap break-words text-ui-foreground">{{ item.requirements }}</dd>
            </div>
          </dl>
        </li>
      </ul>
    </section>
    <nav v-if="pages > 1" class="mt-4 flex flex-wrap items-center gap-3" :aria-label="t('enterprise.adminTitle')">
      <button type="button" class="btn btn-secondary" :disabled="loading || page <= 1" @click="load(page - 1)">
        {{ t('common.back') }}
      </button>
      <span class="text-sm text-ui-muted">{{ page }} / {{ pages }}</span>
      <button type="button" class="btn btn-secondary" :disabled="loading || page >= pages" @click="load(page + 1)">
        {{ t('common.next') }}
      </button>
    </nav>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { listEnterpriseInquiries, type EnterpriseInquiry } from '@/api/enterpriseInquiries'

const { t, locale } = useI18n()
const items = ref<EnterpriseInquiry[]>([])
const loading = ref(true)
const failed = ref(false)
const page = ref(1)
const pages = ref(1)
const pageSize = 20

function formatDate(value: string) {
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
}

async function load(targetPage: number) {
  loading.value = true
  failed.value = false
  try {
    const response = await listEnterpriseInquiries(targetPage, pageSize)
    items.value = response.items
    page.value = response.page
    pages.value = response.pages
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => void load(1))
</script>
