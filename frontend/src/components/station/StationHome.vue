<!-- SEERCAT-CUSTOM(ui-theme): default home page. Custom and compact home modes stay in HomeView. -->
<template>
  <div ref="homeRef" class="station-home">
    <header class="top" :class="{ solid: scrolled }">
      <div class="wrap">
        <span class="brand"><img :src="siteLogo || '/logo.svg'" alt="Logo" /><span>{{ siteName }}</span></span>
        <nav class="sections">
          <a href="#steps" :aria-current="current === 'steps' || undefined" @click.prevent="scrollTo('steps')">{{ t('station.nav.steps') }}</a>
          <a href="#guide" :aria-current="current === 'guide' || undefined" @click.prevent="scrollTo('guide')">{{ t('station.nav.guide') }}</a>
          <a href="#faq" :aria-current="current === 'faq' || undefined" @click.prevent="scrollTo('faq')">{{ t('station.nav.faq') }}</a>
        </nav>
        <div class="actions dark">
          <LocaleSwitcher />
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" :title="t('home.viewDocs')" :aria-label="t('home.viewDocs')">
            <Icon name="book" size="md" />
          </a>
          <router-link v-if="showModelPlaza" to="/model-plaza" :title="t('nav.modelPlaza')" :aria-label="t('nav.modelPlaza')">
            <Icon name="grid" size="md" />
          </router-link>
          <router-link class="enter" :to="isAuthenticated ? dashboardPath : '/login'">
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </div>
    </header>

    <section ref="heroRef" class="hero" @pointermove="trackPointer" @pointerleave="resetPointer">
      <div class="art">
        <div ref="panRef" class="pan">
          <picture>
            <source media="(max-width: 900px)" :srcset="artHeroMobile" />
            <img :src="artHero" :alt="t('station.artAlt')" fetchpriority="high" />
          </picture>
          <button
            ref="relayRef"
            type="button"
            class="relay"
            :aria-label="t('station.tune')"
            :title="t('station.tune')"
            @click="tune"
          >
            <StationDial :mode="broadcasting ? 'ready' : 'idle'" />
          </button>
          <output aria-live="polite">
            <span v-if="broadcasting" :key="line" class="signal">{{ lines[line] }}</span>
          </output>
        </div>
      </div>
      <div class="shade"></div>
      <canvas ref="skyRef" aria-hidden="true"></canvas>

      <div class="wrap">
        <div class="say">
          <h1><span>{{ t('station.headline') }}</span><em>{{ t('station.emphasis') }}</em></h1>
          <p>{{ siteSubtitle || t('station.intro') }}</p>
          <router-link class="go" :to="startPath">{{ startLabel }}</router-link>
          <a class="more" href="#guide" @click.prevent="scrollTo('guide')">{{ t('station.seeGuide') }}</a>
        </div>
      </div>

      <StationRidge class="hero-ridge" />
    </section>

    <div class="wrap dock">
      <div class="endpoint">
        <span>{{ t('station.endpoint') }}</span>
        <code>{{ endpoint }}</code>
        <button type="button" @click="copyEndpoint">{{ copyLabel }}</button>
        <i aria-hidden="true"></i>
        <a v-for="name in guideClients" :key="name" href="#guide" @click.prevent="openGuide(name)">{{ name }}</a>
      </div>
    </div>

    <section id="steps" class="steps">
      <StationScenery :src="artOutpost" :lamps="LAMPS" />
      <div class="wrap">
        <div class="scene-head">
          <h2 data-reveal>{{ t('station.steps.title') }}</h2>
          <p data-reveal style="--i: 1">{{ t('station.steps.lead') }}</p>
        </div>
        <div class="grid-steps" @pointermove="tilt" @pointerout="untilt">
          <article v-for="(step, index) in steps" :key="step.name" :class="step.name" data-reveal="card" :style="{ '--i': index % 2 }">
            <img :src="step.art" alt="" loading="lazy" />
            <div>
              <h3>{{ index + 1 }}. {{ t(`station.steps.${step.name}`) }}</h3>
              <p>{{ t(`station.steps.${step.name}Desc`) }}</p>
            </div>
          </article>
        </div>
      </div>
    </section>

    <StationGuide v-model:client="guideClient" :base-url="baseUrl" />
    <StationFaq />

    <section class="end">
      <StationRidge class="end-ridge" />
      <div class="end-art" data-drift aria-hidden="true">
        <picture>
          <source media="(max-width: 900px)" :srcset="artHeroMobile" />
          <img :src="artHero" alt="" loading="lazy" />
        </picture>
        <StationDial class="end-dial" />
      </div>
      <div class="wrap">
        <h2 data-reveal>{{ t('station.end.title1') }}<br />{{ t('station.end.title2') }}</h2>
        <router-link class="go" :to="startPath">{{ startLabel }}</router-link>
      </div>
    </section>

    <footer>
      <span>&copy; {{ new Date().getFullYear() }} {{ siteName }}</span>
      <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
      <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import artHero from '@/assets/station/hero.webp'
