<!-- SEERCAT-CUSTOM(model-quality) · Explicit request confirmation and review of background pelican runs. -->
<template>
  <AppLayout>
    <div class="mx-auto w-full max-w-[1600px] space-y-6 text-gray-900 dark:text-white">
      <div class="tabs grid w-full grid-cols-6 md:w-fit md:grid-cols-5" role="group" :aria-label="l.view">
        <button v-for="tab in tabs" :key="tab" type="button" class="tab flex items-center justify-center px-1 text-xs md:col-span-1 md:px-2 md:text-sm"
          :aria-pressed="view === tab" :class="[view === tab && 'tab-active', tab === 'timeline' || tab === 'accounts' ? 'col-span-3' : 'col-span-2']"
          :disabled="busy" @click="switchView(tab)">
          {{ l[tab] }}
        </button>
      </div>
      <div v-if="job && active" data-testid="quality-background"
        class="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-primary-200 bg-primary-50 px-4 py-3 text-sm text-primary-900 dark:border-primary-800 dark:bg-primary-950/60 dark:text-primary-100">
        <span class="inline-flex items-center gap-2 font-semibold tabular-nums">
          <Icon :name="job.status === 'queued' ? 'clock' : 'refresh'" size="sm"
            :class="{'motion-safe:animate-spin': job.status === 'running'}" />
          <template v-if="view !== 'tasks'">{{ l[job.status] }}</template>
          <template v-else>#{{ job.id }} · {{ l[job.status] }} · {{ job.finished }} / {{ job.total }}</template>
        </span>
        <span class="text-xs leading-relaxed">{{ l.background }}</span>
        <button type="button" class="ml-auto inline-flex items-center gap-1 text-xs font-semibold hover:underline"
          @click="showProgress">
          {{ l.viewProgress }}<Icon name="arrowRight" size="xs" />
        </button>
      </div>
      <QualityTimeline v-if="view === 'timeline' || view === 'accounts'" :mode="view === 'timeline' ? 'group' : 'account'" />
      <QualityDisplaySettings v-if="view === 'display'" />
      <QualitySchedules v-if="view === 'schedules'" @open="openScheduledResult" />
      <KeepAlive>
        <QualityCheckForm v-if="view === 'tasks'" :busy="busy" @prepare="prepare" />
      </KeepAlive>

      <section v-if="view === 'tasks'" ref="progressPanel" class="scroll-mt-20 space-y-4" aria-labelledby="run-heading">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 id="run-heading" class="text-lg font-semibold">
            {{ l.results }} <span v-if="job" class="ml-1 text-sm font-normal text-gray-500 dark:text-gray-400">#{{ job.id }}</span>
          </h2>
          <div class="flex flex-wrap gap-2">
            <button v-if="job" type="button" :disabled="loading" class="btn btn-ghost btn-sm" @click="refresh">
              <Icon name="refresh" size="sm" />{{ l.refresh }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="openHistory(1)">
              <Icon name="clock" size="sm" />{{ l.history }}
            </button>
          </div>
        </div>

        <div v-if="job" class="card space-y-3 p-4 text-sm sm:px-6">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
              <span class="badge" :class="statusColor(job)">{{ l[job.status] }}</span>
              <strong class="break-all font-medium">{{ job.model }}</strong>
              <span class="text-xs text-gray-500 dark:text-gray-400">{{ job.effort || l.inherit }} · {{ l.repeats }} {{ job.repeats }} · {{ l.concurrency }} {{ job.concurrency }}</span>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-xs tabular-nums" aria-live="polite">{{ l.progress }} {{ job.finished }} / {{ job.total }}</span>
              <button v-if="active" type="button" class="btn btn-ghost btn-sm text-red-600 dark:text-red-300" @click="cancelling = job.id">
                <Icon name="x" size="xs" />{{ l.cancelJob }}
              </button>
            </div>
          </div>
          <div v-if="active" role="progressbar" :aria-label="l.progress" :aria-valuenow="job.finished" :aria-valuemax="job.total"
            class="h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
            <div class="h-full rounded-full bg-primary-500 motion-safe:transition-all" :style="{width: (job.finished / Math.max(1, job.total) * 100) + '%'}" />
          </div>
          <div class="flex flex-wrap justify-between gap-2 text-xs tabular-nums text-gray-500 dark:text-gray-400">
            <span>{{ dateTime(job) }} · {{ l.failed }} {{ job.failed }} · {{ l.skipped }} {{ job.skipped }}</span>
            <span>{{ l.totalUsage }} · {{ l.inputs }} {{ usage.input.toLocaleString() }} / {{ l.outputs }} {{ usage.output.toLocaleString() }} tokens</span>
          </div>
        </div>
        <p v-if="unavailable || recentError || reconnecting" class="text-sm text-amber-700 dark:text-amber-300" role="alert">
          {{ reconnecting ? l.reconnecting : l.error }}
          <button type="button" class="ml-2 underline" @click="retry">{{ l.retry }}</button>
        </p>
        <template v-if="job && rows.length">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ l.manual }}</p>
          <QualityGallery :key="job.id" :rows="rows" :selectedID="positiveId(route.query.result_id)" :busy="busy"
            @rated="showRating" @retest="retest" />
        </template>
        <div v-else-if="loading || recentLoading" class="flex items-center justify-center gap-2 p-10 text-sm" role="status">
          <Icon name="refresh" class="motion-safe:animate-spin" size="sm" />{{ l.loading }}
        </div>
        <div v-else-if="!unavailable && !recentError && !reconnecting" class="card px-4 py-12 text-center">
          <Icon name="inbox" size="xl" class="mx-auto mb-3 text-gray-400" />
          <h3 class="text-sm font-semibold">{{ l.noResults }}</h3>
          <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-gray-400">{{ l.emptyHint }}</p>
        </div>
      </section>

      <BaseDialog :show="!!review" :title="l.confirm" width="normal" @close="closeReview">
        <div v-if="review" class="space-y-4 text-sm">
          <p v-if="review.changed" role="alert" class="text-amber-700 dark:text-amber-300">{{ l.recount }}</p>
          <div>
            <strong class="break-all">{{ review.input.model }}</strong> · {{ review.input.effort || l.inherit }}
            <p class="mt-1 max-h-20 overflow-auto break-words text-xs text-gray-500 dark:text-gray-400">
              {{ review.input.group_id ? l.group + ' #' + review.input.group_id : l.account + ' #' + review.input.account_ids?.join(', #') }}
            </p>
          </div>
          <dl class="grid grid-cols-3 gap-2 rounded-xl bg-gray-50 p-4 text-xs dark:bg-dark-900">
            <div v-for="(count, name) in {eligible: review.plan.eligible, skip: review.plan.skipped, plan: review.plan.requests}" :key="name">
              <dt class="text-gray-500 dark:text-gray-400">{{ l[name] }}</dt>
              <dd class="mt-1 text-2xl font-semibold tabular-nums" :class="{'text-primary-700 dark:text-primary-300': name === 'plan'}">{{ count }}</dd>
            </div>
          </dl>
          <div v-if="skipReasons.length" class="rounded-xl border border-gray-200 px-4 py-3 text-xs dark:border-dark-700">
            <h4 class="mb-2 font-semibold">{{ l.skipReasons }}</h4>
            <dl class="space-y-1 text-gray-600 dark:text-gray-300">
              <div v-for="[reason, count] in skipReasons" :key="reason" class="flex justify-between gap-2">
                <dt>{{ qualityReason(l, reason) }}</dt><dd class="font-medium tabular-nums">{{ count }}</dd>
              </div>
            </dl>
          </div>
          <div class="space-y-1 text-sm">
            <p>{{ l.repeats }} {{ review.input.repeats }} · {{ l.concurrency }} {{ review.input.concurrency }}</p>
            <p>{{ l.pinned }}</p>
            <p v-if="review.plan.requests">{{ l.background }}</p>
            <p v-if="!review.plan.requests" class="text-red-600 dark:text-red-300">{{ l.unavailable }}</p>
            <p v-else-if="review.plan.skipped && !skipReasons.length">{{ l.skippedHelp }}</p>
            <p class="text-amber-700 dark:text-amber-300">{{ l.cost }}</p>
            <p class="text-xs leading-relaxed text-gray-500 dark:text-gray-400">{{ l.retention }}</p>
          </div>
        </div>
        <template #footer>
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="closeReview">{{ l.close }}</button>
          <button type="button" data-testid="quality-send" class="btn btn-primary" :disabled="busy || !review?.plan.requests" @click="execute">
            {{ busy ? l.launching : l.execute }}
          </button>
        </template>
      </BaseDialog>
      <BaseDialog :show="!!cancelling" :title="l.cancelJob + ' #' + cancelling" width="narrow" @close="cancelling = undefined">
        <p class="text-sm leading-relaxed">{{ l.cancelInfo }}</p>
        <template #footer>
          <button type="button" class="btn btn-secondary" @click="cancelling = undefined">{{ l.close }}</button>
          <button type="button" class="btn btn-danger" :disabled="stopping" @click="cancel">{{ l.stop }}</button>
        </template>
      </BaseDialog>
      <BaseDialog :show="historyOpen" :title="l.history" width="wide" @close="historyOpen = false">
        <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">{{ l.retention }}</p>
        <div v-if="historyLoading" class="py-8 text-center text-sm">{{ l.loading }}</div>
        <p v-else-if="historyError" role="alert" class="text-sm">
          {{ l.error }} <button class="underline" type="button" @click="openHistory(historyPage)">{{ l.retry }}</button>
        </p>
        <div v-else-if="!history.length" class="py-8 text-center text-sm">{{ l.noHistory }}</div>
        <div v-else class="divide-y divide-gray-100 dark:divide-dark-700">
          <button v-for="item in history" :key="item.id" type="button"
            class="flex w-full flex-wrap items-center justify-between gap-2 rounded-lg px-2 py-3 text-left hover:bg-gray-50 dark:hover:bg-dark-700"
            @click="choose(item)">
            <span class="min-w-0 text-sm">
              <span class="break-all font-medium">#{{ item.id }} · {{ item.model }}</span>
              <span class="mt-1 block text-xs text-gray-500 dark:text-gray-400">{{ dateTime(item) }} · {{ item.effort || l.inherit }} · {{ l.repeats }} {{ item.repeats }}</span>
            </span>
            <span class="flex items-center gap-3 text-xs tabular-nums">
              {{ item.finished }} / {{ item.total }} <span class="badge" :class="statusColor(item)">{{ l[item.status] }}</span>
              <Icon name="arrowRight" size="xs" />
            </span>
          </button>
        </div>
        <template #footer>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="historyLoading || historyPage === 1" @click="openHistory(historyPage - 1)">{{ l.previous }}</button>
          <span class="text-sm tabular-nums">{{ historyPage }} / {{ Math.max(1, Math.ceil(historyTotal / historySize)) }}</span>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="historyLoading || historyPage * historySize >= historyTotal" @click="openHistory(historyPage + 1)">{{ l.next }}</button>
        </template>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { modelQualityAPI as api, type QualityInput, type QualityJob, type QualityPlan, type QualityResult } from '@/api/admin/modelQuality'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import QualityCheckForm from '@/components/admin/quality/QualityCheckForm.vue'
