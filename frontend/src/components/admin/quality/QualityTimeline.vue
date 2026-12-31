<!-- SEERCAT-CUSTOM(model-quality) · Only display labels and animations. Never load account details or raw-result endpoints. -->
<template>
  <section class="card min-w-0 overflow-hidden" :aria-label="title">
    <header class="flex flex-wrap items-center justify-between gap-3 p-3 sm:p-4">
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="before >= latest"
          data-testid="timeline-newer" @click="load(before + windowSeconds)">
          <Icon name="chevronLeft" size="xs" />{{ l.newer }}
        </button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="before <= earliest + windowSeconds"
          data-testid="timeline-older" @click="load(before - windowSeconds)">
          {{ l.older }}<Icon name="chevronRight" size="xs" />
        </button>
        <button type="button" data-testid="timeline-now" class="btn btn-ghost btn-sm" @click="load(currentEnd())">
          <Icon name="refresh" size="sm" />{{ l.now }}
        </button>
      </div>
      <form class="flex min-w-0 flex-1 flex-wrap items-center justify-end gap-2 sm:flex-none" @submit.prevent="jump">
        <input v-model="target" :aria-label="l.chooseHour" :title="l.chooseHour" type="datetime-local"
          class="input min-w-0 flex-1 px-2 py-1.5 text-xs tabular-nums [color-scheme:light] dark:[color-scheme:dark] sm:flex-none sm:w-auto"
          :min="inputTime(earliest)" :max="inputTime(latest - hour)" step="3600" required />
        <button class="btn btn-secondary btn-sm" type="submit">{{ l.go }}</button>
      </form>
    </header>
    <div ref="scroller" class="overflow-x-auto overscroll-x-contain border-t border-gray-100 dark:border-dark-700">
      <table class="w-full min-w-[700px] table-fixed border-separate border-spacing-0 text-center" :aria-label="title">
        <colgroup><col class="w-28 sm:w-36 xl:w-44" /><col v-for="time in hours" :key="time" /></colgroup>
        <thead class="text-xs text-gray-500 dark:text-gray-400">
          <tr>
            <th scope="col" class="sticky left-0 z-10 border-r border-gray-100 bg-gray-50 px-3 py-3 text-left dark:border-dark-700 dark:bg-dark-900 sm:px-5">
              <span class="block text-sm font-semibold text-gray-800 dark:text-gray-100">{{ mode === 'account' ? l.account : l.groups }}</span>
              <span class="mt-1 block font-normal">{{ l.localTime }}</span>
            </th>
            <th v-for="time in hours" :key="time" scope="col" :title="new Date(time * 1000).toString()"
              class="py-3 font-normal tabular-nums"
              :class="time === latest - hour ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'bg-gray-50 dark:bg-dark-900'">
              <time :datetime="new Date(time * 1000).toISOString()">
                <span class="block text-base font-semibold" :class="{'text-gray-900 dark:text-gray-100': time !== latest - hour}">{{ clock(time) }}</span>
                <span>{{ day(time) }}</span>
              </time>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.id">
            <th scope="row" class="sticky left-0 z-10 border-r border-t border-gray-100 bg-white px-3 text-left text-sm font-semibold dark:border-dark-700 dark:bg-dark-800 sm:px-5">
              <span :title="row.name" class="line-clamp-3 break-words">{{ row.name }}</span>
            </th>
            <td v-for="cell in row.cells" :key="cell.time" class="border-t border-gray-100 p-2 dark:border-dark-700 sm:p-3">
              <div v-if="cell.count" class="relative">
                <div class="relative flex aspect-[3/2] items-center justify-center overflow-hidden rounded-xl border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-900">
                  <button v-if="cell.failed" class="btn btn-ghost btn-sm" type="button" @click="request(cell, cell.index)">
                    <Icon name="refresh" size="sm" />{{ l.retry }}
                  </button>
                  <template v-else-if="cell.work && expanded !== cell">
                    <QualityPreview :key="cell.index" mode="thumbnail" :html="cell.work.html" />
                    <button type="button" data-testid="timeline-enlarge"
                      class="group absolute inset-0 flex cursor-zoom-in justify-end rounded-xl p-2 outline-offset-[-3px] hover:ring-2 hover:ring-inset hover:ring-primary-500 focus-visible:outline-primary-500"
                      :aria-label="l.enlarge + ' · ' + row.name + ' · ' + artworkTime(cell)" :title="artworkTime(cell)" @click="expanded = cell">
                      <span class="h-fit rounded-lg bg-gray-900/75 p-1.5 text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
                        <Icon name="eye" size="sm" />
                      </span>
                    </button>
                  </template>
                  <Icon v-else name="refresh" size="sm" class="text-gray-400 motion-safe:animate-spin" :aria-label="l.loading" />
                </div>
                <div v-if="cell.count > 1" class="mx-auto mt-1 flex max-w-36 items-center justify-between text-xs tabular-nums text-gray-600 dark:text-gray-300">
                  <button type="button" :aria-label="l.previousWork" :title="l.previousWork" :disabled="pending(cell)"
                    class="rounded-lg p-2 hover:bg-gray-100 dark:hover:bg-dark-700" @click="step(cell, -1)">
                    <Icon name="chevronLeft" size="xs" />
                  </button>
                  <span>{{ cell.index + 1 }} / {{ cell.count }}</span>
                  <button type="button" :aria-label="l.nextWork" :title="l.nextWork" :disabled="pending(cell)"
                    class="rounded-lg p-2 hover:bg-gray-100 dark:hover:bg-dark-700" @click="step(cell, 1)">
                    <Icon name="chevronRight" size="xs" />
                  </button>
                </div>
              </div>
              <div v-else class="flex aspect-[3/2] items-center justify-center rounded-xl bg-gray-50/80 text-gray-300 dark:bg-dark-900/50 dark:text-dark-500">
                <span :aria-label="l.noWork">—</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!rows.length" class="flex items-center justify-center gap-2 px-4 py-16 text-center text-sm text-gray-500 dark:text-gray-400" role="status">
      <template v-if="loading"><Icon name="refresh" size="sm" class="motion-safe:animate-spin" />{{ l.loading }}</template>
      <template v-else-if="failed">{{ l.error }} <button type="button" class="underline" @click="load(before, page)">{{ l.retry }}</button></template>
      <template v-else>{{ mode === 'user' ? l.emptyTimeline : l.configureRows }}</template>
    </div>
    <footer v-if="pageCount > 1" class="flex items-center justify-center gap-4 border-t border-gray-100 p-4 text-sm dark:border-dark-700">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page === 1" @click="load(before, page - 1)">{{ l.previous }}</button>
      <span class="tabular-nums">{{ page }} / {{ pageCount }}</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page >= pageCount" @click="load(before, page + 1)">{{ l.next }}</button>
    </footer>
    <BaseDialog :show="!!expanded" :title="expanded?.name || ''" width="wide" @close="expanded = undefined; removing = false">
      <template v-if="expanded">
        <div class="flex h-[min(52vh,540px)] items-center justify-center overflow-hidden rounded-xl border border-gray-100 dark:border-dark-700">
          <button v-if="expanded.failed" class="btn btn-secondary btn-sm" type="button" @click="request(expanded, expanded.index)">
            <Icon name="refresh" size="sm" />{{ l.retry }}
          </button>
          <QualityPreview v-else-if="expanded.work" :key="expanded.index" mode="timeline" :html="expanded.work.html" />
          <Icon v-else name="refresh" class="motion-safe:animate-spin" :aria-label="l.loading" />
        </div>
        <div class="mt-4 flex flex-wrap items-center justify-between gap-2 text-sm tabular-nums">
          <time class="text-gray-600 dark:text-gray-300">{{ artworkTime(expanded) }}</time>
          <button v-if="mode !== 'user' && expanded.work?.result_id" type="button" class="text-xs font-medium text-red-600 hover:underline dark:text-red-300"
            @click="removing = true; removeFailed = false">{{ l.removeWork }}</button>
          <div v-if="expanded.count > 1" class="flex items-center gap-3">
            <button type="button" :aria-label="l.previousWork" :title="l.previousWork" :disabled="pending(expanded)"
              class="btn btn-secondary btn-sm" @click="step(expanded, -1)"><Icon name="chevronLeft" size="sm" /></button>
            <span aria-live="polite">{{ expanded.index + 1 }} / {{ expanded.count }}</span>
            <button type="button" :aria-label="l.nextWork" :title="l.nextWork" :disabled="pending(expanded)"
              class="btn btn-secondary btn-sm" @click="step(expanded, 1)"><Icon name="chevronRight" size="sm" /></button>
          </div>
        </div>
      </template>
    </BaseDialog>
    <BaseDialog v-if="mode !== 'user'" :show="removing" :title="l.removeWork" width="narrow" :z-index="65" @close="removing = false">
      <p class="text-sm leading-relaxed">{{ l.removeNote }}</p>
      <p v-if="removeFailed" role="alert" class="mt-2 text-sm text-red-600 dark:text-red-300">{{ l.actionError }}</p>
      <template #footer>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="saving" @click="removing = false">{{ l.close }}</button>
        <button type="button" class="btn btn-danger btn-sm" :disabled="saving" @click="hideArtwork">{{ l.confirmRemove }}</button>
      </template>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { modelQualityAPI as api } from '@/api/admin/modelQuality'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import QualityPreview from './QualityPreview.vue'
