<!-- SEERCAT-CUSTOM(model-quality) · Account selection only. The immutable prompt is sent by the server. -->
<template>
  <form class="card overflow-hidden" @submit.prevent="prepare">
    <div class="flex items-center gap-4 border-b border-gray-100 bg-gradient-to-r from-primary-50/80 to-transparent px-4 py-4 dark:border-dark-700 dark:from-primary-950/60 sm:px-6">
      <svg viewBox="0 0 112 82" class="hidden w-24 shrink-0 sm:block" fill="none" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <circle cx="48" cy="37" r="35" fill="#14b8a6" fill-opacity=".10" />
        <path d="M5 74h101M9 31h9M2 38h11" stroke="#14b8a6" stroke-width="2" opacity=".45" />
        <g stroke-width="2.5">
          <circle cx="23" cy="57" r="16" fill="white" stroke="#31666b" />
          <circle cx="85" cy="57" r="16" fill="white" stroke="#31666b" />
          <path d="M23 57l17-20 13 20H23m30 0 21-21H40m45 21L70 28h9" stroke="#129681" />
          <path d="M44 38 35 52h9" stroke="#ed9333" />
          <path d="M19 28c8 3 17 1 25 1 9 0 5-23 17-23 5 0 9 3 9 8-2 6-8 5-8 11 1 13-14 19-27 15-9-3-12-8-16-12Z" stroke="#264e56" fill="#fff" />
          <path d="M67 14l35 5C87 31 69 27 65 17" fill="#fdb94b" stroke="#df812a" />
          <path d="M65 17l35 2" stroke="#df812a" stroke-width="1.5" />
          <circle cx="62" cy="13" r="1.9" fill="#264e56" />
          <path d="M51 29c-5-6-16-5-25-7 6 9 10 14 22 13" stroke="#264e56" fill="#d3f4ef" />
          <path d="M47 41l12 5-7 11h8" stroke="#ed9333" />
        </g>
      </svg>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-lg font-semibold tracking-tight">{{ l.title }}</h2>
          <span class="inline-flex items-center gap-1 text-xs text-primary-700 dark:text-primary-300"><Icon name="lock" size="xs" />{{ l.prompt }}</span>
        </div>
        <p class="mt-1 text-sm leading-relaxed text-gray-600 dark:text-gray-300" data-testid="quality-prompt">{{ MODEL_QUALITY_PROMPT }}</p>
      </div>
    </div>
    <div class="space-y-4 p-4 sm:p-6">
      <!-- SEERCAT-CUSTOM(model-quality) Scheduling fields share the same validated submission. -->
      <slot name="schedule" />
      <div class="grid items-end gap-4 md:grid-cols-2">
        <div>
          <div class="tabs w-full" role="group" :aria-label="l.scope">
            <button v-for="key in scopes" :key="key" type="button" class="tab flex-1 px-1 text-xs sm:text-sm" :class="{'tab-active': scope === key}"
              :aria-pressed="scope === key" :data-testid="'scope-' + key" @click="scope = key">{{ l[key] }}</button>
          </div>
        </div>
        <Select v-if="scope === 'group'" id="quality-group" :model-value="group" :options="groupOptions" searchable clearable
          :aria-label="l.selectGroup" :placeholder="l.selectGroup" :loading="groupsLoading" @update:model-value="group = positiveId($event)" />
        <Select v-else id="quality-account" :model-value="scope === 'single' ? single : null" remote clearable :loading="accountsLoading"
          :aria-label="l.selectAccount" :options="accountOptions" :placeholder="scope === 'batch' && many.length ? l.add : l.selectAccount"
          @search="search" @update:model-value="pickAccount" />
      </div>
      <div v-if="loadFailed" class="flex items-center gap-2 text-sm text-red-600 dark:text-red-300" role="alert">
        {{ l.error }}<button type="button" class="underline" @click="loadTargets">{{ l.retry }}</button>
      </div>
      <p v-if="scope === 'group'" class="text-xs leading-relaxed text-gray-600 dark:text-gray-300">{{ l.groupRule }}</p>
      <div v-if="scope === 'batch' && many.length" class="flex max-h-28 flex-wrap items-center gap-2 overflow-y-auto text-xs">
        <span>{{ l.selected }} · {{ many.length }}</span>
        <button type="button" class="text-primary-700 hover:underline dark:text-primary-300" @click="many = []">{{ l.clear }}</button>
        <button v-for="id in many" :key="id" type="button" class="inline-flex max-w-full items-center gap-1 rounded-lg bg-gray-100 px-2 py-1.5 hover:bg-red-50 hover:text-red-600 dark:bg-dark-700"
          @click="many = many.filter(current => current !== id)">
          <span class="truncate">{{ labelFor(id) }}</span><Icon name="x" size="xs" class="shrink-0" />
        </button>
      </div>
      <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-12">
        <div class="col-span-2" :class="scope === 'group' ? 'lg:col-span-6' : 'lg:col-span-5'">
          <label class="input-label" for="quality-model">{{ l.model }}</label>
          <input id="quality-model" v-model="model" type="text" list="quality-models" :placeholder="l.custom"
            maxlength="200" class="input" autocomplete="off" required @focus="suggestModels" />
          <datalist id="quality-models"><option v-for="id in suggestions" :key="id" :value="id" /></datalist>
        </div>
        <div class="col-span-2" :class="scope === 'group' ? 'lg:col-span-6' : 'lg:col-span-3'">
          <label class="input-label" for="quality-effort">{{ l.effort }}</label>
          <select id="quality-effort" v-model="effort" class="input">
            <option value="">{{ l.inherit }}</option>
            <option v-for="level in ['low','medium','high','xhigh']" :key="level" :value="level">{{ level }}</option>
          </select>
        </div>
        <div v-if="scope !== 'group'" class="lg:col-span-2">
          <label class="input-label" for="quality-repeats">{{ l.repeats }}</label>
          <select id="quality-repeats" v-model="repeats" class="input"><option v-for="n in 3" :key="n" :value="n">{{ n }}</option></select>
        </div>
        <div v-if="scope !== 'group'" class="lg:col-span-2">
          <label class="input-label" for="quality-concurrency">{{ l.concurrency }}</label>
          <select id="quality-concurrency" v-model="concurrency" class="input"><option v-for="n in 5" :key="n" :value="n">{{ n }}</option></select>
        </div>
      </div>
      <p v-if="effort" class="text-xs text-amber-700 dark:text-amber-300">{{ l.guided }}</p>
      <div class="flex flex-wrap items-center justify-between gap-4">
        <p class="text-sm text-gray-500 dark:text-gray-400">
          <span v-if="tooMany" class="text-red-600">{{ l.limit }}</span>
          <span v-else>{{ l.estimate }} <strong data-testid="quality-estimate" class="tabular-nums text-gray-900 dark:text-white">{{ estimated }}</strong></span>
          <span class="mx-2 text-gray-300 dark:text-dark-500">·</span>{{ l.cost }}
        </p>
        <button type="submit" class="btn btn-primary w-full sm:w-auto" :disabled="busy || invalid || !ready">
          <Icon :name="busy ? 'refresh' : 'play'" :class="{'animate-spin motion-reduce:animate-none': busy}" size="sm" />
          {{ busy ? l.launching : submitLabel || l.start }}
        </button>
      </div>
    </div>
  </form>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { adminAPI } from '@/api/admin'
