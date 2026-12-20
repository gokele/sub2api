// SEERCAT-CUSTOM(seo)
import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { createPageSeo, customSiteSubtitle, publicSiteName } from '../siteSeo'
import zh from '@/i18n/locales/zh/station'

const content = (name: string) =>
  document.head.querySelector<HTMLMetaElement>(`meta[name="${name}"],meta[property="${name}"]`)?.content
const canonical = () => document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href
const homeURL = 'https://brand.example/app/home'

describe('SeerCat public metadata', () => {
  afterEach(() => {
    document.head.querySelectorAll('[data-seercat-seo], [data-test-site]').forEach(tag => tag.remove())
  })

  it('keeps HTML defaults in sync with the Chinese homepage', () => {
    const page = new DOMParser().parseFromString(readFileSync('index.html', 'utf8'), 'text/html')
    expect(page.title).toBe(`${publicSiteName()} - ${zh.station.seoTitle}`)
    expect(page.querySelector('meta[name="description"]')?.getAttribute('content')).toBe(zh.station.seoDescription)
    expect(publicSiteName(' Sub2API ')).toBe('Sub2API')
    expect(customSiteSubtitle(' AI API Gateway Platform ')).toBe('')
    expect(customSiteSubtitle('Subscription to API Conversion Platform')).toBe('')
    expect(customSiteSubtitle(' My custom text ')).toBe('My custom text')
  })

  it('keeps a single canonical address on return, including from a direct login', () => {
    document.head.insertAdjacentHTML('beforeend', `<meta name="robots" content="noindex" data-seercat-seo data-home-url="${homeURL}">
      <meta name="theme-color" content="#123" data-test-site>`)
    const update = createPageSeo()
    for (let i = 0; i < 2; i++) {
      update(false, 'SeerCat', 'Login', 'Private')
      expect(content('robots')).toBe('noindex')
      expect(canonical()).toBeUndefined()
      expect(content('description')).toBeUndefined()
      expect(content('og:image')).toBeUndefined()
      expect(document.head.querySelector('script[type="application/ld+json"]')).toBeNull()
      update(true, 'SeerCat', 'SeerCat Home', 'Public')
      expect(content('robots')).toBeUndefined()
      expect(canonical()).toBe(homeURL)
      expect(content('og:url')).toBe(homeURL)
      expect(content('twitter:image')).toBe('https://brand.example/app/seer-preview.jpg')
      expect(document.head.querySelectorAll('meta[name="description"]')).toHaveLength(1)
      expect(content('theme-color')).toBe('#123')
    }
  })

  it('safely localizes the server markup and clears the SeerCat image on rebranding', () => {
    document.head.insertAdjacentHTML('beforeend', `<link rel="canonical" href="${homeURL}" data-seercat-seo>
      <script type="application/ld+json" nonce="abc" data-seercat-seo>{}</script>`)
    const update = createPageSeo()
    update(true, 'SeerCat', 'SeerCat', 'Welcome')
    expect(content('og:image')).toBeDefined()
    const description = '</script><b>sample</b>'
    update(true, 'Custom', 'Custom Site', description)
    expect(content('og:image')).toBeUndefined()
    expect(content('og:title')).toBe('Custom Site')
    expect(content('description')).toBe(description)
    expect(document.head.querySelector('b')).toBeNull()
    const scripts = document.head.querySelectorAll<HTMLScriptElement>('script[type="application/ld+json"]')
    expect(scripts).toHaveLength(1)
    expect(scripts[0].nonce).toBe('abc')
    expect(JSON.parse(scripts[0].text)).toMatchObject({ name: 'Custom', url: homeURL, description })
  })
})