import { useQualityLabels } from './qualityLabels'

const props = defineProps<{ mode: 'group' | 'account' | 'user' }>()
type Cell = {
  row: number
  name: string
  time: number
  count: number
  index: number
  failed: boolean
  work?: { html: string; time: string; result_id?: number }
}

const l = useQualityLabels()
const title = computed(() => props.mode === 'account' ? l.value.accounts : l.value.timeline)
const hour = 3600
const windowSeconds = 4 * hour
function endOfHour(d: Date) {
  return Math.floor(d.getTime() / 1000) - d.getMinutes() * 60 - d.getSeconds() + hour
}
const currentEnd = () => endOfHour(new Date())
const latest = ref(currentEnd())
const earliest = computed(() => latest.value - hour - 7 * 24 * hour)
const before = ref(latest.value)
const hours = computed(() => Array.from({ length: 4 }, (_, i) => before.value - (i + 1) * hour))
const pad = (n: number) => String(n).padStart(2, '0')
function inputTime(seconds: number) {
  const d = new Date(seconds * 1000)
  return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) + 'T' + pad(d.getHours()) + ':' + pad(d.getMinutes())
}
const day = (seconds: number) => inputTime(seconds).slice(5, 10).replace('-', '/')
const clock = (seconds: number) => inputTime(seconds).slice(-5)
const target = ref(inputTime(latest.value - hour))
const page = ref(1)
const total = ref(0)
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / 4)))
const loading = ref(false)
const failed = ref(false)
const rows = ref<{id: number; name: string; cells: Cell[]}[]>([])
const scroller = ref<HTMLDivElement>()
const expanded = ref<Cell>()
const removing = ref(false)
const saving = ref(false)
const removeFailed = ref(false)
let generation = 0
let queue: Cell[] = []
let inflight = 0

