<!-- SEERCAT-CUSTOM(ui-theme): orbital relay shared by every sign-in page; slots stay upstream-compatible. -->
<template>
  <div class="station-auth" :class="{ split, 'with-ticket': wide }">
    <div class="visual" aria-hidden="true">
      <div class="scene">
        <img :src="split ? splitArt : authArt" alt="" />
        <StationDial class="aperture" :mode="dialMode" />
      </div>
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
    </main>
    <p class="legal">&copy; {{ currentYear }} {{ siteName }}<template v-if="siteSubtitle"> · {{ siteSubtitle }}</template></p>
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
import { customSiteSubtitle, publicSiteName } from '@/utils/siteSeo' // SEERCAT-CUSTOM(seo)
import { sanitizeUrl } from '@/utils/url'
import StationDial from '@/components/station/StationDial.vue'
import authArt from '@/assets/station/auth.webp'
import splitArt from '@/assets/station/auth-split.webp'
import '@/styles/station.css'

const props = withDefaults(defineProps<{ split?: boolean; wide?: boolean; scene?: 'rest' | 'wave' | 'mail' }>(), {
  split: false,
  wide: false,
  scene: 'rest'
})

const { t } = useI18n()
const appStore = useAppStore()

const siteName = computed(() => publicSiteName(appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => customSiteSubtitle(appStore.cachedPublicSettings?.site_subtitle))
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
  padding: calc(var(--counter-y) - 78px) 16px 0;
}
.station-card {
  width: min(440px, 100%);
  filter: drop-shadow(0 18px 30px #0009);
  animation: rise 0.5s cubic-bezier(0.2, 0.9, 0.3, 1);
}
@keyframes rise { from { opacity: 0; transform: translateY(40px); } }
.body { min-width: 0; padding: 26px 30px 28px; border-radius: 22px; background: #fff; }
.legal { position: relative; max-width: 440px; margin: 24px auto 0; padding: 0 16px 32px; color: #aaa5b3; font-size: 12px; text-align: center; overflow-wrap: anywhere; }

.wide { display: grid; grid-template-columns: minmax(0, 1fr) 250px; width: min(860px, 100%); }
.wide .body {
  --notch: radial-gradient(circle 11px at 100% 0, transparent 98%, #000) 0 0/100% 51% no-repeat,
    radial-gradient(circle 11px at 100% 100%, transparent 98%, #000) 0 100%/100% 51% no-repeat;
  border-radius: 22px 0 0 22px;
  -webkit-mask: var(--notch);
  mask: var(--notch);
}
/* Keep the panorama centred on the instrument, independent of form height. */
.split {
  --form-width: min(440px, 46vw);
  display: grid;
  grid-template-columns: minmax(0, 1fr) var(--form-width);
  grid-template-rows: auto 1fr auto;
  align-items: center;
  column-gap: clamp(24px, 5vw, 92px);
  min-height: 100svh;
  padding-inline: max(5vw, (100% - 1320px) / 2);
}
.split.with-ticket { --form-width: clamp(520px, 51vw, 636px); }
.split .top { grid-area: 1 / 1 / 2 / -1; width: 100%; max-width: none; height: clamp(64px, 9svh, 88px); padding: 0; }
.split .visual {
  position: relative;
  grid-area: 2 / 1;
  align-self: stretch;
  container-type: inline-size;
  pointer-events: none;
}
.split .scene {
  top: 50%;
  left: 50%;
  width: 175vw;
  width: min(416cqi, 365svh);
  height: auto;
  aspect-ratio: 16/5;
  transform: translate(-36%, -50%);
  mask-image: linear-gradient(transparent, #000 12% 85%, transparent), linear-gradient(90deg, transparent, #000 10% 90%, transparent);
  mask-composite: intersect;
}
.split .scene::after { display: none; }
.split .scene > .aperture { left: 36%; top: 50%; width: 5.22%; }
.split .counter { grid-area: 2 / 2; min-width: 0; padding: 0; grid-template-columns: minmax(0,1fr); }
.split .station-card { width: 100%; }
.split .wide { grid-template-columns: minmax(0,1fr) clamp(144px, 14vw, 180px); }
.split .legal { grid-area: 3 / 1 / 4 / -1; max-width: 100%; margin: 0; padding: 16px 0 22px; color: #ccc8d4; }
@media (max-height: 780px) {
  .split .top { height: 60px; }
  .split .body { padding: 18px 24px 20px; }
  .split .legal { padding-block: 12px 14px; }
}
@media (max-width: 820px) {
  .station-auth { --art-h: 640px; --counter-y: 270px; }
  .top { height: 72px; padding-inline: 20px; }
  .counter { padding-top: calc(var(--counter-y) - 62px); }
  .body { padding: 22px 20px 24px; }
  .split { display: flex; flex-direction: column; padding-inline: 16px; }
  .split .top { order: -1; margin: 0; height: 60px; }
  .split .visual { --scene-space: clamp(106px, 17svh, 180px); width: 100%; height: var(--scene-space); flex: none; margin-top: auto; }
  .split .scene { width: calc(var(--scene-space) * 5.7); }
  .split .counter { width: min(100%, 460px); }
  .split .legal { margin-top: auto; padding-block: 10px 12px; }
  .split .body { padding: 18px 20px 20px; }
  .page-switch :deep(> *) { padding: 8px 14px; font-size: 13px; }
}
@media (max-width: 820px), (max-width: 1000px) and (orientation: portrait) {
  .split.with-ticket { --form-width: min(440px, 46vw); }
  .split .wide, .wide { grid-template-columns: minmax(0, 1fr); }
  .wide .body { border-radius: 22px 22px 0 0; -webkit-mask: none; mask: none; }
}
@media (max-width: 380px) {
  .split { padding-inline: 8px; }
  .split .body { padding-inline: 14px; }
}
@media (max-width: 820px) and (max-height: 890px) {
  .split.with-ticket .visual { --scene-space: clamp(90px, 13svh, 114px); }
  .split.with-ticket:has(.station-providers) .visual { --scene-space: 80px; }
  .split .body { padding-block: 14px; }
  .split .legal { padding-block: 6px 8px; }
}
@media (max-width: 820px) and (max-height: 740px) {
  .split .visual { --scene-space: 88px; }
}
@media (max-height: 750px) {
  .split .legal { padding-block: 8px; }
}
@media (prefers-reduced-motion: reduce) {
  .station-card { animation: none; }
}
</style>
