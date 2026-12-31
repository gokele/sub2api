<!-- SEERCAT-CUSTOM(model-quality) · Bounded detail fetching, manual review and isolated source access. -->
<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap gap-1.5">
        <button v-for="key in filters" :key="key" type="button"
          class="inline-flex items-center gap-2 rounded-lg px-3 py-2 text-xs font-medium"
          :class="filter === key ? 'bg-primary-700 text-white dark:bg-primary-600' : 'bg-white text-gray-600 shadow-sm hover:bg-primary-50 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700'"
          :aria-pressed="filter === key" @click="filter = key; page = 1">
          {{ l[key] }}<span class="tabular-nums opacity-80">{{ counts[key] || 0 }}</span>
        </button>
      </div>
      <div class="flex gap-1">
        <button v-if="compare.length" type="button" class="btn btn-ghost btn-sm" @click="compare = []">{{ l.clear }}</button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="compare.length !== 2" @click="zoom = [...compare]">
          <Icon name="swap" size="sm" />{{ l.compare }} · {{ compare.length }}/2
        </button>
      </div>
    </div>
    <div v-if="visible.length" class="grid min-w-0 gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="row in visible" :id="'quality-result-' + row.id" :key="row.id" class="flex min-w-0 flex-col rounded-2xl"
        :class="{'ring-2 ring-primary-500 ring-offset-2 dark:ring-offset-dark-950': compare.includes(row.id) || selectedID === row.id}">
        <QualityResultPanel class="h-full" :row="row" v-bind="panelProps(row)" v-on="actions(row)" />
      </div>
    </div>
    <p v-else class="card p-8 text-center text-sm text-gray-500 dark:text-gray-400">{{ l.noData }}</p>
    <div v-if="pageCount > 1" class="flex items-center justify-center gap-4 text-sm">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="changePage(page - 1)">{{ l.previous }}</button>
      <span class="tabular-nums">{{ page }} / {{ pageCount }}</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pageCount" @click="changePage(page + 1)">{{ l.next }}</button>
    </div>
    <BaseDialog :show="!!zoom.length" :title="zoom.length > 1 ? l.compare : l.previews" :width="zoom.length > 1 ? 'full' : 'wide'"
      :close-on-escape="!removal" @close="zoom = []">
      <div class="grid gap-4" :class="{ 'md:grid-cols-2': zoom.length > 1 }">
        <QualityResultPanel v-for="row in enlarged" :key="row.id" :row="row" large v-bind="panelProps(row)" v-on="actions(row)" />
      </div>
    </BaseDialog>
    <BaseDialog :show="!!source" :title="l.source + ' · ' + (source?.account_name || '')" width="wide" :z-index="65" @close="source = undefined">
      <p class="mb-3 text-xs text-amber-700 dark:text-amber-300">{{ l.textOnly }}</p>
      <pre class="max-h-[55vh] overflow-auto whitespace-pre-wrap break-all rounded-xl bg-gray-950 p-4 text-xs leading-relaxed text-gray-100">{{ source && documents.get(source.id) }}</pre>
      <template #footer>
        <button type="button" class="btn btn-secondary btn-sm" @click="download = source"><Icon name="download" size="sm" />{{ l.download }}</button>
      </template>
    </BaseDialog>
    <BaseDialog :show="!!download" :title="l.download" width="narrow" :z-index="70" @close="download = undefined">
      <p class="text-sm leading-relaxed">{{ l.warning }}</p>
      <template #footer>
        <button type="button" class="btn btn-secondary btn-sm" @click="download = undefined">{{ l.close }}</button>
        <button type="button" class="btn btn-primary btn-sm" @click="saveHTML">{{ l.download }}</button>
      </template>
    </BaseDialog>
    <BaseDialog :show="!!pause" :title="l.pauseTitle" width="narrow" :z-index="65" @close="pause = undefined">
      <p class="break-all font-semibold">{{ pause?.account_name }} · #{{ pause?.account_id }}</p>
      <p class="mt-2 text-sm leading-relaxed">{{ l.pauseInfo }}</p>
      <template #footer>
        <button type="button" class="btn btn-secondary btn-sm" @click="pause = undefined">{{ l.close }}</button>
        <button type="button" class="btn btn-danger btn-sm" :disabled="pausing" @click="pauseAccount">{{ l.pause }}</button>
      </template>
    </BaseDialog>
    <BaseDialog :show="!!removal" :title="l.deleteArtwork" width="narrow" :z-index="70"
      :show-close-button="!deleting" :close-on-escape="!deleting" @close="!deleting && (removal = undefined)">
      <p class="break-all font-semibold">{{ removal?.account_name }} · #{{ removal?.account_id }} · {{ l.repeatLabel }} {{ removal?.attempt }}</p>
      <p class="mt-1 break-all font-mono text-xs text-gray-500 dark:text-gray-400">{{ removal?.upstream_model || removal?.model }}</p>
      <p class="mt-3 text-sm leading-relaxed">{{ l.deleteNote }}</p>
      <template #footer>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="deleting" @click="removal = undefined">{{ l.close }}</button>
        <button type="button" class="btn btn-danger btn-sm" :disabled="deleting" @click="deleteArtwork">{{ l.confirmDelete }}</button>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowReactive, watch } from 'vue'
