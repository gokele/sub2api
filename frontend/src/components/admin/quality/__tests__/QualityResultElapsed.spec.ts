// SEERCAT-CUSTOM(model-quality) · Elapsed time belongs to an individual request, not its batch.
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, nextTick, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { QualityJob, QualityResult } from '@/api/admin/modelQuality'
import QualityResultPanel from '../QualityResultPanel.vue'
import { useQualityRun } from '../useQualityRun'

const api = vi.hoisted(() => ({ get: vi.fn(), results: vi.fn(), watch: vi.fn() }))
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: api }))

const row: QualityResult = {
  id: 33, job_id: 4, account_id: 7, account_name: 'Sample', model: 'model', attempt: 1,
  status: 'running', rating: 'unrated', upstream_model: 'model', response_model: '',
  created_at: '2025-01-01T00:00:00Z', error: '', input_tokens: 0, output_tokens: 0, reasoning_tokens: 0,
  duration_ms: 0, ttft_ms: 0, svg_count: 0, animation_count: 0, html_complete: false
}

const options = (locale = 'zh') => ({
  plugins: [createI18n({ legacy: false, locale })],
  stubs: { QualityPreview: true, Icon: true }
})
function panel(changes: Partial<QualityResult>, locale = 'zh') {
  return mount(QualityResultPanel, { props: { row: { ...row, ...changes } }, global: options(locale) })
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  vi.useFakeTimers()
  vi.setSystemTime(new Date('2026-01-01T12:00:00Z'))
})
afterEach(() => vi.useRealTimers())

describe('quality result elapsed time', () => {
  it('starts at the server sample, aligns to the next second and shows minutes in both places', async () => {
    const view = panel({ elapsed_ms: 59880 })
    const timer = view.get('[role="timer"]')
    expect(timer.text()).toBe('00:59')
    expect(view.text()).toContain('单次检测上限 5 分钟')
    expect(timer.attributes('aria-label')).toBe('耗时')
    expect(view.get('dd').text()).toBe('00:59')
    await vi.advanceTimersByTimeAsync(120)
    expect(timer.text()).toBe('01:00')
    await vi.advanceTimersByTimeAsync(3000)
    expect(view.get('dd').text()).toBe('01:03')
    expect(api.results).not.toHaveBeenCalled()
    view.unmount()
    expect(vi.getTimerCount()).toBe(0)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(vi.getTimerCount()).toBe(0)
  })

  it('explains the 5-minute limit for past timeouts with and without a first text chunk', async () => {
    const failed = { ...row, status: 'failed' as const, error: 'timeout', duration_ms: 300000 }
    const view = panel({ ...failed, ttft_ms: 7800 })
    expect(view.text()).toContain('已收到部分文本')
    expect(view.text()).toContain('单次检测上限 5 分钟')
    expect(view.text()).toContain('300.00s')
    expect(view.text()).toContain('7.80s')
    expect(view.find('[role="timer"]').exists()).toBe(false)
    await view.setProps({ row: failed })
    expect(view.text()).toContain('超时前未收到文本')
    expect(view.text()).not.toContain('已收到部分文本')
    expect(panel({ ...failed, ttft_ms: 7800 }, 'en').text()).toContain('Text arrived')
    expect(panel(failed, 'en').text()).toContain('No text arrived')
    expect(panel({ ...failed, error: 'upstream_error' }).text()).not.toContain('5 分钟')
  })

  it('replaces a running sample for the same ID and stops at the final measured duration', async () => {
    const view = panel({ elapsed_ms: 0 }, 'en')
    expect(view.text()).toContain('Running')
    expect(view.get('[role="timer"]').text()).toBe('00:00')
    expect(view.get('[role="timer"]').attributes('aria-label')).toBe('Duration')
    await vi.advanceTimersByTimeAsync(12000)
    expect(view.get('dd').text()).toBe('00:12')
    await view.setProps({ row: { ...row, elapsed_ms: 15700 } })
    expect(view.get('dd').text()).toBe('00:15')
    expect(vi.getTimerCount()).toBe(1)
    await vi.advanceTimersByTimeAsync(300)
    expect(view.get('dd').text()).toBe('00:16')
    await view.setProps({ row: { ...row, status: 'completed', duration_ms: 16250 } })
    expect(view.find('[role="timer"]').exists()).toBe(false)
    expect(view.get('dd').text()).toBe('16.25s')
    expect(vi.getTimerCount()).toBe(0)
  })

  it('does not time queued requests or infer an unknown start from creation time', async () => {
    const view = panel({ status: 'queued', elapsed_ms: 90000 })
    expect(view.text()).toContain('排队中')
    expect(view.get('dd').text()).toBe('—')
    expect(vi.getTimerCount()).toBe(0)
    await view.setProps({ row })
    expect(view.text()).toContain('检测中')
    expect(view.find('[role="timer"]').exists()).toBe(false)
    expect(view.get('dd').text()).toBe('—')
    await view.setProps({ row: { ...row, elapsed_ms: 1000 } })
    expect(view.get('dd').text()).toBe('00:01')
    await view.setProps({ row: { ...row, status: 'cancelled', elapsed_ms: 1000 } })
    expect(vi.getTimerCount()).toBe(0)
  })

  it('catches up when the browser resumes without replaying suspended timer ticks', async () => {
    const view = panel({ elapsed_ms: 850 })
    vi.setSystemTime(Date.now() + 64500)
    document.dispatchEvent(new Event('visibilitychange'))
    await nextTick()
    expect(view.get('dd').text()).toBe('01:05')
    expect(vi.getTimerCount()).toBe(1)
  })

  it('preserves the receipt time across a hidden panel, and clears stale clocks after terminal refresh failure', async () => {
    const job = { id: 4, status: 'running' } as QualityJob
    api.results.mockResolvedValueOnce([{ ...row, elapsed_ms: 3400 }])
    api.watch.mockReturnValue(vi.fn())
    const view = mount(defineComponent({
      components: { QualityResultPanel },
      setup() { return { ...useQualityRun(), visible: ref(false) } },
      template: '<QualityResultPanel v-if="visible && rows.length" :row="rows[0]" />'
    }), { global: options() })
    await view.vm.open(4, job)
    await vi.advanceTimersByTimeAsync(4000)
    view.vm.visible = true
    await nextTick()
    expect(view.get('dd').text()).toBe('00:07')
    expect(api.results).toHaveBeenCalledTimes(1)
    let rejectFinal!: (reason: Error) => void
    api.results.mockReturnValueOnce(new Promise((_, reject) => { rejectFinal = reject }))
    api.watch.mock.calls[0][1]({ ...job, status: 'completed' })
    await nextTick()
    expect(view.find('[role="timer"]').exists()).toBe(false)
    rejectFinal(new Error('Offline'))
    await flushPromises()
    expect(view.find('[role="timer"]').exists()).toBe(false)
    expect(vi.getTimerCount()).toBe(0)
  })
})

