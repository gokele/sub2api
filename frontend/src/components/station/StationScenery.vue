<!-- SEERCAT-CUSTOM(ui-theme): landscape behind a section title; its lamps come on as it scrolls into view. -->
<template>
  <div class="scenery" aria-hidden="true">
    <div class="layer" data-drift>
      <img :src="src" alt="" loading="lazy" />
      <div class="night" data-reveal="lights"></div>
      <div class="lamps" data-reveal="lamps">
        <i v-for="([x, y, size], index) in lamps" :key="index" :style="{ left: `${x}%`, top: `${y}%`, width: `${size}%`, '--i': index }"></i>
      </div>
      <b class="meteor"></b>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ src: string; lamps: [x: number, y: number, size: number][] }>()
</script>

<style scoped>
.scenery { position: absolute; top: 0; left: 50%; width: 100%; min-width: 1150px; aspect-ratio: 2.4; overflow: hidden; transform: translateX(-50%); -webkit-mask: linear-gradient(transparent, #000 30%, #000 62%, transparent 98%); mask: linear-gradient(transparent, #000 30%, #000 62%, transparent 98%); pointer-events: none; }
.layer { position: absolute; inset: 0; transform: translateY(calc(var(--drift, 0) * 7%)) scale(calc(1.1 + var(--drift, 0) * 0.05)); will-change: transform; }
.layer img { position: absolute; inset: 0; width: 100%; height: 100%; }
.night { position: absolute; inset: 0; background: #0d0d12; opacity: 0; transition: opacity 1.8s ease-out; }
.night[data-waiting] { opacity: 0.82; }
.lamps i { position: absolute; aspect-ratio: 1; border-radius: 50%; background: radial-gradient(#ffdc9c, #ff9d3d66 22%, #ff7a001f 48%, transparent 70%); mix-blend-mode: screen; opacity: 0.7; transform: translate(-50%, -50%); transition: opacity 0.4s calc(0.5s + var(--i) * 0.16s), transform 0.9s calc(0.5s + var(--i) * 0.16s) cubic-bezier(0.2, 1.9, 0.4, 1); animation: breathe 3.6s calc(var(--i) * -0.7s) infinite alternate ease-in-out; }
.lamps[data-waiting] i { opacity: 0; transform: translate(-50%, -50%) scale(0); animation: none; }
@keyframes breathe { 50% { opacity: 0.95; } 58% { opacity: 0.6; } 66% { opacity: 1; } }
.meteor { position: absolute; top: 12%; left: 18%; width: 130px; height: 2px; border-radius: 2px; background: linear-gradient(90deg, transparent, #ffe2bd); opacity: 0; transform: rotate(20deg); animation: meteor 9s 3s infinite linear; }
@keyframes meteor { 0% { opacity: 0; transform: rotate(20deg) translateX(0); } 1.5% { opacity: 1; } 9% { opacity: 0; transform: rotate(20deg) translateX(620px); } 100% { opacity: 0; } }
@media (max-width: 900px) { .scenery { right: 0; left: auto; transform: none; } .scenery.from-left { right: auto; left: 0; } }
@media (prefers-reduced-motion: reduce) { .lamps i, .meteor { animation: none; } }
</style>
