<!-- SEERCAT-CUSTOM(model-quality) · The same metadata and controls accompany enlarged and paired previews. -->
<template>
  <article class="flex min-w-0 flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-card dark:border-dark-700 dark:bg-dark-800">
    <div class="flex items-start justify-between gap-2 p-4">
      <div class="min-w-0">
        <p class="truncate text-sm font-semibold" :title="row.account_name">{{ row.account_name || '#' + row.account_id }}</p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">#{{ row.account_id }} · {{ l.repeatLabel }} {{ row.attempt }}</p>
      </div>
      <span class="badge shrink-0" :class="badge">{{ l[hasArtwork ? (row.rating || 'unrated') : row.status] }}</span>
    </div>
    <div class="relative flex items-center justify-center overflow-hidden border-y border-gray-100 bg-gray-50 dark:border-dark-700 dark:bg-dark-900"
      :class="large ? 'h-[42vh] min-h-[240px]' : row.error === 'timeout' ? 'min-h-[12rem]' : 'aspect-[16/10] min-h-[9rem]'">
      <span v-if="row.artwork_deleted" class="text-sm text-gray-500 dark:text-gray-400">{{ l.artworkDeleted }}</span>
      <template v-else-if="completed">
        <QualityPreview v-if="html" :html="html" />
        <button v-else-if="html === null" type="button" class="btn btn-secondary btn-sm" @click="emit('retry')">
          <Icon name="refresh" size="sm" />{{ l.retry }}
        </button>
        <span v-else class="text-xs text-gray-500 dark:text-gray-400">{{ html === '' ? l.noSource : l.loading }}</span>
      </template>
      <div v-else class="flex flex-col items-center gap-1.5 p-3 text-center text-sm text-gray-500 dark:text-dark-300">
        <Icon :name="row.status === 'running' ? 'refresh' : row.status === 'queued' ? 'clock' : 'exclamationCircle'" size="xl"
          :class="{'animate-spin motion-reduce:animate-none text-primary-600': row.status === 'running'}" />
        <div v-if="elapsed" class="flex items-baseline gap-2 font-medium text-primary-700 dark:text-primary-300">
          {{ l.running }}
          <span role="timer" :aria-label="l.totalTime" class="text-xl font-semibold tabular-nums">{{ elapsed }}</span>
        </div>
        <span v-else>{{ reason }}</span>
        <p v-if="hasOutputMetric" data-testid="quality-received" class="flex flex-wrap items-baseline justify-center gap-x-1.5 text-xs"
          :title="estimated ? l.estimateHint : undefined">
          {{ l.receivedTokens }}
          <strong class="text-sm font-semibold tabular-nums text-gray-800 dark:text-gray-100">{{ outputCount }}</strong>
          <span v-if="outputCount !== '—'">Tokens</span>
        </p>
        <p v-if="row.error === 'timeout'" class="text-xs leading-relaxed">{{ receivedText ? l.timeoutAfterText : l.timeoutNoText }}</p>
        <p v-if="elapsed || row.error === 'timeout'" class="text-xs">{{ l.timeLimit }}</p>
      </div>
      <button v-if="hasArtwork && html && !large" type="button" class="absolute left-2 top-2 flex items-center gap-1.5 rounded-lg border px-2 py-1.5 text-xs font-medium shadow-sm transition-colors"
        :class="selected ? 'border-primary-600 bg-primary-700 text-white' : 'border-gray-200 bg-white/95 text-gray-700 hover:bg-primary-50 disabled:opacity-60 dark:border-dark-600 dark:bg-dark-900/90 dark:text-gray-200'"
        :aria-pressed="selected" :disabled="!selected && comparisonFull" @click="emit('toggle')">
        <Icon :name="selected ? 'check' : 'plus'" size="xs" />{{ selected ? l.removeCompare : l.selectCompare }}
      </button>
    </div>

    <div class="flex flex-1 flex-col gap-3 p-4 text-xs">
      <div class="space-y-1 text-gray-500 dark:text-gray-400">
        <p class="flex items-baseline justify-between gap-2"><span class="shrink-0">{{ l.sent }}</span><span class="break-all text-right font-mono text-gray-800 dark:text-gray-100">{{ row.upstream_model || row.model }}</span></p>
        <p class="flex items-baseline justify-between gap-2"><span class="shrink-0">{{ l.received }}</span><span class="break-all text-right font-mono"
          :class="row.response_model && row.response_model !== (row.upstream_model || row.model) ? 'text-amber-700 dark:text-amber-300' : 'text-gray-800 dark:text-gray-100'">{{ row.response_model || '—' }}</span></p>
      </div>
      <dl class="grid grid-cols-4 gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
        <div v-for="metric in metrics" :key="metric[0]">
          <dt class="text-gray-500 dark:text-gray-400">{{ metric[0] }}</dt>
          <dd class="mt-1 break-words font-medium tabular-nums">{{ metric[1] }}</dd>
        </div>
      </dl>
      <p v-if="estimated && hasOutputMetric" class="leading-relaxed text-gray-500 dark:text-gray-400">{{ l.estimateHint }}</p>
      <p v-if="hasArtwork" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-gray-500 dark:text-gray-400">
        <span>{{ l.svg }} {{ row.svg_count }}</span><span>{{ l.animation }} {{ row.animation_count }}</span>
        <span :class="{'text-amber-700 dark:text-amber-300': !row.html_complete}">{{ row.html_complete ? l.complete : l.incomplete }}</span>
      </p>
      <div v-if="hasArtwork" class="flex flex-wrap gap-1">
        <button v-if="!large" type="button" class="btn btn-ghost btn-sm px-2" :disabled="!html" @click="emit('zoom')">
          <Icon name="eye" size="sm" />{{ l.enlarge }}
        </button>
        <button type="button" class="btn btn-ghost btn-sm px-2" :disabled="!html" @click="emit('source')">
          <Icon name="terminal" size="sm" />{{ l.source }}
        </button>
        <button type="button" class="btn btn-ghost btn-sm px-2" :disabled="!html" @click="emit('download')">
          <Icon name="download" size="sm" />{{ l.download }}
        </button>
        <button type="button" class="btn btn-ghost btn-sm px-2 text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950/30"
          :disabled="!html || ratingPending" @click="emit('deleteArtwork')">
          <Icon name="trash" size="sm" />{{ l.deleteArtwork }}
        </button>
      </div>
      <div class="mt-auto flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
        <select v-if="hasArtwork" :value="row.rating || 'unrated'" class="max-w-full rounded-lg border border-gray-200 bg-white py-1.5 pl-2 pr-1 text-xs dark:border-dark-600 dark:bg-dark-800"
          :aria-label="l.selectRating + ' ' + row.account_name" :disabled="ratingPending" @change="emit('rate', ($event.target as HTMLSelectElement).value as QualityRating)">
          <option v-for="rating in ratings" :key="rating" :value="rating">{{ l[rating] }}</option>
        </select>
        <div class="ml-auto flex flex-wrap gap-3">
          <button v-if="row.status !== 'running' && row.status !== 'queued'" type="button"
            class="font-semibold text-primary-700 hover:underline disabled:opacity-60 dark:text-primary-300"
            :disabled="busy" @click="emit('retest')">{{ l.replay }}</button>
          <button v-if="row.account_id && row.error !== 'account_missing'" type="button"
            class="text-gray-500 hover:text-red-600 disabled:opacity-60 dark:text-gray-300 dark:hover:text-red-300"
            :disabled="paused" @click="emit('pause')">{{ paused ? l.paused : l.pause }}</button>
        </div>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref, watchEffect } from 'vue'
