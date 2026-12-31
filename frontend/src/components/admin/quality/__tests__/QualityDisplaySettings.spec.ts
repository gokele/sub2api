// SEERCAT-CUSTOM(model-quality) · Admin-only timeline presentation controls.
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import type { QualityDisplayRow } from '@/api/admin/modelQuality'
import QualityDisplaySettings from '../QualityDisplaySettings.vue'

const { api, getAll, list } = vi.hoisted(() => ({
  api: {
    enabled: vi.fn(), setEnabled: vi.fn(), displayRows: vi.fn(),
    saveDisplayRow: vi.fn(), deleteDisplayRow: vi.fn()
  },
  getAll: vi.fn(), list: vi.fn()
}))
vi.mock('@/api/admin/modelQuality', () => ({ modelQualityAPI: api }))
vi.mock('@/api/admin', () => ({ adminAPI: { groups: { getAll }, accounts: { list } } }))

const group: QualityDisplayRow = { id: 8, kind: 'group', target_id: 12, display_name: 'New models', visible: true, sort_order: 10 }
const account: QualityDisplayRow = { id: 9, kind: 'account', target_id: 12, display_name: 'Provider 1', visible: true, sort_order: 5 }
async function render(locale = 'zh') {
  const wrapper = mount(QualityDisplaySettings, {
    global: {
      plugins: [createI18n({ legacy: false, locale, missingWarn: false, fallbackWarn: false })],
      stubs: { teleport: true, Select: true }
    }
  })
  await flushPromises()
  return wrapper
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  api.enabled.mockResolvedValue(false)
  api.displayRows.mockResolvedValue([group, account])
  api.saveDisplayRow.mockImplementation(async (row: QualityDisplayRow) => ({ ...row, id: row.id || 20 }))
  getAll.mockResolvedValue([{ id: 12, name: 'Internal group' }, { id: 13, name: 'Other' }])
  list.mockResolvedValue({ items: [{ id: 14, name: 'Internal account' }] })
})

