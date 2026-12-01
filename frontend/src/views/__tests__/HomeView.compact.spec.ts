import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { ref } from 'vue'

import HomeView from '../HomeView.vue'

const { appStore, authStore } = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    get byokOnly() { return this.cachedPublicSettings.byok_only === true },
    get backendModeEnabled() { return this.cachedPublicSettings.backend_mode_enabled === true },
    siteName: 'Fallback site',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null as { email?: string } | null,
    checkAuth: vi.fn(),
  },
}))
const locale = ref('en')

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key, locale }),
  }
})

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = {
    site_name: 'Test site',
    site_subtitle: 'Test subtitle',
    ...settings,
  }

  return mount(HomeView, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
        LocaleSwitcher: { template: '<div data-testid="locale-switcher" />' },
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

function compactDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper.findAllComponents(RouterLinkStub).find(link => link.classes('home-start'))?.props('to')
}

function modelPlazaDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper
    .findAllComponents(RouterLinkStub)
    .find((link) => link.props('to') === '/model-plaza')
    ?.props('to')
}

describe('HomeView compact mode', () => {
  beforeEach(() => {
    locale.value = 'en'
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it.each([true, false])('only shows the supported platform catalog (compact: %s)', (compact) => {
    const wrapper = mountHome({ compact_home_enabled: compact })

    const platforms = wrapper.get('[data-testid="home-supported-platforms"]')
    expect(platforms.findAll('.provider-name').map(platform => platform.text())).toEqual([
      'Anthropic', 'OpenAI', 'Gemini', 'Grok', 'Kimi', 'Zhipu GLM', 'DeepSeek', 'MiniMax',
    ])
    expect(platforms.findAll('svg.model-icon')).toHaveLength(8)
    expect(platforms.findAll('.provider-company')).toHaveLength(0)
    expect(platforms.findComponent(RouterLinkStub).exists()).toBe(false)
    expect(wrapper.find('[data-testid="home-model-list"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows familiar product and company names in Chinese', () => {
    locale.value = 'zh'
    const wrapper = mountHome()
    const platforms = wrapper.get('[data-testid="home-supported-platforms"]')
    expect(platforms.findAll('.provider-name').map(name => name.text())).toEqual([
      'Claude', 'ChatGPT', 'Gemini', 'Grok', 'Kimi', 'GLM', 'DeepSeek', 'MiniMax',
    ])
    expect(platforms.findAll('.provider-company').map(company => company.text())).toEqual([
      'Anthropic', 'OpenAI', 'Google', 'xAI', '月之暗面', '智谱 AI', '深度求索', '稀宇科技',
    ])
    wrapper.unmount()
  })

  it('uses the BYOK homepage, public provider catalog and quickstart in launch mode', () => {
    const wrapper = mountHome({
      byok_only: true,
      registration_enabled: true,
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
      byok_providers: [
        { id: 'deepseek', name: 'DeepSeek' },
        { id: 'qwen', name: '通义千问' },
        { id: 'zhipu', name: '智谱 GLM' },
        { id: 'kimi', name: 'Kimi' },
        { id: 'ark', name: '火山方舟 · 豆包' },
        { id: 'minimax', name: 'MiniMax' },
        { id: 'siliconflow', name: '硅基流动' },
        { id: 'openai', name: 'OpenAI · GPT' },
        { id: 'anthropic', name: 'Anthropic · Claude' },
        { id: 'gemini', name: 'Google Gemini' },
        { id: 'grok', name: 'xAI · Grok' },
      ],
    })

    const home = wrapper.get('[data-testid="byok-home"]')
    const providers = home.get('[data-testid="byok-provider-list"]')
    expect(providers.text()).toContain('Google Gemini')
    expect(providers.findAll('li svg.model-icon')).toHaveLength(11)
    expect(home.findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(expect.arrayContaining(['/register', '/quickstart', '/quickstart#first-request']))
    const headerLinks = wrapper.get('header').findAllComponents(RouterLinkStub)
    expect(headerLinks.find(link => link.text() === 'auth.signUp')?.props('to')).toBe('/register')
    expect(headerLinks.find(link => link.text() === 'home.login')?.props('to')).toBe('/login')
    expect(wrapper.find('#custom-home').exists()).toBe(false)
  })

  it.each([
    { registrationEnabled: false, backendMode: false, authenticated: false, destination: '/login' },
    { registrationEnabled: true, backendMode: true, authenticated: false, destination: '/login' },
    { registrationEnabled: true, backendMode: false, authenticated: true, destination: '/keys' },
  ])('only offers registration to eligible signed-out visitors ($destination)', ({ registrationEnabled, backendMode, authenticated, destination }) => {
    authStore.isAuthenticated = authenticated
    const wrapper = mountHome({
      byok_only: true,
      registration_enabled: registrationEnabled,
      backend_mode_enabled: backendMode,
    })
    const links = wrapper.findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(links).not.toContain('/register')
    expect(links).toContain(destination)
  })

  it('renders custom HTML ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
    })

    expect(wrapper.get('#custom-home').text()).toBe('Custom home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('renders custom URL content ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('treats whitespace-only custom content as empty and selects compact mode', () => {
    const wrapper = mountHome({ compact_home_enabled: true, home_content: ' \n\t ' })

    expect(wrapper.get('[data-testid="compact-home"]').text()).toContain('Test site')
  })

  it.each([undefined, false])('selects the default home when compact mode is %s', (enabled) => {
    const settings = enabled === undefined ? {} : { compact_home_enabled: enabled }
    const wrapper = mountHome(settings)

    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
    expect(wrapper.find('.terminal-container').exists()).toBe(true)
  })

  it('links unauthenticated visitors to login', () => {
    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/login')
  })

  it('links authenticated users to their dashboard', () => {
    authStore.isAuthenticated = true

    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/dashboard')
  })

  it('links administrators to the admin dashboard', () => {
    authStore.isAuthenticated = true
    authStore.isAdmin = true

    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/admin/dashboard')
    expect(authStore.checkAuth).toHaveBeenCalledOnce()
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })

  it('shows the model plaza link to anonymous visitors when public access is enabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link from anonymous visitors when sign-in is required', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })

  it('shows the model plaza link to authenticated visitors when sign-in is required', () => {
    authStore.isAuthenticated = true

    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('shows the model plaza link in the default home header', () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link when the feature is disabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: false,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })
})
