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
  it('defaults to seven local dates, fetching just the newest artwork in each populated day', async () => {
    vi.setSystemTime(new Date(2026, 11, 30, 18, 30))
    api.preview.mockImplementation(async (_id, _time, index) => ({
      html: 'animation-' + index, time: new Date(2026, 11, 30, index === 0 ? 16 : 8, 5).toISOString()
    }))
    const view = render()
    await flushPromises()
    expect(api.timeline).toHaveBeenCalledTimes(1)
    expect(api.timeline).toHaveBeenCalledWith(start, 1, 'group', 'day')
    expect(view.get('[data-testid=timeline-day]').attributes('aria-pressed')).toBe('true')
    expect(view.findAll('thead time').map(t => t.text())).toEqual([
      '12/30今天', '12/29昨天', '12/28周一', '12/27周日', '12/26周六', '12/25周五', '12/24周四'
    ])
    expect(view.findAll('td')).toHaveLength(7)
    expect(api.preview).toHaveBeenCalledTimes(1)
    expect(api.preview).toHaveBeenCalledWith(1, start, 0, 'group', 'day')
    expect(view.get('.animation').text()).toBe('animation-0')
    expect(view.get('tbody time').text()).toBe('16:05')
    await view.get('[aria-label="下一张"]').trigger('click')
    await flushPromises()
    expect(view.get('.animation').text()).toBe('animation-1')
    expect(view.get('tbody time').text()).toBe('08:05')
    expect(view.text()).not.toMatch(/secret-|suspect|951191|683501|下载|源码/)
  })
  it('builds calendar boundaries across clock changes and refreshes into a new year', async () => {
    vi.setSystemTime(new Date(2026, 2, 10, 1))
    const view = render()
    await flushPromises()
    expect(view.findAll('thead time').map(t => t.attributes('datetime'))).toEqual(
      Array.from({ length: 7 }, (_, i) => new Date(2026, 2, 10 - i).toISOString())
    )
    vi.setSystemTime(new Date(2027, 0, 1, 23))
    await view.get('[data-testid=timeline-now]').trigger('click')
    await flushPromises()
    expect(view.findAll('thead time').slice(0, 2).map(t => t.text())).toEqual(['01/01今天', '12/31昨天'])
    expect(api.timeline).toHaveBeenLastCalledWith(new Date(2027, 0, 1).getTime() / 1000, 1, 'group', 'day')
  })
  it('skips every empty hour but keeps hours populated by another row aligned', async () => {
    const view = render('account')
    await flushPromises()
    api.timeline.mockResolvedValue({ total: 2, items: [
      { ...groupRow(1), slots: [{ hour: start - 31 * hour, count: 1 }, { hour: start - hour, count: 0 }] },
      { ...groupRow(2), slots: [{ hour: start - 7 * hour, count: 1 }, { hour: start - 31 * hour, count: 2 }] }
    ] })
    api.preview.mockClear()
    await view.get('[data-testid=timeline-hour]').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start + hour, 1, 'account', 'hour')
    expect(view.findAll('thead time').map(t => t.text())).toEqual(['17:0012/29', '17:0012/28'])
    expect(view.findAll('td').map(t => t.find('.animation').exists())).toEqual([false, true, true, true])
    expect(api.preview).toHaveBeenCalledTimes(3)
    expect(api.preview).toHaveBeenCalledWith(1, start - 31 * hour, 0, 'account', 'hour')
    expect(view.find('[data-testid=timeline-older]').exists()).toBe(false)
    expect(view.find('select').exists()).toBe(false)
  })
  it('pages through active hours locally, jumps to an occupied hour and changes rows', async () => {
    const slots = Array.from({ length: 15 }, (_, i) => ({ hour: start - i * 4 * hour, count: 1 }))
    const view = render('account')
    await flushPromises()
    api.timeline.mockResolvedValue({ items: [{ ...groupRow(1), slots }], total: 5 })
    await view.get('[data-testid=timeline-hour]').trigger('click')
    await flushPromises()
    expect(view.findAll('thead time')).toHaveLength(7)
    expect(view.findAll('select option')).toHaveLength(15)
    await view.get('[data-testid=timeline-older]').trigger('click')
    await flushPromises()
    expect(view.get('thead time').text()).toBe('20:0012/28')
    await view.get('[data-testid=timeline-newer]').trigger('click')
    await flushPromises()
    expect(view.get('thead time').text()).toBe('00:0012/30')
    await view.get('select').setValue('14')
    await flushPromises()
    expect(view.findAll('thead time').map(t => t.text())).toEqual(['16:0012/27'])
    expect(api.timeline).toHaveBeenCalledTimes(2)
    await view.get('[data-testid=timeline-now]').trigger('click')
    await flushPromises()
    expect(view.get('thead time').text()).toBe('00:0012/30')
    await view.get('footer button:last-child').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start + hour, 2, 'account', 'hour')
    await view.get('[data-testid=timeline-day]').trigger('click')
    await flushPromises()
    expect(api.timeline).toHaveBeenLastCalledWith(start, 2, 'account', 'day')
  })
  it('shows an empty state for all-empty hours, keeping row pagination available', async () => {
    const view = render('user')
    await flushPromises()
    api.timeline.mockResolvedValue({ items: [{ ...groupRow(1), slots: [] }], total: 5 })
    api.preview.mockClear()
    await view.get('[data-testid=timeline-hour]').trigger('click')
    await flushPromises()
    expect(view.find('table').exists()).toBe(false)
    expect(view.text()).toContain('本页近 7 天暂无作品')
    expect(view.find('footer').exists()).toBe(true)
    expect(api.preview).not.toHaveBeenCalled()
  })
  it.each([1, 7])('shows all remaining hours when removing the last slot after jumping to offset %i', async (offset) => {
    const view = render()
    await flushPromises()
    const slots = Array.from({ length: 8 }, (_, i) => ({ hour: start - i * hour, count: 1 }))
    api.timeline.mockResolvedValueOnce({ items: [{ ...groupRow(1), slots }], total: 1 })
    await view.get('[data-testid=timeline-hour]').trigger('click')
    await flushPromises()
    if (offset === 7) await view.get('[data-testid=timeline-older]').trigger('click')
    else await view.get('select').setValue(String(offset))
    await flushPromises()
    expect(view.findAll('thead time')).toHaveLength(8 - offset)
    await view.get('td:last-child [data-testid=timeline-enlarge]').trigger('click')
    await view.get('[role=dialog] button').trigger('click')
    api.timeline.mockResolvedValueOnce({ items: [{ ...groupRow(1), slots: slots.slice(0, 7) }], total: 1 })
    await view.get('button.btn-danger').trigger('click')
    await flushPromises()
    expect(view.find('select').exists()).toBe(false)
    expect(view.findAll('thead time')).toHaveLength(7)
    expect(view.get('thead time').text()).toBe('00:0012/30')
  })
  it('enlarges an animation, allows keyboard navigation, and removes only after explicit confirmation', async () => {
    const view = render('account')
    await flushPromises()
    await view.get('[data-testid=timeline-enlarge]').trigger('click')
    expect(view.get('[role=dialog] .animation').text()).toBe('animation-0')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight' }))
    await flushPromises()
    expect(api.preview).toHaveBeenLastCalledWith(1, start, 1, 'account', 'day')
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
    expect(api.timeline).toHaveBeenCalledWith(start, 1, 'user', 'day')
    expect(api.preview).toHaveBeenCalledWith(1, start, 0, 'user', 'day')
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
  it('limits the grid to four rows, seven columns and three simultaneous animation requests', async () => {
    const items = Array.from({ length: 6 }, (_, id) => ({
      ...groupRow(id + 1), slots: Array.from({ length: 7 }, (_, i) => ({ hour: new Date(2026, 11, 30 - i).getTime() / 1000, count: 20 }))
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
    expect(api.preview).toHaveBeenCalledTimes(28)
    expect(view.findAll('.animation')).toHaveLength(28)
    await view.get('[data-testid=timeline-enlarge]').trigger('click')
    expect(view.findAll('.animation')).toHaveLength(28)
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
    expect(api.preview).toHaveBeenLastCalledWith(1, start, 0, 'user', 'day')
    expect(view.text()).not.toContain('private')
    expect(view.get('.animation').text()).toBe('animation-0')
  })
})
