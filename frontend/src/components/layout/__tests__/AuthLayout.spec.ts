// SEERCAT-CUSTOM(ui-theme)
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub, type VueWrapper } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'

import AuthLayout from '../AuthLayout.vue'

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    siteName: 'SeerCat',
    siteLogo: '',
    cachedPublicSettings: {},
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn()
  })
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key })
}))

const Page = defineComponent({
  components: { AuthLayout },
  setup: () => ({ shown: ref(false) }),
  template: `<AuthLayout scene="wave">
    <input id="email" type="email" autocomplete="email" />
    <div>
      <input id="password" :type="shown ? 'text' : 'password'" autocomplete="new-password" />
      <button type="button" id="eye" @click="shown = !shown"><i v-if="shown" key="a" /><b v-else key="b" /></button>
    </div>
  </AuthLayout>`
})

let wrapper: VueWrapper
const mountPage = () =>
  (wrapper = mount(Page, { attachTo: document.body, global: { stubs: { RouterLink: RouterLinkStub } } }))
const visibleFaces = () =>
  wrapper.findAll('img.face').filter((face) => (face.element as HTMLElement).style.display !== 'none')

describe('AuthLayout', () => {
  afterEach(() => wrapper?.unmount())

  it('changes only the face overlay while fields are used, keeping the waving artwork', async () => {
    mountPage()
    expect(visibleFaces()).toHaveLength(0)

    for (const [selector, art] of [['#email', 'auth-look'], ['#password', 'auth-closed']]) {
      const field = wrapper.get(selector).element as HTMLInputElement
      field.focus()
      await wrapper.vm.$nextTick()
      expect(visibleFaces().map((face) => face.attributes('src'))).toEqual([expect.stringContaining(art)])
      expect(wrapper.find('img[src*="auth-wave"]').exists()).toBe(true)
    }
  })

  it('peeks and keeps focus in the field when the password is shown', async () => {
    mountPage()
    ;(wrapper.get('#password').element as HTMLInputElement).focus()
    await wrapper.get('#eye b').trigger('click')
    await wrapper.vm.$nextTick()
    await wrapper.vm.$nextTick()

    expect(document.activeElement?.id).toBe('password')
    expect(visibleFaces()[0].attributes('src')).toContain('auth-peek')
  })

  it('applies the palette only while a sign-in page is mounted', () => {
    mountPage()
    expect(document.body.classList.contains('station-theme')).toBe(true)
    wrapper.unmount()
    expect(document.body.classList.contains('station-theme')).toBe(false)
  })
})
