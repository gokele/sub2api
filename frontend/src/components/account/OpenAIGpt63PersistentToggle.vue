<script setup lang="ts">
// SEERCAT-CUSTOM(gpt63-persistent)
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'

const enabled = defineModel<boolean>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div class="flex items-center justify-between gap-4 border-t border-gray-200 pt-4 dark:border-dark-600">
    <div>
      <div class="input-label mb-0">{{ t('admin.accounts.openai.gpt63PersistentCompat') }}</div>
      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.accounts.openai.gpt63PersistentCompatDesc') }}
      </p>
    </div>
    <Toggle
      v-model="enabled"
      data-testid="openai-gpt63-persistent-compat"
      :aria-label="t('admin.accounts.openai.gpt63PersistentCompat')"
    />
  </div>
</template>