import QualityGallery from '@/components/admin/quality/QualityGallery.vue'
import QualityTimeline from '@/components/admin/quality/QualityTimeline.vue'
import QualityDisplaySettings from '@/components/admin/quality/QualityDisplaySettings.vue'
import QualitySchedules from '@/components/admin/quality/QualitySchedules.vue'
import { positiveId, qualityReason, useQualityLabels } from '@/components/admin/quality/qualityLabels'
import { activeRun, useQualityRun } from '@/components/admin/quality/useQualityRun'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const route = useRoute()
const router = useRouter()
const app = useAppStore()
const l = useQualityLabels()
const progressPanel = ref<HTMLElement>()
const tabs = ['tasks', 'schedules', 'display', 'timeline', 'accounts'] as const
const view = computed(() => tabs.find(tab => tab === route.query.view) || 'tasks')
function switchView(next: typeof tabs[number]) {
  if (next === view.value) return
  return router.replace({ query: { ...route.query, view: next === 'tasks' ? undefined : next } })
}
function openScheduledResult(id: number) {
  if (positiveId(id)) void router.replace({ query: { job_id: String(id) } })
}
async function showProgress() {
  if (view.value !== 'tasks') {
    await switchView('tasks')
    await nextTick()
  }
  progressPanel.value?.scrollIntoView?.({ block: 'start' })
}
const { job, rows, open, reset, loading, unavailable, reconnecting, active, refresh, showRating } = useQualityRun()
const usage = computed(() => rows.value.reduce((sum, item) => {
  sum.input += item.input_tokens || 0
  sum.output += item.output_tokens || 0
  return sum
}, { input: 0, output: 0 }))
const dateTime = (item: QualityJob) => new Date(item.created_at).toLocaleString()
const statusColor = (item: QualityJob) => activeRun(item) ? 'badge-primary' : item.status === 'completed' ? 'badge-success' : item.status === 'failed' ? 'badge-danger' : 'badge-gray'
const showError = (error: unknown) => app.showError(extractApiErrorMessage(error, l.value.actionError))

