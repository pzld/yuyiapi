import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => {
  vi.resetModules()
  localStorage.clear()
})

describe('homepage locale loading', () => {
  it.each(['en', 'zh'] as const)('loads homepage messages and expands %s before other pages', async (locale) => {
    const { i18n, loadLocaleMessages } = await import('..')

    await loadLocaleMessages(locale, true)
    const home = i18n.global.getLocaleMessage(locale)
    expect(home).toHaveProperty('home.heroSubtitle')
    expect(home).toHaveProperty('auth.signUp')
    expect(home).toHaveProperty('dashboard.gettingStarted.prices')
    expect(home).toHaveProperty('byokPublic.homeTitle')
    expect(home).toHaveProperty('announcements.unread')
    expect(home).not.toHaveProperty('admin')

    await loadLocaleMessages(locale)
    expect(i18n.global.getLocaleMessage(locale)).toHaveProperty('admin.settings')
    expect(i18n.global.getLocaleMessage(locale)).toHaveProperty(
      'home.heroSubtitle',
      home.home.heroSubtitle,
    )
  })

  it('retains full messages when homepage and full imports overlap', async () => {
    const { i18n, loadLocaleMessages } = await import('..')

    await Promise.all([loadLocaleMessages('zh'), loadLocaleMessages('zh', true)])

    expect(i18n.global.getLocaleMessage('zh')).toHaveProperty('admin.settings')
  })
})
