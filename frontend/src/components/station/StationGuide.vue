<!-- SEERCAT-CUSTOM(ui-theme): pick a tool, copy its setup. Config formats follow UseKeyModal. -->
<template>
  <section id="guide" class="guide">
    <StationScenery class="from-left" :src="artValley" :lamps="LAMPS" />
    <div class="wrap">
      <div class="scene-head">
        <h2 data-reveal>{{ t('station.guide.title') }}</h2>
        <p data-reveal style="--i: 1">{{ t('station.guide.lead') }}</p>
      </div>
      <div class="columns">
        <div class="tools" role="group" data-reveal="side" :aria-label="t('station.guide.client')" :style="markerPlace">
          <span class="marker" aria-hidden="true"></span>
          <button v-for="name in clients" :key="name" type="button" :aria-pressed="name === client" @click="client = name">
            <i>
              <ModelIcon v-if="TOOLS[name].model" :model="TOOLS[name].model" size="24px" />
              <Icon v-else :name="TOOLS[name].icon" size="lg" />
            </i>
            <span>
              <strong>{{ name }}</strong>
              <small>{{ t(`station.guide.${TOOLS[name].id}.about`) }}</small>
            </span>
            <Icon class="arrow" name="arrowRight" size="md" />
          </button>
        </div>

        <div ref="panelRef" class="terminal-container" data-reveal style="--i: 2">
          <Transition name="swap" mode="out-in" @before-leave="holdHeight" @enter="growHeight" @after-enter="freeHeight" @enter-cancelled="freeHeight">
          <div :key="client" class="panel" :style="{ '--way': way }">
          <div class="row">
            <b>1</b>
            <div>
              <h3>{{ t('station.guide.install') }}</h3>
              <p>{{ t(`station.guide.${tool.id}.install`) }}</p>
              <a v-if="tool.site" :href="`https://${tool.site}`" target="_blank" rel="noopener noreferrer">{{ tool.site }}</a>
            </div>
            <div v-if="tool.install" class="command">
              <code>{{ tool.install }}</code>
              <button type="button" :aria-label="`${t('station.copy')}: ${tool.install}`" @click="copy(tool.install, 'install')">{{ copyLabel('install') }}</button>
            </div>
          </div>

          <div class="row main">
            <b>2</b>
            <div>
              <h3>{{ t('station.guide.setup') }}</h3>
              <p>{{ t(`station.guide.${tool.id}.setup`) }}</p>
            </div>
            <div v-if="config" class="file">
              <div class="file-head">
                <Transition name="path" mode="out-in"><code :key="config.path">{{ config.path }}</code></Transition>
                <div class="systems" :class="{ second: system === SYSTEMS[1] }" role="group" :aria-label="t('station.guide.system')">
                  <button v-for="name in SYSTEMS" :key="name" type="button" :aria-pressed="name === system" @click="system = name">{{ name }}</button>
                </div>
                <button type="button" class="copy" @click="copy(config.code, 'config')"><Icon :key="String(copied?.name === 'config')" :name="copied?.name === 'config' && copied.state === 'copied' ? 'check' : 'copy'" size="sm" />{{ copyLabel('config') }}</button>
              </div>
              <ol class="lines">
                <li v-for="(tokens, index) in highlighted" :key="index" :style="{ '--i': index }"><span v-for="(token, part) in tokens" :key="part" :class="token.kind">{{ token.text }}</span></li>
              </ol>
            </div>
            <dl v-else>
              <div v-for="field in fields" :key="field.label">
                <dt>{{ field.label }}</dt>
                <dd>{{ field.value }}</dd>
                <button v-if="field.copy" type="button" :aria-label="`${t('station.copy')}: ${field.label}`" @click="copy(field.value, field.label)">{{ copyLabel(field.label) }}</button>
              </div>
            </dl>
          </div>

          <div class="row">
            <b>3</b>
            <div>
              <h3>{{ t('station.guide.start') }}</h3>
              <p>{{ t(`station.guide.${tool.id}.start`) }}</p>
            </div>
            <div v-if="tool.start" class="command">
              <code>{{ tool.start }}</code>
              <button type="button" :aria-label="`${t('station.copy')}: ${tool.start}`" @click="copy(tool.start, 'start')">{{ copyLabel('start') }}</button>
            </div>
          </div>
          </div>
          </Transition>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ModelIcon from '@/components/common/ModelIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import artValley from '@/assets/station/valley.webp'
import { buildCodexApiKeyAuthConfig } from '@/utils/codexAuthConfig'
import StationScenery from './StationScenery.vue'
import { canAnimate } from './stationMotion'
import { useGuideClients, type GuideClient } from './guideClients'

