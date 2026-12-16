<!-- SEERCAT-CUSTOM(ui-theme): home page FAQ. Error names match the gateway's own responses. -->
<template>
  <section id="faq" class="faq">
    <div class="wrap">
      <div class="dunes" data-reveal="zoom">
        <div class="float">
          <img :src="artDunes" :alt="t('station.faq.artAlt')" loading="lazy" />
          <img v-show="face === 'right'" class="eyes" :src="eyesRight" alt="" />
          <img v-show="face === 'closed'" class="eyes" :src="eyesClosed" alt="" />
        </div>
      </div>
      <div @pointerenter="watching = true" @pointerleave="watching = false">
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
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import artDunes from '@/assets/station/dunes.webp'
import eyesClosed from '@/assets/station/dunes-closed.webp'
import eyesRight from '@/assets/station/dunes-right.webp'
import { canAnimate } from './stationMotion'

const { t } = useI18n()
const QUESTIONS = ['group', 'topUp', 'lostKey', 'invalidKey', 'balance', 'busy', 'limit', 'reopen', 'usage', 'mail'] as const
type Question = (typeof QUESTIONS)[number]
const open = ref<Question | ''>('')

// The cat looks at the list while the visitor reads it, and blinks on each click.
const watching = ref(false)
const blinking = ref(false)
const face = computed(() => (blinking.value ? 'closed' : watching.value || open.value ? 'right' : ''))
let timer: ReturnType<typeof setTimeout> | undefined
function blink() {
  blinking.value = true
  clearTimeout(timer)
  timer = setTimeout(() => {
    blinking.value = false
    if (canAnimate()) timer = setTimeout(blink, 2800 + Math.random() * 3000)
  }, 150)
}
function toggle(name: Question) {
  open.value = open.value === name ? '' : name
  blink()
}
onMounted(() => {
  if (canAnimate()) timer = setTimeout(blink, 2500)
})
onBeforeUnmount(() => clearTimeout(timer))
</script>

<style scoped>
.faq { padding: 60px 0 70px; scroll-margin-top: 40px; }
.faq > .wrap { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr); gap: 30px; align-items: start; }
.dunes { position: sticky; top: 90px; margin: -20px -40px 0 -110px; -webkit-mask: radial-gradient(closest-side, #000 58%, transparent); mask: radial-gradient(closest-side, #000 58%, transparent); }
.float { position: relative; animation: float 6s infinite alternate ease-in-out; }
@keyframes float { from { transform: translateY(-6px) rotate(-0.6deg); } to { transform: translateY(8px) rotate(0.8deg); } }
.dunes img { display: block; width: 100%; max-width: 100%; }
.dunes img.eyes { position: absolute; top: 49.714%; left: 23%; width: 42%; height: 24%; }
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
  .float { animation: none; }
  .item > button, .item > button::after, .answer, .answer p { transition: none; }
}
</style>
