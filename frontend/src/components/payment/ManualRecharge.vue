<template>
  <div class="recharge-layout">
    <header class="recharge-heading">
      <span class="recharge-icon inline-flex shrink-0 rounded-control bg-ui-link/10 p-2.5 text-ui-link">
        <Icon name="creditCard" size="md" aria-hidden="true" />
      </span>
      <div class="min-w-0">
        <h2 class="text-2xl font-semibold tracking-tight text-ui-foreground">{{ t('manualRecharge.title') }}</h2>
        <p class="mt-1.5 text-sm leading-relaxed text-ui-muted">{{ t('manualRecharge.intro') }}</p>
      </div>
    </header>

    <div class="recharge-sidebar">
      <div class="recharge-rate">
        <div class="recharge-rate-content">
          <p class="text-xs font-medium text-ui-muted">{{ t('manualRecharge.rateLabel') }}</p>
          <p class="recharge-rate-value mt-1.5 text-base font-semibold tabular-nums text-ui-link sm:text-lg">
            {{ t('manualRecharge.rate') }}
          </p>
        </div>
      </div>

      <section class="recharge-support card p-5">
        <h3 class="text-sm font-semibold text-ui-foreground">{{ t('common.qqSupport') }}</h3>
        <SupportQQContact class="recharge-contact mt-4 rounded-xl border border-ui-border bg-ui-canvas p-4" />
      </section>
    </div>

    <section class="recharge-details card p-5 sm:p-7">
      <dl class="grid gap-4 rounded-xl border border-ui-border bg-ui-canvas p-4 sm:grid-cols-[minmax(0,1fr)_auto]">
        <div class="min-w-0">
          <dt class="text-xs text-ui-muted">{{ t('payment.rechargeAccount') }}</dt>
          <dd class="mt-1 break-words text-sm font-medium text-ui-foreground">{{ user?.email || user?.username }}</dd>
        </div>
        <div>
          <dt class="text-xs text-ui-muted">{{ t('payment.currentBalance') }}</dt>
          <dd class="mt-1 text-sm font-semibold tabular-nums text-ui-foreground">{{ balance }}</dd>
        </div>
      </dl>

      <h3 class="mt-6 text-sm font-semibold text-ui-foreground">{{ t('manualRecharge.steps') }}</h3>
      <ol class="mt-3 list-decimal space-y-2 pl-5 text-sm leading-relaxed text-ui-muted marker:font-medium marker:text-ui-link">
        <li>{{ t('manualRecharge.addSupport') }}</li>
        <li>{{ t('manualRecharge.share') }}</li>
        <li>{{ t('manualRecharge.confirm') }}</li>
      </ol>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import SupportQQContact from '@/components/common/SupportQQContact.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const auth = useAuthStore()
const user = computed(() => auth.user)
const balance = computed(() => new Intl.NumberFormat(locale.value, {
  style: 'currency',
  currency: 'USD',
}).format(user.value?.balance ?? 0))
</script>

<style scoped>
.recharge-layout {
  display: grid;
  grid-template-areas: "heading" "rate" "support" "details";
  grid-template-columns: minmax(0, 1fr);
}

.recharge-heading {
  grid-area: heading;
  padding: 1.25rem;
  border: 1px solid rgb(var(--ui-border));
  border-bottom: 0;
  border-radius: var(--ui-radius-panel) var(--ui-radius-panel) 0 0;
  background: rgb(var(--ui-surface));
}

.recharge-icon {
  margin-bottom: .875rem;
}

.recharge-sidebar {
  display: contents;
}

.recharge-rate {
  grid-area: rate;
  padding: 0 1.25rem 1.25rem;
  border: 1px solid rgb(var(--ui-border));
  border-top: 0;
  border-radius: 0 0 var(--ui-radius-panel) var(--ui-radius-panel);
  background: rgb(var(--ui-surface));
  box-shadow: var(--ui-shadow-panel);
}

.recharge-rate-content {
  padding: .875rem 1rem;
  border-radius: var(--ui-radius-control);
  background: rgb(var(--ui-link) / .09);
}

.recharge-support {
  grid-area: support;
  margin-top: 1.25rem;
}

.recharge-details {
  grid-area: details;
  margin-top: 1.25rem;
}

@media (min-width: 1024px) {
  .recharge-layout {
    grid-template:
      "heading sidebar" auto
      "details sidebar" 1fr / minmax(0, 1fr) minmax(15rem, 31%);
    gap: 1.5rem clamp(1.5rem, 3vw, 2.25rem);
    align-items: start;
    padding: clamp(1.5rem, 3vw, 2rem);
    border: 1px solid rgb(var(--ui-border));
    border-radius: var(--ui-radius-panel);
    background: rgb(var(--ui-surface));
    box-shadow: var(--ui-shadow-panel);
  }

  .recharge-heading {
    display: flex;
    align-items: flex-start;
    gap: .875rem;
    padding: 0;
    border: 0;
  }

  .recharge-icon {
    margin: .125rem 0 0;
  }

  .recharge-sidebar {
    display: block;
    grid-area: sidebar;
    padding: 1.25rem;
    border: 1px solid rgb(var(--ui-border));
    border-radius: var(--ui-radius-panel);
    background: linear-gradient(155deg, rgb(var(--ui-link) / .10), rgb(var(--ui-canvas)) 78%);
  }

  .recharge-rate,
  .recharge-rate-content,
  .recharge-support,
  .recharge-details,
  .recharge-contact {
    padding: 0;
    border: 0;
    background: transparent;
    box-shadow: none;
  }

  .recharge-rate-value {
    font-size: clamp(1rem, 1.25vw, 1.125rem);
  }

  .recharge-support {
    padding-top: 1.125rem;
    border-top: 1px solid rgb(var(--ui-border));
    border-radius: 0;
  }

  .recharge-contact {
    margin-top: .5rem;
    text-align: start;
  }

  .recharge-contact :deep(.btn) {
    width: 100%;
    min-height: 2.5rem;
    border-color: transparent;
    background: rgb(var(--ui-action));
    color: rgb(var(--ui-on-action));
  }

  .recharge-contact :deep(.btn:hover) {
    background: rgb(var(--ui-action-hover));
  }

  .recharge-details {
    margin-top: 0;
  }
}
</style>
