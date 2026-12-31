<!-- SEERCAT-CUSTOM(model-quality) — keep the drawing in an unprivileged image frame. -->
<template>
  <div class="relative flex h-full w-full items-center justify-center overflow-hidden bg-white dark:bg-slate-800">
    <template v-if="preview.srcdoc">
      <iframe
        :key="replay"
        :title="label('鹈鹕骑自行车预览', 'Pelican on a bicycle preview')"
        sandbox=""
        referrerpolicy="no-referrer"
        loading="lazy"
        tabindex="-1"
        class="pointer-events-none h-full w-full border-0"
        :srcdoc="preview.srcdoc"
      />
      <button
        v-if="preview.animated && mode !== 'thumbnail'"
        type="button"
        :aria-label="label('重播动画', 'Replay animation')"
        :title="label('重播动画', 'Replay animation')"
        class="absolute bottom-2 right-2 rounded-full bg-white/90 p-2 text-gray-600 shadow-sm ring-1 ring-black/10 transition hover:text-primary-600 dark:bg-gray-900/90 dark:text-gray-200 dark:ring-white/15"
        @click.stop="replay++"
      >
        <Icon name="refresh" size="sm" />
      </button>
      <span
        v-else-if="mode !== 'thumbnail'"
        class="absolute bottom-2 left-2 max-w-[90%] rounded bg-slate-900/75 px-2 py-1 text-xs text-white"
      >
        {{ preview.scripted
          ? label('脚本已禁用，仅显示静态画面', 'Scripts disabled. Showing a static image.')
          : label('未检测到动画', 'No animation detected') }}
      </span>
    </template>
    <p v-else class="max-w-xs p-4 text-center text-sm text-gray-500 dark:text-gray-400">
      {{ preview.error === 'limit'
        ? mode
          ? label('图形过大或过于复杂', 'Drawing too large or complex.')
          : label('图形过大或过于复杂，请查看源码', 'Drawing too large or complex. View the source instead.')
        : preview.scripted
          ? label('脚本已禁用，无法生成预览', 'Scripts disabled. No drawing to preview.')
          : label('未找到可预览的 SVG 图形', 'No previewable SVG drawing found') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { buildQualityPreview } from './qualityPreview'

const props = defineProps<{ html: string; mode?: 'thumbnail' | 'timeline' }>()
const { locale } = useI18n()
const label = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const preview = computed(() => buildQualityPreview(props.html))
const replay = ref(0)
</script>