interface Tool {
  id: 'claude' | 'codex' | 'cherry' | 'ccs'
  icon: 'chat' | 'swap' | 'terminal'
  model?: string
  install?: string
  site?: string
  start?: string
}

const props = defineProps<{ baseUrl: string }>()
const client = defineModel<GuideClient>('client', { required: true })
const { t } = useI18n()

const KEY = 'sk-...'
const LAMPS: [number, number, number][] = [
  [13.8, 68.5, 8], [27.5, 64, 6], [43.1, 61.8, 5.5], [49.2, 61.8, 5], [53.9, 58.2, 4.5], [61.7, 61.8, 4], [98, 31.2, 9]
]
const SYSTEMS = ['macOS / Linux', 'Windows'] as const
const TOOLS: Record<GuideClient, Tool> = {
  'Claude Code': { id: 'claude', icon: 'terminal', model: 'claude', install: 'npm install -g @anthropic-ai/claude-code', start: 'claude' },
  'Codex CLI': { id: 'codex', icon: 'terminal', model: 'gpt', install: 'npm install -g @openai/codex', start: 'codex' },
  'Cherry Studio': { id: 'cherry', icon: 'chat', site: 'cherry-ai.com' },
  'CC Switch': { id: 'ccs', icon: 'swap', site: 'github.com/farion1231/cc-switch' }
}
const clients = useGuideClients()
const tool = computed(() => TOOLS[client.value])
const system = ref<(typeof SYSTEMS)[number]>(/windows/i.test(navigator.userAgent) ? 'Windows' : 'macOS / Linux')

const config = computed(() => {
  const path = (folder: string, file: string) =>
    system.value === 'Windows' ? `%USERPROFILE%\\${folder}\\${file}` : `~/${folder}/${file}`
  if (tool.value.id === 'claude') {
    const env = {
      ANTHROPIC_BASE_URL: props.baseUrl,
      ANTHROPIC_AUTH_TOKEN: KEY,
      CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: '1'
    }
    return { path: path('.claude', 'settings.json'), code: JSON.stringify({ env }, null, 2) }
  }
  if (tool.value.id === 'codex') {
    const code = `model_provider = "station"
model = "gpt-6.1-sol"

[model_providers.station]
name = "station"
base_url = "${props.baseUrl}/v1"
wire_api = "responses"
${buildCodexApiKeyAuthConfig(KEY)}`
    return { path: path('.codex', 'config.toml'), code: code.trim() }
  }
  return null
})

const highlighted = computed(() =>
  (config.value?.code ?? '').split('\n').map((line) =>
    line.split(/("[^"]*"(?:\s*:)?|^\[[^\]]+\])/).filter(Boolean).map((text) => ({
      text,
      kind: text.startsWith('[') ? 'table' : /^"[^"]*"$/.test(text) ? 'value' : ''
    }))
  )
)

const fields = computed(() => {
  const label = (name: string) => t(`station.guide.${tool.value.id}.${name}`)
  return tool.value.id === 'cherry'
    ? [
        { label: label('type'), value: 'OpenAI', copy: false },
        { label: label('address'), value: props.baseUrl, copy: true },
        { label: label('key'), value: KEY, copy: false }
      ]
    : ['open', 'press', 'choose'].map((name) => ({ label: label(name), value: label(`${name}Value`), copy: false }))
})

const copied = ref<{ name: string; state: 'copied' | 'copyFailed' } | null>(null)
const copyLabel = (name: string) => t(`station.${copied.value?.name === name ? copied.value.state : 'copy'}`)
let timer: ReturnType<typeof setTimeout> | undefined
async function copy(text: string, name: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = { name, state: 'copied' }
  } catch {
    copied.value = { name, state: 'copyFailed' }
  }
  clearTimeout(timer)
  timer = setTimeout(() => (copied.value = null), 1600)
}

// Switching tools: the marker slides, then the panel follows in the same direction.
const place = computed(() => Math.max(0, clients.value.indexOf(client.value)))
const markerPlace = computed(() => ({
  '--at': place.value,
  '--count': clients.value.length,
  '--col': place.value % 2,
  '--row': Math.floor(place.value / 2),
  '--rows': Math.ceil(clients.value.length / 2)
}))
const way = ref(1)
watch(place, (next, previous) => (way.value = next > previous ? 1 : -1), { flush: 'sync' })
watch(client, () => (copied.value = null))

const panelRef = ref<HTMLElement | null>(null)
function holdHeight() {
  if (panelRef.value && canAnimate()) panelRef.value.style.height = `${panelRef.value.offsetHeight}px`
}
function growHeight() {
  const panel = panelRef.value
  if (!panel?.style.height) return
  const before = panel.style.height
  panel.style.height = ''
  const after = panel.offsetHeight
  panel.style.height = before
  void panel.offsetHeight
  panel.style.height = `${after}px`
}
function freeHeight() {
  if (panelRef.value) panelRef.value.style.height = ''
}
onBeforeUnmount(() => clearTimeout(timer))
</script>

