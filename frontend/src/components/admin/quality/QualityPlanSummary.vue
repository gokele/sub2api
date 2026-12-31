<!-- SEERCAT-CUSTOM(model-quality) · Manual checks and schedules use the same server-selected first account. -->
<template>
  <div v-if="group" class="space-y-1">
    <p v-if="plan.first_account_id" class="break-all" data-testid="quality-first-account">
      {{ l.firstAccount }} · <strong>{{ plan.first_account_name }} #{{ plan.first_account_id }}</strong>
    </p>
    <p class="text-xs leading-relaxed text-gray-600 dark:text-gray-300">{{ l.groupRule }}</p>
  </div>
  <dl class="grid grid-cols-3 gap-2 rounded-xl bg-gray-50 p-4 text-xs dark:bg-dark-900">
    <div v-for="(count, name) in {eligible: plan.eligible, skip: plan.skipped, plan: plan.requests}" :key="name">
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
  <p v-if="!plan.requests" role="alert" class="text-amber-700 dark:text-amber-300">{{ group ? l.groupUnavailable : l.unavailable }}</p>
  <p v-else-if="plan.skipped && !skipReasons.length">{{ l.skippedHelp }}</p>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { QualityPlan } from '@/api/admin/modelQuality'
import { qualityReason, useQualityLabels } from './qualityLabels'

const props = defineProps<{ group?: number; plan: QualityPlan }>()
const l = useQualityLabels()
const skipReasons = computed(() => Object.entries(props.plan.skip_reasons ?? {}).filter(([, count]) => count > 0))
</script>