const historyOpen = ref(false)
const historyLoading = ref(false)
const historyError = ref(false)
const historyPage = ref(1)
const historyTotal = ref(0)
const historySize = 10
const history = ref<QualityJob[]>([])
let historyRequest = 0
let historyTimer: ReturnType<typeof setTimeout> | undefined
function stopHistoryUpdates() {
  historyRequest++
  clearTimeout(historyTimer)
}
watch(historyOpen, visible => { if (!visible) stopHistoryUpdates() }, { flush: 'sync' })
onBeforeUnmount(stopHistoryUpdates)

// Keep the current page visible during a refresh. Only poll while it contains live jobs.
async function openHistory(page: number, silent = false) {
  clearTimeout(historyTimer)
  const request = ++historyRequest
  historyOpen.value = true
  historyLoading.value = !silent
  historyPage.value = page
  historyError.value = false
  try {
    const result = await api.list(page, historySize)
    if (request !== historyRequest) return
    history.value = result.items || []
    historyTotal.value = result.total
  } catch {
    if (request === historyRequest && !silent) historyError.value = true
  } finally {
    if (request === historyRequest) {
      historyLoading.value = false
      if (historyOpen.value && !historyError.value && history.value.some(activeRun)) {
        historyTimer = setTimeout(() => { void openHistory(page, true) }, 3000)
      }
    }
  }
}

