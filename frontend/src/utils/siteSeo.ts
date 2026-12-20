// SEERCAT-CUSTOM(seo): keep SPA navigation in sync with the initial HTML from internal/web.
export const DEFAULT_SITE_NAME = 'SeerCat'

export function publicSiteName(value?: string): string {
  return value?.trim() || DEFAULT_SITE_NAME
}

export function customSiteSubtitle(value?: string): string {
  const subtitle = value?.trim() || ''
  return ['Subscription to API Conversion Platform', 'AI API Gateway Platform'].includes(subtitle) ? '' : subtitle
}

// Only manage tags belonging to this app. The server resolves the public URL
// from trusted settings, including when the first page is a login or callback.
export function createPageSeo() {
  const head = document.head
  const canonical = head.querySelector<HTMLLinkElement>('link[data-seercat-seo][rel="canonical"]')
  const robots = head.querySelector<HTMLMetaElement>('meta[data-seercat-seo][name="robots"]')
  const homeURL = canonical?.href || robots?.dataset.homeUrl
  const schema = head.querySelector<HTMLScriptElement>('script[data-seercat-seo][type="application/ld+json"]')
    ?? document.createElement('script')
  if (!schema.nonce) schema.nonce = head.querySelector<HTMLScriptElement>('script[nonce]')?.nonce || ''
  schema.type = 'application/ld+json'
  schema.dataset.seercatSeo = ''

  function meta(key: string, value: string) {
    const tag = document.createElement('meta')
    tag.dataset.seercatSeo = ''
    tag.setAttribute(key.startsWith('og:') ? 'property' : 'name', key)
    tag.content = value
    head.append(tag)
  }

  return (home: boolean, site: string, title: string, description: string) => {
    head.querySelectorAll('[data-seercat-seo]').forEach(tag => tag.remove())
    if (!home) {
      meta('robots', 'noindex')
      return
    }

    meta('description', description)
    meta('og:site_name', site)
    meta('og:title', title)
    meta('og:description', description)
    meta('og:type', 'website')
    meta('twitter:title', title)
    meta('twitter:description', description)
    if (homeURL) {
      const link = document.createElement('link')
      link.dataset.seercatSeo = ''
      link.rel = 'canonical'
      link.href = homeURL
      head.append(link)
      meta('og:url', homeURL)
    }
    if (homeURL && site === DEFAULT_SITE_NAME) {
      const image = homeURL.replace(/\/home$/, '/seer-preview.jpg')
      meta('og:image', image)
      meta('og:image:width', '1200')
      meta('og:image:height', '630')
      meta('twitter:card', 'summary_large_image')
      meta('twitter:image', image)
    } else {
      meta('twitter:card', 'summary')
    }

    schema.textContent = JSON.stringify({
      '@context': 'https://schema.org', '@type': 'WebSite',
      name: site, url: homeURL, description,
    }).replace(/</g, '\\u003c')
    head.append(schema)
  }
}
