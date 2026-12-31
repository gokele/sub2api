<!-- SEERCAT-CUSTOM(model-quality) — authenticated, read-only group timeline. -->
<template>
  <AppLayout>
    <div class="min-w-0 w-full text-gray-900 dark:text-white">
      <h1 class="mb-4 text-lg font-semibold lg:hidden">{{ t('nav.modelQualityTimeline') }}</h1>
      <QualityTimeline v-if="access === 'enabled'" mode="user" />
      <div v-else class="card px-4 py-12 text-center text-sm text-gray-500 dark:text-dark-400" role="status">
        {{ access === 'checking' ? t('common.loading') : t('nav.modelQualityUnavailable') }}
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import QualityTimeline from '@/components/admin/quality/QualityTimeline.vue'
import { useModelQualityTimelineAccess } from '@/composables/useModelQualityTimelineAccess'

const { t } = useI18n()
const access = useModelQualityTimelineAccess('page')
</script>