import { adminAPI } from '@/api/admin'
import { modelQualityAPI as api, type QualityRating, type QualityResult } from '@/api/admin/modelQuality'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { saveAs } from 'file-saver'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import QualityResultPanel from './QualityResultPanel.vue'
import { useQualityLabels } from './qualityLabels'

const props = defineProps<{ rows: QualityResult[]; selectedID?: number; busy: boolean }>()
const emit = defineEmits<{ retest: [row: QualityResult]; rated: [id: number, rating: QualityRating]; deleted: [id: number] }>()
const l = useQualityLabels()
const app = useAppStore()
const perPage = 9
const page = ref(1)
const categories = ['all', 'unrated', 'excellent', 'normal', 'suspect', 'failed', 'skipped', 'queued', 'running', 'cancelled', 'deleted'] as const
type Category = typeof categories[number]
const filter = ref<Category>('all')
const category = (r: QualityResult) => r.artwork_deleted ? 'deleted' : r.status === 'completed' ? r.rating || 'unrated' : r.status
const counts = computed(() => {
  const values: Partial<Record<Category, number>> = { all: props.rows.length }
  for (const row of props.rows) {
    const key = category(row)
    values[key] = (values[key] ?? 0) + 1
  }
  return values
})
const filters = computed(() => categories.filter(key => key === 'all' || key === filter.value || counts.value[key]))
const filtered = computed(() => filter.value === 'all' ? props.rows : props.rows.filter(row => category(row) === filter.value))
const pageCount = computed(() => Math.max(1, Math.ceil(filtered.value.length / perPage)))
watch(pageCount, max => { page.value = Math.min(page.value, max) })
const visible = computed(() => filtered.value.slice((page.value - 1) * perPage, page.value * perPage))
async function changePage(next: number) {
  page.value = next
  await nextTick()
  if (visible.value.length) document.getElementById('quality-result-' + visible.value[0].id)?.scrollIntoView?.({ block: 'nearest' })
}
const selectedIndex = computed(() => props.rows.findIndex(r => r.id === props.selectedID))
watch([selectedIndex, () => props.selectedID], ([index]) => {
  if (index < 0) return
  filter.value = 'all'
  page.value = Math.floor(index / perPage) + 1
  void nextTick(() => document.getElementById('quality-result-' + props.selectedID)?.scrollIntoView?.({ block: 'center' }))
}, { immediate: true })

const compare = ref<number[]>([])
const zoom = ref<number[]>([])
const source = ref<QualityResult>()
const download = ref<QualityResult>()
const removal = ref<QualityResult>()
const deleting = ref(false)
const pause = ref<QualityResult>()
const pausing = ref(false)
const paused = ref(new Set<number>())
const updating = ref(new Set<number>())
const enlarged = computed(() => zoom.value.map(id => props.rows.find(r => r.id === id)).filter((row): row is QualityResult => !!row))