const running = {
  id: 4, status: 'running', running: 1, finished: 0, total: 1, skipped: 0, failed: 0
} as QualityJob
const sample = {
  id: 33, ttft_ms: 2500, estimated_output_tokens: 247, input_tokens: 0, output_tokens: 0, reasoning_tokens: 0
}

async function startRun(results: QualityResult[] = [{ ...row, elapsed_ms: 0 }]) {
  api.results.mockResolvedValueOnce(results)
  const view = mount(defineComponent({
    components: { QualityResultPanel },
    setup: useQualityRun,
    template: '<QualityResultPanel v-for="r in rows" :key="r.id" :row="r" />'
  }), { global: options() })
  await view.vm.open(4, running)
  await nextTick()
  return { view, progress: api.watch.mock.calls[0][1], disconnect: api.watch.mock.calls[0][2] }
}

describe('SEERCAT-CUSTOM(model-quality) live output counters', () => {
  it('labels estimates in both places and switches to reported usage as soon as it appears', async () => {
    const view = panel({ elapsed_ms: 0 })
    const label = view.get('[data-testid="quality-received"]')
    expect(label.text()).toContain('已接收')
    expect(label.get('strong').text()).toBe('0')
    expect(view.findAll('dd')[2].text()).toBe('0')
    await view.setProps({ row: { ...row, ...sample } })
    expect(label.get('strong').text()).toBe('约 247')
    expect(view.findAll('dd')[2].text()).toBe('约 247')
    expect(view.text()).toContain('不计入检测总用量')
    await view.setProps({ row: { ...row, ...sample, output_tokens: 196 } })
    expect(label.get('strong').text()).toBe('196')
    expect(view.findAll('dd')[2].text()).toBe('196')
    expect(view.text()).not.toContain('估算')
    await view.setProps({ row: { ...row, status: 'queued' } })
    expect(view.find('[data-testid="quality-received"]').exists()).toBe(false)
    expect(view.findAll('dd')[2].text()).toBe('—')
    const failed = panel({ ...sample, status: 'failed', error: 'timeout' }, 'en')
    expect(failed.text()).toContain('Est. 247')
    expect(failed.text()).toContain('Excluded from usage totals')
    expect(failed.text()).toContain('Text arrived')
    for (const status of ['completed', 'failed', 'cancelled'] as const) {
      await failed.setProps({ row: { ...row, ...sample, status } })
      expect(failed.findAll('dd')[2].text()).toBe('Est. 247')
    }
  })

  it('distinguishes unknown counts on legacy results with text from an actual zero before first text', async () => {
    const view = panel({ status: 'failed', error: 'timeout', ttft_ms: 4100 })
    expect(view.get('[data-testid="quality-received"] strong').text()).toBe('—')
    expect(view.text()).toContain('已收到部分文本')
    expect(view.findAll('dd')[2].text()).toBe('—')
    for (const fields of [
      { status: 'completed' }, { status: 'cancelled', ttft_ms: 7800 },
      { status: 'failed', svg_count: 1 }, { status: 'running', ttft_ms: 10 }
    ] as const) {
      await view.setProps({ row: { ...row, ...fields } })
      expect(view.findAll('dd')[2].text()).toBe('—')
    }
    await view.setProps({ row: { ...row, status: 'failed', error: 'timeout' } })
    expect(view.get('[data-testid="quality-received"] strong').text()).toBe('0')
    expect(view.text()).toContain('超时前未收到文本')
    expect(view.findAll('dd')[2].text()).toBe('0')
  })

  it('merges only numeric progress into running rows without restarting clocks or counting estimates as usage', async () => {
    const { view, progress } = await startRun()
    const liveRow = view.vm.rows[0]
    await vi.advanceTimersByTimeAsync(1800)
    progress({ ...running, progress: [sample] })
    await vi.advanceTimersByTimeAsync(2000)
    expect(view.vm.rows[0]).toBe(liveRow)
    expect(view.get('dd').text()).toBe('00:03')
    expect(view.text()).toContain('2.50s')
    expect(view.text()).toContain('约 247')
    expect(view.vm.rows[0].output_tokens).toBe(0)
    progress({ ...running, progress: [{ ...sample, input_tokens: 8, output_tokens: 188, reasoning_tokens: 72 }] })
    await vi.advanceTimersByTimeAsync(2200)
    expect(view.vm.rows[0]).toMatchObject({ input_tokens: 8, output_tokens: 188, reasoning_tokens: 72 })
    expect(view.get('[data-testid="quality-received"] strong').text()).toBe('188')
    expect(api.get).not.toHaveBeenCalled()
    expect(api.results).toHaveBeenCalledTimes(1)
    api.results.mockResolvedValueOnce([{ ...row, status: 'completed', output_tokens: 173 }])
    progress({ ...running, status: 'completed', finished: 1, running: 0 })
    await flushPromises()
    expect(api.results).toHaveBeenCalledTimes(2)
    expect(view.vm.rows[0].output_tokens).toBe(173)
    expect(view.findAll('dd')[2].text()).toBe('173')
    expect(view.find('[role="timer"]').exists()).toBe(false)
  })

  it('never rolls back live counters when an earlier full refresh completes late', async () => {
    const { view, progress } = await startRun()
    let release!: (rows: QualityResult[]) => void
    api.results.mockReturnValueOnce(new Promise(resolve => { release = resolve }))
    const pending = view.vm.refresh()
    progress({ ...running, progress: [sample] })
    release([{ ...row, estimated_output_tokens: 111 }])
    await pending
    await nextTick()
    expect(view.vm.rows[0]).toMatchObject({ estimated_output_tokens: 247, ttft_ms: 2500 })
    expect(view.text()).toContain('约 247')
    api.results.mockResolvedValueOnce([{ ...row, status: 'failed', error: 'timeout', duration_ms: 300000 }])
    progress({ ...running, status: 'completed', finished: 1, running: 0, failed: 1 })
    await flushPromises()
    expect(view.vm.rows[0].output_tokens).toBe(0)
    expect(view.text()).toContain('约 247')
    expect(view.text()).toContain('已收到部分文本')
  })

  it('coalesces changed or missing sample rows into a refresh before applying progress', async () => {
    const { view, progress } = await startRun([{ ...row, status: 'queued' }])
    api.results.mockResolvedValueOnce([{ ...row, elapsed_ms: 2500 }])
    progress({ ...running, progress: [sample] })
    progress({ ...running, progress: [{ ...sample, estimated_output_tokens: 251 }] })
    expect(view.vm.rows[0].estimated_output_tokens).toBeUndefined()
    await vi.advanceTimersByTimeAsync(401)
    expect(api.results).toHaveBeenCalledTimes(2)
    expect(view.vm.rows[0].estimated_output_tokens).toBe(251)
    api.results.mockResolvedValueOnce([{ ...row, status: 'completed', output_tokens: 177 }])
    progress({ ...running, finished: 1, running: 0, progress: [] })
    await vi.advanceTimersByTimeAsync(401)
    expect(api.results).toHaveBeenCalledTimes(3)
    expect(view.vm.rows[0].output_tokens).toBe(177)
  })

  it('applies fallback progress while disconnected and fetches final results when the summary changes', async () => {
    const { view, disconnect } = await startRun()
    api.get.mockResolvedValueOnce({ ...running, progress: [sample] })
    disconnect()
    await flushPromises()
    expect(view.text()).toContain('约 247')
    expect(api.results).toHaveBeenCalledTimes(1)
    api.get.mockResolvedValueOnce({ ...running, status: 'completed', running: 0, finished: 1 })
    api.results.mockResolvedValueOnce([{ ...row, status: 'completed', output_tokens: 422 }])
    await vi.advanceTimersByTimeAsync(3000)
    expect(api.results).toHaveBeenCalledTimes(2)
    expect(view.findAll('dd')[2].text()).toBe('422')
    expect(vi.getTimerCount()).toBe(0)
  })
})
