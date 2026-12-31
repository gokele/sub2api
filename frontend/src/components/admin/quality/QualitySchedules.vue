<!-- SEERCAT-CUSTOM(model-quality) · Schedule the same fixed probe, always preview before saving or resuming. -->
<template>
  <section class="card divide-y divide-gray-100 dark:divide-dark-700">
    <header class="flex flex-wrap items-center justify-between gap-3 p-4 sm:px-6">
      <div>
        <h2 class="font-semibold">{{ q.schedules }}</h2>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ l.zone }} · {{ localZone }}</p>
      </div>
      <div class="flex gap-2">
        <button class="btn btn-secondary btn-sm" type="button" :disabled="busy" @click="load">
          <Icon name="refresh" size="sm" />{{ q.refresh }}
        </button>
        <button type="button" data-testid="schedule-add" class="btn btn-primary btn-sm" :disabled="busy" @click="edit()">
          <Icon name="plus" size="sm" />{{ l.add }}
        </button>
      </div>
    </header>
    <p v-if="error && !draft" role="alert" class="p-4 text-sm text-red-600 dark:text-red-300">{{ error }}</p>
    <p v-else-if="!items.length" class="p-8 text-center text-sm text-gray-500 dark:text-gray-400">{{ busy ? q.loading : l.empty }}</p>
    <article v-for="item in items" :key="item.id" class="grid gap-4 px-4 py-5 text-sm sm:px-6 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] xl:items-center">
      <div class="min-w-0 space-y-1">
        <h3 class="flex flex-wrap items-center gap-2">
          <span class="break-all font-semibold">{{ item.name }}</span>
          <span class="badge" :class="item.enabled ? 'badge-success' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'">
            {{ item.enabled ? l.on : l.off }}
          </span>
        </h3>
        <p class="break-words">{{ frequency(item) }} · {{ item.timezone }}</p>
        <p class="break-all text-xs text-gray-500 dark:text-gray-400">
          {{ item.input.model }} · {{ item.input.group_id ? q.group + ' #' + item.input.group_id : q.account + ' × ' + item.input.account_ids?.length }}
        </p>
      </div>
      <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-xs tabular-nums">
        <dt class="text-gray-500 dark:text-gray-400">{{ l.next }}</dt>
        <dd>{{ stamp(item.next_run_at) }}</dd>
        <dt class="text-gray-500 dark:text-gray-400">{{ l.last }}</dt>
        <dd>{{ status(item.last_status) }}<span v-if="item.last_run_at"> · {{ stamp(item.last_run_at) }}</span></dd>
      </dl>
      <div class="flex flex-wrap items-center gap-2">
        <button v-if="item.last_job_id" type="button" class="btn btn-ghost btn-sm text-primary-700 dark:text-primary-300"
          :data-testid="'schedule-open-' + item.id" @click="$emit('open', item.last_job_id)">{{ l.result }}</button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" :data-testid="'schedule-edit-' + item.id"
          @click="edit(item)">{{ l.edit }}</button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" :data-testid="'schedule-toggle-' + item.id"
          @click="toggle(item)">{{ item.enabled ? l.pause : l.enable }}</button>
        <button type="button" class="btn btn-ghost btn-sm text-red-600 dark:text-red-300" :disabled="busy"
          :data-testid="'schedule-delete-' + item.id" @click="removing = item">{{ l.remove }}</button>
      </div>
    </article>

    <BaseDialog :show="!!draft" width="wide" :title="draft?.item.id ? l.edit : l.add" :show-close-button="!busy" @close="close">
      <QualityCheckForm v-if="draft" :busy="busy" :initial="draft.item.input" :submit-label="l.preview" :invalid="!valid" @prepare="prepare">
        <template #schedule>
          <div class="space-y-4 border-b border-gray-100 pb-4 dark:border-dark-700">
            <div class="flex flex-wrap items-end gap-4">
              <div class="min-w-0 flex-1 basis-52">
                <label class="input-label" for="schedule-name">{{ l.name }} · {{ name.length }}/80</label>
                <input id="schedule-name" v-model="draft.item.name" class="input" type="text" required autocomplete="off" :aria-invalid="invalidName" />
              </div>
              <label class="flex items-center gap-2 pb-2 text-sm">
                {{ l.enable }}<Toggle v-model="draft.item.enabled" :aria-label="l.enable" data-testid="schedule-enabled" />
              </label>
            </div>
            <div class="grid min-w-0 gap-3 sm:grid-cols-3">
              <div>
                <label for="schedule-period" class="input-label">{{ l.repeat }}</label>
                <select id="schedule-period" v-model="draft.period" class="input">
                  <option v-for="key in periods" :key="key" :value="key">{{ l[key] }}</option>
                </select>
              </div>
              <div v-if="draft.period === 'once'" class="min-w-0 sm:col-span-2">
                <label for="schedule-date" class="input-label">{{ l.when }}</label>
                <input id="schedule-date" v-model="draft.date" class="input min-w-0 [color-scheme:light] dark:[color-scheme:dark]" type="datetime-local" required />
              </div>
              <div v-else-if="draft.period === 'hourly'">
                <label for="schedule-minute" class="input-label">{{ l.minute }}</label>
                <input id="schedule-minute" v-model.number="draft.minute" type="number" class="input" min="0" max="59" step="1" required />
              </div>
              <template v-else>
                <div v-if="draft.period === 'weekly'">
                  <label for="schedule-day" class="input-label">{{ l.day }}</label>
                  <select id="schedule-day" v-model="draft.day" class="input">
                    <option v-for="n in [1,2,3,4,5,6,0]" :key="n" :value="n">{{ l.days[n] }}</option>
                  </select>
                </div>
                <div>
                  <label for="schedule-time" class="input-label">{{ l.when }}</label>
                  <input id="schedule-time" v-model="draft.time" type="time" required class="input [color-scheme:light] dark:[color-scheme:dark]" />
                </div>
              </template>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ l.scheduleZone }} · {{ zone }}</p>
            <p v-if="invalidName || invalidDate || error" class="text-sm text-red-600 dark:text-red-300" role="alert">
              {{ invalidName ? l.nameHint : invalidDate ? l.dateHint : error }}
            </p>
          </div>
        </template>
      </QualityCheckForm>
    </BaseDialog>

    <BaseDialog :show="!!review" :title="l.review" :show-close-button="!busy" @close="cancelReview">
      <div v-if="review" class="space-y-4 text-sm">
        <div class="space-y-1">
          <h3 class="break-all font-semibold">{{ review.item.name }} · {{ review.item.enabled ? l.on : l.off }}</h3>
          <p>{{ frequency(review.item) }} · {{ review.item.timezone }}</p>
          <p>{{ review.item.enabled ? l.next : l.candidate }} · {{ stamp(review.plan.next_run_at, review.item.timezone) }}</p>
          <p v-if="!review.item.enabled" class="text-xs text-gray-500 dark:text-gray-400">{{ l.disabledHint }}</p>
        </div>
        <div class="space-y-1">
          <p class="break-all">{{ review.item.input.model }} · {{ review.item.input.effort || q.inherit }} · {{ q.repeats }} {{ review.item.input.repeats }} · {{ q.concurrency }} {{ review.item.input.concurrency }}</p>
          <p v-if="review.item.input.group_id">{{ q.group }} #{{ review.item.input.group_id }} · {{ l.groupHint }}</p>
          <p v-else class="max-h-20 overflow-y-auto break-words">{{ q.account }} #{{ review.item.input.account_ids?.join(', #') }}</p>
        </div>
        <dl class="grid grid-cols-3 gap-2 rounded-lg bg-gray-50 p-3 text-center dark:bg-dark-900">
          <div v-for="(count, key) in { eligible: review.plan.eligible, skip: review.plan.skipped, plan: review.plan.requests }" :key="key">
            <dt class="text-xs text-gray-500 dark:text-gray-400">{{ q[key] }}</dt>
            <dd class="font-semibold tabular-nums">{{ count }}</dd>
          </div>
        </dl>
        <p class="text-sm text-amber-700 dark:text-amber-300">{{ l.cost }} {{ q.cost }}</p>
        <p v-if="!review.plan.requests" role="alert" class="text-sm text-amber-700 dark:text-amber-300">{{ q.unavailable }}</p>
        <p v-if="!review.plan.next_run_at" role="alert" class="text-red-600 dark:text-red-300">{{ l.dateHint }}</p>
      </div>
      <template #footer>
        <div class="flex flex-wrap justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="cancelReview">{{ l.cancel }}</button>
          <button type="button" data-testid="schedule-confirm" class="btn btn-primary" :disabled="busy || !canSave" @click="save">{{ l.save }}</button>
        </div>
      </template>
    </BaseDialog>

    <ConfirmDialog :show="!!removing" :title="l.remove" :message="l.removeHint" :confirm-text="l.remove" :cancel-text="l.cancel" danger
      @confirm="remove" @cancel="removing = null">
      <p class="break-all text-sm font-medium">{{ removing?.name }}</p>
    </ConfirmDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { modelQualityAPI as api, type QualityInput, type QualitySchedule } from '@/api/admin/modelQuality'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import QualityCheckForm from './QualityCheckForm.vue'
