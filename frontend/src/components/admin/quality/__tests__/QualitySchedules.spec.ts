// SEERCAT-CUSTOM(model-quality) · Schedule editor and server-confirmed execution budgets.
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import type { QualitySchedule } from '@/api/admin/modelQuality'
import Select from '@/components/common/Select.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import QualitySchedules from '../QualitySchedules.vue'

const { api } = vi.hoisted(() => ({
  api: {
    schedules: vi.fn(), planSchedule: vi.fn(), saveSchedule: vi.fn(),
    disableSchedule: vi.fn(), deleteSchedule: vi.fn()
  }
}))
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: api, MODEL_QUALITY_PROMPT: 'Fixed prompt' }))
vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: { list: async () => ({ items: [{ id: 3, name: 'First', platform: 'openai' }] }) },
    groups: { getAll: async () => [{ id: 8, name: 'Team', account_count: 12 }] }
  }
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ query: { account_id: '999', group_id: '888', model: 'ignored' } }) }))

const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone
const candidate = '2099-01-02T08:00:00Z'
const schedule: QualitySchedule = {
  id: 42, revision: 3, name: 'Scheduled checks', enabled: false, timezone: 'Asia/Singapore',
  cron: '15 16 * * 0', run_at: null, next_run_at: null, last_job_id: 75, last_status: 'completed',
  input: { account_ids: [3, 6], model: 'sample', effort: 'high', repeats: 2, concurrency: 3 }
}
const plan = { plan_token: 'review-token', next_run_at: candidate, requests: 4, eligible: 2, skipped: 0 }
async function render(row = schedule, locale = 'zh') {
  api.schedules.mockResolvedValue([row])
  const view = mount(QualitySchedules, {
    global: {
      plugins: [createI18n({ legacy: false, locale, missingWarn: false, fallbackWarn: false })],
      stubs: { teleport: true, Select: true }
    }
  })
  await flushPromises()
  return view
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  api.planSchedule.mockResolvedValue(plan)
})