function jump() {
  const time = Date.parse(target.value)
  if (Number.isFinite(time)) void load(endOfHour(new Date(time)))
}
function artworkTime(cell: Cell) {
  const time = Date.parse(cell.work?.time || '')
  return Number.isFinite(time) ? new Date(time).toLocaleString() : day(cell.time) + ' ' + clock(cell.time)
}
const pending = (cell: Cell) => !cell.failed && !cell.work
function request(cell: Cell, index: number) {
  cell.index = index
  cell.work = undefined
  cell.failed = false
  queue.unshift(cell)
  pump()
}
function step(cell: Cell, delta: number) {
  if (pending(cell) || cell.count < 2) return
  request(cell, (cell.index + delta + cell.count) % cell.count)
}

// Each visible cell owns at most one animation. Load only nonempty cells, at most three at once.
// Changing the time window invalidates the old queue and all late responses.
function pump() {
  while (inflight < 3 && queue.length) {
    const cell = queue.shift()!
    const current = generation
    const index = cell.index
    inflight++
    void api.preview(cell.row, cell.time, index, props.mode).then(work => {
      if (current !== generation || index !== cell.index) return
      if (work?.html) cell.work = work
      else cell.failed = true
    }).catch(() => {
      if (current === generation && index === cell.index) cell.failed = true
    }).finally(() => {
      inflight--
      pump()
    })
  }
}
// Moving horizontally should keep the same rows in view.
async function load(end: number, nextPage = page.value) {
  const current = ++generation
  expanded.value = undefined
  removing.value = false
  latest.value = currentEnd()
  before.value = Math.min(latest.value, Math.max(end, earliest.value + windowSeconds))
  target.value = inputTime(before.value - hour)
  page.value = nextPage
  loading.value = true
  failed.value = false
  rows.value = []
  queue = []
  if (scroller.value) scroller.value.scrollLeft = 0
  try {
    const result = await api.timeline(before.value, page.value, props.mode)
    if (current !== generation) return
    total.value = result.total
    if (page.value > pageCount.value) return void load(end, pageCount.value)
    rows.value = (result.items || []).slice(0, 4).map(row => ({
      id: row.row_id, name: row.display_name,
      cells: hours.value.map(time => ({
        row: row.row_id, name: row.display_name, time,
        count: row.slots?.find(slot => slot.hour === time)?.count || 0,
        index: 0, failed: false
      }))
    }))
    queue = rows.value.flatMap(row => row.cells.filter(cell => cell.count > 0))
    pump()
  } catch {
    if (current === generation) failed.value = true
  } finally {
    if (current === generation) loading.value = false
  }
}
async function hideArtwork() {
  const id = expanded.value?.work?.result_id
  if (props.mode === 'user' || saving.value || !removing.value || !id) return
  const current = generation
  saving.value = true
  removeFailed.value = false
  try {
    await api.hideArtwork(id)
    if (current === generation) void load(before.value, page.value)
  } catch {
    if (current === generation) removeFailed.value = true
  } finally {
    saving.value = false
  }
}
function keydown(event: KeyboardEvent) {
  if (!expanded.value || removing.value || event.altKey || event.ctrlKey || event.metaKey) return
  if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
    event.preventDefault()
    step(expanded.value, event.key === 'ArrowLeft' ? -1 : 1)
  }
}
watch(() => props.mode, () => {
  total.value = 0
  void load(currentEnd(), 1)
}, { flush: 'sync' })
onMounted(() => {
  window.addEventListener('keydown', keydown)
  void load(latest.value)
})
onBeforeUnmount(() => {
  generation++
  queue = []
  window.removeEventListener('keydown', keydown)
})
</script>
