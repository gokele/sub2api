// SEERCAT-CUSTOM(model-quality) — untrusted model output is never mounted as HTML.
const SVG_NS = 'http://www.w3.org/2000/svg'
const MAX_BYTES = 512 * 1024
const MAX_ELEMENTS = 2000
const MAX_DEPTH = 48
const MAX_ANIMATIONS = 160

const tags = new Set([
  'svg', 'g', 'defs', 'symbol', 'use', 'path', 'circle', 'ellipse', 'rect', 'line',
  'polyline', 'polygon', 'text', 'tspan', 'linearGradient', 'radialGradient', 'stop',
  'clipPath', 'mask', 'animate', 'animateTransform', 'animateMotion', 'mpath'
])
const animatable = new Set([
  'transform', 'opacity', 'x', 'y', 'x1', 'y1', 'x2', 'y2', 'cx', 'cy', 'r', 'rx',
  'ry', 'd', 'points', 'width', 'height', 'fill', 'fill-opacity', 'stroke', 'stroke-width',
  'stroke-opacity', 'stroke-dasharray', 'stroke-dashoffset', 'stop-color', 'stop-opacity'
])
const attributes = new Set([
  ...animatable,
  'id', 'class', 'style', 'viewBox', 'preserveAspectRatio', 'transform-origin',
  'transform-box', 'stroke-linecap', 'stroke-linejoin', 'stroke-miterlimit', 'fill-rule',
  'clip-path', 'clip-rule', 'mask', 'maskUnits', 'maskContentUnits', 'color', 'vector-effect',
  'gradientUnits', 'gradientTransform', 'offset', 'fx', 'fy', 'spreadMethod', 'clipPathUnits',
  'text-anchor', 'font-size', 'font-weight', 'font-family', 'dominant-baseline', 'dx', 'dy',
  'pathLength', 'attributeName', 'type', 'begin', 'dur', 'repeatCount', 'repeatDur',
  'from', 'to', 'by', 'values', 'keyTimes', 'keyPoints', 'keySplines', 'calcMode', 'additive',
  'accumulate', 'rotate', 'path'
])
const localRef = /^#[\w.-]+$/