describe('QualityDisplaySettings', () => {
  it('requires confirmation before enabling, sorts rows and keeps account rows private', async () => {
    const wrapper = await render()
    const toggle = wrapper.get('[data-testid="display-enable"]')
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(wrapper.findAll('h3').map(el => el.text())).toEqual(['Provider 1', 'New models'])
    await toggle.trigger('click')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('show')).toBe(true)
    expect(dialog.props('message')).toContain('有该分组权限')
    expect(dialog.props('message')).toContain('原始 HTML 源码')
    expect(dialog.props('message')).toContain('隔离框')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(api.setEnabled).not.toHaveBeenCalled()
    await toggle.trigger('click')
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(api.setEnabled).toHaveBeenCalledWith(true)
    expect(toggle.attributes('aria-checked')).toBe('true')
    expect(wrapper.findAll('.badge').map(el => el.text())).toEqual(['仅管理员可见', '授权用户可见'])
    await toggle.trigger('click')
    await flushPromises()
    expect(api.setEnabled).toHaveBeenLastCalledWith(false)
    expect(toggle.attributes('aria-checked')).toBe('false')
  })

  it('creates hidden rows by default, rejects duplicates and checks name and order limits', async () => {
    const wrapper = await render()
    await wrapper.get('[data-testid="display-add"]').trigger('click')
    await flushPromises()
    const select = wrapper.getComponent(Select)
    expect(select.props('searchable')).toBe(true)
    expect(wrapper.get('[data-testid="display-visible"]').attributes('aria-checked')).toBe('false')
    const submit = wrapper.get('#display-editor')
    const name = wrapper.get('#display-name')
    select.vm.$emit('update:modelValue', 12)
    await name.setValue('Duplicate')
    await submit.trigger('submit')
    expect(wrapper.get('[role="alert"]').text()).toContain('已有展示行')
    select.vm.$emit('update:modelValue', 13)
    for (const invalid of ['   ', '🐦'.repeat(81), 'internal\u0007title']) {
      await name.setValue(invalid)
      await submit.trigger('submit')
    }
    await name.setValue('  ' + '🐦'.repeat(80) + '  ')
    for (const invalid of [-1, 1.5, 1000000]) {
      await wrapper.get('#display-order').setValue(invalid)
      await submit.trigger('submit')
    }
    expect(api.saveDisplayRow).not.toHaveBeenCalled()
    await wrapper.get('#display-order').setValue(999999)
    await submit.trigger('submit')
    await flushPromises()
    expect(api.saveDisplayRow).toHaveBeenCalledWith({
      id: 0, kind: 'group', target_id: 13, display_name: '🐦'.repeat(80), sort_order: 999999, visible: false
    })
    expect(wrapper.text()).toContain('已隐藏')
    expect(wrapper.find('#display-editor').exists()).toBe(false)
  })

  it('searches accounts remotely without copying private names and clears the alias when switching types', async () => {
    api.enabled.mockResolvedValue(true)
    const wrapper = await render('en')
    await wrapper.get('[data-testid="display-add"]').trigger('click')
    await wrapper.get('#display-name').setValue('Alias')
    await wrapper.get('[data-testid="display-kind-account"]').trigger('click')
    const picker = wrapper.getComponent(Select)
    expect(picker.props('remote')).toBe(true)
    picker.vm.$emit('search', 'Internal')
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith(1, 50, { lite: 'true', search: 'Internal' }, { signal: expect.any(AbortSignal) })
    picker.vm.$emit('update:modelValue', 14)
    const name = wrapper.get<HTMLInputElement>('#display-name')
    expect(name.element.value).toBe('')
    await name.setValue('Internal row')
    await wrapper.get('[data-testid="display-visible"]').trigger('click')
    await wrapper.get('#display-editor').trigger('submit')
    await flushPromises()
    expect(api.saveDisplayRow).toHaveBeenCalledWith({
      id: 0, kind: 'account', target_id: 14, display_name: 'Internal row', sort_order: 0, visible: true
    })
    expect(wrapper.findAll('.badge')[0].text()).toBe('Admins only')
    expect(wrapper.getComponent(ConfirmDialog).props('show')).toBe(false)
  })

  it('requires explicit confirmation to change an exposed group even when hiding it', async () => {
    api.enabled.mockResolvedValue(true)
    const wrapper = await render()
    await wrapper.get('[data-testid="display-edit-8"]').trigger('click')
    await wrapper.get('#display-name').setValue('Revised')
    await wrapper.get('[data-testid="display-visible"]').trigger('click')
    await wrapper.get('#display-editor').trigger('submit')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('message')).toContain('立即更改')
    expect(dialog.props('show')).toBe(true)
    expect(api.saveDisplayRow).not.toHaveBeenCalled()
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(api.saveDisplayRow).toHaveBeenCalledWith({ ...group, display_name: 'Revised', visible: false })
    expect(wrapper.text()).toContain('Revised')
    expect(group.display_name).toBe('New models')
  })

  it('confirms deletion of the presentation only, preserving the list until success', async () => {
    const wrapper = await render()
    const button = wrapper.get('[data-testid="display-delete-8"]')
    await button.trigger('click')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('message')).toContain('保留原有分组、账号和检测记录')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(api.deleteDisplayRow).not.toHaveBeenCalled()
    api.deleteDisplayRow.mockRejectedValueOnce(new Error('private details'))
    await button.trigger('click')
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(wrapper.text()).toContain('New models')
    expect(wrapper.text()).not.toContain('private details')
    await button.trigger('click')
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(api.deleteDisplayRow).toHaveBeenCalledWith(8)
    expect(wrapper.text()).not.toContain('New models')
    expect(wrapper.text()).toContain('Provider 1')
  })

  it('does not offer an unknown switch or allow changes if settings fail to load', async () => {
    api.enabled.mockRejectedValueOnce(new Error('unavailable'))
    const wrapper = await render()
    expect(wrapper.find('[data-testid="display-enable"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="display-add"]').exists()).toBe(false)
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="display-enable"]').exists()).toBe(true)
  })
})
