<!-- SEERCAT-CUSTOM(model-quality) · Only display labels and animations. Never load account details or raw-result endpoints. -->
<template>
  <section class="card min-w-0 overflow-hidden" :aria-label="title">
    <header class="flex flex-wrap items-center justify-between gap-2 p-3 sm:p-4">
      <div class="flex items-center gap-3">
        <div class="tabs" role="group" :aria-label="l.period">
          <button v-for="option in periods" :key="option" type="button" class="tab px-3 py-1.5 text-sm"
            :data-testid="'timeline-' + option" :aria-pressed="period === option" :class="{'tab-active': period === option}"
            @click="changePeriod(option)">{{ l[option] }}</button>
        </div>
        <span class="text-xs text-gray-500 dark:text-gray-400">{{ l.lastWeek }}</span>
      </div>
      <div v-if="!daily && hours.length > columnLimit" class="order-last flex w-full flex-wrap items-center gap-2 md:order-none md:ml-auto md:w-auto">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="hourOffset === 0"
          data-testid="timeline-newer" @click="showWindow(hourOffset - columnLimit)">
          <Icon name="chevronLeft" size="xs" />{{ l.newer }}
        </button>
        <select :value="hourOffset" :aria-label="l.chooseHour" class="input w-auto py-1.5 text-xs tabular-nums"
          @change="showWindow(Number(($event.target as HTMLSelectElement).value))">
          <option v-for="(time, i) in hours" :key="time" :value="i">{{ day(time) }} {{ clock(time) }}</option>
        </select>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="hourOffset + columnLimit >= hours.length"
          data-testid="timeline-older" @click="showWindow(hourOffset + columnLimit)">
          {{ l.older }}<Icon name="chevronRight" size="xs" />
        </button>
      </div>
      <button type="button" data-testid="timeline-now" class="btn btn-ghost btn-sm" @click="load()">
        <Icon name="refresh" size="sm" />{{ hourOffset ? l.now : l.refresh }}
      </button>
    </header>
    <div v-if="rows.length" ref="scroller" class="overflow-x-auto overscroll-x-contain border-t border-gray-100 dark:border-dark-700">
      <table class="w-full table-fixed border-separate border-spacing-0 text-center"
        :style="{ minWidth: (112 + columns.length * 106) + 'px' }" :aria-label="title">
        <colgroup><col class="w-24 sm:w-36 xl:w-44" /><col v-for="time in columns" :key="time" /></colgroup>
        <thead class="text-xs text-gray-500 dark:text-gray-400">
          <tr>
            <th scope="col" class="sticky left-0 z-10 border-r border-gray-100 bg-gray-50 px-3 py-3 text-left dark:border-dark-700 dark:bg-dark-900 sm:px-5">
              <span class="block text-sm font-semibold text-gray-800 dark:text-gray-100">{{ mode === 'account' ? l.account : l.groups }}</span>
              <span class="mt-1 block font-normal">{{ l.localTime }}</span>
            </th>
            <th v-for="(time, i) in columns" :key="time" scope="col" :title="new Date(time * 1000).toString()"
              class="py-3 font-normal tabular-nums"
              :class="time === currentColumn ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'bg-gray-50 dark:bg-dark-900'">
              <time :datetime="new Date(time * 1000).toISOString()">
                <span class="block text-base font-semibold" :class="{'text-gray-900 dark:text-gray-100': time !== currentColumn}">{{ daily ? day(time) : clock(time) }}</span>
                <span>{{ daily ? dayLabel(time, i) : day(time) }}</span>
              </time>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.id">
            <th scope="row" class="sticky left-0 z-10 border-r border-t border-gray-100 bg-white px-3 text-left text-sm font-semibold dark:border-dark-700 dark:bg-dark-800 sm:px-5">
              <span :title="row.name" class="line-clamp-3 break-words">{{ row.name }}</span>
            </th>
            <td v-for="cell in row.cells" :key="cell.time" class="border-t border-gray-100 px-1.5 pb-1 pt-3 align-top dark:border-dark-700">
              <div v-if="cell.count" class="relative mx-auto max-w-64">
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
                      <span v-if="cell.count > 1" class="absolute bottom-1 right-1 rounded-md bg-gray-900/75 px-1.5 text-xs tabular-nums text-white">
                        {{ cell.index + 1 }}/{{ cell.count }}
                      </span>
                    </button>
                  </template>
                  <Icon v-else name="refresh" size="sm" class="text-gray-400 motion-safe:animate-spin" :aria-label="l.loading" />
                </div>
                <div class="mx-auto mt-1 flex min-h-7 max-w-36 items-center text-xs tabular-nums text-gray-600 dark:text-gray-300"
                  :class="cell.count > 1 ? 'justify-between' : 'justify-center'">
                  <button v-if="cell.count > 1" type="button" :aria-label="l.previousWork" :title="l.previousWork" :disabled="pending(cell)"
                    class="rounded-lg p-1.5 hover:bg-gray-100 dark:hover:bg-dark-700" @click="step(cell, -1)">
                    <Icon name="chevronLeft" size="xs" />
                  </button>
                  <time v-if="cell.work" :datetime="cell.work.time" :title="artworkTime(cell)">{{ completionTime(cell.work.time) }}</time>
                  <button v-if="cell.count > 1" type="button" :aria-label="l.nextWork" :title="l.nextWork" :disabled="pending(cell)"
                    class="rounded-lg p-1.5 hover:bg-gray-100 dark:hover:bg-dark-700" @click="step(cell, 1)">
                    <Icon name="chevronRight" size="xs" />
                  </button>
                </div>
              </div>
              <div v-else class="mx-auto flex aspect-[3/2] max-w-64 items-center justify-center rounded-xl bg-gray-50/80 text-gray-300 dark:bg-dark-900/50 dark:text-dark-500">
                <span :aria-label="l.noWork">—</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else class="flex items-center justify-center gap-2 px-4 py-16 text-center text-sm text-gray-500 dark:text-gray-400" role="status">
      <template v-if="loading"><Icon name="refresh" size="sm" class="motion-safe:animate-spin" />{{ l.loading }}</template>
      <template v-else-if="failed">{{ l.error }} <button type="button" class="underline" @click="load(page, hourOffset)">{{ l.retry }}</button></template>
      <template v-else-if="items.length">{{ l.emptyHours }}</template>
      <template v-else>{{ mode === 'user' ? l.emptyTimeline : l.configureRows }}</template>
    </div>
    <footer v-if="pageCount > 1" class="flex items-center justify-center gap-4 border-t border-gray-100 p-4 text-sm dark:border-dark-700">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page === 1" @click="load(page - 1)">{{ l.previous }}</button>
      <span class="tabular-nums">{{ page }} / {{ pageCount }}</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page >= pageCount" @click="load(page + 1)">{{ l.next }}</button>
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
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { modelQualityAPI as api, type QualityTimelinePeriod, type QualityTimelineRow } from '@/api/admin/modelQuality'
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
// SEERCAT-CUSTOM(model-quality) Seven local calendar days or only the hours with artwork on this page.
const periods = ['day', 'hour'] as const
const period = ref<QualityTimelinePeriod>('day')
const daily = computed(() => period.value === 'day')
function changePeriod(next: QualityTimelinePeriod) {
  if (period.value === next) return
  period.value = next
  void load()
}
const columnLimit = 7
const hour = 3600
function endOfHour(d: Date) {
  return Math.floor(d.getTime() / 1000) - d.getMinutes() * 60 - d.getSeconds() + hour
}
const before = ref(localDay(new Date()))
const items = shallowRef<QualityTimelineRow[]>([])
const hourOffset = ref(0)
// Share columns across all visible rows. An hour disappears only if every row is empty.
const hours = computed(() => {
  if (daily.value) return []
  const active = new Set<number>()
  for (const row of items.value) {
    for (const slot of row.slots || []) {
      if (slot.count > 0) active.add(slot.hour)
    }
  }
  return [...active].sort((a, b) => b - a)
})
// Construct each midnight separately so a DST transition doesn't move the column by an hour.
function localDay(date: Date, offset = 0) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + offset).getTime() / 1000
}
const columns = computed(() => {
  if (!daily.value) return hours.value.slice(hourOffset.value, hourOffset.value + columnLimit)
  const date = new Date(before.value * 1000)
  return Array.from({ length: columnLimit }, (_, i) => localDay(date, -i))
})
const currentColumn = computed(() => daily.value ? before.value : before.value - hour)
function dayLabel(time: number, i: number) {
  if (i === 0) return l.value.today
  if (i === 1) return l.value.yesterday
  return l.value.weekdays[new Date(time * 1000).getDay()]
}
const pad = (n: number) => String(n).padStart(2, '0')
function day(seconds: number) {
  const d = new Date(seconds * 1000)
  return pad(d.getMonth() + 1) + '/' + pad(d.getDate())
}
function clock(seconds: number) {
  const d = new Date(seconds * 1000)
  return pad(d.getHours()) + ':' + pad(d.getMinutes())
}
function completionTime(value: string) {
  const ms = Date.parse(value)
  return Number.isFinite(ms) ? clock(ms / 1000) : '—'
}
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
    void api.preview(cell.row, cell.time, index, props.mode, period.value).then(work => {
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
// Switching between populated hours reuses counts and only loads visible artwork.
function showWindow(offset: number) {
  generation++
  // Removing the last artwork can also remove the last page of hours.
  hourOffset.value = hours.value.length > columnLimit && offset > 0 && offset < hours.value.length ? offset : 0
  if (scroller.value) scroller.value.scrollLeft = 0
  rows.value = columns.value.length ? items.value.map(row => ({
    id: row.row_id, name: row.display_name,
    cells: columns.value.map(time => ({
      row: row.row_id, name: row.display_name, time,
      count: row.slots?.find(slot => slot.hour === time)?.count || 0,
      index: 0, failed: false
    }))
  })) : []
  queue = rows.value.flatMap(row => row.cells.filter(cell => cell.count > 0))
  pump()
}
async function load(nextPage = page.value, offset = 0) {
  const current = ++generation
  expanded.value = undefined
  removing.value = false
  before.value = daily.value ? localDay(new Date()) : endOfHour(new Date())
  page.value = nextPage
  hourOffset.value = offset
  loading.value = true
  failed.value = false
  items.value = []
  rows.value = []
  queue = []
  try {
    const result = await api.timeline(before.value, page.value, props.mode, period.value)
    if (current !== generation) return
    total.value = result.total
    if (page.value > pageCount.value) return void load(pageCount.value)
    items.value = (result.items || []).slice(0, 4)
    loading.value = false
    showWindow(offset)
  } catch {
    if (current === generation) {
      failed.value = true
      loading.value = false
    }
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
    if (current === generation) void load(page.value, hourOffset.value)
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
  void load(1)
}, { flush: 'sync' })
onMounted(() => {
  window.addEventListener('keydown', keydown)
  void load()
})
onBeforeUnmount(() => {
  generation++
  queue = []
  window.removeEventListener('keydown', keydown)
})
</script>
