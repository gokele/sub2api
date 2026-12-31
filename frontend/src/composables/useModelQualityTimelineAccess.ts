// SEERCAT-CUSTOM(model-quality) — one visibility check for a signed-in user's sidebar and page.
import { computed, ref, shallowRef, watch, type Ref } from 'vue'
import { modelQualityAPI } from '@/api/admin/modelQuality'
import { useAuthStore } from '@/stores'

type Access = {
  userID: number
  state: Ref<'checking' | 'enabled' | 'closed'>
  checking: boolean
  observers: number
  stop: () => void
}

// Keep the menu hidden until the server opts this user in. The timeline and
// each individual preview independently recheck permissions on the server.
const sessionAccess = new WeakMap<ReturnType<typeof useAuthStore>, Access>()

async function check(access: Access, background = false) {
  if (access.checking) return
  access.checking = true
  if (!background) access.state.value = 'checking'
  try {
    access.state.value = (await modelQualityAPI.userEnabled()) === true ? 'enabled' : 'closed'
  } catch {
    access.state.value = 'closed'
  } finally {
    access.checking = false
  }
}

function observe(userID: number): Access {
  const access: Access = {
    userID,
    state: ref('closed'),
    checking: false,
    observers: 0,
    stop() {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
      window.removeEventListener('focus', refresh)
    },
  }
  // Revoke an already-visible link without a reload. Avoid polling every
  // logged-in client when the feature is off (the default).
  function refresh() {
    if (!document.hidden) void check(access, true)
  }
  const timer = setInterval(() => {
    if (access.state.value === 'enabled') refresh()
  }, 30_000)
  document.addEventListener('visibilitychange', refresh)
  window.addEventListener('focus', refresh)
  return access
}

export function useModelQualityTimelineAccess(entry: 'sidebar' | 'page') {
  const auth = useAuthStore()
  const current = shallowRef<Access>()
  watch(
    () => auth.isAuthenticated && (entry === 'page' || !auth.isAdmin) ? auth.user?.id : null,
    (userID, _, onCleanup) => {
      current.value = undefined
      if (!userID) return
      const previous = sessionAccess.get(auth)
      const access = previous?.userID === userID ? previous : observe(userID)
      sessionAccess.set(auth, access)
      current.value = access
      access.observers++
      if (access.observers === 1 || entry === 'page') void check(access)
      onCleanup(() => {
        if (--access.observers !== 0) return
        access.stop()
        if (sessionAccess.get(auth) === access) sessionAccess.delete(auth)
      })
    },
    { immediate: true },
  )
  return computed(() => current.value?.state.value ?? 'closed')
}
