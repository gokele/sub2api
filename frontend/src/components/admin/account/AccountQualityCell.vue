<!-- SEERCAT-CUSTOM(model-quality) Only link to the result; no generated HTML in the account list. -->
<template>
  <button
    v-if="summary"
    type="button"
    class="flex max-w-32 flex-col items-start gap-0.5 rounded text-left text-xs hover:underline"
    :title="[t('admin.accounts.quality.review'), summary.model, formatDateTime(summary.created_at)].join(' · ')"
    @click.stop="$router.push({
      path: '/admin/model-quality',
      query: { job_id: String(summary.job_id), result_id: String(summary.id) }
    })"
  >
    <span :class="['rounded px-1.5 py-0.5 font-medium', badgeClasses[rating]]">
      {{ t('admin.accounts.quality.' + rating) }}
    </span>
    <span class="max-w-full truncate text-gray-700 dark:text-gray-300">{{ summary.model }}</span>
    <time :datetime="summary.created_at" class="text-gray-500 dark:text-gray-400">
      {{ formatRelativeTime(summary.created_at) }}
    </time>
  </button>
  <button
    v-else
    type="button"
    class="text-xs text-gray-500 hover:text-primary-600 hover:underline dark:text-gray-400 dark:hover:text-primary-400"
    :title="t('admin.accounts.quality.action')"
    @click.stop="$emit('test')"
  >
    {{ t('admin.accounts.quality.untested') }}
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AccountQualitySummary } from '@/types'
import { formatDateTime, formatRelativeTime } from '@/utils/format'

const props = defineProps<{ summary?: AccountQualitySummary | null }>()
defineEmits<{ test: [] }>()
const { t } = useI18n()
const rating = computed(() => props.summary?.status === 'failed' ? 'failed' : props.summary?.rating || 'unrated')
const badgeClasses = {
  excellent: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300',
  normal: 'bg-sky-100 text-sky-800 dark:bg-sky-900/40 dark:text-sky-300',
  suspect: 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300',
  failed: 'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300',
  unrated: 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
}
</script>
