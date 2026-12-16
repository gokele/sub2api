// SEERCAT-CUSTOM(ui-theme): tools covered by the home page guide.
import { computed } from 'vue'
import { useAppStore } from '@/stores'

const GUIDE_CLIENTS = ['Claude Code', 'Codex CLI', 'Cherry Studio', 'CC Switch'] as const
export type GuideClient = (typeof GUIDE_CLIENTS)[number]

// The CCS import button can be hidden in system settings; its guide goes with it.
export function useGuideClients() {
  const appStore = useAppStore()
  return computed(() =>
    GUIDE_CLIENTS.filter((name) => name !== 'CC Switch' || !appStore.cachedPublicSettings?.hide_ccs_import_button)
  )
}