import artHeroMobile from '@/assets/station/hero-mobile.webp'
import StationDial from './StationDial.vue'
import artTicket from '@/assets/station/ticket.webp'
import artEnergy from '@/assets/station/energy.webp'
import artKey from '@/assets/station/key.webp'
import artTerminal from '@/assets/station/terminal.webp'
import artOutpost from '@/assets/station/outpost.webp'
import StationFaq from './StationFaq.vue'
import StationGuide from './StationGuide.vue'
import StationRidge from './StationRidge.vue'
import { useGuideClients, type GuideClient } from './guideClients'
import StationScenery from './StationScenery.vue'
import { canAnimate, createDrift, useReveal } from './stationMotion'
import { createSky } from './stationSky'
import '@/styles/station.css'

const props = defineProps<{
  siteName: string
  siteLogo: string
  siteSubtitle: string
  docUrl: string
  githubUrl: string
  apiBaseUrl: string
  isAuthenticated: boolean
  dashboardPath: string
  registrationEnabled: boolean
  showModelPlaza: boolean
}>()
const { t } = useI18n()

const startPath = computed(() =>
  props.isAuthenticated ? props.dashboardPath : props.registrationEnabled ? '/register' : '/login'
)
const startLabel = computed(() =>
  props.isAuthenticated ? t('home.goToDashboard') : props.registrationEnabled ? t('station.getKey') : t('home.login')
)
const animated = canAnimate()
const homeRef = ref<HTMLElement | null>(null)
useReveal(homeRef)

function scrollTo(id: string) {
  document.getElementById(id)?.scrollIntoView({ behavior: animated ? 'smooth' : 'auto' })
}
const guideClients = useGuideClients()
const guideClient = ref<GuideClient>('Claude Code')
function openGuide(name: GuideClient) {
  guideClient.value = name
  scrollTo('guide')
}

// Sticky header: solid after the first screen starts moving, with the current section marked.
const scrolled = ref(false)
const current = ref('')
function followScroll() {
  scrolled.value = window.scrollY > 24
  const line = window.innerHeight * 0.45
  current.value = ['faq', 'guide', 'steps'].find((id) => {
    const top = document.getElementById(id)?.getBoundingClientRect().top
    return top !== undefined && top <= line
  }) ?? ''
}

// The first transmission follows the visitor's local time. Later ones are API tips.
const line = ref(-1)
const broadcasting = ref(false)
const lines = computed(() => {
  const hour = new Date().getHours()
  const greeting = hour < 5 || hour >= 22 ? 'night' : hour < 11 ? 'morning' : hour < 18 ? 'day' : 'evening'
  return [greeting, 'endpoint', 'group', 'key'].map(name => t(`station.talk.${name}`))
})
let signalTimer: ReturnType<typeof setTimeout> | undefined
function tune() {
  line.value = (line.value + 1) % lines.value.length
  broadcasting.value = true
  clearTimeout(signalTimer)
  signalTimer = setTimeout(() => (broadcasting.value = false), 3500)
}

