<!-- SEERCAT-CUSTOM(ui-theme): orbital relay shared by every sign-in page; slots stay upstream-compatible. -->
<template>
  <div class="station-auth">
    <div class="scene" aria-hidden="true">
      <img :src="authArt" alt="" />
      <StationDial class="aperture" :mode="dialMode" />
    </div>

    <header class="top">
      <router-link v-if="settingsLoaded" to="/home" class="brand" :title="t('station.backHome')">
        <img :src="siteLogo || '/logo.svg'" alt="Logo" />
        <span>{{ siteName }}</span>
      </router-link>
      <span v-else></span>
      <div class="page-switch"><slot name="footer" /></div>
    </header>

    <main class="counter">
      <div
        ref="cardRef"
        class="station-card"
        :class="{ wide }"
        @focusin="updateFieldMode"
        @focusout="fieldMode = null"
        @mousedown="keepFieldFocus"
        @click="handleCardClick"
      >
        <div class="body"><slot /></div>
        <slot name="stub" />
      </div>
      <p class="legal">&copy; {{ currentYear }} {{ siteName }}<template v-if="siteSubtitle"> · {{ siteSubtitle }}</template></p>
    </main>
  </div>
</template>

<script lang="ts">
// Dialogs on these pages are teleported to <body>, so the palette is applied there.
// Counted because the next page mounts before the previous one unmounts.
let mountedLayouts = 0
</script>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import StationDial from '@/components/station/StationDial.vue'
import authArt from '@/assets/station/auth.webp'
import '@/styles/station.css'

const props = withDefaults(defineProps<{ wide?: boolean; scene?: 'rest' | 'wave' | 'mail' }>(), {
  wide: false,
  scene: 'rest'
})

const { t } = useI18n()
const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => {
  const subtitle = appStore.cachedPublicSettings?.site_subtitle || ''
  return subtitle === 'Subscription to API Conversion Platform' ? '' : subtitle // stock text, not customised
})
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const currentYear = computed(() => new Date().getFullYear())

const sceneModes = { rest: 'idle', wave: 'ready', mail: 'mail' } as const
const fieldMode = ref<'focus' | 'closed' | 'partial' | null>(null)
const dialMode = computed(() => fieldMode.value ?? sceneModes[props.scene])
const cardRef = ref<HTMLElement | null>(null)

function updateFieldMode() {
  const field = document.activeElement
  if (!(field instanceof HTMLInputElement) || !cardRef.value?.contains(field) || field.type === 'checkbox') {
    fieldMode.value = null
  } else if (field.type === 'password') {
    fieldMode.value = 'closed'
  } else {
    fieldMode.value = field.autocomplete.includes('password') ? 'partial' : 'focus'
  }
}

// A successful submission can remove the focused input without firing focusout.
watch(() => props.scene, updateFieldMode, { flush: 'post' })

// The show/hide eye button sits next to its password field: keep the caret there.
// Uses the event path because toggling replaces the clicked icon before the event bubbles here.
function passwordFieldFor(event: MouseEvent) {
  const button = event.composedPath().find((node) => node instanceof HTMLButtonElement && node.type === 'button') as
    | HTMLButtonElement
    | undefined
  return button?.parentElement?.querySelector<HTMLInputElement>(':scope > input[autocomplete*="password"]') ?? null
}
function keepFieldFocus(event: MouseEvent) {
  if (passwordFieldFor(event)) event.preventDefault()
}
async function handleCardClick(event: MouseEvent) {
  const field = passwordFieldFor(event)
  if (!field) return
  await nextTick()
  field.focus()
  updateFieldMode()
}

onMounted(() => {
  mountedLayouts += 1
  document.body.classList.add('station-theme')
  appStore.fetchPublicSettings()
  updateFieldMode()
})

onBeforeUnmount(() => {
  mountedLayouts -= 1
  if (mountedLayouts === 0) document.body.classList.remove('station-theme')
})
</script>

<style scoped>
.station-auth {
  --art-h: max(56.25vw, 110vh, 640px);
  --counter-y: max(300px, 42vh, calc(var(--art-h) * .38));
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  background: #0d0d12;
}
.scene {
  position: absolute;
  top: calc(var(--counter-y) - var(--art-h) * 0.479);
  left: 50%;
  height: var(--art-h);
  aspect-ratio: 16/9;
  transform: translateX(-50%);
}
.scene > img { position: absolute; inset: 0; width: 100%; max-width: none; height: 100%; }
.scene > .aperture {
  position: absolute;
  left: 50%;
  top: 35%;
  width: 9.4%;
  height: auto;
  aspect-ratio: 1;
  transform: translate(-50%, -50%);
}
.scene::after { position: absolute; inset: 0; background: linear-gradient(transparent 72%, #0d0d12 98%); content: ''; }

.top {
  position: relative;
  z-index: 3;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  max-width: 1280px;
  height: 88px;
  margin: auto;
  padding-inline: 36px;
  color: #fff;
}
.brand { display: flex; align-items: center; gap: 10px; min-width: 0; font: 700 20px var(--station-round); }
.brand img { width: 40px; height: 40px; flex: none; border-radius: 10px; object-fit: contain; }
.brand span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.page-switch { flex: none; white-space: nowrap; }
.page-switch :deep(> *) {
  padding: 9px 20px;
  border: 1px solid #ffffff40;
  border-radius: 20px;
  background: #0d0d12d9;
  color: #ddd9e2;
  font-size: 14px;
}
.page-switch :deep(a), .page-switch :deep(button) { color: var(--station-glow); }

.counter {
  position: relative;
  z-index: 2;
  display: grid;
  justify-items: center;
  padding: calc(var(--counter-y) - 78px) 16px 32px;
}
.station-card {
  width: min(440px, 100%);
  filter: drop-shadow(0 18px 30px #0009);
  animation: rise 0.5s cubic-bezier(0.2, 0.9, 0.3, 1);
}
@keyframes rise { from { opacity: 0; transform: translateY(40px); } }
.body { min-width: 0; padding: 26px 30px 28px; border-radius: 22px; background: #fff; }
.legal { max-width: 440px; margin-top: 24px; color: #aaa5b3; font-size: 12px; text-align: center; }

.wide { display: grid; grid-template-columns: minmax(0, 1fr) 250px; width: min(860px, 100%); }
.wide .body {
  --notch: radial-gradient(circle 11px at 100% 0, transparent 98%, #000) 0 0/100% 51% no-repeat,
    radial-gradient(circle 11px at 100% 100%, transparent 98%, #000) 0 100%/100% 51% no-repeat;
  border-radius: 22px 0 0 22px;
  -webkit-mask: var(--notch);
  mask: var(--notch);
}
@media (max-width: 820px) {
  .station-auth { --art-h: 640px; --counter-y: 270px; }
  .top { height: 72px; padding-inline: 20px; }
  .counter { padding-top: calc(var(--counter-y) - 62px); }
  .body { padding: 22px 20px 24px; }
  .wide { grid-template-columns: minmax(0, 1fr); }
  .wide .body { border-radius: 22px 22px 0 0; -webkit-mask: none; mask: none; }
  .page-switch :deep(> *) { padding: 8px 14px; font-size: 13px; }
}
@media (prefers-reduced-motion: reduce) {
  .station-card { animation: none; }
}
</style>