<style scoped>
.guide { position: relative; padding: 0 0 90px; }
.guide > .wrap { position: relative; }
.columns { display: grid; grid-template-columns: minmax(0, 330px) minmax(0, 1fr); gap: 24px; min-height: 560px; }

.tools { position: relative; z-index: 1; display: grid; grid-auto-rows: 1fr; gap: 12px; }
.marker { pointer-events: none; position: absolute; top: calc((100% + 12px) / var(--count) * var(--at)); right: 0; left: 0; z-index: 1; height: calc((100% - 12px * (var(--count) - 1)) / var(--count)); border-radius: 22px; background: linear-gradient(115deg, #ff9a36, #ff7200); box-shadow: 0 12px 36px #ff7a0040; transition: top 0.5s cubic-bezier(0.3, 1.35, 0.45, 1), left 0.5s cubic-bezier(0.3, 1.35, 0.45, 1); }
.tools button { display: flex; align-items: center; gap: 16px; min-height: 92px; padding: 16px 20px; border-radius: 22px; background: #f9eee4; color: #212025; text-align: left; transition: translate 0.25s; }
.tools button:not([aria-pressed='true']):hover { translate: 5px; }
.tools button > * { position: relative; z-index: 2; }
.tools i { display: grid; flex: none; place-items: center; width: 50px; height: 50px; border-radius: 15px; background: #ecd9c6; color: #7a3410; transition: background 0.35s, transform 0.5s cubic-bezier(0.3, 1.8, 0.5, 1); }
.tools button > span { flex: 1; min-width: 0; }
.tools strong { display: block; font: 700 20px/1.4 var(--station-round); }
.tools small { color: #6a6470; font-size: 14px; transition: color 0.35s; }
.arrow { flex: none; opacity: 0; transform: translateX(-14px); transition: opacity 0.3s, transform 0.5s cubic-bezier(0.2, 0.8, 0.2, 1); }
.tools [aria-pressed='true'] i { background: #fff3e4; transform: rotate(-6deg) scale(1.06); }
.tools [aria-pressed='true'] small { color: #3d1f08; }
.tools [aria-pressed='true'] .arrow { opacity: 1; transform: none; }

.terminal-container { display: flex; flex-direction: column; overflow: hidden; border: 1px solid #ffb56b2e; border-radius: 26px; background: linear-gradient(160deg, #2a1a15, #17141a 55%); box-shadow: 0 30px 80px #0009; transition: height 0.45s cubic-bezier(0.2, 0.8, 0.2, 1); }
.panel { display: flex; flex: 1; flex-direction: column; }
.swap-leave-active { transition: opacity 0.16s ease-in, transform 0.16s ease-in; }
.swap-leave-to { opacity: 0; transform: translateY(calc(var(--way) * -18px)); }
.swap-enter-active { transition: opacity 0.75s; }
.swap-enter-active > .row { animation: arrive 0.5s backwards cubic-bezier(0.2, 0.8, 0.2, 1); }
.swap-enter-active > .row:nth-child(2) { animation-delay: 0.08s; }
.swap-enter-active > .row:nth-child(3) { animation-delay: 0.16s; }
@keyframes arrive { from { opacity: 0; transform: translateY(calc(var(--way) * 34px)); } }
.swap-enter-active .lines li { animation: type 0.4s backwards ease-out; animation-delay: calc(0.16s + var(--i) * 0.035s); }
@keyframes type { from { clip-path: inset(0 100% 0 0); } to { clip-path: inset(0); } }
.path-enter-active, .path-leave-active { transition: opacity 0.16s, transform 0.16s; }
.path-enter-from { opacity: 0; transform: translateY(8px); }
.path-leave-to { opacity: 0; transform: translateY(-8px); }
.row { display: grid; grid-template-columns: 32px minmax(0, 1fr) auto; gap: 6px 16px; align-items: center; padding: 20px 28px; }
.row + .row { border-top: 1px solid #ffffff14; }
.row > b { display: grid; align-self: start; place-items: center; width: 32px; height: 32px; border-radius: 50%; background: #ff7a0026; color: var(--station-glow); font: 700 16px var(--station-round); }
h3 { font: 700 18px/32px var(--station-round); }
.row p { color: #c9c5cf; font-size: 15px; line-height: 1.65; }
.row a { color: var(--station-glow); font-size: 15px; text-decoration: underline; text-underline-offset: 4px; }
code, .lines, dd { font-family: ui-monospace, Menlo, Consolas, monospace; }
.command { display: flex; align-items: center; gap: 12px; min-width: 0; padding: 7px 7px 7px 16px; border-radius: 12px; background: #0b0a0e; font-size: 14px; }
.command code { overflow-wrap: anywhere; }
.command button, dl button { flex: none; padding: 6px 14px; border-radius: 8px; background: #ffffff17; color: #fff; font-size: 14px; }
.command button:hover, dl button:hover { background: #ffffff2e; }
.main { flex: 1; align-content: start; }
.main > .file, .main > dl { grid-column: 2/-1; }
.file { margin-top: 10px; overflow: hidden; border-radius: 16px; background: #0b0a0e; }
.file-head { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 14px; padding: 10px 10px 10px 20px; border-bottom: 1px solid #ffffff12; color: #d9d5de; font-size: 14px; }
.file-head > code { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.systems { position: relative; display: grid; grid-template-columns: 1fr 1fr; color: #a5a1ab; }
.systems::before { position: absolute; inset: 0 50% 0 0; border-radius: 8px; background: #ffffff1c; transition: transform 0.35s cubic-bezier(0.3, 1.3, 0.5, 1); content: ''; }
.systems.second::before { transform: translateX(100%); }
.systems button { position: relative; padding: 5px 10px; border-radius: 8px; transition: color 0.3s; white-space: nowrap; }
.systems [aria-pressed='true'] { color: #fff; }
.copy { display: inline-flex; align-items: center; gap: 6px; padding: 7px 16px; border-radius: 10px; background: var(--station-glow); color: #231205; font-weight: 650; transition: background 0.2s, scale 0.2s; }
.copy:active, .command button:active { scale: 0.94; }
.copy svg { animation: pop 0.35s cubic-bezier(0.3, 1.8, 0.5, 1); }
@keyframes pop { from { transform: scale(0.3); } }
.copy:hover { background: #ffc994; }
.lines { padding: 16px 20px 18px 0; counter-reset: line; font-size: 14px; line-height: 1.9; }
.lines li { position: relative; min-height: 1.9em; padding-left: 62px; color: #efe9e4; counter-increment: line; overflow-wrap: anywhere; white-space: pre-wrap; }
.lines li::before { position: absolute; left: 0; width: 38px; color: #86818d; text-align: right; content: counter(line); }
.value { color: #ffc27d; }
.table { color: #8fdcc8; }
dl { margin-top: 10px; overflow: hidden; border-radius: 16px; background: #0b0a0e; }
dl > div { display: flex; align-items: center; gap: 16px; min-height: 60px; padding: 10px 12px 10px 20px; }
dl > div + div { border-top: 1px solid #ffffff12; }
dt { flex: none; width: 7em; color: #b5b1bb; font-size: 15px; }
dd { flex: 1; min-width: 0; color: #ffc27d; font-size: 15px; overflow-wrap: anywhere; }

@media (max-width: 900px) {
  .guide { padding-bottom: 50px; }
  .columns { grid-template-columns: minmax(0, 1fr); gap: 16px; min-height: 0; }
  .tools { grid-template-columns: 1fr 1fr; gap: 10px; }
  .tools button { flex-direction: column; align-items: flex-start; gap: 8px; min-height: 0; padding: 14px; border-radius: 18px; }
  .tools button:not([aria-pressed='true']):hover { translate: none; }
  .marker { top: calc((100% + 10px) / var(--rows) * var(--row)); right: auto; left: calc((100% + 10px) / 2 * var(--col)); width: calc((100% - 10px) / 2); height: calc((100% - 10px * (var(--rows) - 1)) / var(--rows)); border-radius: 18px; }
  .tools i { width: 40px; height: 40px; border-radius: 12px; }
  .tools strong { font-size: 17px; }
  .tools small { font-size: 13px; }
  .arrow { display: none; }
  .terminal-container { border-radius: 22px; }
  .row { grid-template-columns: 30px minmax(0, 1fr); gap: 6px 12px; padding: 18px 14px; }
  .command { grid-column: 1/-1; justify-content: space-between; margin-top: 6px; }
  .main > .file, .main > dl { grid-column: 1/-1; }
  .file-head { gap: 10px 4px; padding-left: 14px; }
  .file-head > code { flex-basis: 100%; }
  .systems { flex: 1; font-size: 13px; }
  .systems button { padding-inline: 8px; }
  .copy { padding-inline: 12px; }
  .lines { font-size: 13px; }
  .lines li { padding-left: 40px; }
  .lines li::before { width: 26px; }
  dt { width: 5.5em; }
  dl > div { padding-left: 14px; }
}
@media (prefers-reduced-motion: reduce) {
  .marker, .tools *, .terminal-container, .systems::before, .swap-leave-active, .swap-enter-active, .path-enter-active, .path-leave-active { transition: none; }
  .swap-enter-active > .row, .swap-enter-active .lines li, .copy svg { animation: none; }
}
</style>