const heroRef = ref<HTMLElement | null>(null)
const panRef = ref<HTMLElement | null>(null)
const relayRef = ref<HTMLButtonElement | null>(null)
const skyRef = ref<HTMLCanvasElement | null>(null)
const pointer = { x: 0, y: 0 }
const drift = { x: 0, y: 0 }

function trackPointer(event: PointerEvent) {
  if (!animated || !relayRef.value || event.pointerType === 'touch') return
  pointer.x = event.clientX / window.innerWidth - 0.5
  pointer.y = event.clientY / window.innerHeight - 0.5
  const box = relayRef.value.getBoundingClientRect()
  const dx = event.clientX - box.left - box.width / 2
  const dy = event.clientY - box.top - box.height / 2
  const distance = Math.max(1, box.width, Math.hypot(dx, dy))
  const style = relayRef.value.style
  style.setProperty('--bearing', `${pointer.x * 100}deg`)
  style.setProperty('--aim-x', `${dx / distance * 10}%`)
  style.setProperty('--aim-y', `${dy / distance * 10}%`)
}
function resetPointer() {
  pointer.x = pointer.y = 0
  for (const name of ['--bearing', '--aim-x', '--aim-y']) relayRef.value?.style.removeProperty(name)
}

// Steps and endpoint
const steps = [
  { name: 'ticket', art: artTicket },
  { name: 'energy', art: artEnergy },
  { name: 'key', art: artKey },
  { name: 'terminal', art: artTerminal }
]
const LAMPS: [number, number, number][] = [
  [86.1, 78.7, 9], [72.4, 70.8, 7], [56.8, 67.2, 6], [50.8, 68.8, 5.5], [46, 63.5, 5], [38.2, 57.2, 4.5], [5.3, 54, 7]
]

// Cards lean towards the pointer.
function tilt(event: PointerEvent) {
  const card = (event.target as HTMLElement).closest('article')
  if (!animated || !card || event.pointerType !== 'mouse') return
  const box = card.getBoundingClientRect()
  const x = (event.clientX - box.left) / box.width
  const y = (event.clientY - box.top) / box.height
  card.style.setProperty('--tilt-x', `${((0.5 - y) * 5).toFixed(2)}deg`)
  card.style.setProperty('--tilt-y', `${((x - 0.5) * 6).toFixed(2)}deg`)
  card.style.setProperty('--light', `${(x * 100).toFixed(1)}% ${(y * 100).toFixed(1)}%`)
}
function untilt(event: PointerEvent) {
  const card = (event.target as HTMLElement).closest('article')
  if (!card || card.contains(event.relatedTarget as Node | null)) return
  for (const name of ['--tilt-x', '--tilt-y']) card.style.removeProperty(name)
}

const baseUrl = computed(() => (props.apiBaseUrl || window.location.origin).replace(/\/+$/, '').replace(/\/v1$/, ''))
const endpoint = computed(() => `${baseUrl.value}/v1`)
const copyState = ref<'copy' | 'copied' | 'copyFailed'>('copy')
const copyLabel = computed(() => t(`station.${copyState.value}`))
let copyTimer: ReturnType<typeof setTimeout> | undefined
async function copyEndpoint() {
  try {
    await navigator.clipboard.writeText(endpoint.value)
    copyState.value = 'copied'
  } catch {
    copyState.value = 'copyFailed'
  }
  clearTimeout(copyTimer)
  copyTimer = setTimeout(() => (copyState.value = 'copy'), 1600)
}

let frame = 0
let sky: ReturnType<typeof createSky> | undefined
const resizeSky = () => sky?.resize()