// Keep local gradient, clip and mask references. Reject styles with imports, escapes,
// external resource functions or CSS capable of synthesizing arbitrary resource URLs.
function safeValue(text: string): string {
  const value = text.replace(/\/\*[\s\S]*?\*\//g, '')
  const withoutLocalPaint = value.replace(/url\(\s*(['"]?)#[\w.-]+\1\s*\)/gi, '')
  if (/[\\\uFFFD]|@(?!(?:keyframes|-webkit-keyframes|media)\b)|(?:url|src|image|image-set|cross-fade|expression|filter|:has)\s*\(|(?:https?|javascript|data|file|blob):/i.test(withoutLocalPaint)) {
    return ''
  }
  return value
}

export interface QualityPreviewDocument {
  srcdoc: string
  animated: boolean
  scripted: boolean
  error: '' | 'invalid' | 'limit'
}

function unavailable(error: 'invalid' | 'limit', scripted = false): QualityPreviewDocument {
  return { srcdoc: '', error, scripted, animated: false }
}

// Count expanded <use> trees too. A short SVG can describe a recursive or
// exponentially large drawing even with very few elements in the source.
function withinBudget(root: Element): boolean {
  let remaining = MAX_ELEMENTS * 2
  let animations = MAX_ANIMATIONS
  function visit(el: Element, depth: number): boolean {
    if (--remaining < 0 || depth > MAX_DEPTH) return false
    if (el.localName.startsWith('animate') && --animations < 0) return false
    if (el.localName === 'use') {
      const id = el.getAttribute('href')?.slice(1)
      const target = id && root.ownerDocument.getElementById(id)
      if (target && !visit(target, depth + 1)) return false
    }
    for (const child of el.children) {
      if (!visit(child, depth + 1)) return false
    }
    return true
  }
  return visit(root, 0)
}

export function buildQualityPreview(html: string): QualityPreviewDocument {
  if (!html) return unavailable('invalid')
  if (html.length > MAX_BYTES || new TextEncoder().encode(html).length > MAX_BYTES ||
    (html.match(/</g)?.length ?? 0) > MAX_ELEMENTS * 3) return unavailable('limit')

  // Template contents in a detached document are inert even during parsing.
  // No DOMParser(text/html), live document or iframe sees the original HTML.
  const template = document.implementation.createHTMLDocument('').createElement('template')
  template.innerHTML = html
  const content = template.content
  const scripted = !!content.querySelector('script, [onload]')
  const source = content.querySelector('svg')
  if (!source || source.namespaceURI !== SVG_NS) return unavailable('invalid', scripted)

  const doc = document.implementation.createDocument(SVG_NS, 'svg', null)
  const svg = doc.documentElement
  let count = 0
  let animation = false
  function copy(from: Element, to: Element, depth: number): boolean {
    if (++count > MAX_ELEMENTS || depth > MAX_DEPTH) return false
    for (const attr of from.attributes) {
      if (attr.localName === 'href' && ['use', 'mpath', 'animate', 'animateTransform', 'animateMotion'].includes(from.localName)) {
        if (localRef.test(attr.value)) to.setAttribute('href', attr.value)
      } else if (!attr.namespaceURI && attributes.has(attr.name)) {
        const value = safeValue(attr.value)
        if (value) to.setAttribute(attr.name, value)
      }
    }
    for (const child of from.childNodes) {
      if (child.nodeType === Node.TEXT_NODE && ['text', 'tspan'].includes(from.localName)) {
        to.appendChild(doc.createTextNode(child.textContent ?? ''))
      }
      if (child.nodeType !== Node.ELEMENT_NODE) continue
      const element = child as Element
      const tag = element.localName
      if (element.namespaceURI !== SVG_NS || !tags.has(tag)) continue
      if (tag.startsWith('animate')) {
        const name = element.getAttribute('attributeName') || ''
        if (tag === 'animateMotion' ? name !== '' : !animatable.has(name)) continue
        animation = true
      }
      const node = doc.createElementNS(SVG_NS, tag)
      if (!copy(element, node, depth + 1)) return false
      to.appendChild(node)
    }
    return true
  }
  if (!copy(source, svg, 0) || !withinBudget(svg)) return unavailable('limit', scripted)
  if (!svg.querySelector('path, rect, circle, ellipse, polygon, polyline, line, text')) {
    return unavailable('invalid', scripted)
  }
  const sheets = Array.from(content.querySelectorAll('style'), el => el.textContent || '')
  if (sheets.reduce((n, s) => n + s.length, 0) > 65536) return unavailable('limit', scripted)
  const css = sheets.map(safeValue).join('\n')
  if ((css.match(/{/g)?.length ?? 0) > 512) return unavailable('limit', scripted)
  if (css) {
    const style = doc.createElementNS(SVG_NS, 'style')
    style.textContent = css
    svg.prepend(style)
  }
  if (!svg.hasAttribute('viewBox')) {
    const w = parseFloat(svg.getAttribute('width') || '')
    const h = parseFloat(svg.getAttribute('height') || '')
    if (w > 0 && h > 0 && isFinite(w) && isFinite(h)) svg.setAttribute('viewBox', `0 0 ${w} ${h}`)
  }
  const xml = new XMLSerializer().serializeToString(svg)
  // Unpaired surrogates and non-XML text must not break the entire results page.
  if (/[^\t\n\r\u0020-\ud7ff\ue000-\ufffd\u{10000}-\u{10ffff}]/u.test(xml)) {
    return unavailable('invalid', scripted)
  }
  // SVG image mode disables interactive content and external resources. The
  // sandboxed frame has its own restrictive policy in addition to the site CSP.
  const policy = "default-src 'none'; script-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'"
  const srcdoc = `<!doctype html><meta http-equiv="Content-Security-Policy" content="${policy}"><style>html,body,img{margin:0;width:100%;height:100%;display:block;object-fit:contain;overflow:hidden}</style><img alt="" src="data:image/svg+xml;charset=utf-8,${encodeURIComponent(xml)}">`
  return { srcdoc, error: '', scripted, animated: animation || /(?:^|[;\s"{])animation(?:-name)?\s*:/i.test(xml) }
}
