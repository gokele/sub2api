<!-- SEERCAT-CUSTOM(ui-theme): curved horizon that joins two home page sections. -->
<template>
  <svg class="ridge" viewBox="0 0 1440 150" preserveAspectRatio="none" aria-hidden="true">
    <path class="far" d="M0 62C210 8 420 6 660 40s420 58 780-14V150H0Z" />
    <path class="mid" d="M0 92C260 30 470 40 720 68s470 36 720-24V150H0Z" />
    <path class="near" d="M0 118C290 62 520 70 760 92s440 24 680-18V151H0Z" />
    <path class="rim" d="M0 118C290 62 520 70 760 92s440 24 680-18" />
  </svg>
</template>

<style scoped>
.ridge { position: absolute; right: 0; left: 0; z-index: 3; display: block; width: 100%; height: clamp(70px, 10.4vw, 190px); pointer-events: none; }
.far { fill: #5c2413; opacity: 0.42; }
.mid { fill: #32160f; opacity: 0.8; }
.near { fill: #0d0d12; }
.rim { fill: none; stroke: #ff9a4d; stroke-opacity: 0.75; stroke-width: 1.5; vector-effect: non-scaling-stroke; filter: drop-shadow(0 0 6px #ff7a00); }
</style>