onMounted(() => {
  followScroll()
  window.addEventListener('scroll', followScroll, { passive: true })
  if (!animated || !skyRef.value) return
  sky = createSky(skyRef.value)
  sky.resize()
  window.addEventListener('resize', resizeSky)
  const moveScenes = homeRef.value ? createDrift(homeRef.value) : undefined
  const tick = (time: number) => {
    moveScenes?.()
    if (heroRef.value && heroRef.value.getBoundingClientRect().bottom > 0) {
      const exit = Math.min(1, window.scrollY / heroRef.value.offsetHeight)
      heroRef.value.style.setProperty('--exit', exit.toFixed(4))
      drift.x += (pointer.x - drift.x) * 0.05
      drift.y += (pointer.y - drift.y) * 0.05
      if (panRef.value) panRef.value.style.transform = `translate(${-drift.x * 1.2}%, ${-drift.y * 1.2 + exit * 9}%) scale(${1 + exit * 0.05})`
      sky?.draw(time)
    }
    frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  window.removeEventListener('resize', resizeSky)
  window.removeEventListener('scroll', followScroll)
  for (const timer of [signalTimer, copyTimer]) clearTimeout(timer)
})
</script>

<style scoped>
.station-home { overflow-x: clip; background: #0d0d12; color: #fff; font-size: 15px; line-height: 1.7; }
.station-home :deep(.wrap) { width: 100%; max-width: 1280px; margin-inline: auto; padding-inline: 36px; }
.station-home :deep(h2) { font: 700 clamp(32px, 3.6vw, 52px)/1.3 var(--station-round); text-wrap: balance; }
.station-home :deep(.scene-head) { height: clamp(440px, 34vw, 660px); padding-top: clamp(84px, 7vw, 130px); text-align: center; text-shadow: 0 2px 20px #0d0d12; }
.station-home :deep(.scene-head p) { max-width: 36em; margin: 8px auto 0; color: #d9d5de; font-size: 17px; }
.station-home :deep(:focus-visible) { outline: 2px solid var(--station-glow); outline-offset: 3px; }
.station-home img { max-width: none; }
.station-home :deep([data-reveal]) { transition: opacity 0.8s calc(var(--i, 0) * 0.09s), translate 0.9s calc(var(--i, 0) * 0.09s) cubic-bezier(0.2, 0.8, 0.2, 1), scale 0.9s calc(var(--i, 0) * 0.09s) cubic-bezier(0.2, 0.8, 0.2, 1); }
.station-home :deep([data-reveal=''][data-waiting]) { opacity: 0; translate: 0 44px; }
.station-home :deep([data-reveal='side'][data-waiting]) { opacity: 0; translate: 40px 0; }
.station-home :deep([data-reveal='zoom'][data-waiting]) { opacity: 0; scale: 0.82; }
.station-home :deep([data-reveal='card'][data-waiting]) { opacity: 0; translate: 0 90px; scale: 0.94; }
.go {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 54px;
  padding: 0 30px;
  border-radius: 27px;
  background: linear-gradient(#ff9a36, #ff7200);
  box-shadow: inset 0 1px 0 #ffd2a0, 0 8px 30px #ff7a0055;
  color: #231205;
  font: 700 17px var(--station-round);
  transition: transform 0.2s, box-shadow 0.2s;
}
.go:hover { box-shadow: inset 0 1px 0 #ffd2a0, 0 12px 40px #ff7a0088; transform: translateY(-2px); }
.go:active { transform: none; }

/* Hero */
.hero { --hero-h: clamp(580px, min(100vh - 44px, 64vw), 1180px); position: relative; height: var(--hero-h); overflow: hidden; background: #0c0c12; }
.art { position: absolute; top: 50%; right: 0; width: max(100vw, calc(var(--hero-h) * 1.7778)); aspect-ratio: 16/9; transform: translateY(-50%); animation: arrive 1.5s cubic-bezier(0.2, 0.8, 0.2, 1); }
@keyframes arrive { from { opacity: 0; scale: 1.1; } }
.pan { position: absolute; inset: -1%; will-change: transform; }
.pan picture img, .end-art img { position: absolute; inset: 0; width: 100%; height: 100%; }
.relay, .end-dial { position: absolute; top: 47.4%; left: 70%; width: 12.6%; aspect-ratio: 1; border-radius: 50%; transform: translate(-50%, -50%); }
.relay { cursor: pointer; transition: box-shadow .3s; }
.relay:hover, .relay:focus-visible { box-shadow: 0 0 28px #61efff85, inset 0 0 18px #61efff50; }
.relay > svg { width: 100%; }
.signal {
  position: absolute;
  top: min(76%, calc(50% + var(--hero-h) * .32));
  left: 70%;
  width: max-content;
  max-width: 36%;
  padding: 9px 18px;
  border: 1px solid #ffbd735c;
  border-radius: 14px;
  background: #10151bf2;
  box-shadow: 0 6px 20px #0004;
  color: #ffebd3;
  text-align: center;
  transform: translateX(-50%);
  animation: tune-in .26s ease-out;
  pointer-events: none;
}
.signal::before { display: inline-block; width: 6px; height: 6px; margin: 0 10px 2px 0; border-radius: 50%; background: #ffb56b; box-shadow: 0 0 10px #ff7a00; content: ''; }
@keyframes tune-in { from { opacity: 0; translate: 0 8px; } }
.shade, .hero canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }
.shade { background: linear-gradient(90deg, #0c0c12e6, #0c0c1266 34%, transparent 52%), linear-gradient(#0c0c12b0, transparent 14%); }
.hero-ridge { bottom: -1px; transform: scaleY(calc(1 + var(--exit, 0) * 0.9)); transform-origin: 50% 100%; }

.top { position: sticky; top: 0; z-index: 20; height: 76px; margin-bottom: -76px; border-bottom: 1px solid transparent; transition: background 0.3s, border-color 0.3s; }
.top > .wrap { display: flex; align-items: center; gap: 32px; height: 100%; }
.top.solid { border-color: #ff9a4d33; background: #0d0d12e0; backdrop-filter: blur(14px); }
.brand { display: flex; align-items: center; gap: 10px; min-width: 0; font: 700 20px var(--station-round); }
.brand img { flex: none; width: 40px; height: 40px; border-radius: 10px; object-fit: contain; }
.brand span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sections { display: flex; gap: 30px; white-space: nowrap; }
.sections a { position: relative; padding: 8px 0; }
.sections a::after { position: absolute; right: 0; bottom: 2px; left: 0; height: 2px; border-radius: 1px; background: var(--station-orange); transform: scaleX(0); transition: transform 0.3s; content: ''; }
.sections a[aria-current]::after { transform: none; }
.sections a:hover, .sections a[aria-current], .more:hover { color: var(--station-glow); }
.actions { display: flex; flex: none; align-items: center; gap: 6px; margin-left: auto; padding: 4px; border-radius: 24px; background: #0d0d12b0; }
.solid .actions { background: none; }
.actions > a:not(.enter) { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 12px; color: #d9d5de; }
.actions > a:not(.enter):hover { background: #2a2830; }
.enter { padding: 8px 22px; border-radius: 20px; background: #f9eee4; color: #212025; font-weight: 650; white-space: nowrap; }
.enter:hover { background: #fff; }

.hero > .wrap { pointer-events: none; }
.say { position: relative; z-index: 4; max-width: min(600px, 45vw); padding-top: calc(76px + clamp(30px, var(--hero-h) * 0.12, 140px)); pointer-events: none; opacity: calc(1 - var(--exit, 0) * 1.5); transform: translateY(calc(var(--exit, 0) * 130px)); }
.say > * { pointer-events: auto; animation: rise 0.9s backwards cubic-bezier(0.2, 0.8, 0.2, 1); }
.say > h1 { animation: none; }
.say p { animation-delay: 0.35s; }
.say .go { animation-delay: 0.47s; }
.say .more { animation-delay: 0.56s; }
@keyframes rise { from { opacity: 0; translate: 0 34px; } }
.say h1 { font: 700 clamp(40px, 4.6vw, 76px)/1.24 var(--station-round); letter-spacing: 0.01em; text-shadow: 0 2px 24px #0c0c12; }
.say h1 > * { display: block; font-style: normal; animation: unveil 1s backwards cubic-bezier(0.2, 0.8, 0.2, 1); }
.say h1 em { animation-delay: 0.14s; }
@keyframes unveil { from { clip-path: inset(0 0 100%); opacity: 0; translate: 0 70%; } to { clip-path: inset(-20%); } }
.say h1 em { color: var(--station-glow); }
.say p { max-width: 23em; margin: 22px 0 34px; color: #d9d5de; font-size: 18px; overflow-wrap: anywhere; }
.more { margin-left: 24px; padding-bottom: 3px; border-bottom: 1px solid #fff8; }
.dock { position: relative; z-index: 6; height: 0; animation: rise 0.9s 0.7s backwards cubic-bezier(0.2, 0.8, 0.2, 1); }
.endpoint { display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 0 auto; padding: 12px 14px 12px 26px; border-radius: 22px; background: #f9eee4; box-shadow: 0 18px 50px #000a, inset 0 -4px 10px #b9957440; color: #212025; font-size: 16px; transform: translateY(-62%); }
.endpoint span { flex: none; color: #6a6470; }
.endpoint code { overflow: hidden; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.endpoint button { flex: none; padding: 8px 18px; border-radius: 12px; background: #212025; color: #fff; font-weight: 600; }
.endpoint button:hover { background: #3a3741; }
.endpoint i { flex: none; width: 1px; height: 26px; margin: 0 6px; background: #d3c2b1; }
.endpoint a { flex: none; padding: 8px 14px; border-radius: 12px; font-weight: 600; transition: background 0.2s, translate 0.25s; white-space: nowrap; }
.endpoint a:hover { background: #ecd9c6; translate: 0 -2px; }

/* Steps */
.steps { position: relative; padding: 0 0 70px; }
.steps > .wrap { position: relative; }
.grid-steps { display: grid; grid-template-columns: repeat(12, 1fr); gap: 20px; }
article { position: relative; grid-column: span 5; height: 430px; overflow: hidden; border-radius: 26px; transform: perspective(1100px) rotateX(var(--tilt-x, 0deg)) rotateY(var(--tilt-y, 0deg)); }
.station-home article[data-reveal] { transition: opacity 0.8s calc(var(--i) * 0.12s), translate 1s calc(var(--i) * 0.12s) cubic-bezier(0.2, 0.8, 0.2, 1), scale 1s calc(var(--i) * 0.12s) cubic-bezier(0.2, 0.8, 0.2, 1), transform 0.3s ease-out; }
article::after { position: absolute; inset: 0; background: radial-gradient(circle at var(--light, 50% 50%), #ffffff2e, transparent 42%); opacity: 0; transition: opacity 0.4s; content: ''; pointer-events: none; }
article:hover::after { opacity: 1; }
article[data-waiting] img { transform: translateY(16%) scale(1.2) rotate(3deg); }
article img { display: block; width: 100%; height: 100%; object-fit: cover; object-position: 50% 100%; transform-origin: 60% 80%; transition: transform 0.9s cubic-bezier(0.2, 0.8, 0.2, 1); }
article:hover img { transform: scale(1.05); }
article > div { position: absolute; top: 24px; right: 24px; left: 30px; }
article h3 { font: 700 28px var(--station-round); }
article p { font-size: 16px; line-height: 1.55; }
article.ticket, article.terminal { grid-column: span 7; }
article.ticket { background: #d65314; color: #210e06; }
article.energy img, article.terminal img { object-position: 72% 100%; }
article.terminal { background: #173c43; }
article.key { color: #2b190c; }
article.ticket img, article.terminal img { width: 76%; margin-left: auto; -webkit-mask: linear-gradient(90deg, transparent, #000 22%); mask: linear-gradient(90deg, transparent, #000 22%); }

.end { position: relative; display: grid; align-items: center; height: clamp(520px, 44vw, 800px); overflow: hidden; }
.end-ridge { top: -1px; transform: scaleY(-1); }
.end-art { position: absolute; right: 0; top: 50%; width: max(100%, 980px); aspect-ratio: 16/9; transform: translateY(calc(-50% + var(--drift, 0) * 4%)) scale(1.05); }
.end::before { position: absolute; inset: 0; z-index: 1; background: linear-gradient(transparent 74%, #0d0d12), linear-gradient(90deg, #0d0d12d9 14%, transparent 52%); content: ''; }
.end .wrap { position: relative; z-index: 4; padding-top: 60px; }
.end .go { margin-top: 26px; }
footer { display: flex; flex-wrap: wrap; justify-content: center; gap: 8px 22px; padding: 24px; color: #b5b1bb; }
footer a:hover { color: #fff; }

@media (max-width: 1060px) { .sections { display: none; } }
@media (min-width: 901px) and (max-width: 1100px) {
  article { height: 370px; }
  .say p { max-width: 35vw; }
  .endpoint { gap: 8px; }
  .endpoint a { padding-inline: 10px; }
}
@media (max-width: 900px) {
  .station-home :deep(.wrap) { padding-inline: 20px; }
  .hero { --hero-h: 700px; height: auto; padding-bottom: min(125vw, 750px); }
  .art { inset: auto auto 0 50%; width: min(150%, 900px); aspect-ratio: 1; transform: translateX(-50%); mask: linear-gradient(transparent, #000 21%); }
  .relay, .end-dial { top: 53.8%; left: 50%; width: 16.8%; }
  .signal { top: 21%; left: 50%; max-width: 90vw; font-size: 14px; }
  .shade { background: none; }
  .top > .wrap { gap: 10px; }
  .say { max-width: none; padding-top: 98px; }
  .actions > a[target] { display: none; } /* docs stay in the footer */
  .say h1 { font-size: min(11.4vw, 64px); }
  .say p { font-size: 16px; }
  .endpoint { width: 100%; justify-content: space-between; padding: 9px 9px 9px 16px; border-radius: 18px; transform: translateY(-40%); }
  .endpoint span, .endpoint i, .endpoint a { display: none; }
  .steps { padding-bottom: 40px; }
  .station-home :deep(.scene-head) { height: 410px; padding-top: 96px; }
  .station-home :deep(.scene-head p) { font-size: 16px; }
  .end { height: 560px; align-items: end; padding-bottom: 60px; }
  .end-art { top: 29%; left: 50%; width: max(100%, 590px); aspect-ratio: 1; translate: -50% 0; }
  .end::before { background: linear-gradient(transparent 36%, #0d0d12 75%); }
  .grid-steps { gap: 14px; }
  .grid-steps article { grid-column: 1/-1; height: max(330px, 75vw); }
  .grid-steps article img { width: 100%; -webkit-mask: none; mask: none; }
  article > div { top: 18px; left: 22px; }
  article h3 { font-size: 24px; }
  article p { font-size: 15px; line-height: 1.45; }
}
@media (min-width: 640px) and (max-width: 900px) {
  .grid-steps article { grid-column: span 6; height: max(330px, 39vw); }
  .say { max-width: 568px; margin: auto; }
}
@media (max-width: 370px) {
  .brand { gap: 6px; font-size: 17px; }
  .brand img { width: 32px; height: 32px; }
  .enter { padding-inline: 14px; }
  .more { margin-left: 14px; }
  .go { padding-inline: 21px; }
  .signal { padding-block: 5px; }
}
@media (prefers-reduced-motion: reduce) {
  .signal, .art, .dock, .say > *, .say h1 > * { animation: none; }
  .relay, .go, article, article::after, .endpoint a, article img, .top, .sections a::after { transition: none; }
}
</style>
