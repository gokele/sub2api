// SEERCAT-CUSTOM(ui-theme): animated moves between the home page and the sign-in pages.
// Other routes, unsupported browsers and reduced motion keep the plain navigation.
import { nextTick } from 'vue'
import type { Router } from 'vue-router'

const STATION_PATHS = new Set(['/home', '/login', '/register', '/forgot-password', '/reset-password'])
const IMAGE_WAIT_MS = 400

// Where the two lanterns hang in each picture: their midpoint (x, y) and the gap between them.
// Lining them up makes the home page and the counter read as one shop seen by a moving camera.
const SHOPS = [
  { selector: '.station-home .art', x: 0.698, y: 0.427, gap: 0.412 },
  { selector: '.station-home .art-mobile', x: 0.517, y: 0.656, gap: 0.74 },
  { selector: '.station-auth .scene', x: 0.503, y: 0.233, gap: 0.401 }
]
interface Lanterns { x: number; y: number; gap: number }

function findLanterns(): Lanterns | undefined {
  for (const shop of SHOPS) {
    const box = document.querySelector(shop.selector)?.getBoundingClientRect()
    if (!box?.width) continue
    return { x: box.left + box.width * shop.x, y: box.top + box.height * shop.y, gap: box.width * shop.gap }
  }
  return undefined
}

function aimCamera(before: Lanterns | undefined, after: Lanterns | undefined) {
  const visible = before && after && before.y > 0 && before.y < window.innerHeight
  const move = visible
    ? { x: after.x - before.x, y: after.y - before.y, zoom: after.gap / before.gap }
    : { x: 0, y: 0, zoom: 1.15 }
  const style = document.documentElement.style
  style.setProperty('--shop-x', `${move.x.toFixed(1)}px`)
  style.setProperty('--shop-y', `${move.y.toFixed(1)}px`)
  style.setProperty('--shop-zoom', move.zoom.toFixed(4))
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
  let before: Lanterns | undefined

  router.beforeResolve((to, from) => {
    if (!from.name || to.path === from.path) return
    if (!STATION_PATHS.has(to.path) || !STATION_PATHS.has(from.path)) return
    if (!document.startViewTransition || document.hidden) return
    if (!window.matchMedia('(prefers-reduced-motion: no-preference)').matches) return

    finish?.()
    const root = document.documentElement
    root.classList.add('station-move', 'station-moved') // station-moved stays: entrance animations must not replay
    before = findLanterns()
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
    aimCamera(before, findLanterns())
    resolve()
  })
  router.onError(() => {
    finish?.()
    finish = undefined
  })
}
