<!-- SEERCAT-CUSTOM(ui-theme): boarding-pass stub shown beside the registration form. -->
<template>
  <div class="station-ticket" :class="{ stamped }" aria-hidden="true">
    <small>{{ t('station.pass.title') }}</small>
    <b class="passenger">{{ passenger }}</b>
    <dl>
      <div>
        <dt>{{ t('station.pass.route') }}</dt>
        <dd>{{ t('station.pass.routeValue') }}</dd>
      </div>
      <div>
        <dt>{{ t('station.pass.date') }}</dt>
        <dd>{{ date }}</dd>
      </div>
    </dl>
    <div class="barcode"><i v-for="(width, index) in bars" :key="index" :style="{ flexGrow: width }"></i></div>
    <span class="stamp">{{ t('station.pass.stamp') }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ email: string; stamped?: boolean }>()
const { t } = useI18n()

const passenger = computed(() => props.email.trim().split('@')[0] || t('station.pass.newcomer'))

const now = new Date()
const pad = (n: number) => String(n).padStart(2, '0')
const date = `${now.getFullYear()}.${pad(now.getMonth() + 1)}.${pad(now.getDate())}`

// Decorative only: the widths carry no account data.
const bars = computed(() => {
  let hash = 7
  for (const char of props.email) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  return Array.from({ length: 26 }, () => {
    hash = (Math.imul(hash, 1103515245) + 12345) >>> 0
    return 1 + ((hash >>> 16) % 4)
  })
})
</script>

<style scoped>
.station-ticket {
  --notch: radial-gradient(circle 11px at 0 0, transparent 98%, #000) 0 0/100% 51% no-repeat,
    radial-gradient(circle 11px at 0 100%, transparent 98%, #000) 0 100%/100% 51% no-repeat;
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 24px 16px;
  border-left: 2px dashed #fff;
  border-radius: 0 22px 22px 0;
  background: #f5832b;
  color: #251104;
  -webkit-mask: var(--notch);
  mask: var(--notch);
  transition: transform 0.7s cubic-bezier(0.5, 0, 0.8, 0.5) 0.65s, opacity 0.7s 0.65s;
}
.passenger {
  display: -webkit-box;
  min-height: 60px;
  overflow: hidden;
  font: 700 24px/1.25 var(--station-round);
  word-break: break-all;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}
dl { display: grid; gap: 10px; margin-top: 14px; }
dt { font-size: 13px; }
dd { font-weight: 700; }
.barcode { display: flex; gap: 2px; height: 56px; margin-top: auto; padding-top: 12px; }
.barcode i { flex: 1 1 0; background: #251104; transition: flex-grow 0.25s; }
.stamp {
  position: absolute;
  right: 18px;
  bottom: 100px;
  padding: 3px 12px;
  border: 4px solid #fff;
  border-radius: 10px;
  color: #fff;
  font: 700 25px var(--station-round);
  opacity: 0;
  transform: rotate(-14deg) scale(2.4);
}
.stamped .stamp { opacity: 1; transform: rotate(-14deg); transition: 0.22s cubic-bezier(0.3, 1.5, 0.5, 1); }
.station-ticket.stamped { opacity: 0; transform: translate(60px, 170px) rotate(16deg); }
@media (max-width: 820px), (max-width: 1000px) and (orientation: portrait) {
  .station-ticket {
    display: grid;
    grid-template-columns: minmax(0,1fr) auto;
    align-items: center;
    column-gap: 8px;
    padding: 10px 20px 12px;
    border-top: 2px dashed #fff;
    border-left: 0;
    border-radius: 0 0 22px 22px;
    -webkit-mask: none;
    mask: none;
  }
  .passenger { min-height: 0; font-size: 18px; -webkit-line-clamp: 1; }
  dl { grid-area: 1 / 2 / 3 / 3; margin: 0; gap: 0; text-align: right; font-size: 13px; }
  dt { display: none; }
  .barcode { grid-column: 1 / -1; height: 24px; padding-top: 8px; }
  .stamp { bottom: 18px; right: 28%; font-size: 18px; }
}
@media (max-width: 820px) and (max-height: 890px) {
  .station-ticket { grid-template-columns: minmax(0,1fr) auto 60px; padding: 7px 16px; column-gap: 14px; }
  .barcode { grid-area: 1 / 3 / 3 / 4; height: 34px; gap: 1px; padding: 0; margin: 0; }
}
</style>
