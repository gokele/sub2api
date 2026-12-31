// SEERCAT-CUSTOM(model-quality) — account shortcuts, output-free summaries and filters.
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type { Account, AccountQualitySummary } from '@/types'
import AccountQualityCell from '../AccountQualityCell.vue'
import AccountTableFilters from '../AccountTableFilters.vue'
import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'
import AccountActionMenu from '../AccountActionMenu.vue'
import Select from '@/components/common/Select.vue'

vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({ t: (key: string) => key })
}))

const summary: AccountQualitySummary = {
  job_id: 12, id: 32, account_id: 1, model: 'sample-model',
  status: 'completed', rating: 'suspect', created_at: '2026-01-02T03:04:05Z'
}

describe('Account quality diagnostics', () => {
  it('links the latest model and rating to the exact result, and distinguishes a failed run', async () => {
    const push = vi.fn()
    const wrapper = mount(AccountQualityCell, {
      props: { summary },
      global: { mocks: { $router: { push } } }
    })
    expect(wrapper.text()).toContain('admin.accounts.quality.suspect')
    expect(wrapper.text()).toContain('sample-model')
    expect(wrapper.get('time').attributes('datetime')).toBe(summary.created_at)
    await wrapper.get('button').trigger('click')
    expect(push).toHaveBeenCalledWith({
      path: '/admin/model-quality', query: { job_id: '12', result_id: '32' }
    })
    await wrapper.setProps({ summary: { ...summary, status: 'failed' } })
    expect(wrapper.text()).toContain('admin.accounts.quality.failed')
    expect(wrapper.text()).not.toContain('admin.accounts.quality.suspect')
    await wrapper.setProps({ summary: null })
    expect(wrapper.text()).toContain('admin.accounts.quality.untested')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('test')).toHaveLength(1)
    expect(push).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('emits one selected account and closes the menu', async () => {
    const account = { id: 31, platform: 'openai', type: 'oauth' } as Account
    const wrapper = mount(AccountActionMenu, {
      props: { account, show: true, anchorRect: new DOMRect(50, 50, 20, 20) },
      global: { stubs: { teleport: true } }
    })
    await wrapper.get('[data-testid="account-quality"]').trigger('click')
    expect(wrapper.emitted('quality')).toEqual([[account]])
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('applies both quality filters and clears them without losing group scope', async () => {
    const filters = { group: '9' }
    const wrapper = mount(AccountTableFilters, {
      props: { searchQuery: '', filters },
      global: { stubs: { Select: true, SearchInput: true } }
    })
    const toggle = wrapper.get('[data-testid="quality-toggle"]')
    await toggle.trigger('click')
    await wrapper.get('input[type=search]').setValue(' sample-model ')
    const withModel = { ...filters, quality_model: 'sample-model' }
    expect(wrapper.emitted('update:filters')?.[0]).toEqual([withModel])
    await wrapper.setProps({ filters: withModel })
    const select = wrapper.findAllComponents(Select).at(-1)!
    expect(select.props('options').map((item) => item.value)).toEqual([
      '', 'excellent', 'normal', 'suspect', 'unrated', 'failed', 'untested'
    ])
    select.vm.$emit('update:modelValue', 'suspect')
    expect(wrapper.emitted('update:filters')?.[1]).toEqual([{ ...withModel, quality_rating: 'suspect' }])
    await toggle.trigger('click')
    expect(wrapper.emitted('update:filters')?.[2]).toEqual([{ group: '9', quality_model: '', quality_rating: '' }])
    expect(wrapper.emitted('change')).toHaveLength(3)
    wrapper.unmount()
  })

  it('prevents a quality check while selecting all or above the 500-account limit', async () => {
    const ids = Array.from({ length: 500 }, (_, i) => i + 1)
    const wrapper = mount(AccountBulkActionsBar, {
      props: { selectedIds: ids, totalResults: 501, selectingAll: true, allResultsSelected: false }
    })
    const check = wrapper.get('[data-testid="bulk-quality"]')
    expect(check.attributes('disabled')).toBeDefined()
    await wrapper.setProps({ selectingAll: false })
    await check.trigger('click')
    expect(wrapper.emitted('quality')).toHaveLength(1)
    await wrapper.setProps({ selectedIds: [...ids, 501] })
    expect(check.attributes('disabled')).toBeDefined()
    expect(check.attributes('title')).toContain('quality.batchLimit')
    wrapper.unmount()
  })
})
