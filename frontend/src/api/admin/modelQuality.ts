// SEERCAT-CUSTOM(model-quality) — isolated admin diagnostics, never a customer's API key.
import { apiClient, buildApiUrl } from '../client'
import { ADMIN_UI_REQUEST_HEADER } from '../adminUIRequest'

export const MODEL_QUALITY_PROMPT = '建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试'
const base = '/admin/model-quality'
export type QualityRating = 'excellent' | 'normal' | 'suspect' | 'unrated'
export interface QualityInput {
  account_ids?: number[]
  group_id?: number
  model: string
  effort: string
  repeats: number
  concurrency: number
  plan_token?: string
}

export interface QualitySchedule {
  id: number
  name: string
  timezone: string
  cron: string
  run_at: string | null
  enabled: boolean
  revision: number
  input: QualityInput
  next_run_at?: string | null
  last_run_at?: string | null
  last_job_id?: number
  last_status?: string
}

export interface QualityPlan {
  total: number
  eligible: number
  skipped: number
  requests: number
  // SEERCAT-CUSTOM(model-quality) · A group plan selects just its first account, even if skipped.
  first_account_id?: number
  first_account_name?: string
  skip_reasons?: Record<string, number>
  prompt: string
  plan_token: string
}

export type QualityTimelineMode = 'group' | 'account' | 'user'
export type QualityTimelinePeriod = 'day' | 'hour'
export interface QualityDisplayRow {
  id: number
  kind: 'group' | 'account'
  target_id: number
  display_name: string
  sort_order: number
  visible: boolean
}

export interface QualityTimelineRow {
  row_id: number
  display_name: string
  slots: { hour: number; count: number }[]
}

// SEERCAT-CUSTOM(model-quality) Per-request progress contains only numeric counters.
export interface QualityProgress {
  id: number
  ttft_ms: number
  estimated_output_tokens: number
  input_tokens: number
  output_tokens: number
  reasoning_tokens: number
}

export interface QualityJob {
  id: number
  group_id?: number
  status: 'queued' | 'running' | 'completed' | 'cancelled' | 'failed'
  model: string
  effort: string
  repeats: number
  concurrency: number
  total: number
  finished: number
  running?: number
  progress?: QualityProgress[]
  skipped: number
  failed: number
  created_at: string
  prompt: string
}

export interface QualityResult {
  id: number
  job_id: number
  account_id: number
  account_name: string
  model: string
  attempt: number
  status: QualityJob['status'] | 'skipped'
  rating: QualityRating
  upstream_model: string
  response_model: string
  created_at: string
  error: string
  html?: string
  artwork_deleted?: boolean
  input_tokens: number
  output_tokens: number
  reasoning_tokens: number
  duration_ms: number
  elapsed_ms?: number
  estimated_output_tokens?: number
  ttft_ms: number
  svg_count: number
  animation_count: number
  html_complete: boolean
}

function watch(
  id: number,
  onProgress: (job: QualityJob) => void,
  onEnd: () => void,
  onHeartbeat?: () => void,
) {
  const controller = new AbortController()
  const { signal } = controller
  async function read() {
    const response = await fetch(buildApiUrl(`${base}/jobs/${id}/events`), {
      signal,
      cache: 'no-store',
      headers: {
        Accept: 'text/event-stream',
        Authorization: `Bearer ${localStorage.getItem('auth_token') || ''}`,
        [ADMIN_UI_REQUEST_HEADER]: '1',
      },
    })
    if (!response.ok || !response.body) return
    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    try {
      let buffer = ''
      while (!signal.aborted) {
        const { value, done } = await reader.read()
        if (done) return
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() ?? ''
        if (buffer.length > 64 * 1024) return
        for (const line of lines) {
          if (signal.aborted) return
          if (line.startsWith(':')) onHeartbeat?.()
          if (line.startsWith('data:')) {
            onProgress(JSON.parse(line.slice(5)) as QualityJob)
          }
        }
      }
    } finally {
      await reader.cancel()
    }
  }
  // The caller switches to authenticated polling on token expiry, EOF or a proxy error.
  void read().catch(() => undefined).finally(() => {
    if (!signal.aborted) onEnd()
  })
  return () => controller.abort()
}