import { useQualityLabels } from './qualityLabels'

defineEmits<{ open: [id: number] }>()
const { locale } = useI18n({ useScope: 'global' })
const q = useQualityLabels()
const zh = {
  zone: '列表时间按本地时区显示', scheduleZone: '执行时区', add: '新增定时任务', edit: '编辑', pause: '暂停', enable: '启用',
  empty: '还没有定时任务。添加后可以定期检查账号或分组。', on: '已启用', off: '已关闭', never: '尚未执行',
  next: '下次执行', last: '上次状态', result: '最近结果', candidate: '启用后的预计时间', disabledHint: '按关闭状态保存，不会自动执行。',
  name: '任务名称', nameHint: '最多填写 80 个字符，请勿使用控制字符。', repeat: '执行频率', once: '仅一次', hourly: '每小时', daily: '每天', weekly: '每周',
  minute: '第几分钟（0–59）', when: '执行时间', day: '星期', days: ['星期日','星期一','星期二','星期三','星期四','星期五','星期六'],
  dateHint: '请选择有效的未来时间。', preview: '试算并确认', review: '确认定时任务', save: '确认保存', cancel: '取消', remove: '删除',
  groupHint: '每次执行按当时的分组成员检测，实际请求数可能变化。', cost: '以上为当前单次执行的预计请求数。',
  removeHint: '删除后不再触发新检测，已开始的检测和历史结果将保留。', changed: '未能保存更改，请刷新列表，核对设置后重试。',
  planError: '试算失败，请核对时间和检测范围后重试。', unsupported: '当前执行频率无法编辑。'
}
const en: typeof zh = {
  zone: 'List times use your local time zone', scheduleZone: 'Schedule time zone', add: 'Add schedule', edit: 'Edit', pause: 'Pause', enable: 'Enable',
  empty: 'Add a schedule to check accounts or groups regularly.', on: 'Enabled', off: 'Disabled', never: 'Never run',
  next: 'Next run', last: 'Last status', result: 'Latest results', candidate: 'Next run if enabled', disabledHint: 'This schedule will be saved disabled and will not run automatically.',
  name: 'Schedule name', nameHint: 'Use up to 80 characters without control characters.', repeat: 'Frequency', once: 'Once', hourly: 'Hourly', daily: 'Daily', weekly: 'Weekly',
  minute: 'Minute (0–59)', when: 'Run at', day: 'Weekday', days: ['Sunday','Monday','Tuesday','Wednesday','Thursday','Friday','Saturday'],
  dateHint: 'Choose a valid future time.', preview: 'Preview schedule', review: 'Confirm schedule', save: 'Confirm and save', cancel: 'Cancel', remove: 'Delete',
  groupHint: 'Each run checks the group members at that time. Request counts may change.', cost: 'The estimate is for one run with current accounts.',
  removeHint: 'Deleting this schedule stops future runs. Active jobs and previous results are kept.', changed: 'Could not save changes. Refresh the list and review the settings.',
  planError: 'Could not preview the schedule. Check the time and targets.', unsupported: 'This frequency cannot be edited.'
}
const l = computed(() => locale.value.startsWith('zh') ? zh : en)
const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
const periods = ['once', 'hourly', 'daily', 'weekly'] as const
type Period = typeof periods[number]
type Schedule = QualitySchedule
type Timing = { period: Period; minute: number; day: number; time: string; date: string }
type Review = { item: Schedule; plan: Awaited<ReturnType<typeof api.planSchedule>> }
const items = ref<Schedule[]>([])
const draft = ref<(Timing & { item: Schedule }) | null>(null)
const review = ref<Review | null>(null)
const removing = ref<Schedule | null>(null)
const busy = ref(false)
const error = ref('')
const zone = computed(() => draft.value?.period === 'once' ? localZone : draft.value?.item.timezone || localZone)
const name = computed(() => Array.from(draft.value?.item.name.trim() || ''))
const invalidName = computed(() => name.value.length > 80 || /\p{Cc}/u.test(name.value.join('')))
const invalidDate = computed(() => draft.value?.period === 'once' && !futureDate(draft.value.date))
const valid = computed(() => {
  const d = draft.value
  if (!d || !name.value.length || invalidName.value) return false
  if (d.period === 'once') return !invalidDate.value
  if (d.period === 'hourly') return Number.isInteger(d.minute) && d.minute >= 0 && d.minute < 60
  return !!d.time
})
const canSave = computed(() => {
  const r = review.value
  return !!r?.plan.plan_token && !!r.plan.next_run_at && (!r.item.enabled || !!r.item.input.group_id || r.plan.requests > 0)
})

