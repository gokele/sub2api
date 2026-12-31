<!-- SEERCAT-CUSTOM(model-quality) · Explicitly opt in to displaying named rows for authorized users. -->
<template>
  <section class="space-y-5 text-gray-900 dark:text-white">
    <div class="card flex items-center justify-between gap-4 p-4 sm:p-6">
      <div>
        <h2 class="font-semibold">{{ l.publicTitle }}</h2>
        <p class="mt-1 text-sm leading-relaxed text-gray-500 dark:text-gray-400">{{ l.scope }}</p>
      </div>
      <Toggle v-if="enabled !== null" data-testid="display-enable" :model-value="enabled"
        :aria-label="l.publicTitle" :disabled="busy || loading || (!enabled && !rows)" @update:model-value="togglePublic" />
    </div>
    <p v-if="loading" role="status" class="text-sm text-gray-500 dark:text-gray-400">{{ l.loading }}</p>
    <p v-else-if="!rows || enabled === null || (failure && !draft)" role="alert" class="text-sm text-red-600 dark:text-red-300">
      {{ failure ? l.failed : l.loadError }}
      <button class="ml-2 underline" type="button" :disabled="busy" @click="load">{{ l.retry }}</button>
    </p>
    <div v-if="rows && enabled !== null && !loading" class="card divide-y divide-gray-100 dark:divide-dark-700">
      <header class="flex flex-wrap items-center justify-between gap-3 px-4 py-4 sm:px-6">
        <h2 class="font-semibold">{{ l.rows }} <span class="ml-1 text-sm font-normal text-gray-500 dark:text-gray-400">{{ rows.length }}</span></h2>
        <button type="button" class="btn btn-primary btn-sm" data-testid="display-add" :disabled="busy" @click="edit()">
          <Icon name="plus" size="sm" />{{ l.add }}
        </button>
      </header>
      <p v-if="!rows.length" class="p-8 text-center text-sm text-gray-500 dark:text-gray-400">{{ l.empty }}</p>
      <div v-for="row in ordered" :key="row.id" class="flex flex-wrap items-center gap-x-4 gap-y-3 px-4 py-4 sm:px-6">
        <div class="min-w-0 flex-1 basis-48">
          <h3 class="break-all text-sm font-medium">{{ row.display_name }}</h3>
          <p class="mt-1 text-xs tabular-nums text-gray-500 dark:text-gray-400">
            {{ l[row.kind] }} #{{ row.target_id }} · {{ l.order }} {{ row.sort_order }}
          </p>
        </div>
        <span class="badge" :class="shared(row) ? 'badge-success' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'">
          {{ !row.visible ? l.hidden : shared(row) ? l.authorized : l.adminOnly }}
        </span>
        <div class="flex items-center gap-2">
          <button type="button" class="btn btn-secondary btn-sm" :data-testid="'display-edit-' + row.id"
            :disabled="busy" @click="edit(row)">{{ l.edit }}</button>
          <button type="button" class="btn btn-ghost btn-sm text-red-600 dark:text-red-300" :data-testid="'display-delete-' + row.id"
            :disabled="busy" @click="confirm = { action: 'delete', row }">{{ l.remove }}</button>
        </div>
      </div>
    </div>

    <BaseDialog :show="!!draft" :title="draft?.id ? l.editRow : l.add" :show-close-button="!busy" @close="closeEdit">
      <form v-if="draft" id="display-editor" class="space-y-4" @submit.prevent="submit">
        <div class="tabs flex" role="group" :aria-label="l.kind">
          <button v-for="kind in kinds" :key="kind" type="button" class="tab flex-1" :class="{'tab-active': draft.kind === kind}"
            :aria-pressed="draft.kind === kind" :data-testid="'display-kind-' + kind" :disabled="busy" @click="changeKind(kind)">
            {{ l[kind] }}
          </button>
        </div>
        <div>
          <Select :key="draft.kind" id="display-target" :model-value="draft.target_id || null" :options="options"
            :remote="draft.kind === 'account'" searchable clearable :loading="searching" :disabled="busy"
            :aria-label="l[draft.kind]" :placeholder="draft.kind === 'group' ? l.selectGroup : l.selectAccount"
            @search="loadTargets" @update:model-value="draft.target_id = positiveId($event) || 0" />
          <p v-if="targetError" role="alert" class="mt-1 text-xs text-red-600 dark:text-red-300">
            {{ l.loadError }} <button type="button" class="underline" @click="loadTargets()">{{ l.retry }}</button>
          </p>
          <p v-else-if="duplicate" role="alert" class="mt-1 text-xs text-red-600 dark:text-red-300">{{ l.duplicate }}</p>
        </div>
        <div>
          <label class="input-label" for="display-name">{{ l.name }}</label>
          <input id="display-name" v-model="draft.display_name" required type="text" class="input" autocomplete="off"
            :aria-invalid="nameSize > 80 || hasControl" aria-describedby="display-name-info" :disabled="busy" />
          <div id="display-name-info" class="mt-1 flex justify-between gap-3 text-xs text-gray-500 dark:text-gray-400">
            <span v-if="hasControl" role="alert" class="text-red-600 dark:text-red-300">{{ l.invalidName }}</span>
            <span v-else>{{ draft.kind === 'group' ? l.nameHint : l.accountHint }}</span>
            <span class="shrink-0 tabular-nums" :class="{'text-red-600 dark:text-red-300': nameSize > 80}">{{ nameSize }}/80</span>
          </div>
        </div>
        <div class="flex flex-wrap items-end justify-between gap-4">
          <div>
            <label class="input-label" for="display-order">{{ l.order }}</label>
            <input id="display-order" v-model.number="draft.sort_order" class="input w-32" type="number"
              min="0" max="999999" step="1" required :disabled="busy" />
          </div>
          <label class="flex items-center gap-2 py-2 text-sm">
            {{ l.visible }}<Toggle v-model="draft.visible" :aria-label="l.visible" data-testid="display-visible" :disabled="busy" />
          </label>
        </div>
        <p v-if="affectsUsers" class="rounded-lg bg-amber-50 p-3 text-sm text-amber-800 dark:bg-amber-900/30 dark:text-amber-200">{{ l.changeHint }}</p>
        <p v-if="failure" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ l.failed }}</p>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="closeEdit">{{ l.cancel }}</button>
          <button type="submit" form="display-editor" data-testid="display-save" class="btn btn-primary" :disabled="busy || !valid">{{ l.save }}</button>
        </div>
      </template>
    </BaseDialog>

    <ConfirmDialog :show="!!confirm" :title="confirm?.action === 'enable' ? l.enable : confirm?.action === 'delete' ? l.remove : l.save"
      :message="confirm?.action === 'enable' ? l.enableHint : confirm?.action === 'delete' ? l.removeHint : l.changeHint"
      :danger="confirm?.action === 'delete'" :confirm-text="l.confirm" :cancel-text="l.cancel"
      @cancel="confirm = null" @confirm="applyConfirmation">
      <p v-if="confirm && confirm.action !== 'enable'" class="break-all text-sm font-medium">
        {{ confirm.row.display_name }} · {{ l[confirm.row.kind] }} #{{ confirm.row.target_id }}
      </p>
    </ConfirmDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { modelQualityAPI as api, type QualityDisplayRow } from '@/api/admin/modelQuality'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { positiveId } from './qualityLabels'