describe('QualitySchedules', () => {
  it.each([
    ['hourly', 'schedule-minute', '35', '35 * * * *'],
    ['daily', 'schedule-time', '04:05', '5 4 * * *'],
    ['weekly', 'schedule-time', '10:09', '9 10 * * 0'],
    ['once', 'schedule-date', '2099-01-05T20:25', '']
  ])('previews %s locally and saves only the confirmed estimate with the latest token', async (period, field, value, cron) => {
    const view = await render()
    await view.get('[data-testid="schedule-add"]').trigger('click')
    expect(view.get('[data-testid="schedule-enabled"]').attributes('aria-checked')).toBe('false')
    expect(view.get<HTMLInputElement>('#quality-model').element.value).toBe('')
    expect(view.getComponent(Select).props('modelValue')).toBeUndefined()
    await view.get('#schedule-name').setValue('  Morning  ')
    await view.get('#schedule-period').setValue(period)
    await view.get('#' + field).setValue(value)
    if (period === 'weekly') await view.get('#schedule-day').setValue('0')
    await view.get('#quality-model').setValue('my-model')
    view.getComponent(Select).vm.$emit('update:modelValue', 3)
    await view.get('form').trigger('submit')
    await flushPromises()
    const expected = {
      id: 0, revision: 0, timezone: localZone, name: 'Morning', enabled: false, cron,
      run_at: period === 'once' ? new Date(value).toISOString() : null,
      input: { account_ids: [3], model: 'my-model', repeats: 1, concurrency: 3, effort: '' }
    }
    expect(api.planSchedule).toHaveBeenCalledWith(expected)
    expect(api.saveSchedule).not.toHaveBeenCalled()
    expect(view.text()).toContain('按关闭状态保存')
    expect(view.text()).toContain('消耗上游额度')
    await view.get('[data-testid="schedule-confirm"]').trigger('click')
    await flushPromises()
    expect(api.saveSchedule).toHaveBeenCalledWith({ ...expected, input: { ...expected.input, plan_token: plan.plan_token } })
  })

  it('retains loaded account IDs, zone and cadence on edit, independently of manual check URL parameters', async () => {
    const view = await render()
    expect(view.text()).toContain('已完成')
    await view.get('[data-testid="schedule-open-42"]').trigger('click')
    expect(view.emitted('open')).toEqual([[75]])
    await view.get('[data-testid="schedule-edit-42"]').trigger('click')
    expect(view.get('[data-testid="scope-batch"]').attributes('aria-pressed')).toBe('true')
    expect(view.get<HTMLSelectElement>('#schedule-day').element.value).toBe('0')
    await view.get('[data-testid="schedule-enabled"]').trigger('click')
    await view.get('form').trigger('submit')
    expect(api.planSchedule).toHaveBeenCalledWith(expect.objectContaining({
      id: 42, revision: 3, enabled: true, cron: '15 16 * * 0', input: schedule.input, timezone: schedule.timezone
    }))
  })

  it('allows saving a schedule when the first account is unavailable now, with no fallback account', async () => {
    api.planSchedule.mockResolvedValue({ ...plan, requests: 0, eligible: 0, skipped: 1, first_account_name: 'Alice', first_account_id: 3, skip_reasons: { disabled: 1 } })
    const view = await render()
    await view.get('[data-testid="schedule-edit-42"]').trigger('click')
    await view.get('[data-testid="scope-group"]').trigger('click')
    view.getComponent(Select).vm.$emit('update:modelValue', 8)
    await view.get('[data-testid="schedule-enabled"]').trigger('click')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(view.text()).toContain('每次执行时重新确定首个账号')
    expect(view.text()).toContain('不换号')
    expect(view.text()).toContain('账号停用')
    expect(view.get('[data-testid="quality-first-account"]').text()).toContain('Alice #3')
    expect(view.get('[data-testid="schedule-confirm"]').attributes('disabled')).toBeUndefined()
    expect(api.planSchedule.mock.calls[0][0].input).toEqual({
      group_id: 8, model: 'sample', repeats: 1, effort: 'high', concurrency: 1
    })
  })

  it.each(['edit', 'toggle'])('normalizes a legacy group schedule on %s before the estimate and save', async action => {
    const legacy = { ...schedule, input: { group_id: 8, model: 'sample', effort: 'high', repeats: 3, concurrency: 5 } }
    const expected = { ...legacy.input, repeats: 1, concurrency: 1 }
    api.planSchedule.mockResolvedValue({ ...plan, requests: 1, eligible: 1, first_account_name: 'Alice', first_account_id: 3 })
    const view = await render(legacy)
    await view.get('[data-testid=schedule-' + action + '-42]').trigger('click')
    if (action === 'edit') {
      expect(view.find('#quality-repeats').exists()).toBe(false)
      expect(view.find('#quality-concurrency').exists()).toBe(false)
      expect(view.get('[data-testid=quality-estimate]').text()).toBe('1')
      await view.get('form').trigger('submit')
    }
    await flushPromises()
    expect(api.planSchedule).toHaveBeenCalledWith(expect.objectContaining({ input: expected }))
    expect(view.get('[data-testid=quality-first-account]').text()).toContain('Alice #3')
    expect(view.text()).not.toMatch(/每账号次数|并发数/)
    await view.get('[data-testid=schedule-confirm]').trigger('click')
    await flushPromises()
    expect(api.saveSchedule).toHaveBeenCalledWith(expect.objectContaining({ input: { ...expected, plan_token: 'review-token' } }))
    expect(legacy.input.repeats).toBe(3)
  })

  it('explains the selection rule in English and shows no placeholder account for an empty group', async () => {
    const row = { ...schedule, input: { group_id: 8, model: 'sample', effort: '', repeats: 3, concurrency: 4 } }
    api.planSchedule.mockResolvedValue({ ...plan, requests: 0, eligible: 0 })
    const view = await render(row, 'en')
    await view.get('[data-testid=schedule-toggle-42]').trigger('click')
    await flushPromises()
    expect(view.text()).toContain('sorted by name, then by ID')
    expect(view.text()).toContain('without trying another account')
    expect(view.find('[data-testid=quality-first-account]').exists()).toBe(false)
  })

  it('does not let an old server schedule multiple requests for the group', async () => {
    const view = await render({ ...schedule, input: { group_id: 8, model: 'sample', effort: '', repeats: 2, concurrency: 4 } })
    await view.get('[data-testid=schedule-toggle-42]').trigger('click')
    await flushPromises()
    expect(view.text()).toContain('分组试算超过 1 次')
    expect(view.find('[data-testid=schedule-confirm]').exists()).toBe(false)
    expect(api.saveSchedule).not.toHaveBeenCalled()
  })

  it('requires a new estimate when resuming and disallows unavailable accounts', async () => {
    const view = await render()
    api.planSchedule.mockResolvedValueOnce({ ...plan, requests: 0, eligible: 0 })
    await view.get('[data-testid="schedule-toggle-42"]').trigger('click')
    await flushPromises()
    expect(api.planSchedule).toHaveBeenCalledWith(expect.objectContaining({ enabled: true, revision: 3 }))
    expect(view.get('[data-testid="schedule-confirm"]').attributes('disabled')).toBeDefined()
    expect(api.saveSchedule).not.toHaveBeenCalled()
  })

  it('asks for a future time before enabling an expired one-shot job', async () => {
    const view = await render({ ...schedule, cron: '', run_at: '2001-01-01T00:00:00Z' })
    await view.get('[data-testid="schedule-toggle-42"]').trigger('click')
    expect(view.text()).toContain('有效的未来时间')
    await view.get('form').trigger('submit')
    expect(api.planSchedule).not.toHaveBeenCalled()
  })

  it('pauses immediately and requires a separate confirmation to delete with the saved revision', async () => {
    const view = await render({ ...schedule, enabled: true, next_run_at: candidate })
    await view.get('[data-testid="schedule-toggle-42"]').trigger('click')
    await flushPromises()
    expect(api.disableSchedule).toHaveBeenCalledWith(42, 3)
    expect(api.planSchedule).not.toHaveBeenCalled()
    await view.get('[data-testid="schedule-delete-42"]').trigger('click')
    expect(api.deleteSchedule).not.toHaveBeenCalled()
    view.getComponent(ConfirmDialog).vm.$emit('confirm')
    await flushPromises()
    expect(api.deleteSchedule).toHaveBeenCalledWith(42, 3)
  })

  it('blocks invalid cadence and names, and does not reuse a stale token after a failed save', async () => {
    const view = await render()
    await view.get('[data-testid="schedule-edit-42"]').trigger('click')
    await view.get('#schedule-name').setValue('x'.repeat(81))
    await view.get('form').trigger('submit')
    await view.get('#schedule-name').setValue('🐦'.repeat(80))
    await view.get('#schedule-period').setValue('hourly')
    await view.get('#schedule-minute').setValue(60)
    await view.get('form').trigger('submit')
    expect(api.planSchedule).not.toHaveBeenCalled()
    await view.get('#schedule-minute').setValue(0)
    await view.get('form').trigger('submit')
    await flushPromises()
    api.saveSchedule.mockRejectedValueOnce(new Error('private'))
    await view.get('[data-testid="schedule-confirm"]').trigger('click')
    await flushPromises()
    expect(view.find('[data-testid="schedule-confirm"]').exists()).toBe(false)
    expect(view.text()).not.toContain('private')
    expect(view.text()).toContain('刷新列表')
    expect(api.saveSchedule).toHaveBeenCalledTimes(1)
  })
})