import type { QualityRating } from '@/api/admin/modelQuality'
import type { QualityRunResult } from './useQualityRun'
import Icon from '@/components/icons/Icon.vue'
import QualityPreview from './QualityPreview.vue'
import { qualityReason, useQualityLabels } from './qualityLabels'

const props = defineProps<{
  row: QualityRunResult
  html?: string | null
  selected?: boolean
  comparisonFull?: boolean
  paused?: boolean
  ratingPending?: boolean
  busy?: boolean
  large?: boolean
}>()
const emit = defineEmits<{
  retry: []; toggle: []; zoom: []; source: []; download: []; deleteArtwork: []; pause: []; retest: []; rate: [rating: QualityRating]
}>()
const l = useQualityLabels()
const ratings = ['unrated', 'excellent', 'normal', 'suspect'] as const
const completed = computed(() => props.row.status === 'completed')
// SEERCAT-CUSTOM(model-quality) A deleted artwork still has a completed run and recorded usage.
const hasArtwork = computed(() => completed.value && !props.row.artwork_deleted)
const badge = computed(() => {
  if (props.row.artwork_deleted) return 'badge-gray'
  if (!completed.value) return props.row.status === 'failed' ? 'badge-danger' : props.row.status === 'running' ? 'badge-primary' : 'badge-gray'
  return { excellent: 'badge-success', normal: 'badge-primary', suspect: 'badge-warning', unrated: 'badge-gray' }[props.row.rating] || 'badge-gray'
})
const reason = computed(() => props.row.error ? qualityReason(l.value, props.row.error) : l.value[props.row.status])
const seconds = (ms: number) => ms > 0 ? (ms / 1000).toFixed(2) + 's' : '—'
const tokens = (count: number) => count > 0 ? count.toLocaleString() : '—'
// SEERCAT-CUSTOM(model-quality) Only the server knows when this individual request left the queue.
// Re-anchor on each new snapshot. A backgrounded tab may skip ticks, so never count callbacks.
const elapsed = ref('')
watchEffect(onCleanup => {
  const { status, elapsed_ms: sample, elapsedSampledAt = Date.now() } = props.row
  if (status !== 'running' || sample == null || !Number.isFinite(sample) || sample < 0) {
    elapsed.value = ''
    return
  }
  let timer: ReturnType<typeof setTimeout>
  const tick = () => {
    clearTimeout(timer)
    const ms = sample + Math.max(0, Date.now() - elapsedSampledAt)
    const seconds = Math.floor(ms / 1000)
    elapsed.value = String(Math.floor(seconds / 60)).padStart(2, '0') + ':' + String(seconds % 60).padStart(2, '0')
    timer = setTimeout(tick, 1000 - (ms % 1000))
  }
  tick()
  document.addEventListener('visibilitychange', tick)
  onCleanup(() => {
    clearTimeout(timer)
    document.removeEventListener('visibilitychange', tick)
  })
})
const duration = computed(() => props.row.status === 'running' || props.row.status === 'queued'
  ? elapsed.value || '—'
  : seconds(props.row.duration_ms))
// SEERCAT-CUSTOM(model-quality) An estimate is display-only and must never populate output_tokens.
const hasOutputMetric = computed(() => !['queued', 'skipped'].includes(props.row.status))
const estimated = computed(() => !props.row.output_tokens && (props.row.estimated_output_tokens || 0) > 0)
// Older runs can have a first chunk or a complete document without any recorded token count.
const receivedText = computed(() => props.row.ttft_ms > 0 || (props.row.estimated_output_tokens || 0) > 0 ||
  completed.value || props.row.svg_count > 0 || props.row.html_complete || !!props.row.html || !!props.html)
const outputCount = computed(() => {
  if (!hasOutputMetric.value) return '—'
  if (props.row.output_tokens > 0) return props.row.output_tokens.toLocaleString()
  const estimate = props.row.estimated_output_tokens ?? 0
  if (estimate > 0) return l.value.estimated + ' ' + estimate.toLocaleString()
  return receivedText.value ? '—' : '0'
})
const metrics = computed(() => [
  [l.value.totalTime, duration.value],
  [l.value.firstToken, seconds(props.row.ttft_ms)],
  [l.value.outputs, outputCount.value],
  [l.value.reasoning, tokens(props.row.reasoning_tokens)]
])
</script>
