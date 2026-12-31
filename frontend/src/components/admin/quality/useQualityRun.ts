// SEERCAT-CUSTOM(model-quality) · One active subscription per view, with polling for interrupted streams.
import { computed, onBeforeUnmount, ref } from 'vue'
import { modelQualityAPI as api, type QualityJob, type QualityResult, type QualityRating } from '@/api/admin/modelQuality'

export const activeRun = (job: QualityJob) => job.status === 'running' || job.status === 'queued'

export function useQualityRun() {
  const job = ref<QualityJob>()
  const rows = ref<QualityResult[]>([])
  const loading = ref(false)
  const reconnecting = ref(false)
  const unavailable = ref(false)
  const active = computed(() => !!job.value && activeRun(job.value))
  let stop: (() => void) | undefined
  let fallback: ReturnType<typeof setInterval> | undefined
  let delay: ReturnType<typeof setTimeout> | undefined
  let version = 0
  let fetching = false
  let dirty = false
  let lastEvent = 0
  let ratingVersion = 0
  const ratings = new Map<number, QualityRating>()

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
    job.value = undefined
    rows.value = []
    loading.value = reconnecting.value = unavailable.value = false
  }
  onBeforeUnmount(reset)

  function showRating(id: number, rating: QualityRating) {
    const row = rows.value.find(item => item.id === id)
    if (!row) return
    row.rating = rating
    ratings.set(id, rating)
    ratingVersion++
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
        if (job.value === current) job.value = summary
      }
      const results = await api.results(current.id)
      if (v !== version) return
      if (edit !== ratingVersion) {
        for (const row of results) row.rating = ratings.get(row.id) ?? row.rating
      }
      rows.value = results || []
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
          if (v !== version || next.id !== id) return
          lastEvent = Date.now()
          job.value = next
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
  return { job, rows, open, loading, unavailable, reconnecting, active, refresh, showRating, reset }
}