// SEERCAT-CUSTOM(model-quality) Original playback is a private, group-authorized JSON response.
const userBase = '/model-quality'
// SEERCAT-CUSTOM(model-quality) The GET interceptor supplies the browser's IANA timezone.
function timelineTarget(mode: QualityTimelineMode, period?: 'day' | 'active_hour') {
  return {
    path: mode === 'user' ? userBase : base,
    params: { ...(mode === 'user' ? {} : { kind: mode }), ...(period ? { period } : {}) },
  }
}

export const modelQualityAPI = {
  async schedules() {
    return (await apiClient.get<QualitySchedule[]>(`${base}/schedules`)).data
  },
  async planSchedule(plan: QualitySchedule) {
    return (await apiClient.post<QualityPlan & { next_run_at: string | null }>(`${base}/schedules/plan`, plan)).data
  },
  async saveSchedule(plan: QualitySchedule) {
    const path = `${base}/schedules`
    return (plan.id > 0
      ? await apiClient.put<QualitySchedule>(`${path}/${plan.id}`, plan)
      : await apiClient.post<QualitySchedule>(path, plan)).data
  },
  async deleteSchedule(id: number, revision: number) {
    await apiClient.delete(`${base}/schedules/${id}`, { params: { revision } })
  },
  async disableSchedule(id: number, revision: number) {
    await apiClient.post(`${base}/schedules/${id}/disable`, { revision })
  },
  async userEnabled() {
    return (await apiClient.get<{ enabled: boolean }>(`${userBase}/enabled`)).data.enabled
  },
  async enabled() {
    return (await apiClient.get<{ enabled: boolean }>(`${base}/enabled`)).data.enabled
  },
  async setEnabled(enabled: boolean) {
    await apiClient.put(`${base}/enabled`, { enabled })
  },
  async displayRows() {
    return (await apiClient.get<QualityDisplayRow[]>(`${base}/display-rows`)).data
  },
  async saveDisplayRow(row: QualityDisplayRow) {
    const path = `${base}/display-rows`
    return (row.id > 0
      ? await apiClient.put<QualityDisplayRow>(`${path}/${row.id}`, row)
      : await apiClient.post<QualityDisplayRow>(path, row)).data
  },
  async deleteDisplayRow(id: number) {
    await apiClient.delete(`${base}/display-rows/${id}`)
  },
  async hideArtwork(resultId: number) {
    await apiClient.delete(`${base}/timeline/artworks/${resultId}`)
  },
  async timeline(before: number, page: number, mode: QualityTimelineMode, period?: QualityTimelinePeriod) {
    const { path, params } = timelineTarget(mode, period === 'hour' ? 'active_hour' : period)
    return (await apiClient.get<{ items: QualityTimelineRow[]; total: number }>(`${path}/timeline`, {
      params: { ...params, before, page },
    })).data
  },
  async preview(rowId: number, hour: number, index: number, mode: QualityTimelineMode, period: QualityTimelinePeriod = 'hour') {
    const { path, params } = timelineTarget(mode, period === 'day' ? period : undefined)
    return (await apiClient.get<{ html: string; time: string; result_id?: number }>(`${path}/timeline/preview`, {
      params: { ...params, row_id: rowId, hour, index, format: 'html' },
    })).data
  },
  async plan(input: QualityInput) {
    return (await apiClient.post<QualityPlan>(`${base}/plan`, input)).data
  },
  async create(input: QualityInput) {
    return (await apiClient.post<QualityJob>(`${base}/jobs`, input)).data
  },
  async list(page = 1, pageSize = 20) {
    return (await apiClient.get<{ items: QualityJob[]; total: number }>(`${base}/jobs`, {
      params: { page, page_size: pageSize },
    })).data
  },
  async get(id: number) {
    return (await apiClient.get<QualityJob>(`${base}/jobs/${id}`)).data
  },
  async results(id: number) {
    return (await apiClient.get<QualityResult[]>(`${base}/jobs/${id}/results`)).data
  },
  async detail(id: number) {
    return (await apiClient.get<QualityResult>(`${base}/results/${id}`)).data
  },
  async deleteArtwork(id: number) {
    await apiClient.delete(`${base}/results/${id}`)
  },
  async cancel(id: number) {
    await apiClient.post(`${base}/jobs/${id}/cancel`)
  },
  async rate(id: number, rating: QualityRating) {
    await apiClient.put(`${base}/results/${id}/rating`, { rating })
  },
  watch,
}