const zh = {
  publicTitle: '用户端分组时间线', scope: '默认关闭。开启后，用户只能查看已授权分组中设为展示的行。账号行始终仅管理员可见。',
  enable: '开启用户端分组时间线？', enableHint: '有该分组权限的用户可以查看展示名称和作品，并取得原始 HTML 源码。作品会在隔离框中自动播放，请先核对展示内容。',
  rows: '时间线展示行', add: '新增展示行', edit: '编辑', editRow: '编辑展示行', remove: '删除',
  empty: '还没有展示行。添加一个分组或账号，设置它在时间线中的名称和顺序。',
  hidden: '已隐藏', authorized: '授权用户可见', adminOnly: '仅管理员可见', group: '分组', account: '账号', kind: '展示类型',
  selectGroup: '搜索并选择分组', selectAccount: '搜索并选择账号', name: '显示名称', order: '排序', visible: '在时间线展示',
  invalidName: '请移除名称中的控制字符。', nameHint: '此名称会显示给有权限的用户，请勿填写内部信息。', accountHint: '账号行只在管理员时间线展示。',
  changeHint: '保存后会立即更改授权用户看到的分组时间线。请确认展示名称和分组无误。',
  removeHint: '只删除这条展示配置，保留原有分组、账号和检测记录。', duplicate: '此对象已有展示行，请直接编辑。',
  loadError: '加载失败，请重试。', failed: '未能确认保存结果，请重试。', loading: '加载中…', retry: '重试',
  confirm: '确认', cancel: '取消', save: '保存'
}
const en: typeof zh = {
  publicTitle: 'Group timeline for users', scope: 'Off by default. Users can only see visible rows for groups they can access. Account rows are always admin-only.',
  enable: 'Enable the group timeline for users?', enableHint: 'Authorized users can see the display names and access the original HTML, which plays in a sandboxed frame. Check the artwork before enabling.',
  rows: 'Timeline rows', add: 'Add row', edit: 'Edit', editRow: 'Edit row', remove: 'Delete',
  empty: 'Add a group or account to set its display name and position on the timeline.',
  hidden: 'Hidden', authorized: 'Authorized users', adminOnly: 'Admins only', group: 'Group', account: 'Account', kind: 'Row type',
  selectGroup: 'Search for a group', selectAccount: 'Search for an account', name: 'Display name', order: 'Order', visible: 'Show on timeline',
  invalidName: 'Remove control characters from the display name.', nameHint: 'Authorized users will see this name. Do not include internal information.', accountHint: 'Account rows only appear on the admin timeline.',
  changeHint: 'Saving immediately changes the timeline for authorized users. Check the group and display name before continuing.',
  removeHint: 'Only this display row will be removed. The group, account and test history will be kept.', duplicate: 'This target already has a row. Edit the existing row.',
  loadError: 'Could not load settings.', failed: 'Could not confirm the change. Please retry.', loading: 'Loading…', retry: 'Retry',
  confirm: 'Confirm', cancel: 'Cancel', save: 'Save'
}
const { locale } = useI18n({ useScope: 'global' })
const l = computed(() => locale.value.startsWith('zh') ? zh : en)
const kinds = ['group', 'account'] as const
type Row = QualityDisplayRow
type Action = { action: 'enable' } | { action: 'save' | 'delete'; row: Row }
const enabled = ref<boolean | null>(null)
const rows = ref<Row[] | null>(null)
const ordered = computed(() => [...(rows.value || [])].sort((a, b) => a.sort_order - b.sort_order || a.id - b.id))
const busy = ref(false)
const loading = ref(false)
const failure = ref(false)
const draft = ref<Row | null>(null)
const confirm = ref<Action | null>(null)
const shared = (row: Row) => enabled.value === true && row.kind === 'group' && row.visible
const affectsUsers = computed(() => !!draft.value && (shared(draft.value) || rows.value?.some(row => row.id === draft.value?.id && shared(row))))
const nameSize = computed(() => Array.from(draft.value?.display_name.trim() || '').length)
const hasControl = computed(() => /\p{Cc}/u.test(draft.value?.display_name.trim() || ''))
const duplicate = computed(() => rows.value?.some(row => row.id !== draft.value?.id && row.kind === draft.value?.kind && row.target_id === draft.value?.target_id))
const valid = computed(() => {
  const row = draft.value
  return row && row.target_id > 0 && !duplicate.value && !hasControl.value && nameSize.value > 0 && nameSize.value <= 80 &&
    Number.isInteger(row.sort_order) && row.sort_order >= 0 && row.sort_order <= 999999
})

