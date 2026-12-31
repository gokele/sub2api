import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import AppSidebar from '../AppSidebar.vue'

// SEERCAT-CUSTOM(model-quality)
const userEnabled = vi.hoisted(() => vi.fn<() => Promise<boolean>>())
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: { userEnabled } }))
function createAuth() {
  return reactive({ isAuthenticated: true, isAdmin: true, isSimpleMode: true, user: { id: 1 } })
}
let auth = createAuth()
const app = reactive({
  sidebarScrollTop: 0,
  publicSettingsLoaded: true,
  cachedPublicSettings: {
    available_channels_enabled: true,
    channel_monitor_enabled: true
  }
})

vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => ({ customMenuItems: [], fetch: vi.fn() })
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/admin/channels/monitor' }),
  useRouter: () => ({})
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))

enableAutoUnmount(afterEach)

function renderLinks() {
  const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
  return () => wrapper.findAllComponents(RouterLinkStub).map((link) => link.props('to'))
}

describe('channel navigation', () => {
  beforeEach(() => {
    // SEERCAT-CUSTOM(model-quality)
    auth = createAuth()
    userEnabled.mockReset().mockResolvedValue(false)
    app.cachedPublicSettings = { available_channels_enabled: true, channel_monitor_enabled: true }
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  // SEERCAT-CUSTOM(model-quality)
  it.each([true, false])('shows one opt-in user link and no admin tools in simple mode %s', async simple => {
    auth.isSimpleMode = simple
    userEnabled.mockResolvedValue(true)
    const links = renderLinks()
    await flushPromises()
    expect(links()).toContain('/admin/model-quality')
    expect(links()).not.toContain('/model-quality')
    expect(userEnabled).not.toHaveBeenCalled()

    auth.isAdmin = false
    await flushPromises()
    expect(links()).not.toContain('/admin/model-quality')
    expect(links().filter(path => path === '/model-quality')).toHaveLength(1)
    const remounted = renderLinks()
    await flushPromises()
    expect(remounted()).toContain('/model-quality')
    expect(userEnabled).toHaveBeenCalledTimes(1)
  })

  it.each([true, false])('removes a revoked menu on an already open page in simple mode %s', async simple => {
    vi.useFakeTimers()
    try {
      auth.isAdmin = false
      auth.isSimpleMode = simple
      userEnabled.mockResolvedValueOnce(true).mockResolvedValue(false)
      const links = renderLinks()
      await vi.advanceTimersByTimeAsync(1)
      expect(links()).toContain('/model-quality')
      await vi.advanceTimersByTimeAsync(30_000)
      expect(links()).not.toContain('/model-quality')
      await vi.advanceTimersByTimeAsync(30_000)
      expect(userEnabled).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })

  it('fails closed for guests, disabled settings and failed visibility checks', async () => {
    auth.isAdmin = false
    auth.isAuthenticated = false
    const links = renderLinks()
    await flushPromises()
    expect(userEnabled).not.toHaveBeenCalled()
    expect(links()).not.toContain('/model-quality')
    auth.isAuthenticated = true
    await flushPromises()
    expect(links()).not.toContain('/model-quality')
    userEnabled.mockRejectedValueOnce(new Error('network'))
    auth.user = { id: 2 }
    await flushPromises()
    expect(userEnabled).toHaveBeenCalledTimes(2)
    expect(links()).not.toContain('/model-quality')
  })

  // SEERCAT-CUSTOM(model-quality)
  it.each([true, false])('limits the quality link to admins in simple mode %s', async (simpleMode) => {
    auth.isSimpleMode = simpleMode
    const links = renderLinks()
    expect(links()).toContain('/admin/model-quality')
    auth.isAdmin = false
    await nextTick()
    expect(links()).not.toContain('/admin/model-quality')
  })

  it.each([true, false])('honors both public switches independently in simple mode (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    const links = renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
    expect(links()).not.toContain('/admin/channels/pricing')
    expect(links()).not.toContain('/subscriptions')

    app.cachedPublicSettings.channel_monitor_enabled = false
    await nextTick()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links()).not.toContain('/admin/channels/monitor')

    app.cachedPublicSettings = { available_channels_enabled: false, channel_monitor_enabled: true }
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
  })

  it('keeps one copy of each link in the full admin sidebar', () => {
    auth.isSimpleMode = false
    const links = renderLinks()
    for (const path of ['/available-channels', '/monitor', '/admin/channels/monitor', '/admin/channels/pricing']) {
      expect(links().filter((link) => link === path)).toHaveLength(1)
    }
  })
})
