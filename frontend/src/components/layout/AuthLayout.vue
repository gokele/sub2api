<!-- SEERCAT-CUSTOM(ui-theme): counter scene shared by every sign-in page; slots stay upstream-compatible. -->
<template>
  <div class="station-auth">
    <div class="scene" aria-hidden="true">
      <img :src="artRest" alt="" />
      <transition name="station-fade">
        <img v-if="scene !== 'rest'" :src="artWave" alt="" />
      </transition>
      <transition name="station-fade">
        <img v-if="scene === 'mail'" class="mail" :src="artMail" alt="" />
      </transition>
      <img v-for="(src, name) in faces" v-show="face === name" :key="name" class="face" :src="src" alt="" />
      <i class="glow" style="left: 30.2%; top: 23.3%; width: 13%"></i>
      <i class="glow" style="left: 70.4%; top: 23.3%; width: 13%; animation-delay: -1.3s"></i>
      <i class="glow" style="left: 72.5%; top: 49.7%; width: 8%; animation-delay: -2s"></i>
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
        @focusin="updateFace"
        @focusout="updateFaceSoon"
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
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import artRest from '@/assets/station/auth.webp'
import artWave from '@/assets/station/auth-wave.webp'
import artMail from '@/assets/station/auth-mail.webp'
import faceLook from '@/assets/station/auth-look.webp'
import faceClosed from '@/assets/station/auth-closed.webp'
import facePeek from '@/assets/station/auth-peek.webp'
import '@/styles/station.css'

withDefaults(defineProps<{ wide?: boolean; scene?: 'rest' | 'wave' | 'mail' }>(), {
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

type Face = '' | 'look' | 'closed' | 'peek'
const faces = { look: faceLook, closed: faceClosed, peek: facePeek }
const face = ref<Face>('')
const cardRef = ref<HTMLElement | null>(null)

// Email: look down. Password: eyes closed. Password shown: peek with one eye.
function updateFace() {
  const field = document.activeElement
  if (!(field instanceof HTMLInputElement) || !cardRef.value?.contains(field) || field.type === 'checkbox') {
    face.value = ''
  } else if (field.type === 'password') {
    face.value = 'closed'
  } else {
    face.value = field.autocomplete.includes('password') ? 'peek' : 'look'
  }
}

let focusTimer: ReturnType<typeof setTimeout> | undefined
function updateFaceSoon() {
  clearTimeout(focusTimer)
  focusTimer = setTimeout(updateFace, 30)
}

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
  updateFace()
}

let blinkTimer: ReturnType<typeof setTimeout> | undefined
function scheduleBlink() {
  blinkTimer = setTimeout(() => {
    if (face.value === '') {
      face.value = 'closed'
      clearTimeout(focusTimer)
      focusTimer = setTimeout(updateFace, 130)
    }
    scheduleBlink()
  }, 3000 + Math.random() * 3000)
}

onMounted(() => {
  mountedLayouts += 1
  document.body.classList.add('station-theme')
  appStore.fetchPublicSettings()
  updateFace()
  if (window.matchMedia?.('(prefers-reduced-motion: no-preference)')?.matches) scheduleBlink()
})

onBeforeUnmount(() => {
  clearTimeout(focusTimer)
  clearTimeout(blinkTimer)
  mountedLayouts -= 1
  if (mountedLayouts === 0) document.body.classList.remove('station-theme')
})
</script>

<style scoped>
.station-auth {
  --art-h: max(56.25vw, 110vh, 640px);
  --counter-y: max(300px, 42vh);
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
.scene > img.mail { inset: 24.4444% auto auto 53.75%; width: 12.1875%; height: 25.5556%; }
.scene > img.face {
  --oval: radial-gradient(closest-side, #000 86%, transparent);
  inset: 27.6667% auto auto 43.75%;
  width: 11.4375%;
  height: 13.6667%;
  -webkit-mask: var(--oval);
  mask: var(--oval);
}
.scene::after { position: absolute; inset: 0; background: linear-gradient(transparent 72%, #0d0d12 98%); content: ''; }
.glow {
  position: absolute;
  aspect-ratio: 1;
  border-radius: 50%;
  background: radial-gradient(#ff8a2b88, #ff6a0030 45%, transparent 70%);
  mix-blend-mode: screen;
  transform: translate(-50%, -50%);
  animation: flicker 3.4s infinite alternate;
}
@keyframes flicker { 0% { opacity: 0.35; } 18% { opacity: 0.75; } 24% { opacity: 0.4; } 60% { opacity: 0.9; } 100% { opacity: 0.5; } }
.station-fade-enter-active, .station-fade-leave-active { transition: opacity 0.45s; }
.station-fade-enter-from, .station-fade-leave-to { opacity: 0; }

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
  .glow, .station-card { animation: none; }
}
</style>
