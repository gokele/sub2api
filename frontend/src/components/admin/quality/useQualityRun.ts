// SEERCAT-CUSTOM(model-quality) · One active subscription per view, with polling for interrupted streams.
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { modelQualityAPI as api, type QualityJob, type QualityProgress, type QualityResult, type QualityRating } from '@/api/admin/modelQuality'

// SEERCAT-CUSTOM(model-quality) Capture sample receipt before any filtering, pagination or tab switch.
export type QualityRunResult = QualityResult & { elapsedSampledAt?: number }

export const activeRun = (job: QualityJob) => job.status === 'running' || job.status === 'queued'

// SEERCAT-CUSTOM(model-quality) Both SSE and the fallback summary carry cumulative counters.
// Only merge live samples. A finished result has authoritative usage, even when lower.
function mergeLive(row: QualityRunResult, sample: QualityProgress | QualityRunResult) {
  for (const key of ['input_tokens', 'output_tokens', 'reasoning_tokens', 'estimated_output_tokens'] as const) {
    const value = sample[key] ?? 0
    if (value > (row[key] ?? 0)) row[key] = value
  }
  if (!row.ttft_ms && sample.ttft_ms > 0) row.ttft_ms = sample.ttft_ms
}

export function useQualityRun() {
  const job = ref<QualityJob>()
  const rows = ref<QualityRunResult[]>([])
  const loading = ref(false)
  const reconnecting = ref(false)
  const unavailable = ref(false)
  const active = computed(() => !!job.value && activeRun(job.value))
  // Stop immediately on a terminal event, even when the final result response is delayed or lost.
  watch(active, running => {
    if (running) return
    for (const row of rows.value) {
      if (row.status === 'running') row.elapsed_ms = undefined
    }
  })
  let stop: (() => void) | undefined
  let fallback: ReturnType<typeof setInterval> | undefined
  let delay: ReturnType<typeof setTimeout> | undefined
  let version = 0
  let fetching = false
  let dirty = false
  let lastEvent = 0
  let ratingVersion = 0
  const ratings = new Map<number, QualityRating>()
  const deleted = new Set<number>()
  const runningRows = new Map<number, QualityRunResult>()

  // A token-only event must not request a full batch or restart the per-card timers.
  function updateSummary(next: QualityJob) {
    const previous = job.value
    job.value = next
    if (!previous || !activeRun(next) || !next.progress?.length) return false
    const unchanged = previous.status === next.status && previous.finished === next.finished &&
      previous.running === next.running && previous.total === next.total &&
      previous.failed === next.failed && previous.skipped === next.skipped
    let matched = next.running == null || next.running === runningRows.size
    for (const sample of next.progress) {
      const row = runningRows.get(sample.id)
      if (row) mergeLive(row, sample)
      else matched = false
    }
    if (unchanged && matched) {
      reconnecting.value = unavailable.value = false
      return true
    }
    return false
  }

  function replaceResults(results: QualityResult[]) {
    const elapsedSampledAt = Date.now()
    rows.value = results.map(result => {
      if (result.artwork_deleted) deleted.add(result.id)
      if (deleted.has(result.id)) return withoutArtwork(result)
      const previous = runningRows.get(result.id)
      if (result.status === 'queued' && previous) return previous
      if (result.status !== 'running') {
        // Preserve partial text received before a cancellation or timeout without inventing usage.
        if (previous?.estimated_output_tokens && !result.estimated_output_tokens &&
            !result.output_tokens && result.status !== 'queued' && result.status !== 'skipped') {
          return { ...result, estimated_output_tokens: previous.estimated_output_tokens, ttft_ms: result.ttft_ms || previous.ttft_ms }
        }
        return result
      }
      const row = { ...result, elapsedSampledAt }
      if (!active.value) row.elapsed_ms = undefined
      // Progress may have arrived while this snapshot was in flight.
      if (previous) mergeLive(row, previous)
      return row
    })
    runningRows.clear()
    if (!active.value) return
    for (const row of rows.value) {
      if (row.status === 'running') runningRows.set(row.id, row)
    }
    for (const sample of job.value?.progress ?? []) {
      const row = runningRows.get(sample.id)
      if (row) mergeLive(row, sample)
    }
  }

  function disconnect() {
    stop?.()
    stop = undefined
    clearInterval(fallback)
    clearTimeout(delay)
    delay = undefined
  }
  function reset() {
    version++
    disconnect()
    fetching = dirty = false
    ratings.clear()
    deleted.clear()
    runningRows.clear()
    job.value = undefined
    rows.value = []
    loading.value = reconnecting.value = unavailable.value = false
  }
  onBeforeUnmount(reset)

  function showRating(id: number, rating: QualityRating) {
    const row = rows.value.find(item => item.id === id)
    if (!row || row.artwork_deleted) return
    row.rating = rating
    ratings.set(id, rating)
    ratingVersion++
  }

  // SEERCAT-CUSTOM(model-quality) Never let an older in-flight list response restore an artwork.
  function withoutArtwork(row: QualityResult): QualityResult {
    return { ...row, artwork_deleted: true, html: undefined, rating: 'unrated' }
  }
  function showDeleted(id: number) {
    const index = rows.value.findIndex(item => item.id === id)
    if (index < 0) return
    ratings.delete(id)
    deleted.add(id)
    rows.value[index] = withoutArtwork(rows.value[index])
  }

  // Coalesce progress from simultaneous accounts; never let a slow response replace a later snapshot.
  async function refresh() {
    const current = job.value
    if (!current) return
    if (fetching) {
      dirty = true
      return
    }
    fetching = true
    const v = version
    const edit = ratingVersion
    try {
      if (activeRun(current) && (lastEvent === 0 || Date.now() - lastEvent > 6000)) {
        // Fetch the summary before results so the terminal snapshot never retains queued rows.
        const summary = await api.get(current.id)
        if (v !== version) return
        if (job.value !== current || updateSummary(summary)) return
      }
      const results = await api.results(current.id)
      if (v !== version || (dirty && !active.value)) return
      if (edit !== ratingVersion) {
        for (const row of results) row.rating = ratings.get(row.id) ?? row.rating
      }
      replaceResults(results || [])
      reconnecting.value = unavailable.value = false
      if (!active.value && !dirty) disconnect()
    } catch {
      if (v !== version) return
      reconnecting.value = active.value
      unavailable.value = !active.value
      if (!active.value) disconnect()
    } finally {
      if (v === version) {
        fetching = loading.value = false
        if (dirty) {
          dirty = false
          void refresh()
        }
      }
    }
  }

  async function open(id: number, initial?: QualityJob) {
    reset()
    const v = version
    loading.value = true
    try {
      const snapshot = initial ?? await api.get(id)
      if (version !== v) return
      job.value = snapshot
      lastEvent = Date.now()
      if (activeRun(snapshot)) {
        stop = api.watch(id, next => {
          if (v !== version || next.id !== id || !active.value) return
          lastEvent = Date.now()
          if (updateSummary(next)) return
          if (!activeRun(next)) {
            clearTimeout(delay)
            void refresh()
          } else if (!delay) {
            delay = setTimeout(() => { delay = undefined; void refresh() }, 400)
          }
        }, () => {
          if (version !== v || !active.value) return
          lastEvent = 0
          void refresh()
        }, () => {
          if (v === version) lastEvent = Date.now()
        })
        fallback = setInterval(() => {
          if ((reconnecting.value || Date.now() - lastEvent > 6000) && !fetching) void refresh()
        }, 3000)
      }
      await refresh()
    } catch {
      if (version !== v) return
      loading.value = false
      unavailable.value = true
      disconnect()
    }
  }
  return { job, rows, open, loading, unavailable, reconnecting, active, refresh, showRating, showDeleted, reset }
}
