<!-- SEERCAT-CUSTOM(model-quality) Only the dedicated, opaque player receives artwork. -->
<template>
  <div ref="container" class="relative flex h-full w-full items-center justify-center overflow-hidden bg-white dark:bg-slate-800">
    <template v-if="valid">
      <iframe
        v-if="visible && !failed"
        :key="replay"
        ref="player"
        :title="label('鹈鹕骑自行车预览', 'Pelican on a bicycle preview')"
        sandbox="allow-scripts"
        referrerpolicy="no-referrer"
        tabindex="-1"
        class="pointer-events-none h-full w-full border-0"
        src="/api/v1/model-quality/player"
        @load="onLoad"
      />
      <button v-if="failed" type="button" class="btn btn-secondary btn-sm" @click.stop="restart">
        {{ label('预览加载失败，点击重试', 'Preview unavailable. Retry') }}
      </button>
      <button
        v-else-if="mode !== 'thumbnail'"
        type="button"
        :aria-label="label('重播动画', 'Replay animation')"
        :title="label('重播动画', 'Replay animation')"
        class="absolute bottom-2 right-2 rounded-full bg-white/90 p-2 text-gray-600 shadow-sm ring-1 ring-black/10 transition hover:text-primary-600 dark:bg-gray-900/90 dark:text-gray-200 dark:ring-white/15"
        @click.stop="restart"
      >
        <Icon name="refresh" size="sm" />
      </button>
    </template>
    <p v-else class="p-4 text-sm text-gray-500">
      {{ label('作品为空或超过预览大小限制', 'Artwork is empty or too large to preview.') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeMount, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ html: string; mode?: 'thumbnail' | 'timeline' }>()
const { locale } = useI18n()
const label = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const container = ref<HTMLElement>()
const player = ref<HTMLIFrameElement>()
const valid = computed(() => !!props.html.trim() && new TextEncoder().encode(props.html).length <= 512 * 1024)
const visible = ref(typeof IntersectionObserver === 'undefined')
const replay = ref(0)
const failed = ref(false)
let observer: IntersectionObserver | undefined
let delivered = false
let timer: ReturnType<typeof setTimeout> | undefined

// The static outer frame offers a one-use channel. Do not broadcast HTML, pass
// credentials, or accept messages from an artwork's nested browsing context.
function onReady(event: MessageEvent) {
  if (event.origin !== 'null' || !player.value || event.source !== player.value.contentWindow ||
      event.data !== 'seercat-player-ready' || delivered || !visible.value || !valid.value) return
  const port = event.ports?.[0]
  if (!port) return
  delivered = true
  clearTimeout(timer)
  port.postMessage(props.html)
  port.close()
}

function onLoad() {
  if (delivered) return
  clearTimeout(timer)
  timer = setTimeout(() => { failed.value = !delivered }, 4000)
}

function restart() {
  clearTimeout(timer)
  delivered = false
  failed.value = false
  replay.value++
}

watch(() => props.html, restart, { flush: 'sync' })
onBeforeMount(() => window.addEventListener('message', onReady))
onMounted(() => {
  if (!container.value || typeof IntersectionObserver === 'undefined') return
  observer = new IntersectionObserver(([entry]) => {
    if (visible.value === entry.isIntersecting) return
    visible.value = entry.isIntersecting
    restart()
  })
  observer.observe(container.value)
})
onBeforeUnmount(() => {
  clearTimeout(timer)
  observer?.disconnect()
  window.removeEventListener('message', onReady)
})
</script>
