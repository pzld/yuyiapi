import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import en from '@/i18n/locales/en/dashboard'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import PlazaModelCard from '../PlazaModelCard.vue'
import { referenceCatalog } from '../referenceCatalog'

vi.mock('@/api/modelPlaza', () => ({
  getPlazaExchangeRate: async () => ({ usd_to_cny: 6.65475, published_at: '2026-12-01T11:59:20+08:00' }),
  getPlazaHealth: async () => [{
    platform: 'deepseek', model: 'DEEPSEEK-FLASH', success_rate: 0.998,
    ttft_p50_ms: 900, state: 'healthy', data_through: '2026-12-01T00:00:00Z'
  }]
}))

it('filters models and shows matching dual-currency quotes and gateway metrics', async () => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/model-plaza', component: ModelPlazaContent }]
  })
  await router.push('/model-plaza?embedded=1')
  const wrapper = mount(ModelPlazaContent, {
    global: {
      plugins: [router, createPinia(), createI18n({ legacy: false, locale: 'en', messages: { en } })],
      stubs: { Icon: true, ModelIcon: true }
    }
  })

  expect(wrapper.find('.plaza-discount').exists()).toBe(false)
  expect(wrapper.find('.quote-cny s').exists()).toBe(false)
  await flushPromises()
  const cards = wrapper.findAllComponents(PlazaModelCard)
  const openAIModels = referenceCatalog.models.filter(model => model.platform === 'openai')
  expect(cards).toHaveLength(referenceCatalog.models.length)
  expect(cards.slice(0, openAIModels.length).every(card => card.props('model').platform === 'openai')).toBe(true)
  expect(wrapper.findAll('#plaza-platform option').slice(0, 2).map(option => option.attributes('value')))
    .toEqual(['', 'openai'])
  await wrapper.get('#plaza-platform').setValue('deepseek')
  expect(wrapper.findAllComponents(PlazaModelCard)).toHaveLength(2)
  await wrapper.get('input[type="search"]').setValue('deepseek-flash')
  const card = wrapper.getComponent(PlazaModelCard)
  expect(card.text()).toContain('¥1.44')
  expect(card.text()).toContain('$0.72')
  expect(card.get('.plaza-discount').text()).toBe('78.36% off in CNY')
  expect(card.text()).toContain('99.8%')
  expect(card.text()).toContain('900 ms')
  expect(card.text()).toContain('Cache read')
  expect(card.text()).toContain('¥0.0288')
  expect(card.findAll('s').map(el => el.text())).toEqual(expect.arrayContaining([
    expect.stringContaining('¥6.65475')
  ]))
  await card.get('h2 a').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.query).toEqual({
    embedded: '1', model: 'deepseek-flash', platform: 'deepseek'
  })
  expect(wrapper.get('table').text()).toContain('¥0.0288')
  expect(wrapper.get('table').get('.quote-cny s').text()).toContain('¥6.65475')
  expect(wrapper.get('.plaza-discount').text()).toBe('78.36% off in CNY')
  expect(wrapper.text()).toContain('BOC FX midpoint')

  await router.push('/model-plaza?model=claude-fable-5&platform=anthropic')
  expect(wrapper.get('table').text()).toContain('¥38.40')
  expect(wrapper.get('table').text()).toContain('$19.20')
  expect(wrapper.get('table').text()).toContain('Cache write (1 hour)')
  expect(wrapper.get('table').text()).toContain('¥192.00')
  expect(wrapper.get('.plaza-discount').text()).toBe('42.3% off in CNY')
  expect(wrapper.get('table').get('.quote-cny s').text()).toContain('¥66.5475')
  expect(wrapper.get('table').find('.quote-billing s').exists()).toBe(false)
  expect(wrapper.text()).not.toMatch(/WandAPI/i)
  wrapper.unmount()
})