const pad = (n: number) => String(n).padStart(2, '0')
function localInput(d: Date) {
  return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) + 'T' + pad(d.getHours()) + ':' + pad(d.getMinutes())
}
function futureDate(value: string) {
  const instant = new Date(value)
  // Reject nonexistent wall times during a daylight-saving transition.
  if (instant.getTime() > Date.now() && localInput(instant) === value) return instant.toISOString()
}
function stamp(value?: string | null, timeZone = localZone) {
  if (!value) return '—'
  return new Date(value).toLocaleString(locale.value, { timeZone, dateStyle: 'medium', timeStyle: 'short' })
}
function parse(item: Schedule): Timing | null {
  const date = localInput(item.run_at ? new Date(item.run_at) : new Date(Date.now() + 3600000))
  if (!item.cron) return { period: 'once', date, time: '08:00', minute: 0, day: 1 }
  const match = /^(\d{1,2}) (\*|\d{1,2}) \* \* (\*|[0-6])$/.exec(item.cron)
  if (!match || (match[2] === '*' && match[3] !== '*')) return null
  const minute = Number(match[1])
  const hour = match[2] === '*' ? 0 : Number(match[2])
  if (minute >= 60 || hour >= 24) return null
  const period = match[2] === '*' ? 'hourly' : match[3] === '*' ? 'daily' : 'weekly'
  return { period, date, time: pad(hour) + ':' + pad(minute), minute, day: match[3] === '*' ? 1 : Number(match[3]) }
}
function frequency(item: Schedule) {
  const f = parse(item)
  if (!f) return item.cron
  if (f.period === 'once') return l.value.once + ' · ' + stamp(item.run_at, item.timezone)
  if (f.period === 'hourly') {
    return locale.value.startsWith('zh') ? `每小时 ${pad(f.minute)} 分` : `Hourly at minute ${pad(f.minute)}`
  }
  return (f.period === 'weekly' ? l.value.days[f.day] : l.value.daily) + ' · ' + f.time
}
function status(value?: string) {
  switch (value) {
    case 'queued': case 'running': case 'completed': case 'cancelled': case 'failed': case 'skipped':
      return q.value[value]
    default: return l.value.never
  }
}
async function load() {
  busy.value = true
  error.value = ''
  try { items.value = await api.schedules() }
  catch { error.value = q.value.error }
  finally { busy.value = false }
}
void load()