async function load() {
  loading.value = true
  failure.value = false
  const [setting, list] = await Promise.allSettled([api.enabled(), api.displayRows()])
  enabled.value = setting.status === 'fulfilled' ? setting.value : null
  rows.value = list.status === 'fulfilled' ? list.value : null
  loading.value = false
}
void load()

const targets = ref<{ value: number; label: string }[]>([])
const options = computed(() => {
  const id = draft.value?.target_id
  if (!id || targets.value.some(t => t.value === id)) return targets.value
  return [{ value: id, label: '#' + id }, ...targets.value]
})
const searching = ref(false)
const targetError = ref(false)
let controller: AbortController | undefined
onBeforeUnmount(() => controller?.abort())
async function loadTargets(query = '') {
  const kind = draft.value?.kind
  if (!kind) return
  controller?.abort()
  const request = new AbortController()
  controller = request
  searching.value = true
  targetError.value = false
  try {
    const results = kind === 'account'
      ? (await adminAPI.accounts.list(1, 50, { lite: 'true', search: query }, { signal: request.signal })).items
      : await adminAPI.groups.getAll()
    if (!request.signal.aborted) targets.value = results.map(t => ({ value: t.id, label: t.name + ' / #' + t.id }))
  } catch {
    if (!request.signal.aborted) targetError.value = true
  } finally {
    if (!request.signal.aborted) searching.value = false
  }
}
function edit(row?: Row) {
  failure.value = false
  draft.value = row ? { ...row } : { id: 0, kind: 'group', target_id: 0, display_name: '', sort_order: 0, visible: false }
  targets.value = []
  void loadTargets()
}
function changeKind(kind: Row['kind']) {
  if (!draft.value || draft.value.kind === kind) return
  Object.assign(draft.value, { kind, target_id: 0, display_name: '', visible: false })
  targets.value = []
  void loadTargets()
}
function closeEdit() {
  if (busy.value) return
  controller?.abort()
  draft.value = null
  failure.value = false
}
function togglePublic(value: boolean) {
  if (busy.value || enabled.value === null) return
  if (value && rows.value) confirm.value = { action: 'enable' }
  if (!value) void apply({ action: 'disable' })
}
function submit() {
  if (!draft.value || !valid.value || busy.value) return
  const row = { ...draft.value, display_name: draft.value.display_name.trim() }
  if (affectsUsers.value) confirm.value = { action: 'save', row }
  else void apply({ action: 'save', row })
}
function applyConfirmation() {
  if (confirm.value) void apply(confirm.value)
}
async function apply(change: Action | { action: 'disable' }) {
  if (busy.value) return
  confirm.value = null
  busy.value = true
  failure.value = false
  try {
    if (change.action === 'delete') {
      await api.deleteDisplayRow(change.row.id)
      rows.value = (rows.value || []).filter(row => row.id !== change.row.id)
    } else if (change.action === 'save') {
      const saved = await api.saveDisplayRow(change.row)
      rows.value = [...(rows.value || []).filter(row => row.id !== saved.id), saved]
      controller?.abort()
      draft.value = null
    } else {
      const next = change.action === 'enable'
      await api.setEnabled(next)
      enabled.value = next
    }
  } catch {
    // On an interrupted switch request, don't assume that the server kept the previous state.
    if (change.action === 'enable' || change.action === 'disable') await load()
    failure.value = true
  } finally {
    busy.value = false
  }
}
</script>
