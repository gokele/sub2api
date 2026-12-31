<template>
  <!-- 窄屏两列网格铺满宽度，sm 起恢复单行流式排布 -->
  <div class="grid w-full grid-cols-2 gap-3 sm:flex sm:w-auto sm:flex-wrap sm:items-center">
    <SearchInput
      :model-value="searchQuery"
      :placeholder="t('admin.accounts.searchAccounts')"
      class="col-span-2 sm:w-52"
      @update:model-value="$emit('update:searchQuery', $event)"
      @search="$emit('change')"
    />
    <Select :model-value="filters.platform" class="min-w-0 sm:w-40" :options="pOpts" @update:model-value="updatePlatform" @change="$emit('change')" />
    <Select :model-value="filters.type" class="min-w-0 sm:w-40" :options="tOpts" @update:model-value="updateType" @change="$emit('change')" />
    <Select :model-value="filters.status" class="min-w-0 sm:w-40" :options="sOpts" @update:model-value="updateStatus" @change="$emit('change')" />
    <Select :model-value="filters.privacy_mode" class="min-w-0 sm:w-48" :options="privacyOpts" @update:model-value="updatePrivacyMode" @change="$emit('change')" />
    <Select :model-value="filters.group" class="col-span-2 min-w-0 sm:w-40" :options="gOpts" @update:model-value="updateGroup" @change="$emit('change')" />
    <!-- SEERCAT-CUSTOM(model-quality) -->
    <button
      type="button"
      data-testid="quality-toggle"
      class="btn btn-secondary col-span-2"
      :aria-expanded="showQualityFilters"
      @click="toggleQualityFilters"
    >
      <Icon name="beaker" size="sm" />
      {{ t(showQualityFilters ? 'admin.accounts.quality.clear' : 'admin.accounts.quality.filter') }}
    </button>
    <template v-if="showQualityFilters">
      <input
        type="search"
        maxlength="200"
        class="input min-w-0 sm:w-52"
        :value="filters.quality_model"
        :aria-label="t('admin.accounts.quality.model')"
        :placeholder="t('admin.accounts.quality.model')"
        @input="updateQuality({ quality_model: ($event.target as HTMLInputElement).value.trim() })"
      />
      <Select
        :model-value="filters.quality_rating || ''"
        class="min-w-0 sm:w-40"
        :options="qualityOptions"
        @update:model-value="updateQuality({ quality_rating: $event })"
      />
      <span v-if="filters.quality_model && !filters.quality_rating" class="col-span-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.accounts.quality.modelHint') }}
      </span>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Icon from '@/components/icons/Icon.vue'
import type { AdminGroup } from '@/types'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
const props = defineProps<{ searchQuery: string; filters: Record<string, any>; groups?: AdminGroup[] }>()
const emit = defineEmits(['update:searchQuery', 'update:filters', 'change']); const { t } = useI18n()
const updatePlatform = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, platform: value }) }
const updateType = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, type: value }) }
const updateStatus = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, status: value }) }
const updatePrivacyMode = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, privacy_mode: value }) }
const updateGroup = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, group: value }) }
// SEERCAT-CUSTOM(model-quality) Model alone selects the summary; only a rating narrows the result set.
const showQualityFilters = ref(Boolean(props.filters.quality_model || props.filters.quality_rating))
const qualityOptions = computed(() => [
  { value: '', label: t('admin.accounts.quality.all') },
  ...['excellent', 'normal', 'suspect', 'unrated', 'failed', 'untested'].map(value => ({
    value, label: t('admin.accounts.quality.' + value)
  }))
])
const updateQuality = (changes: Record<string, unknown>) => {
  emit('update:filters', { ...props.filters, ...changes })
  emit('change')
}
const toggleQualityFilters = () => {
  showQualityFilters.value = !showQualityFilters.value
  if (!showQualityFilters.value && (props.filters.quality_model || props.filters.quality_rating)) {
    updateQuality({ quality_model: '', quality_rating: '' })
  }
}
const pOpts = computed(() => [{ value: '', label: t('admin.accounts.allPlatforms') }, ...CONCRETE_PLATFORM_OPTIONS])
const tOpts = computed(() => [{ value: '', label: t('admin.accounts.allTypes') }, { value: 'oauth', label: t('admin.accounts.oauthType') }, { value: 'setup-token', label: t('admin.accounts.setupToken') }, { value: 'apikey', label: t('admin.accounts.apiKey') }, { value: 'bedrock', label: 'AWS Bedrock' }])
const sOpts = computed(() => [{ value: '', label: t('admin.accounts.allStatus') }, { value: 'active', label: t('admin.accounts.status.active') }, { value: 'inactive', label: t('admin.accounts.status.inactive') }, { value: 'error', label: t('admin.accounts.status.error') }, { value: 'rate_limited', label: t('admin.accounts.status.rateLimited') }, { value: 'temp_unschedulable', label: t('admin.accounts.status.tempUnschedulable') }, { value: 'unschedulable', label: t('admin.accounts.status.unschedulable') }])
const privacyOpts = computed(() => [
  { value: '', label: t('admin.accounts.allPrivacyModes') },
  { value: '__unset__', label: t('admin.accounts.privacyUnset') },
  { value: 'training_off', label: 'Privacy' },
  { value: 'training_set_cf_blocked', label: 'CF' },
  { value: 'training_set_failed', label: 'Fail' }
])
const gOpts = computed(() => [
  { value: '', label: t('admin.accounts.allGroups') },
  { value: 'ungrouped', label: t('admin.accounts.ungroupedGroup') },
  ...(props.groups || []).map(g => ({ value: String(g.id), label: g.name }))
])
</script>