function edit(item?: Schedule) {
  const source: Schedule = item || {
    id: 0, name: '', enabled: false, timezone: localZone, revision: 0, cron: '0 8 * * *', run_at: null,
    input: { model: '', effort: '', repeats: 1, concurrency: 3 }
  }
  const timing = parse(source)
  if (!timing) { error.value = l.value.unsupported; return }
  error.value = ''
  draft.value = { ...timing, item: { ...source } }
}
function close() {
  if (busy.value) return
  draft.value = null
  error.value = ''
}
function cancelReview() {
  if (!busy.value) review.value = null
}
function prepare(input: QualityInput) {
  const d = draft.value
  if (!d || !valid.value || busy.value) return
  const [hour, minute] = d.time.split(':').map(Number)
  const runAt = d.period === 'once' ? futureDate(d.date) : null
  if (runAt === undefined) { error.value = l.value.dateHint; return }
  const cron = d.period === 'once' ? '' : d.period === 'hourly' ? d.minute + ' * * * *' :
    [minute, hour, '*', '*', d.period === 'weekly' ? d.day : '*'].join(' ')
  const { id, name, revision, enabled } = d.item
  void preview({ id, name: name.trim(), revision, enabled, timezone: zone.value, cron, run_at: runAt, input })
}
async function preview(item: Schedule) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const plan = await api.planSchedule(item)
    review.value = { item, plan }
  } catch { error.value = l.value.planError }
  finally { busy.value = false }
}
async function save() {
  if (busy.value || !canSave.value || !review.value) return
  const { item, plan } = review.value
  busy.value = true
  try {
    await api.saveSchedule({ ...item, input: { ...item.input, plan_token: plan.plan_token } })
    draft.value = null
    await load()
  } catch { error.value = l.value.changed }
  finally { review.value = null; busy.value = false }
}
async function toggle(item: Schedule) {
  if (busy.value) return
  if (!item.enabled) {
    if (!item.cron && (!item.run_at || Date.parse(item.run_at) <= Date.now())) return edit(item)
    const { id, name, revision, timezone, run_at, cron, input } = item
    return preview({ id, name, revision, timezone, run_at, cron, input, enabled: true })
  }
  busy.value = true
  try {
    await api.disableSchedule(item.id, item.revision)
    await load()
  } catch { error.value = l.value.changed }
  finally { busy.value = false }
}
async function remove() {
  if (busy.value || !removing.value) return
  const { id, revision } = removing.value
  removing.value = null
  busy.value = true
  try {
    await api.deleteSchedule(id, revision)
    await load()
  } catch { error.value = l.value.changed }
  finally { busy.value = false }
}
</script>
