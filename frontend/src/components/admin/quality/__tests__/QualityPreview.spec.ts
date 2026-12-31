// SEERCAT-CUSTOM(model-quality)
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import QualityPreview from '../QualityPreview.vue'
import { buildQualityPreview } from '../qualityPreview'

const frameSource = (html: string) => {
  const preview = buildQualityPreview(html)
  expect(preview.error).toBe('')
  const match = preview.srcdoc.match(/src="data:image\/svg\+xml;charset=utf-8,([^"]+)"/)
  expect(match).not.toBeNull()
  return decodeURIComponent(match![1])
}

const animated = `<html>
  <style>@keyframes pedal { to { transform: rotate(360deg) } }
    .wheel { transform-origin:center;animation: pedal 3s linear infinite }</style>
  <body><svg width="800" height="450">
    <defs><linearGradient id="sky"><stop stop-color="blue"/></linearGradient>
      <circle id="tyre" r="10"/></defs>
    <rect width="800" height="450" fill="url(#sky)"/>
    <g class="wheel"><use xlink:href="#tyre" />
      <animateTransform attributeName="transform" type="rotate" from="0" to="360" dur="2s" repeatCount="indefinite"/>
    </g></svg></body></html>`

describe('quality SVG preview', () => {
  afterEach(() => vi.restoreAllMocks())

  it('keeps local paints, dimensions, reused shapes, CSS and SMIL', () => {
    const svg = frameSource(animated)
    expect(svg).toContain('viewBox="0 0 800 450"')
    expect(svg).toContain('fill="url(#sky)"')
    expect(svg).toContain('<use href="#tyre"')
    expect(svg).toContain('@keyframes pedal')
    expect(svg).toContain('<animateTransform attributeName="transform"')
    expect(buildQualityPreview(animated).animated).toBe(true)
    expect(buildQualityPreview('<svg><path style="animation:ride 1s infinite"/></svg>').animated).toBe(true)
    expect(buildQualityPreview('<svg><path><animateMotion dur="3s" path="M0,0 L4,4"/></path></svg>').animated).toBe(true)
  })

  it('discards active content, navigations, external references and unsafe animations', () => {
    const raw = `<base href="//invalid.test/"><meta http-equiv="refresh" content="0;url=//invalid.test">
      <style>@import "//invalid.test";</style><style>svg { background: u/**/rl(//invalid.test) }</style>
      <script>parent.alert(1)</script><iframe src="//invalid.test"></iframe>
      <svg viewBox="0 0 600 300" onload="alert(1)">
        <foreignObject><div><img src="//invalid.test"></div></foreignObject>
        <image href="//invalid.test" /><use href="//invalid.test#foo"/>
        <a href="javascript:alert(1)"><text>click</text></a>
        <path onmouseover="parent.alert(1)" style="fill:url(&#x2f;/invalid.test)">
          <animate attributeName="href" values="javascript:alert(1)" dur="1s"/>
          <set attributeName="href" to="//invalid.test"/>
          <animate attributeName="opacity" values="1;0;1" dur="1s"/>
        </path><script>parent.postMessage(1)</script>
      </svg>`
    const svg = frameSource(raw)
    expect(svg).not.toMatch(/invalid\.test|javascript|onload|onmouseover|alert|parent\.|<a\s|<script|<image|<foreign|<set|attributeName="href"/i)
    expect(svg).toContain('attributeName="opacity"')
    expect(buildQualityPreview(raw).srcdoc).toContain("default-src 'none'; script-src 'none'")
  })

  it('keeps text inert and does not send input to a live document or HTML DOMParser', () => {
    const parse = vi.spyOn(DOMParser.prototype, 'parseFromString')
    const svg = frameSource('<svg><text>&lt;/text&gt;&lt;script&gt;evil()&lt;/script&gt;</text></svg>')
    expect(svg).toContain('&lt;script&gt;')
    expect(svg).not.toContain('<script>')
    expect(parse).not.toHaveBeenCalled()
    expect(document.body.textContent).not.toContain('evil()')
  })

  it('bounds raw bytes, nesting depth, animation count and recursive references', () => {
    for (const input of [
      '鹈'.repeat(200000),
      '<style>' + ' '.repeat(66000) + '</style><svg><rect/></svg>',
      '<svg>' + '<g>'.repeat(60) + '<path/>' + '</g>'.repeat(60) + '</svg>',
      '<svg><path/>' + '<animate attributeName="opacity" dur="1s"/>'.repeat(180) + '</svg>',
      '<svg><g id="loop"><path/><use href="#loop"/></g></svg>',
      '<svg><g id="a"><use href="#b"/></g><g id="b"><path/><use href="#a"/></g></svg>'
    ]) {
      expect(buildQualityPreview(input)).toMatchObject({ srcdoc: '', error: 'limit' })
    }
  })

  it('keeps valid Unicode text and rejects malformed UTF-16 without throwing', () => {
    expect(frameSource('<svg><text>🚲</text></svg>')).toContain('🚲')
    expect(buildQualityPreview('<svg><text>\ud800</text></svg>').error).toBe('invalid')
  })

  it('renders a sandboxed frame, remounts on replay and reports disabled scripts', async () => {
    const wrapper = mount(QualityPreview, {
      props: { html: animated },
      global: { plugins: [createI18n({ legacy: false, locale: 'zh' })] }
    })
    const frame = wrapper.get('iframe')
    expect(frame.attributes('sandbox')).toBe('')
    expect(frame.attributes('referrerpolicy')).toBe('no-referrer')
    expect(frame.attributes('srcdoc')).toContain('data:image/svg+xml')
    await wrapper.get('button').trigger('click')
    expect(wrapper.get('iframe').element).not.toBe(frame.element)
    await wrapper.setProps({ html: '<svg><circle r="15"/></svg><script>alert(1)</script>' })
    expect(wrapper.text()).toContain('脚本已禁用')
    expect(wrapper.find('button').exists()).toBe(false)
    await wrapper.setProps({ html: '<svg></svg><script>document.write("x")</script>' })
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.text()).toContain('脚本已禁用')
    await wrapper.setProps({ html: 'hello' })
    expect(wrapper.text()).toContain('未找到')
    wrapper.unmount()
  })
})
