<!-- SEERCAT-CUSTOM(ui-theme): home page FAQ. Error names match the gateway's own responses. -->
<template>
  <section id="faq" class="faq">
    <div class="wrap">
      <div class="dunes" :data-mode="mode" data-reveal="zoom">
        <img :src="artDunes" :alt="t('station.faq.artAlt')" width="1000" height="1167" loading="lazy" />
        <img class="track" :src="artTrack" alt="" loading="lazy" />
        <img class="pulse" :src="artPulse" alt="" loading="lazy" @animationend="pulsing = false" @animationcancel="pulsing = false" />
      </div>
      <div
        @pointerenter="hovering = $event.pointerType !== 'touch'"
        @pointerleave="hovering = false"
        @focusin="focused = true"
        @focusout="focused = false"
      >
        <h2 data-reveal>{{ t('station.faq.title') }}</h2>
        <div v-for="(name, index) in QUESTIONS" :key="name" class="item" data-reveal="side" :class="{ open: name === open }" :style="{ '--i': index % 5 }">
          <button :id="`faq-${name}`" type="button" :aria-expanded="name === open" :aria-controls="`faq-${name}-answer`" @click="toggle(name)">
            {{ t(`station.faq.${name}.q`) }}
          </button>
          <div :id="`faq-${name}-answer`" class="answer" role="region" :aria-labelledby="`faq-${name}`" :inert="name !== open">
            <div><p>{{ t(`station.faq.${name}.a`) }}</p></div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import artDunes from '@/assets/station/dunes.webp'
import artTrack from '@/assets/station/dunes-track.webp'
import artPulse from '@/assets/station/dunes-pulse.webp'
import { canAnimate } from './stationMotion'

const { t } = useI18n()
const QUESTIONS = ['group', 'topUp', 'lostKey', 'invalidKey', 'balance', 'busy', 'limit', 'reopen', 'usage', 'mail'] as const
type Question = (typeof QUESTIONS)[number]
const open = ref<Question | ''>('')

// The signal fades back to the tracking frame while a question is active.
const hovering = ref(false)
const focused = ref(false)
const pulsing = ref(false)
const mode = computed(() => {
  if (pulsing.value) return 'pulse'
  return hovering.value || focused.value || open.value ? 'track' : 'idle'
})
function toggle(name: Question) {
  open.value = open.value === name ? '' : name
  pulsing.value = canAnimate()
}
</script>

<style scoped>
.faq { padding: 60px 0 70px; scroll-margin-top: 40px; }
.faq > .wrap { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr); gap: 30px; align-items: start; }
.dunes { display: grid; grid-template-columns: minmax(0, 1fr); position: sticky; top: 90px; margin: -20px -40px 0 -110px; pointer-events: none; -webkit-mask: radial-gradient(closest-side, #000 68%, transparent); mask: radial-gradient(closest-side, #000 68%, transparent); }
.dunes img { grid-area: 1 / 1; display: block; width: 100%; height: auto; }
.track { opacity: 0; transition: opacity 0.18s ease-out; }
.dunes:not([data-mode='idle']) .track { opacity: 1; }
.pulse { opacity: 0; }
.dunes[data-mode='pulse'] .pulse { animation: receive 0.56s ease-out; }
@keyframes receive {
  0%, 100% { opacity: 0; }
  32% { opacity: 1; }
}
h2 { margin-bottom: 22px; }
.item { border-top: 1px solid #35323c; }
.item > button { display: flex; align-items: center; justify-content: space-between; gap: 16px; width: 100%; padding: 18px 2px; font-size: 17px; font-weight: 600; text-align: left; transition: color 0.2s, padding 0.35s cubic-bezier(0.2, 0.8, 0.2, 1); }
.item > button::after { flex: none; width: 10px; height: 10px; margin: 0 6px 4px 0; border: solid var(--station-glow); border-width: 0 2px 2px 0; transform: rotate(45deg); transition: transform 0.45s cubic-bezier(0.3, 1.6, 0.5, 1); content: ''; }
.item.open > button::after { transform: translateY(4px) rotate(225deg); }
.item > button:hover, .item.open > button { padding-left: 10px; color: var(--station-glow); }
.answer { display: grid; grid-template-rows: 0fr; transition: grid-template-rows 0.45s cubic-bezier(0.2, 0.8, 0.2, 1); }
.answer > div { min-height: 0; overflow: hidden; }
.open .answer { grid-template-rows: 1fr; }
.answer p { max-width: 36em; padding: 0 10px 22px; color: #c9c5cf; font-size: 16px; line-height: 1.8; opacity: 0; transform: translateY(-12px); transition: opacity 0.2s, transform 0.45s cubic-bezier(0.2, 0.8, 0.2, 1); }
.open .answer p { opacity: 1; transform: none; transition-delay: 0.08s; transition-duration: 0.4s, 0.45s; }
@media (max-width: 900px) {
  .faq { padding: 0 0 40px; }
  .faq > .wrap { grid-template-columns: minmax(0, 1fr); gap: 0; }
  .dunes { position: static; margin: 0 -20px -50px; }
}
@media (prefers-reduced-motion: reduce) {
  .dunes[data-mode='pulse'] .pulse { animation: none; }
  .track, .item > button, .item > button::after, .answer, .answer p { transition: none; }
}
</style>
