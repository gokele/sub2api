<!-- SEERCAT-CUSTOM(ui-theme): shared optical instrument on the relay and sign-in scenes. -->
<template>
  <svg class="station-dial" :data-mode="mode" viewBox="-50 -50 100 100" aria-hidden="true" focusable="false">
    <defs>
      <linearGradient :id="blade" x2="1" y2="1">
        <stop stop-color="#445669" />
        <stop offset="1" stop-color="#142232" />
      </linearGradient>
    </defs>
    <!-- The shutter stays behind the chart so it can close without fetching another image. -->
    <g v-if="mode === 'closed' || mode === 'partial'" class="blades">
      <path v-for="n in 8" :key="n" :transform="`rotate(${45 * n})`" :fill="`url(#${blade})`"
        d="M0 0Q26 5 50 0A50 50 0 0 1 35.36 35.36Q14.85 21.92 0 0Z" stroke="#0c1725" stroke-width=".75" />
      <circle r="43" fill="none" stroke="#97a6b0" stroke-opacity=".5" stroke-dasharray="1 5" />
    </g>
    <g class="chart">
      <circle v-if="mode === 'partial'" r="24" fill="#112e40" stroke="#9de9ea" stroke-width="4" />
      <g class="map">
        <g fill="none" stroke="currentColor" stroke-width=".6">
          <circle r="44" stroke-dasharray=".75 5.01" />
          <circle r="37" opacity=".55" />
          <circle r="21" opacity=".6" />
          <path d="M-45 0H45M0 -45V45" opacity=".42" />
          <path d="M-34 -15A37 37 0 0 1 -6 -36.5M32 19A37 37 0 0 1 20 31" stroke-width="1.5" />
        </g>
        <g class="orbit" fill="#ffcb7b">
          <circle cx="30" cy="-21.66" r="2.8" />
          <circle cx="-18" cy="10.8" r="2.1" fill="#b6faff" />
          <circle cy="37" r="1.5" />
        </g>
      </g>
      <g class="beacon" fill="#fff6d9">
        <g v-if="mode === 'mail'" fill="none" stroke="#fff6d9" stroke-width="2.5" stroke-linejoin="round">
          <rect x="-17" y="-12" width="34" height="24" rx="3" />
          <path d="M-16 -10L0 2L16 -10" />
        </g>
        <path v-else d="M0 -32C4 -8 6 -5 27 0C6 5 4 8 0 32C-4 8 -6 5 -27 0C-6 -5 -4 -8 0 -32Z" />
      </g>
    </g>
    <g v-if="mode === 'closed'" class="lock" stroke="#ffc179" stroke-width="2.4">
      <rect x="-8" y="-3" width="16" height="13" rx="2" fill="#ffc179" />
      <path d="M-5 -3V-7A5 5 0 0 1 5 -7V-3" fill="none" />
      <path d="M0 1V6" stroke="#1a2736" />
    </g>
  </svg>
</template>

<script setup lang="ts">
import { useId } from 'vue'

withDefaults(defineProps<{ mode?: 'idle' | 'focus' | 'closed' | 'partial' | 'ready' | 'mail' }>(), {
  mode: 'idle'
})
const blade = useId()
</script>

<style scoped>
.station-dial { display: block; aspect-ratio: 1; border-radius: 50%; color: #9bedff; }
.chart { clip-path: circle(50%); transition: clip-path .32s ease-out; }
.map, .beacon { transform-origin: 0 0; transition: transform .42s ease-out; }
.map { transform: rotate(var(--bearing, 0deg)); }
.orbit { transform-origin: 0 0; animation: orbit 24s linear infinite; }
.beacon { filter: drop-shadow(0 0 4px #82f5ff); transform: translate(var(--aim-x, 0), var(--aim-y, 0)); }
[data-mode="focus"] .map { transform: rotate(60deg); }
[data-mode="focus"] .beacon { transform: translateY(14%) scale(.8); }
[data-mode="ready"], [data-mode="mail"] { color: #ffcc87; }
[data-mode="ready"] .beacon, [data-mode="mail"] .beacon { filter: drop-shadow(0 0 5px #ff8b20); }
[data-mode="closed"] .chart { clip-path: circle(0%); }
[data-mode="partial"] .chart { clip-path: circle(24%); }
[data-mode="partial"] .beacon { transform: scale(.55); }
.blades { transform-origin: 0 0; animation: close .32s ease-out; }
.lock { animation: light .32s ease-out; }
@keyframes orbit { to { transform: rotate(360deg); } }
@keyframes close { from { transform: rotate(-38deg); } }
@keyframes light { from { opacity: 0; } }
@media (prefers-reduced-motion: reduce) {
  .chart, .map, .beacon { transition: none; }
  .orbit, .blades, .lock { animation: none; }
}
</style>
