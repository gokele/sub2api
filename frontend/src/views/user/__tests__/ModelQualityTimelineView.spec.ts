// SEERCAT-CUSTOM(model-quality) — deep links must not bypass the authenticated switch.
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ModelQualityTimelineView from '../ModelQualityTimelineView.vue'

const auth = reactive({ isAuthenticated: true, isAdmin: false, user: { id: 1 } })
const userEnabled = vi.hoisted(() => vi.fn<() => Promise<boolean>>())
vi.mock('@/stores', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: { userEnabled } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: { template: '<main><slot /></main>' },
}))
vi.mock('@/components/admin/quality/QualityTimeline.vue', () => ({
  default: { props: ['mode'], template: '<section data-test="timeline">{{ mode }}</section>' },
}))

enableAutoUnmount(afterEach)

describe('model quality timeline access', () => {
  beforeEach(() => {
    auth.isAuthenticated = true
    auth.user = { id: 1 }
    userEnabled.mockReset()
  })

  it('mounts only the user timeline after confirmation and rechecks each direct visit', async () => {
    userEnabled.mockResolvedValueOnce(true).mockResolvedValueOnce(false)
    const first = mount(ModelQualityTimelineView)
    expect(first.find('section').exists()).toBe(false)
    expect(first.get('[role="status"]').text()).toBe('common.loading')
    await flushPromises()
    expect(first.get('section').text()).toBe('user')
    auth.user = { id: 1 }
    await flushPromises()
    expect(first.get('section').text()).toBe('user')
    expect(userEnabled).toHaveBeenCalledTimes(1)
    first.unmount()
    const second = mount(ModelQualityTimelineView)
    expect(second.find('section').exists()).toBe(false)
    await flushPromises()
    expect(userEnabled).toHaveBeenCalledTimes(2)
    expect(second.find('section').exists()).toBe(false)
    expect(second.get('[role="status"]').text()).toBe('nav.modelQualityUnavailable')
  })

  it('closes an open timeline when focus returns after an administrator disables it', async () => {
    userEnabled.mockResolvedValueOnce(true).mockResolvedValue(false)
    const view = mount(ModelQualityTimelineView)
    await flushPromises()
    expect(view.get('section').text()).toBe('user')
    window.dispatchEvent(new Event('focus'))
    await flushPromises()
    expect(view.find('section').exists()).toBe(false)
    expect(view.get('[role="status"]').text()).toBe('nav.modelQualityUnavailable')
    view.unmount()
    window.dispatchEvent(new Event('focus'))
    expect(userEnabled).toHaveBeenCalledTimes(2)
  })

  it('does not request or display the timeline on lookup failure', async () => {
    userEnabled.mockRejectedValueOnce(new Error('forbidden'))
    const wrapper = mount(ModelQualityTimelineView)
    await flushPromises()
    expect(wrapper.find('section').exists()).toBe(false)
    expect(wrapper.get('[role="status"]').text()).toBe('nav.modelQualityUnavailable')
  })

  it('ignores a stale success when the active user changes', async () => {
    let finish!: (enabled: boolean) => void
    userEnabled.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce(false)
    const wrapper = mount(ModelQualityTimelineView)
    auth.user = { id: 2 }
    await flushPromises()
    finish(true)
    await flushPromises()
    expect(wrapper.find('section').exists()).toBe(false)
    expect(userEnabled).toHaveBeenCalledTimes(2)
  })
})
