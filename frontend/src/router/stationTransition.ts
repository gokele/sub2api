// SEERCAT-CUSTOM(ui-theme): animated moves between the home page and the sign-in pages.
// Other routes, unsupported browsers and reduced motion keep the plain navigation.
import { nextTick } from 'vue'
import type { Router } from 'vue-router'

const STATION_PATHS = new Set(['/home', '/login', '/register', '/forgot-password', '/reset-password'])
const IMAGE_WAIT_MS = 400

// Use the rendered instrument as the camera anchor, including mobile art and pointer drift.
function findDial() {
  return document.querySelector('.station-home .relay, .station-auth .station-dial')?.getBoundingClientRect()
}

function aimCamera(before: DOMRect | undefined, after: DOMRect | undefined) {
  const move = before?.width && after?.width && before.bottom > 0 && before.top < window.innerHeight
    ? {
        x: after.left + after.width / 2 - (before.left + before.width / 2),
        y: after.top + after.height / 2 - (before.top + before.height / 2),
        zoom: after.width / before.width
      }
    : { x: 0, y: 0, zoom: 1.15 }
  const style = document.documentElement.style
  style.setProperty('--relay-x', `${move.x.toFixed(1)}px`)
  style.setProperty('--relay-y', `${move.y.toFixed(1)}px`)
  style.setProperty('--relay-zoom', move.zoom.toFixed(4))
}

async function imagesReady() {
  const visible = [...document.images].filter((image) => image.loading !== 'lazy' && image.offsetParent)
  await Promise.race([
    Promise.allSettled(visible.map((image) => image.decode())),
    new Promise((resolve) => setTimeout(resolve, IMAGE_WAIT_MS))
  ])
}

export function installStationTransition(router: Router) {
  let finish: (() => void) | undefined
  let before: DOMRect | undefined

  router.beforeResolve((to, from) => {
    if (!from.name || to.path === from.path) return
    if (!STATION_PATHS.has(to.path) || !STATION_PATHS.has(from.path)) return
    if (!document.startViewTransition || document.hidden) return
    if (!window.matchMedia('(prefers-reduced-motion: no-preference)').matches) return

    finish?.()
    const root = document.documentElement
    root.classList.add('station-move', 'station-moved') // station-moved stays: entrance animations must not replay
    before = findDial()
    return new Promise<void>((proceed) => {
      const transition = document.startViewTransition(() => {
        const updated = new Promise<void>((resolve) => (finish = resolve))
        proceed()
        return updated
      })
      transition.ready.catch(() => undefined) // skipped, for example when the tab is hidden
      transition.updateCallbackDone.catch(() => undefined)
      const done = () => root.classList.remove('station-move')
      transition.finished.then(done, done)
    })
  })

  router.afterEach(async () => {
    const resolve = finish
    if (!resolve) return
    finish = undefined
    await nextTick()
    await imagesReady()
    aimCamera(before, findDial())
    resolve()
  })
  router.onError(() => {
    finish?.()
    finish = undefined
  })
}