// Do not transfer an entire batch of HTML into the browser. Limit concurrent requests and
// release payloads when their cards leave the page (except the two comparison selections).
const documents = shallowReactive(new Map<number, string | null>())
const inflight = new Set<number>()
// SEERCAT-CUSTOM(model-quality) A deletion must close open documents and evict cached HTML.
const deleted = computed(() => new Set(props.rows.filter(row => row.artwork_deleted).map(row => row.id)))
watch(deleted, ids => {
  if (!ids.size) return
  compare.value = compare.value.filter(id => !ids.has(id))
  zoom.value = zoom.value.filter(id => !ids.has(id))
  if (source.value && ids.has(source.value.id)) source.value = undefined
  if (download.value && ids.has(download.value.id)) download.value = undefined
  if (removal.value && ids.has(removal.value.id)) removal.value = undefined
})
const wanted = computed(() => new Set([
  ...visible.value.filter(row => row.status === 'completed').map(row => row.id),
  ...compare.value, ...zoom.value, ...(source.value ? [source.value.id] : []), ...(download.value ? [download.value.id] : [])
].filter(id => !deleted.value.has(id))))
let disposed = false
onBeforeUnmount(() => { disposed = true })
function loadVisible() {
  if (disposed) return
  for (const id of documents.keys()) if (!wanted.value.has(id)) documents.delete(id)
  for (const id of wanted.value) {
    if (inflight.size >= 3) return
    if (documents.has(id) || inflight.has(id)) continue
    inflight.add(id)
    void api.detail(id).then(item => {
      if (disposed || !wanted.value.has(id)) return
      if (item.artwork_deleted) {
        documents.set(id, null)
        emit('deleted', id)
        return
      }
      documents.set(id, item.html || '')
    }).catch(() => {
      if (!disposed && wanted.value.has(id)) documents.set(id, null)
    }).finally(() => {
      inflight.delete(id)
      loadVisible()
    })
  }
}
watch(wanted, loadVisible, { immediate: true })

function panelProps(row: QualityResult) {
  return { html: documents.get(row.id), selected: compare.value.includes(row.id), comparisonFull: compare.value.length >= 2,
    paused: paused.value.has(row.account_id), ratingPending: updating.value.has(row.id), busy: props.busy }
}
function actions(row: QualityResult) {
  return {
    retry() { documents.delete(row.id); loadVisible() },
    toggle() {
      if (compare.value.includes(row.id)) compare.value = compare.value.filter(n => n !== row.id)
      else if (compare.value.length < 2) compare.value.push(row.id)
    },
    zoom() { zoom.value = [row.id] },
    source() { source.value = row },
    download() { download.value = row },
    deleteArtwork() { if (!deleting.value) removal.value = row },
    pause() { pause.value = row },
    retest() { zoom.value = []; emit('retest', row) },
    async rate(rating: QualityRating) {
      if (updating.value.has(row.id)) return
      updating.value.add(row.id)
      try {
        await api.rate(row.id, rating)
        emit('rated', row.id, rating)
        app.showSuccess(l.value.ratingSaved)
      } catch (error) {
        app.showError(extractApiErrorMessage(error, l.value.actionError))
      } finally {
        updating.value.delete(row.id)
      }
    }
  }
}
async function deleteArtwork() {
  const id = removal.value?.id
  if (!id || deleting.value || deleted.value.has(id) || updating.value.has(id)) return
  deleting.value = true
  try {
    await api.deleteArtwork(id)
    emit('deleted', id)
    removal.value = undefined
    app.showSuccess(l.value.artworkDeleted)
  } catch (error) {
    app.showError(extractApiErrorMessage(error, l.value.actionError))
  } finally {
    deleting.value = false
  }
}
async function pauseAccount() {
  const id = pause.value?.account_id
  if (!id || pausing.value) return
  pausing.value = true
  try {
    await adminAPI.accounts.setSchedulable(id, false)
    paused.value.add(id)
    app.showSuccess(l.value.paused)
    if (pause.value?.account_id === id) pause.value = undefined
  } catch (error) {
    app.showError(extractApiErrorMessage(error, l.value.actionError))
  } finally {
    pausing.value = false
  }
}
function saveHTML() {
  const row = download.value
  const code = row && documents.get(row.id)
  if (!row || !code) return
  saveAs(new Blob([code], { type: 'application/octet-stream' }), 'pelican-' + row.account_id + '-' + row.id + '.html')
  download.value = undefined
}
</script>
