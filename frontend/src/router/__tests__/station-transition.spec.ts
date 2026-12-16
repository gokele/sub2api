import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { installStationTransition } from '../stationTransition'

const page = { template: '<div />' }

async function routerAt(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: ['/home', '/login', '/register', '/dashboard'].map((route) => ({ path: route, name: route, component: page }))
  })
  installStationTransition(router)
  await router.push(path)
  return router
}

describe('station page transition', () => {
  const start = vi.fn((update: () => Promise<void>) => {
    const done = Promise.resolve().then(update)
    return { ready: done, updateCallbackDone: done, finished: done }
  })

  beforeEach(() => {
    start.mockClear()
    Object.defineProperty(document, 'startViewTransition', { configurable: true, value: start })
  })
  afterEach(() => {
    Reflect.deleteProperty(document, 'startViewTransition')
    document.documentElement.className = ''
  })

  it('animates between the home page and sign-in pages and cleans up', async () => {
    const router = await routerAt('/home')
    expect(start).not.toHaveBeenCalled()
    await router.push('/login')
    expect(router.currentRoute.value.path).toBe('/login')
    expect(start).toHaveBeenCalledTimes(1)
    await vi.waitFor(() => expect(document.documentElement.classList.contains('station-move')).toBe(false))
  })

  it('leaves console navigation alone', async () => {
    const router = await routerAt('/login')
    await router.push('/dashboard')
    await router.push('/login')
    expect(start).not.toHaveBeenCalled()
  })

  it('navigates normally when the browser has no view transitions', async () => {
    Reflect.deleteProperty(document, 'startViewTransition')
    const router = await routerAt('/home')
    await router.push('/register')
    expect(router.currentRoute.value.path).toBe('/register')
  })
})