import { MODEL_QUALITY_PROMPT, type QualityInput } from '@/api/admin/modelQuality'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { positiveId, useQualityLabels } from './qualityLabels'

const props = defineProps<{ busy: boolean; initial?: QualityInput; submitLabel?: string; invalid?: boolean }>()
const emit = defineEmits<{ prepare: [input: QualityInput] }>()
const l = useQualityLabels()
const scopes = ['single', 'group', 'batch'] as const
const scope = ref<typeof scopes[number]>('single')
const single = ref<number>()
const many = ref<number[]>([])
const group = ref<number>()
const model = ref('')
const effort = ref('')
const repeats = ref(1)
const concurrency = ref(3)

// SEERCAT-CUSTOM(model-quality) A schedule editor must never inherit URL targets from manual runs.
if (props.initial) {
  const input = props.initial
  const ids = input.account_ids || []
  group.value = input.group_id
  if (ids.length === 1) single.value = ids[0]
  else many.value = [...ids]
  scope.value = group.value ? 'group' : many.value.length ? 'batch' : 'single'
  model.value = input.model
  effort.value = input.effort
  repeats.value = input.repeats
  concurrency.value = input.concurrency
} else {
  const route = useRoute()
  watch(() => [route.query.account_id, route.query.group_id, route.query.account_ids, route.query.model] as const,
    ([id, groupID, ids, preset], previous) => {
      if (previous?.every((value, i) => value === [id, groupID, ids, preset][i])) return
      single.value = positiveId(id)
      group.value = positiveId(groupID)
      many.value = Array.from(new Set(String(ids || '').split(',').map(positiveId).filter((n): n is number => !!n)))
      scope.value = group.value ? 'group' : many.value.length ? 'batch' : 'single'
      if (typeof preset === 'string') model.value = preset.trim()
    }, { immediate: true })
}

