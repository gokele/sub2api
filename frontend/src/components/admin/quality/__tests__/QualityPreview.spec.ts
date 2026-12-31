// SEERCAT-CUSTOM(model-quality) — run original HTML only in the isolated player.
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { nextTick } from 'vue'
import QualityPreview from '../QualityPreview.vue'

const html = '<!doctype html><svg><circle r="20"/></svg><script>requestAnimationFrame(ride)</script>'
const show = (mode?: 'thumbnail' | 'timeline') => mount(QualityPreview, {
  attachTo: document.body,
  props: { html, mode },
  global: { plugins: [createI18n({ legacy: false, locale: 'zh' })] }
})
function offer(source: Window, origin = 'null', data = 'seercat-player-ready') {
  const port = { postMessage: vi.fn(), close: vi.fn() }
  const event = new MessageEvent('message', { data, origin, source })
  Object.defineProperty(event, 'ports', { value: [port] })
  window.dispatchEvent(event)
  return port
}

describe('original HTML artwork preview', () => {
  beforeEach(() => { vi.stubGlobal('IntersectionObserver', undefined) })
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.useRealTimers()
    document.body.replaceChildren()
  })

  it.each([undefined, 'thumbnail', 'timeline'] as const)('autoplays %s without putting artwork on the host page', mode => {
    const wrapper = show(mode)
    const frame = wrapper.get('iframe')
    expect(frame.attributes('sandbox')).toBe('allow-scripts')
    expect(frame.attributes('referrerpolicy')).toBe('no-referrer')
    expect(frame.attributes('src')).toBe('/api/v1/model-quality/player')
    expect(frame.attributes('srcdoc')).toBeUndefined()
    expect(wrapper.html()).not.toContain('requestAnimationFrame')
    const player = frame.element.contentWindow!
    expect(player).toBeTruthy()
    expect(offer(window).postMessage).not.toHaveBeenCalled()
    expect(offer(player, location.origin).postMessage).not.toHaveBeenCalled()
    expect(offer(player, 'null', 'wrong').postMessage).not.toHaveBeenCalled()
    const port = offer(player)
    expect(port.postMessage).toHaveBeenCalledWith(html)
    expect(port.close).toHaveBeenCalledOnce()
    expect(offer(player).postMessage).not.toHaveBeenCalled()
    expect(wrapper.find('button').exists()).toBe(mode !== 'thumbnail')
    wrapper.unmount()
    expect(offer(player).postMessage).not.toHaveBeenCalled()
  })

  it('remounts on replay and change, never sends the new document to the old player', async () => {
    const wrapper = show()
    const original = wrapper.get('iframe').element
    offer(original.contentWindow!)
    await wrapper.get('button').trigger('click')
    const second = wrapper.get('iframe').element
    expect(second).not.toBe(original)
    expect(offer(second.contentWindow!).postMessage).toHaveBeenCalledWith(html)
    const previous = second.contentWindow!
    await wrapper.setProps({ html: '<svg><path/></svg>' })
    expect(offer(previous).postMessage).not.toHaveBeenCalled()
    expect(offer(wrapper.get('iframe').element.contentWindow!).postMessage).toHaveBeenCalledWith('<svg><path/></svg>')
    wrapper.unmount()
  })

  it('does not start a player for empty or oversized UTF-8 documents', async () => {
    const wrapper = show()
    for (const input of ['', '  ', '鹈'.repeat(200000)]) {
      await wrapper.setProps({ html: input })
      expect(wrapper.find('iframe').exists()).toBe(false)
    }
    wrapper.unmount()
  })

  it('unloads offscreen players and restarts them when visible', async () => {
    let notify!: (entries: { isIntersecting: boolean }[]) => void
    const disconnect = vi.fn()
    vi.stubGlobal('IntersectionObserver', class {
      constructor(cb: typeof notify) { notify = cb }
      observe() {}
      disconnect = disconnect
    })
    const wrapper = show('thumbnail')
    expect(wrapper.find('iframe').exists()).toBe(false)
    for (const isIntersecting of [true, false, true]) {
      notify([{ isIntersecting }])
      await nextTick()
      expect(wrapper.find('iframe').exists()).toBe(isIntersecting)
      if (isIntersecting) expect(offer(wrapper.get('iframe').element.contentWindow!).postMessage).toHaveBeenCalledWith(html)
    }
    wrapper.unmount()
    expect(disconnect).toHaveBeenCalledOnce()
  })

  it('fails closed when the player is blocked and permits a fresh attempt', async () => {
    vi.useFakeTimers()
    const wrapper = show()
    await wrapper.get('iframe').trigger('load')
    await vi.advanceTimersByTimeAsync(4000)
    expect(wrapper.text()).toContain('重试')
    expect(wrapper.find('iframe').exists()).toBe(false)
    await wrapper.get('button').trigger('click')
    const player = wrapper.get('iframe')
    await player.trigger('load')
    offer(player.element.contentWindow!)
    await vi.advanceTimersByTimeAsync(5000)
    expect(wrapper.find('iframe').exists()).toBe(true)
    wrapper.unmount()
  })
})
