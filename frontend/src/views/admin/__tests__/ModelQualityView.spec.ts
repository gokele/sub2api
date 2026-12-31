// SEERCAT-CUSTOM(model-quality) · Run UI tests against local fixtures only.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import type { QualityJob, QualityResult } from '@/api/admin/modelQuality'
import ModelQualityView from '../ModelQualityView.vue'

const fixtures = vi.hoisted(() => ({
  query: {} as Record<string, string>,
  replace: vi.fn(),
  stop: vi.fn(),
  alert: vi.fn(),
  pause: vi.fn(),
  download: vi.fn(),
  api: {
    list: vi.fn(), plan: vi.fn(), create: vi.fn(), get: vi.fn(), results: vi.fn(),
    detail: vi.fn(), watch: vi.fn(), rate: vi.fn(), cancel: vi.fn(), timeline: vi.fn(), preview: vi.fn(),
    deleteArtwork: vi.fn(), hideArtwork: vi.fn()
  }
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: fixtures.query }), useRouter: () => ({ replace: fixtures.replace })
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' }, t: (key: string) => key }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: fixtures.alert, showSuccess: vi.fn() }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('@/utils/apiError', () => ({ extractApiErrorMessage: (_: unknown, fallback: string) => fallback }))
vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: { list: async () => ({ items: [{ id: 12, name: 'Sample', platform: 'openai' }] }), setSchedulable: fixtures.pause },
    groups: { getAll: async () => [{ id: 7, name: 'Team', account_count: 4 }] }
  }
}))
vi.mock('@/api/admin/modelQuality', async importOriginal => ({
  ...await importOriginal<typeof import('@/api/admin/modelQuality')>(), modelQualityAPI: fixtures.api
}))
vi.mock('@/api/client', () => ({ apiClient: {}, buildApiUrl: vi.fn() }))
vi.mock('file-saver', () => ({ saveAs: fixtures.download }))

const { api } = fixtures
const prompt = '建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试'
const plan = { total: 2, eligible: 1, skipped: 1, requests: 1, prompt, plan_token: 'reviewed' }
const groupPlan = { ...plan, total: 1, skipped: 0, first_account_id: 12, first_account_name: 'Alice' }
const job: QualityJob = {
  id: 46, model: 'demo', effort: 'high', repeats: 2, concurrency: 3, created_at: '2026-12-31T10:01:00Z',
  status: 'completed', total: 2, finished: 2, skipped: 0, failed: 0, prompt
}
const sample: QualityResult = {
  id: 70, job_id: 46, account_id: 12, account_name: 'Sample', model: 'demo', attempt: 1, status: 'completed', rating: 'unrated',
  upstream_model: 'model-a', response_model: 'model-b', created_at: job.created_at, error: '', input_tokens: 3, output_tokens: 40,
  reasoning_tokens: 20, duration_ms: 840, ttft_ms: 25, svg_count: 1, animation_count: 3, html_complete: true
}
const code = '<html><svg></svg><script>alert(0)</script></html>'
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  api.get.mockResolvedValue(job)
  api.list.mockResolvedValue({ items: [job], total: 1 })
  api.plan.mockResolvedValue(plan)
  api.create.mockResolvedValue(job)
  api.results.mockImplementation(async () => [{ ...sample }, { ...sample, id: 71, attempt: 2 }])
  api.detail.mockImplementation(async (id: number) => ({ ...sample, id, html: code }))
  api.watch.mockImplementation(() => fixtures.stop)
})
function render(query: Record<string, string>) {
  fixtures.query = reactive(query)
  return mount(ModelQualityView, {
    global: { stubs: {
      BaseDialog: { props: ['show', 'title'], template: '<section role="dialog" v-if="show" @keydown.esc="$emit(\'close\')"><h3>{{title}}</h3><slot /><slot name="footer"/></section>' },
      QualityPreview: { props: ['html'], template: '<aside class="mock-animation">{{ html }}</aside>' },
      QualitySchedules: { template: '<button type="button" @click="$emit(\'open\', 97)">Open scheduled run</button>' },
      Icon: true,
      Select: true
    } }
  })
}
function button(view: ReturnType<typeof render>, label: string) {
  const found = view.findAll('button').find(el => el.text() === label)
  if (!found) throw new Error('Missing button ' + label)
  return found
}

