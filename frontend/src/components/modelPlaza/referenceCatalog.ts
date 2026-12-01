import snapshot from '../../../../backend/internal/service/yuyiPricingCatalog.json'
import { platformLabel } from '@/utils/platformColors'

export type ReferenceModel = (typeof referenceCatalog.models)[number]
export type ReferenceCharge = ReferenceModel['charges'][number]
export type QuoteCurrency = 'billing' | 'cny'

export const referenceCatalog = {
  ...snapshot,
  models: snapshot.models.map(model => {
    const billing = model.charges.find(charge => charge.billing.base > 0)?.billing
    const discountPercent = billing ? Math.round(10000 * (1 - billing.sale / billing.base)) / 100 : 0

    return {
      ...model,
      discountPercent,
      charges: model.charges.map(charge => ({
        ...charge,
        cny: {
          sale: charge.billing.sale * snapshot.yuanPerBillingDollar
        }
      }))
    }
  })
}

const formatters = {
  cny: new Intl.NumberFormat('zh-CN', {
    style: 'currency',
    currency: 'CNY',
    maximumFractionDigits: 6
  }),
  billing: new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: 6
  })
}

export function plazaPlatformLabel(platform: string): string {
  if (platform === 'qwen') return 'Qwen'
  if (platform === 'gemini') return 'Google Gemini'
  if (platform === 'grok') return 'xAI Grok'
  return platformLabel(platform)
}

export function referenceChargeKey(type: string): string {
  return `modelPlaza.reference.charges.${type}`
}

export function referenceUnitKey(unit: string): string {
  return `modelPlaza.reference.units.${unit}`
}

export function formatQuote(amount: number, currency: QuoteCurrency): string {
  return formatters[currency].format(amount)
}
