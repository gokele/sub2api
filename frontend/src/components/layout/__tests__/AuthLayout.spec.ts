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
  props: { scene: String, split: Boolean },
  setup: () => ({ shown: ref(false) }),
  template: `<AuthLayout :scene="scene" :split="split">
    <input v-if="scene !== 'mail'" id="email" type="email" autocomplete="email" />
    <div>
      <input id="password" :type="shown ? 'text' : 'password'" autocomplete="new-password" />
      <button type="button" id="eye" @click="shown = !shown"><i v-if="shown" key="a" /><b v-else key="b" /></button>
    </div>
  </AuthLayout>`
})

let wrapper: VueWrapper
const mountPage = () =>
  (wrapper = mount(Page, { attachTo: document.body, global: { stubs: { RouterLink: RouterLinkStub } } }))
const dialMode = () => wrapper.get('.scene > svg.station-dial.aperture').attributes('data-mode')

describe('AuthLayout', () => {
  afterEach(() => wrapper?.unmount())

  it('uses one background and switches the dial for each scene', async () => {
    mountPage()
    expect(dialMode()).toBe('idle')
    await wrapper.setProps({ scene: 'wave' })
    expect(dialMode()).toBe('ready')
    await wrapper.setProps({ scene: 'mail' })
    expect(dialMode()).toBe('mail')
    expect(wrapper.findAll('.scene img')).toHaveLength(1)
    expect(wrapper.get('.scene img').attributes('src')).toContain('auth.webp')
  })

  it('opts into the panorama without remounting the fields or their interactive dial', async () => {
    mountPage()
    const email = wrapper.get('#email').element as HTMLInputElement
    email.focus()
    await wrapper.setProps({ split: true })
    expect(wrapper.get('.station-auth').classes()).toContain('split')
    expect(wrapper.get('.scene img').attributes('src')).toContain('auth-split.webp')
    expect(document.activeElement).toBe(email)
    expect(dialMode()).toBe('focus')
    await wrapper.setProps({ scene: 'mail' })
    expect(dialMode()).toBe('mail')
  })

  it('restores the scene mode after blur or removal of the focused input', async () => {
    mountPage()
    await wrapper.setProps({ scene: 'wave' })
    const email = wrapper.get('#email').element as HTMLInputElement
    email.focus()
    await wrapper.vm.$nextTick()
    expect(dialMode()).toBe('focus')
    email.blur()
    await wrapper.vm.$nextTick()
    expect(dialMode()).toBe('ready')
    email.focus()
    await wrapper.setProps({ scene: 'mail' })
    expect(dialMode()).toBe('mail')
  })

  it('keeps focus in the password field and adjusts the aperture when toggling visibility', async () => {
    mountPage()
    const password = wrapper.get('#password').element as HTMLInputElement
    password.focus()
    await wrapper.vm.$nextTick()
    expect(dialMode()).toBe('closed')

    await wrapper.get('#eye b').trigger('click')
    await wrapper.vm.$nextTick()
    expect(document.activeElement).toBe(password)
    expect(dialMode()).toBe('partial')

    await wrapper.get('#eye i').trigger('click')
    await wrapper.vm.$nextTick()
    expect(document.activeElement).toBe(password)
    expect(dialMode()).toBe('closed')
  })

  it('applies the palette only while a sign-in page is mounted', () => {
    mountPage()
    expect(document.body.classList.contains('station-theme')).toBe(true)
    wrapper.unmount()
    expect(document.body.classList.contains('station-theme')).toBe(false)
  })
})
