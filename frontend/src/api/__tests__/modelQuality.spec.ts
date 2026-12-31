// SEERCAT-CUSTOM(model-quality) — authenticated observation never starts another probe.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { modelQualityAPI, MODEL_QUALITY_PROMPT } from '@/api/admin/modelQuality'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get }, buildApiUrl: (url: string) => '/api/v1' + url }))

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.removeItem('auth_token')
})

describe('model quality progress', () => {
  it('decodes split UTF-8, forwards heartbeats and signals end of stream', async () => {
    expect(MODEL_QUALITY_PROMPT).toBe('建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试')
    const job = { id: 3, prompt: MODEL_QUALITY_PROMPT, status: 'running' }
    const bytes = new TextEncoder().encode('data: ' + JSON.stringify(job) + '\n\n: keepalive\r\n\r\n')
    const body = new ReadableStream({
      start(controller) {
        for (let i = 0; i < bytes.length; i += 5) controller.enqueue(bytes.slice(i, i + 5))
        controller.close()
      }
    })
    const fetch = vi.fn().mockResolvedValue({ ok: true, body })
    vi.stubGlobal('fetch', fetch)
    localStorage.setItem('auth_token', 'fixture')
    const progress = vi.fn()
    const heartbeat = vi.fn()
    await new Promise<void>((resolve) => modelQualityAPI.watch(3, progress, resolve, heartbeat))
    expect(progress).toHaveBeenCalledTimes(1)
    expect(progress).toHaveBeenCalledWith(job)
    expect(heartbeat).toHaveBeenCalledTimes(1)
    expect(fetch).toHaveBeenCalledTimes(1)
    expect(fetch).toHaveBeenCalledWith('/api/v1/admin/model-quality/jobs/3/events',
      expect.objectContaining({ cache: 'no-store', headers: expect.objectContaining({ Authorization: 'Bearer fixture' }) }))
  })
  it('falls back once on error and never polls after intentional disconnect', async () => {
    const fetch = vi.fn().mockRejectedValue(new Error('network'))
    vi.stubGlobal('fetch', fetch)
    const fallback = vi.fn()
    const progress = vi.fn()
    modelQualityAPI.watch(2, progress, fallback)
    const stop = modelQualityAPI.watch(3, progress, fallback)
    stop()
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(fetch.mock.calls[1][1].signal.aborted).toBe(true)
    expect(fallback).toHaveBeenCalledTimes(1)
    expect(progress).not.toHaveBeenCalled()
  })
})

describe('model quality timeline isolation', () => {
  it('uses separate signed-in reader routes and explicit admin modes', async () => {
    get.mockResolvedValue({ data: { enabled: true } })
    expect(await modelQualityAPI.userEnabled()).toBe(true)
    await modelQualityAPI.timeline(36000, 1, 'user')
    await modelQualityAPI.preview(7, 32400, 1, 'user')
    await modelQualityAPI.timeline(36000, 2, 'account')
    await modelQualityAPI.preview(9, 32400, 0, 'group')
    await modelQualityAPI.timeline(36000, 1, 'user', 'day')
    await modelQualityAPI.preview(7, 36000, 1, 'user', 'day')
    await modelQualityAPI.timeline(36000, 2, 'account', 'hour')
    await modelQualityAPI.preview(9, 32400, 0, 'account', 'hour')
    expect(get.mock.calls).toEqual([
      ['/model-quality/enabled'],
      ['/model-quality/timeline', { params: { before: 36000, page: 1 } }],
      ['/model-quality/timeline/preview', { params: { row_id: 7, hour: 32400, index: 1, format: 'html' } }],
      ['/admin/model-quality/timeline', { params: { kind: 'account', before: 36000, page: 2 } }],
      ['/admin/model-quality/timeline/preview', { params: { kind: 'group', row_id: 9, hour: 32400, index: 0, format: 'html' } }],
      ['/model-quality/timeline', { params: { before: 36000, page: 1, period: 'day' } }],
      ['/model-quality/timeline/preview', { params: { row_id: 7, hour: 36000, index: 1, format: 'html', period: 'day' } }],
      ['/admin/model-quality/timeline', { params: { kind: 'account', before: 36000, page: 2, period: 'active_hour' } }],
      ['/admin/model-quality/timeline/preview', { params: { kind: 'account', row_id: 9, hour: 32400, index: 0, format: 'html' } }],
    ])
  })
})
