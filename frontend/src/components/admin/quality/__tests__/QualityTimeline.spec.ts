// SEERCAT-CUSTOM(model-quality) · Shared admin and user animation timeline, isolated from task details.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { QualityTimelineMode } from '@/api/admin/modelQuality'
import QualityTimeline from '../QualityTimeline.vue'

const fixtures = vi.hoisted(() => ({
  api: { timeline: vi.fn(), preview: vi.fn(), hideArtwork: vi.fn() }, locale: 'zh'
}))
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: fixtures.api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: fixtures.locale } }) }))

const { api } = fixtures
const start = new Date(2026, 11, 30, 0).getTime() / 1000
const hour = 3600
function groupRow(id: number) {
  return {
    row_id: id, display_name: 'Public ' + id, slots: [{ hour: start, count: 2 }],
    account_name: 'secret-name', model: 'secret-model', rating: 'suspect', job_id: 951191
  }
}
const page = { items: [groupRow(1)], total: 1 }
function render(mode: QualityTimelineMode = 'group') {
  return mount(QualityTimeline, {
    props: { mode },
    global: { stubs: {
      QualityPreview: { props: ['html', 'mode'], template: '<div class="animation" :data-mode="mode">{{ html }}</div>' },
      BaseDialog: { props: ['show', 'title'], template: '<div role="dialog" v-if="show"><h3>{{title}}</h3><slot/><slot name="footer"/></div>' },
      Icon: true
    } }
  })
}
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(start * 1000 + 29 * 60000)
  vi.resetAllMocks()
  fixtures.locale = 'zh'
  api.timeline.mockResolvedValue(page)
  api.preview.mockImplementation(async (_id: number, time: number, index: number) => ({
    html: 'animation-' + index, result_id: 683501, time: new Date(time * 1000).toISOString(),
    account_name: 'secret-name', model: 'secret-model'
  }))
})
afterEach(() => { vi.useRealTimers() })

describe('QualityTimeline', () => {
  it('shows the current local hour first across midnight and requests only nonempty cells', async () => {
    const view = render()
    await flushPromises()
    expect(api.timeline).toHaveBeenCalledWith(start + hour, 1, 'group')
    expect(view.findAll('thead time').map(t => t.text())).toEqual(['00:0012/30', '23:0012/29', '22:0012/29', '21:0012/29'])
    expect(view.findAll('td')).toHaveLength(4)
    expect(api.preview).toHaveBeenCalledTimes(1)
    expect(api.preview).toHaveBeenCalledWith(1, start, 0, 'group')
    expect(view.get('.animation').text()).toBe('animation-0')
    await view.get('[aria-label="下一张"]').trigger('click')
    await flushPromises()
    expect(view.get('.animation').text()).toBe('animation-1')
    expect(view.text()).not.toMatch(/secret-|suspect|951191|683501|下载|源码/)
  })
  it('navigates time windows and pages, jumps to a date, and returns to the current hour', async () => {
    api.timeline.mockResolvedValue({ ...page, total: 5 })
    const view = render('account')
    await flushPromises()
    await view.get('footer button:last-child').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start + hour, 2, 'account')
    await view.get('[data-testid=timeline-older]').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start - 3 * hour, 2, 'account')
    await view.get('footer button:first-child').trigger('click')
    await flushPromises()
    await view.get('[data-testid=timeline-newer]').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start + hour, 1, 'account')
    await view.get('input').setValue('2026-12-28T02:00')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(new Date(2026, 11, 28, 3).getTime() / 1000, 1, 'account')
    await view.get('[data-testid=timeline-now]').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start + hour, 1, 'account')
  })
  it('enlarges an animation, allows keyboard navigation, and removes only after explicit confirmation', async () => {
    const view = render('account')
    await flushPromises()
    await view.get('[data-testid=timeline-enlarge]').trigger('click')
    expect(view.get('[role=dialog] .animation').text()).toBe('animation-0')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight' }))
    await flushPromises()
    expect(api.preview).toHaveBeenLastCalledWith(1, start, 1, 'account')
    expect(view.get('[role=dialog] .animation').text()).toBe('animation-1')
    await view.get('[role=dialog] button').trigger('click')
    expect(view.text()).toContain('账号时间线和分组时间线')
    expect(api.hideArtwork).not.toHaveBeenCalled()
    api.timeline.mockResolvedValue({ items: [{ ...groupRow(1), slots: [] }], total: 1 })
    await view.get('button.btn-danger').trigger('click')
    await flushPromises()
    expect(api.hideArtwork).toHaveBeenCalledWith(683501)
    expect(api.timeline).toHaveBeenCalledTimes(2)
    expect(view.find('[role=dialog]').exists()).toBe(false)
    expect(view.find('.animation').exists()).toBe(false)
    expect(view.get('tbody th').text()).toBe('Public 1')
  })
  it('uses only user endpoints and never exposes admin metadata or actions on the user page', async () => {
    fixtures.locale = 'en'
    const view = render('user')
    await flushPromises()
    expect(api.timeline).toHaveBeenCalledWith(start + hour, 1, 'user')
    expect(api.preview).toHaveBeenCalledWith(1, start, 0, 'user')
    await view.get('[data-testid=timeline-enlarge]').trigger('click')
    await view.get('[role=dialog] [aria-label="Next animation"]').trigger('click')
    await flushPromises()
    expect(view.get('[role=dialog] .animation').text()).toBe('animation-1')
    expect(view.text()).not.toMatch(/Remove|Source|Download|account|secret-|suspect|951191|683501/)
    expect(api.hideArtwork).not.toHaveBeenCalled()
    api.timeline.mockResolvedValueOnce({ items: [], total: 0 })
    await view.get('[data-testid=timeline-now]').trigger('click')
    await flushPromises()
    expect(view.text()).toContain('Nothing to display')
    expect(view.text()).not.toContain('Display settings')
  })
  it('limits the grid to four rows, four columns and three simultaneous animation requests', async () => {
    const items = Array.from({ length: 6 }, (_, id) => ({
      ...groupRow(id + 1), slots: Array.from({ length: 4 }, (_, i) => ({ hour: start - i * hour, count: 20 }))
    }))
    api.timeline.mockResolvedValueOnce({ items, total: 6 })
    let release!: () => void
    const gate = new Promise<void>(resolve => { release = resolve })
    api.preview.mockImplementation(async () => { await gate; return { html: 'pelican' } })
    const view = render()
    await flushPromises()
    expect(api.preview).toHaveBeenCalledTimes(3)
    release()
    await flushPromises()
    expect(api.preview).toHaveBeenCalledTimes(16)
    expect(view.findAll('.animation')).toHaveLength(16)
    await view.get('[data-testid=timeline-enlarge]').trigger('click')
    expect(view.findAll('.animation')).toHaveLength(16)
  })
  it('discards late responses when switching modes without leaking a previous animation', async () => {
    let release!: () => void
    api.preview.mockImplementationOnce(() => new Promise(resolve => {
      release = () => resolve({ html: 'private' })
    }))
    const view = render('account')
    await flushPromises()
    await view.setProps({ mode: 'user' })
    release()
    await flushPromises()
    expect(api.preview).toHaveBeenLastCalledWith(1, start, 0, 'user')
    expect(view.text()).not.toContain('private')
    expect(view.get('.animation').text()).toBe('animation-0')
  })
})
