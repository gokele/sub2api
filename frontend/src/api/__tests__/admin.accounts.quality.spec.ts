// SEERCAT-CUSTOM(model-quality) Keep the same account scope for refreshes and exports.
import { describe, expect, it, vi } from 'vitest'
import { exportData, getUpstreamBillingRatesWithEtag, list, listWithEtag } from '@/api/admin/accounts'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

describe('admin account quality filters', () => {
  it('keeps model and rating when listing, refreshing rates and exporting filtered accounts', async () => {
    get.mockResolvedValue({ status: 200, data: { items: [] } })
    const filters = { quality_rating: 'suspect', quality_model: 'test-model', group: '5' }
    const columns = { ...filters, include_quality: '1' }
    await list(2, 50, columns)
    await listWithEtag(2, 50, columns, { etag: 'previous' })
    await getUpstreamBillingRatesWithEtag(2, 50, filters)
    await exportData({ filters })
    expect(get.mock.calls.map(([, options]) => options.params)).toEqual([
      { page: 2, page_size: 50, ...columns },
      { page: 2, page_size: 50, ...columns },
      { page: 2, page_size: 50, ...filters },
      filters
    ])
    expect(get.mock.calls[1][1].headers).toEqual({ 'If-None-Match': 'previous' })
    await exportData({ ids: [7, 18], filters })
    expect(get).toHaveBeenLastCalledWith('/admin/accounts/data', { params: { ids: '7,18' } })
  })
})