describe('ModelQualityView', () => {
  it('keeps a running subscription while switching to a timeline without displaying job details there', async () => {
    api.get.mockResolvedValueOnce({ ...job, status: 'running', finished: 1 })
    api.timeline.mockResolvedValue({ items: [], total: 0 })
    const view = render({ job_id: '46' })
    await flushPromises()
    await button(view, '分组时间线').trigger('click')
    expect(fixtures.replace).toHaveBeenCalledWith({ query: { job_id: '46', view: 'timeline' } })
    fixtures.query.view = 'timeline'
    await flushPromises()
    expect(view.get('[data-testid=quality-background]').text()).toContain('检测中')
    expect(view.text()).not.toMatch(/#46|demo|model-a|Sample/)
    delete fixtures.query.view
    await flushPromises()
    expect(api.watch).toHaveBeenCalledTimes(1)
    expect(api.cancel).not.toHaveBeenCalled()
    expect(api.create).not.toHaveBeenCalled()
    expect(view.get('[data-testid=quality-background]').text()).toContain('#46')
  })
  it('switches from a schedule to the selected run without carrying over stale selection filters', async () => {
    const view = render({ view: 'schedules', group_id: '3', job_id: '46', result_id: '123' })
    await button(view, 'Open scheduled run').trigger('click')
    expect(fixtures.replace).toHaveBeenCalledWith({ query: { job_id: '97' } })
    expect(api.create).not.toHaveBeenCalled()
    expect(api.cancel).not.toHaveBeenCalled()
  })
  it.each([['timeline', 'group'], ['accounts', 'account']])('opens %s directly without loading account or task details', async (viewName, mode) => {
    api.timeline.mockResolvedValue({ items: [], total: 0 })
    const view = render({ view: viewName, job_id: '46' })
    await flushPromises()
    expect(api.timeline).toHaveBeenCalledWith(expect.any(Number), 1, mode, 'day')
    expect(view.text()).toContain('请先在「展示管理」中添加')
    expect(api.list).not.toHaveBeenCalled()
    expect(api.get).not.toHaveBeenCalled()
    expect(api.detail).not.toHaveBeenCalled()
    expect(api.cancel).not.toHaveBeenCalled()
    expect(view.find('#quality-model').exists()).toBe(false)
    await button(view, '检测任务').trigger('click')
    expect(fixtures.replace).toHaveBeenCalledWith({ query: { view: undefined, job_id: '46' } })
  })
  it.each([
    [{ account_id: '12' }, { account_ids: [12] }],
    [{ account_ids: '12,10,12,invalid' }, { account_ids: [12, 10] }]
  ])('requires a reviewed plan for %o', async (query, target) => {
    const view = render({ ...query, model: 'demo' })
    await flushPromises()
    expect(view.get('[data-testid=quality-prompt]').text()).toBe(prompt)
    expect(view.find('textarea').exists()).toBe(false)
    expect(api.plan).not.toHaveBeenCalled()
    await view.get('#quality-repeats').setValue('3')
    await view.get('#quality-concurrency').setValue('5')
    await view.get('form').trigger('submit')
    await flushPromises()
    const payload = { ...target, model: 'demo', effort: '', repeats: 3, concurrency: 5 }
    expect(api.plan).toHaveBeenCalledWith(payload)
    expect(api.create).not.toHaveBeenCalled()
    expect(view.get('[role=dialog]').text()).toContain('动画、源码、检测记录和评级保留 7 天，到期自动删除')
    await view.get('[data-testid=quality-send]').trigger('click')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith({ ...payload, plan_token: 'reviewed' })
    expect(api.results).toHaveBeenCalledWith(job.id)
    expect(view.text()).toContain('model-a')
    expect(view.text()).toContain('model-b')
  })
  it('limits a multi-member group to one request and identifies the first account before confirmation', async () => {
    api.plan.mockResolvedValueOnce(groupPlan)
    const view = render({ group_id: '7', model: 'demo' })
    await flushPromises()
    expect(view.find('#quality-repeats').exists()).toBe(false)
    expect(view.find('#quality-concurrency').exists()).toBe(false)
    expect(view.get('[data-testid=quality-estimate]').text()).toBe('1')
    expect(view.get('form').text()).toContain('按账号名称升序')
    expect(view.get('form').text()).toContain('不换号')
    await view.get('form').trigger('submit')
    await flushPromises()
    const input = { group_id: 7, model: 'demo', effort: '', repeats: 1, concurrency: 1 }
    expect(api.plan).toHaveBeenCalledWith(input)
    expect(api.create).not.toHaveBeenCalled()
    expect(view.get('[data-testid=quality-first-account]').text()).toContain('Alice #12')
    expect(view.get('[role=dialog]').text()).not.toMatch(/每账号次数|并发数/)
    await view.get('[data-testid=quality-send]').trigger('click')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith({ ...input, plan_token: 'reviewed' })
  })
  it.each([
    ['single', '3'], ['batch', '6']
  ])('preserves %s settings through a temporary switch to the group scope', async (scope, count) => {
    const view = render({ group_id: '7', account_id: '12', account_ids: '12,7', model: 'demo' })
    await view.get('[data-testid=scope-' + scope + ']').trigger('click')
    await view.get('#quality-repeats').setValue('3')
    await view.get('#quality-concurrency').setValue('5')
    await view.get('[data-testid=scope-group]').trigger('click')
    expect(view.get('[data-testid=quality-estimate]').text()).toBe('1')
    await view.get('[data-testid=scope-' + scope + ']').trigger('click')
    expect(view.get<HTMLSelectElement>('#quality-repeats').element.value).toBe('3')
    expect(view.get<HTMLSelectElement>('#quality-concurrency').element.value).toBe('5')
    expect(view.get('[data-testid=quality-estimate]').text()).toBe(count)
  })
  it('does not submit a multi-request group estimate from an older server', async () => {
    api.plan.mockResolvedValueOnce({ ...plan, requests: 4 })
    const view = render({ group_id: '7', model: 'demo' })
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(fixtures.alert).toHaveBeenCalledWith(expect.stringContaining('超过 1 次'))
    expect(view.find('[data-testid=quality-send]').exists()).toBe(false)
    expect(api.create).not.toHaveBeenCalled()
  })
  it('requires another confirmation if the first account changes even with the same request count', async () => {
    api.create.mockRejectedValueOnce({ status: 409 })
    api.plan.mockResolvedValueOnce(groupPlan).mockResolvedValueOnce({ ...groupPlan, first_account_id: 13, first_account_name: 'Bob', plan_token: 'new' })
    const view = render({ group_id: '7', model: 'demo' })
    await view.get('form').trigger('submit')
    await flushPromises()
    await view.get('[data-testid=quality-send]').trigger('click')
    await flushPromises()
    expect(api.plan).toHaveBeenCalledTimes(2)
    expect(api.create).toHaveBeenCalledTimes(1)
    expect(view.text()).toContain('账号或可用性已变化')
    expect(view.get('[data-testid=quality-first-account]').text()).toContain('Bob #13')
    await view.get('[data-testid=quality-send]').trigger('click')
    await flushPromises()
    expect(api.create).toHaveBeenLastCalledWith(expect.objectContaining({ plan_token: 'new' }))
  })
  it('blocks batches above the limit and plans with no eligible accounts', async () => {
    const view = render({ account_ids: Array.from({length: 501}, (_, i) => i + 1).join(','), model: 'demo', group_id: '7' })
    await view.get('[data-testid=scope-batch]').trigger('click')
    await view.get('form').trigger('submit')
    expect(api.plan).not.toHaveBeenCalled()
    api.plan.mockResolvedValueOnce({ ...groupPlan, eligible: 0, skipped: 1, requests: 0, skip_reasons: { disabled: 1 } })
    await view.get('[data-testid=scope-group]').trigger('click')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(view.get('[data-testid=quality-send]').attributes('disabled')).toBeDefined()
    expect(view.get('[data-testid=quality-first-account]').text()).toContain('Alice #12')
    expect(view.get('[role=dialog]').text()).toContain('账号停用')
    expect(api.create).not.toHaveBeenCalled()
  })
  it('explains why the single account was skipped before the request can be sent', async () => {
    api.plan.mockResolvedValueOnce({ ...plan, eligible: 0, requests: 0, skip_reasons: { unsupported_model: 1, disabled: 0 } })
    const view = render({ account_id: '12', model: 'unknown' })
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(view.get('[role=dialog]').text()).toContain('不支持该模型')
    expect(view.get('[role=dialog]').text()).not.toContain('账号停用')
    expect(view.get('[data-testid=quality-send]').attributes('disabled')).toBeDefined()
  })
  it('loads recent runs, opens history, compares two previews and treats raw HTML as text only', async () => {
    const view = render({})
    await flushPromises()
    expect(api.list).toHaveBeenCalledWith(1, 1)
    await button(view, '检测历史').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith(1, 10)
    expect(view.get('[role=dialog]').text()).toContain('7 天，到期自动删除')
    await view.get('[role="dialog"] button').trigger('click')
    await flushPromises()
    await button(view, '加入对比').trigger('click')
    await button(view, '加入对比').trigger('click')
    await button(view, '并排对比 · 2/2').trigger('click')
    expect(view.findAll('[role="dialog"] .mock-animation')).toHaveLength(2)
    await button(view, '源码').trigger('click')
    expect(view.get('pre').text()).toBe(code)
    expect(view.find('script').exists()).toBe(false)
    await button(view, '下载 HTML').trigger('click')
    expect(view.text()).toContain('隔离环境')
    expect(fixtures.download).not.toHaveBeenCalled()
    await view.get('.btn-primary.btn-sm').trigger('click')
    expect(fixtures.download).toHaveBeenCalledWith(expect.any(Blob), 'pelican-12-70.html')
  })
  // SEERCAT-CUSTOM(model-quality) The sandbox, source and download share one original document.
  it('uses the original HTML for the sandboxed grid, zoom, source and download', async () => {
    const view = render({ job_id: '46' })
    await flushPromises()
    expect(view.get('.mock-animation').text()).toBe(code)
    await button(view, '放大').trigger('click')
    expect(view.get('[role="dialog"] .mock-animation').text()).toBe(code)
    await view.get('[role="dialog"]').trigger('keydown', { key: 'Escape' })
    await button(view, '源码').trigger('click')
    expect(view.get('pre').text()).toBe(code)
    await view.get('[role="dialog"] button').trigger('click')
    await view.get('[role="dialog"] .btn-primary').trigger('click')
    const blob: Blob = fixtures.download.mock.calls[0][0]
    const text = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result))
      reader.onerror = () => reject(reader.error)
      reader.readAsText(blob)
    })
    expect(text).toBe(code)
  })
  it('confirms before deleting, keeps failed deletes retryable, and never restores from a stale refresh', async () => {
    const view = render({ job_id: '46' })
    await flushPromises()
    await view.get('article select').setValue('excellent')
    await flushPromises()
    await button(view, '删除作品').trigger('click')
    expect(view.get('[role="dialog"]').text()).toContain('Sample · #12 · 轮次 1')
    expect(view.get('[role="dialog"]').text()).toContain('此操作无法撤销')
    await button(view, '关闭').trigger('click')
    expect(api.deleteArtwork).not.toHaveBeenCalled()
    api.deleteArtwork.mockRejectedValueOnce(new Error('temporary'))
    await button(view, '删除作品').trigger('click')
    await button(view, '确认删除').trigger('click')
    await flushPromises()
    expect(fixtures.alert).toHaveBeenCalled()
    expect(view.get('#quality-result-70 .badge').text()).toBe('优秀')
    expect(view.findAll('.mock-animation')).toHaveLength(2)
    let finish!: () => void
    api.deleteArtwork.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    await button(view, '确认删除').trigger('click')
    expect(button(view, '确认删除').attributes('disabled')).toBeDefined()
    await button(view, '确认删除').trigger('click')
    expect(api.deleteArtwork.mock.calls).toEqual([[70], [70]])
    expect(api.hideArtwork).not.toHaveBeenCalled()
    finish()
    await flushPromises()
    expect(view.find('[role="dialog"]').exists()).toBe(false)
    await button(view, '刷新').trigger('click')
    await flushPromises()
    const card = view.get('#quality-result-70')
    expect(card.text()).toContain('作品已删除')
    expect(card.text()).toContain('0.84s')
    expect(card.text()).toContain('40')
    expect(card.findAll('button').map(item => item.text())).toEqual(['重新检测', '暂停调度'])
    expect(card.get('.badge').text()).toBe('已完成')
    expect(card.find('select').exists()).toBe(false)
    expect(api.detail).toHaveBeenCalledTimes(2)
    expect(view.findAll('.mock-animation')).toHaveLength(1)
  })
  it('removes only the confirmed artwork from paired previews and closes an empty zoom', async () => {
    const view = render({ job_id: '46' })
    await flushPromises()
    await button(view, '加入对比').trigger('click')
    await button(view, '加入对比').trigger('click')
    await button(view, '并排对比 · 2/2').trigger('click')
    const removeInDialog = async () => {
      const control = view.findAll('[role="dialog"] button').find(el => el.text() === '删除作品')
      await control!.trigger('click')
      await button(view, '确认删除').trigger('click')
      await flushPromises()
    }
    await removeInDialog()
    expect(view.findAll('[role="dialog"] .mock-animation')).toHaveLength(1)
    expect(view.get('[role="dialog"]').text()).toContain('轮次 2')
    expect(view.text()).toContain('并排对比 · 1/2')
    await removeInDialog()
    expect(api.deleteArtwork.mock.calls).toEqual([[70], [71]])
    expect(view.find('[role="dialog"]').exists()).toBe(false)
    expect(view.text()).toContain('并排对比 · 0/2')
    expect(view.find('.mock-animation').exists()).toBe(false)
  })
  it('skips previously deleted details and invalidates open source and export dialogs on refresh', async () => {
    const deleted = { ...sample, artwork_deleted: true }
    api.results.mockResolvedValueOnce([deleted, { ...sample, id: 71 }])
    const view = render({ job_id: '46' })
    await flushPromises()
    expect(api.detail.mock.calls).toEqual([[71]])
    await button(view, '源码').trigger('click')
    await view.get('[role="dialog"] button').trigger('click')
    expect(view.findAll('[role="dialog"]')).toHaveLength(2)
    api.results.mockResolvedValueOnce([deleted, { ...deleted, id: 71 }])
    await button(view, '刷新').trigger('click')
    await flushPromises()
    expect(view.find('[role="dialog"]').exists()).toBe(false)
    expect(view.text()).not.toContain(code)
    expect(fixtures.download).not.toHaveBeenCalled()
  })
  it('drops a stale detail and respects a deletion discovered by a later detail request', async () => {
    let finish!: (row: QualityResult) => void
    api.detail.mockReturnValueOnce(new Promise<QualityResult>(resolve => { finish = resolve }))
    api.detail.mockResolvedValueOnce({ ...sample, id: 71, artwork_deleted: true })
    const view = render({ job_id: '46' })
    await flushPromises()
    expect(view.get('#quality-result-71').text()).toContain('作品已删除')
    api.results.mockResolvedValueOnce([{ ...sample, artwork_deleted: true }, { ...sample, id: 71 }])
    await button(view, '刷新').trigger('click')
    await flushPromises()
    finish({ ...sample, html: 'stale' })
    await flushPromises()
    expect(view.find('.mock-animation').exists()).toBe(false)
    expect(api.detail).toHaveBeenCalledTimes(2)
    expect(view.text()).not.toContain('stale')
  })
  it('keeps ratings separate from scheduling and confirms before pausing an account', async () => {
    const view = render({ job_id: '46' })
    await flushPromises()
    await view.get('article select').setValue('suspect')
    await flushPromises()
    expect(api.rate).toHaveBeenCalledWith(70, 'suspect')
    expect(view.get('article .badge').text()).toBe('疑似降智')
    expect(fixtures.pause).not.toHaveBeenCalled()
    await button(view, '暂停调度').trigger('click')
    expect(fixtures.pause).not.toHaveBeenCalled()
    await view.get('[role="dialog"] .btn-danger').trigger('click')
    await flushPromises()
    expect(fixtures.pause).toHaveBeenCalledWith(12, false)
    await button(view, '重新检测').trigger('click')
    expect(api.plan).toHaveBeenCalledWith({ account_ids: [12], model: 'demo', effort: 'high', repeats: 1, concurrency: 1 })
    expect(api.create).not.toHaveBeenCalled()
  })
  it('opens the relevant page for deep links and fetches only visible previews', async () => {
    api.results.mockResolvedValueOnce(Array.from({ length: 20 }, (_, id) => ({ ...sample, id: id + 1 })))
    const view = render({ job_id: '46', result_id: '20' })
    await flushPromises()
    expect(view.findAll('article')).toHaveLength(2)
    expect(api.detail).toHaveBeenCalledTimes(2)
    expect(api.detail).toHaveBeenCalledWith(20)
  })
  it('supports active progress, cancellation and subscription cleanup', async () => {
    const running = { ...job, finished: 0, status: 'running' }
    api.get.mockResolvedValueOnce(running).mockResolvedValueOnce({ ...job, status: 'cancelled' })
    const view = render({ job_id: '46' })
    await flushPromises()
    expect(api.watch).toHaveBeenCalledTimes(1)
    api.watch.mock.calls[0][1]({ ...running, finished: 1 })
    await flushPromises()
    expect(view.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('1')
    await button(view, '取消检测').trigger('click')
    expect(api.cancel).not.toHaveBeenCalled()
    await button(view, '确认取消').trigger('click')
    await flushPromises()
    expect(api.cancel).toHaveBeenCalledWith(46)
    expect(fixtures.stop).toHaveBeenCalledTimes(1)
    expect(view.text()).toContain('已取消')
  })
  it('resumes a background job after a page refresh or sidebar visit without creating or cancelling a job', async () => {
    const running = { ...job, finished: 1, status: 'running' }
    api.create.mockResolvedValueOnce({ ...running, finished: 0, status: 'queued' })
    api.get.mockResolvedValueOnce(running)
    api.list.mockResolvedValueOnce({ items: [running], total: 2 })
    const first = render({ account_id: '12', model: 'demo' })
    await first.get('form').trigger('submit')
    await flushPromises()
    await first.get('[data-testid=quality-send]').trigger('click')
    await flushPromises()
    expect(first.get('[data-testid=quality-background]').text()).toContain('#46 · 排队中 · 0 / 2')
    expect(fixtures.replace).toHaveBeenCalledWith({ query: expect.objectContaining({ job_id: '46' }) })
    first.unmount()
    expect(fixtures.stop).toHaveBeenCalledTimes(1)

    const reloaded = render({ job_id: '46', account_id: '12' })
    await flushPromises()
    expect(api.get).toHaveBeenCalledWith(46)
    expect(reloaded.get('[data-testid=quality-background]').text()).toContain('#46 · 检测中 · 1 / 2')
    expect(reloaded.text()).toContain('可以放心离开页面')
    const scroll = vi.fn()
    reloaded.get('[aria-labelledby="run-heading"]').element.scrollIntoView = scroll
    await button(reloaded, '查看进度').trigger('click')
    expect(scroll).toHaveBeenCalledOnce()
    reloaded.unmount()

    const sidebar = render({})
    await flushPromises()
    expect(api.list).toHaveBeenCalledWith(1, 1)
    expect(sidebar.get('[data-testid=quality-background]').text()).toContain('#46 · 检测中 · 1 / 2')
    api.watch.mock.calls[2][1](job)
    await flushPromises()
    expect(sidebar.find('[data-testid=quality-background]').exists()).toBe(false)
    expect(api.plan).toHaveBeenCalledTimes(1)
    expect(api.create).toHaveBeenCalledTimes(1)
    expect(api.cancel).not.toHaveBeenCalled()
  })
  it('quietly refreshes active history rows until completion or dialog close', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      const live = { items: [{ ...job, finished: 1, status: 'running' }], total: 1 }
      api.list.mockResolvedValueOnce(live).mockResolvedValueOnce({ items: [job], total: 1 }).mockResolvedValueOnce(live)
      const view = render({ account_id: '12' })
      await button(view, '检测历史').trigger('click')
      await flushPromises()
      expect(view.get('[role=dialog]').text()).toContain('检测中')
      vi.advanceTimersByTime(3000)
      expect(view.get('[role=dialog]').text()).toContain('检测中')
      await flushPromises()
      expect(view.get('[role=dialog]').text()).toContain('已完成')
      await vi.advanceTimersByTimeAsync(6000)
      expect(api.list).toHaveBeenCalledTimes(2)
      await view.get('[role=dialog]').trigger('keydown', { key: 'Escape' })
      await button(view, '检测历史').trigger('click')
      await flushPromises()
      expect(view.get('[role=dialog]').text()).toContain('检测中')
      await view.get('[role=dialog]').trigger('keydown', { key: 'Escape' })
      expect(view.find('[role=dialog]').exists()).toBe(false)
      await vi.advanceTimersByTimeAsync(6000)
      expect(api.list).toHaveBeenCalledTimes(3)
      expect(api.create).not.toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })
  it('falls back to authenticated requests if the event stream is interrupted', async () => {
    api.get.mockResolvedValueOnce({ ...job, status: 'running' })
    const view = render({ job_id: '46' })
    await flushPromises()
    api.watch.mock.calls[0][2]()
    await flushPromises()
    expect(api.get).toHaveBeenCalledTimes(2)
    expect(view.text()).toContain('已完成')
    expect(fixtures.stop).toHaveBeenCalledTimes(1)
  })
  it('does not fetch the result list on keepalives, but recovers when the stream stalls', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
    try {
      api.get.mockResolvedValueOnce({ ...job, status: 'running' })
      const view = render({ job_id: '46' })
      await flushPromises()
      for (let i = 0; i < 6; i++) {
        await vi.advanceTimersByTimeAsync(2000)
        api.watch.mock.calls[0][3]()
      }
      expect(api.get).toHaveBeenCalledTimes(1)
      expect(api.results).toHaveBeenCalledTimes(1)
      await vi.advanceTimersByTimeAsync(9000)
      await flushPromises()
      expect(api.get).toHaveBeenCalledTimes(2)
      expect(api.results).toHaveBeenCalledTimes(2)
      expect(view.text()).toContain('已完成')
    } finally {
      vi.useRealTimers()
    }
  })
})