const recentLoading = ref(false)
const recentError = ref(false)
let sequence = 0
let disposed = false
onBeforeUnmount(() => { sequence++; disposed = true })

async function load() {
  const request = ++sequence
  if (view.value !== 'tasks') return
  const { job_id, account_id, account_ids, group_id } = route.query
  recentError.value = recentLoading.value = false
  const id = positiveId(job_id)
  if (id) {
    if (job.value?.id !== id) void open(id)
    return
  }
  reset()
  if (account_id || account_ids || group_id) return
  recentLoading.value = true
  try {
    const { items } = await api.list(1, 1)
    if (request === sequence && items?.length) void open(items[0].id, items[0])
  } catch {
    if (request === sequence) recentError.value = true
  } finally {
    if (request === sequence) recentLoading.value = false
  }
}
watch([view, () => route.query.job_id, () => route.query.account_id, () => route.query.account_ids, () => route.query.group_id], load, { immediate: true })
function retry() {
  if (job.value) void open(job.value.id)
  else void load()
}
function choose(item: QualityJob) {
  if (disposed) return
  sequence++
  recentLoading.value = recentError.value = historyOpen.value = false
  void open(item.id, item)
  void router.replace({ query: { ...route.query, job_id: String(item.id), result_id: undefined } })
}

const cancelling = ref<number>()
const stopping = ref(false)
async function cancel() {
  const id = cancelling.value
  if (!id || stopping.value) return
  stopping.value = true
  try {
    await api.cancel(id)
    if (job.value?.id === id && active.value) void open(id)
    cancelling.value = undefined
  } catch (error) {
    showError(error)
  } finally {
    stopping.value = false
  }
}

const busy = ref(false)
const review = ref<{ input: QualityInput; plan: QualityPlan; changed: boolean }>()
const skipReasons = computed(() => Object.entries(review.value?.plan.skip_reasons ?? {}).filter(([, count]) => count > 0))
async function prepare(input: QualityInput, changed = false) {
  if (busy.value) return
  busy.value = true
  try {
    review.value = { input, plan: await api.plan(input), changed }
  } catch (error) {
    showError(error)
  } finally {
    busy.value = false
  }
}
function closeReview() {
  if (!busy.value) review.value = undefined
}
function retest(row: QualityResult) {
  void prepare({ account_ids: [row.account_id], model: row.model, effort: job.value?.effort || '', repeats: 1, concurrency: 1 })
}
async function execute() {
  if (busy.value || !review.value?.plan.requests) return
  const { input, plan } = review.value
  busy.value = true
  try {
    const item = await api.create({ ...input, plan_token: plan.plan_token })
    review.value = undefined
    choose(item)
  } catch (error) {
    if ((error as { status?: number })?.status === 409) {
      // Account availability may have changed. Never send a revised plan without a second confirmation.
      review.value = undefined
      busy.value = false
      await prepare(input, true)
    } else {
      showError(error)
    }
  } finally {
    busy.value = false
  }
}
</script>
