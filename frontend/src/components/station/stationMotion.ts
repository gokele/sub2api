// SEERCAT-CUSTOM(ui-theme): scroll reveals and parallax for the home page.
import { onBeforeUnmount, onMounted, type Ref } from 'vue'

export const canAnimate = () => window.matchMedia?.('(prefers-reduced-motion: no-preference)')?.matches ?? false

// Elements with data-reveal wait below the fold, then play their CSS transition once.
// The waiting state is an attribute because Vue rewrites class lists.
export function useReveal(root: Ref<HTMLElement | null>) {
  let observer: IntersectionObserver | undefined
  onMounted(() => {
    if (!root.value || !canAnimate() || typeof IntersectionObserver === 'undefined') return
    observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue
        entry.target.removeAttribute('data-waiting')
        observer?.unobserve(entry.target)
      }
    }, { rootMargin: '0px 0px -12% 0px' })
    for (const element of root.value.querySelectorAll('[data-reveal]')) {
      element.setAttribute('data-waiting', '')
      observer.observe(element)
    }
  })
  onBeforeUnmount(() => observer?.disconnect())
}

// Writes --drift to each [data-drift] element: -1 entering from below, 0 centred, 1 leaving at the top.
export function createDrift(root: HTMLElement) {
  const layers = [...root.querySelectorAll<HTMLElement>('[data-drift]')].map((element) => ({ element, value: NaN }))
  return () => {
    for (const layer of layers) {
      const box = (layer.element.parentElement ?? layer.element).getBoundingClientRect()
      if (box.bottom < -200 || box.top > window.innerHeight + 200) continue
      const reach = (window.innerHeight + box.height) / 2
      const target = Math.max(-1, Math.min(1, (window.innerHeight / 2 - box.top - box.height / 2) / reach))
      if (Math.abs(target - layer.value) < 0.0005) continue
      layer.value = Number.isNaN(layer.value) ? target : layer.value + (target - layer.value) * 0.14
      layer.element.style.setProperty('--drift', layer.value.toFixed(4))
    }
  }
}
