<template>
  <div class="min-h-screen bg-ui-canvas text-ui-foreground">
    <header class="border-b border-ui-border bg-ui-surface">
      <div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-5 py-4 sm:px-8">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-3 font-semibold">
          <img :src="siteLogo" alt="" width="36" height="36" class="shrink-0 rounded-lg" />
          <span class="truncate">{{ appStore.siteName }}</span>
        </RouterLink>
        <LocaleSwitcher />
      </div>
    </header>
    <main class="mx-auto grid max-w-5xl gap-8 px-5 py-10 sm:px-8 md:grid-cols-[minmax(0,0.8fr)_minmax(0,1fr)] md:gap-12 md:py-16">
      <div>
        <h1 class="text-3xl font-semibold tracking-tight sm:text-4xl">{{ t('enterprise.title') }}</h1>
        <p class="mt-4 max-w-sm text-base leading-relaxed text-ui-muted">{{ t('enterprise.intro') }}</p>
      </div>
      <form v-if="!submitted" class="card space-y-5 p-5 sm:p-7" @submit.prevent="submit">
        <div v-for="field in requiredFields" :key="field.name">
          <label class="input-label" :for="field.name">
            {{ t(`enterprise.${field.name}`) }} <span class="text-red-500" aria-hidden="true">*</span>
          </label>
          <input
            :id="field.name"
            v-model.trim="form[field.name]"
            class="input"
            :autocomplete="field.autocomplete"
            :maxlength="field.maxLength"
            :placeholder="field.name === 'contact_method' ? t('enterprise.contactHint') : undefined"
            required
          />
        </div>
        <div>
          <label for="requirements" class="input-label">{{ t('enterprise.requirements') }}</label>
          <textarea
            id="requirements"
            v-model.trim="form.requirements"
            class="input min-h-28 resize-y"
            maxlength="2000"
            :placeholder="t('enterprise.requirementsHint')"
          />
        </div>
        <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
        <button type="submit" class="btn btn-primary w-full sm:w-auto" :disabled="pending">
          {{ pending ? t('common.submitting') : t('enterprise.submit') }}
        </button>
      </form>
      <section v-else class="card p-6 sm:p-8" role="status">
        <h2 class="text-lg font-semibold">{{ t('enterprise.submitted') }}</h2>
        <p class="mt-2 text-sm text-ui-muted">{{ t('enterprise.followUp') }}</p>
        <RouterLink to="/home" class="btn btn-secondary mt-5">{{ t('enterprise.home') }}</RouterLink>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { submitEnterpriseInquiry, type EnterpriseInquiryForm } from '@/api/enterpriseInquiries'
import { useAppStore } from '@/stores/app'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()
const siteLogo = computed(() =>
  sanitizeUrl(appStore.siteLogo, { allowRelative: true, allowDataUrl: true }) || '/brand/yuyiapi-icon.png',
)
const requiredFields = [
  { name: 'company_name', autocomplete: 'organization', maxLength: 160 },
  { name: 'contact_method', autocomplete: 'off', maxLength: 160 },
  { name: 'contact_name', autocomplete: 'name', maxLength: 80 },
] as const
const form = reactive<EnterpriseInquiryForm>({
  company_name: '',
  contact_method: '',
  contact_name: '',
  requirements: '',
})
const pending = ref(false)
const submitted = ref(false)
const error = ref('')

async function submit() {
  if (pending.value) return
  error.value = ''
  if (requiredFields.some(({ name }) => !form[name].trim())) {
    error.value = t('enterprise.requiredFields')
    return
  }
  pending.value = true
  try {
    await submitEnterpriseInquiry({ ...form })
    submitted.value = true
  } catch (cause) {
    const status = (cause as { status?: number } | null)?.status
    error.value = t(status === 429 ? 'enterprise.rateLimited' : 'enterprise.submitError')
  } finally {
    pending.value = false
  }
}
</script>