const chosen = computed(() => scope.value === 'batch' ? many.value : single.value ? [single.value] : [])
const tooMany = computed(() => scope.value === 'batch' && many.value.length > 500)
const ready = computed(() => model.value.trim() && !tooMany.value && (scope.value === 'group' ? !!group.value : !!chosen.value.length))
// SEERCAT-CUSTOM(model-quality) Keep the manual repeat/concurrency selection when switching scopes.
const estimated = computed(() => scope.value === 'group' ? Number(!!group.value) : chosen.value.length * repeats.value)
function prepare() {
  if (!ready.value || props.busy) return
  emit('prepare', {
    model: model.value.trim(), effort: effort.value,
    ...(scope.value === 'group'
      ? { group_id: group.value, repeats: 1, concurrency: 1 }
      : { account_ids: [...chosen.value], repeats: repeats.value, concurrency: concurrency.value })
  })
}

// Keep the remote index light; a deep link may reference an ID outside the current search page.
const accounts = ref<number[]>([])
const names = ref(new Map<number, string>())
const groups = ref<{ id: number; name: string }[]>([])
const accountsLoading = ref(false)
const groupsLoading = ref(false)
const loadFailed = ref(false)
let controller: AbortController | undefined
const labelFor = (id: number) => names.value.get(id) || '#' + id
const accountOptions = computed(() => {
  const ids = new Set(accounts.value)
  if (scope.value === 'single' && single.value) ids.add(single.value)
  if (scope.value === 'batch') many.value.forEach(id => ids.delete(id))
  return [...ids].map(id => ({ value: id, label: labelFor(id) }))
})
const groupOptions = computed(() => {
  const options = groups.value.map(item => ({ value: item.id, label: item.name + ' / #' + item.id }))
  if (group.value && !options.some(o => o.value === group.value)) options.push({ value: group.value, label: '#' + group.value })
  return options
})
function pickAccount(value: unknown) {
  const id = positiveId(value)
  if (scope.value === 'single') single.value = id
  else if (id && !many.value.includes(id)) many.value.push(id)
}
async function search(query: string) {
  controller?.abort()
  const request = new AbortController()
  controller = request
  accountsLoading.value = true
  try {
    const page = await adminAPI.accounts.list(1, 50, { lite: 'true', search: query }, { signal: request.signal })
    if (request.signal.aborted) return
    accounts.value = page.items.map(a => a.id)
    for (const a of page.items) names.value.set(a.id, a.name + ' / #' + a.id + ' · ' + a.platform)
  } catch {
    if (!request.signal.aborted) loadFailed.value = true
  } finally {
    if (!request.signal.aborted) accountsLoading.value = false
  }
}
async function loadTargets() {
  loadFailed.value = false
  void search('')
  groupsLoading.value = true
  try {
    groups.value = (await adminAPI.groups.getAll()).map(g => ({ id: g.id, name: g.name }))
  } catch {
    loadFailed.value = true
  } finally {
    groupsLoading.value = false
  }
}
void loadTargets()
onBeforeUnmount(() => controller?.abort())

// Model discovery can call an upstream catalog. Run only on demand; custom IDs remain valid.
const suggestions = ref<string[]>([])
const modelScope = computed(() => scope.value === 'group' ? group.value : chosen.value[0])
watch([scope, modelScope], () => { suggestions.value = [] })
async function suggestModels() {
  const id = modelScope.value
  const current = scope.value
  if (!id || suggestions.value.length) return
  try {
    const models = current === 'group'
      ? await adminAPI.groups.getModelAllowlistCandidates(id)
      : (await adminAPI.accounts.getAvailableModels(id)).map(m => m.id)
    if (modelScope.value === id && scope.value === current) suggestions.value = models
  } catch {
    // Manual input stays available if the provider does not expose a model catalog.
  }
}
</script>
