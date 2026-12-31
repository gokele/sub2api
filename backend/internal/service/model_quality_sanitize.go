// SEERCAT-CUSTOM(model-quality) — the user timeline receives only reconstructed artwork.
package service

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	qualityShapes = qualityNames("circle ellipse line path polygon polyline rect")
	qualityTags   = qualityNames("svg g defs symbol use linearGradient radialGradient stop clipPath mask animate animateTransform animateMotion mpath")
	qualityPaint  = qualityNames(`transform opacity x y x1 y1 x2 y2 cx cy r rx ry d points width height fill fill-opacity
		stroke stroke-width stroke-opacity stroke-dasharray stroke-dashoffset stop-color stop-opacity`)
	qualityAttrs = qualityNames(`id class viewBox preserveAspectRatio transform-origin transform-box stroke-linecap
		stroke-linejoin stroke-miterlimit fill-rule clip-path clip-rule mask maskUnits maskContentUnits color
		vector-effect gradientUnits gradientTransform offset fx fy spreadMethod clipPathUnits pathLength attributeName
		type begin dur repeatCount repeatDur from to by values keyTimes keyPoints keySplines calcMode additive accumulate rotate path`)
	qualityCSSProps = qualityNames(`transform-origin transform-box stroke-linecap stroke-linejoin stroke-miterlimit
		fill-rule clip-path clip-rule mask color vector-effect visibility display animation animation-name animation-delay
		animation-duration animation-direction animation-iteration-count animation-timing-function animation-fill-mode`)

	qualityFragment = regexp.MustCompile(`^#[\w.-]+$`)
	qualityPaintRef = regexp.MustCompile(`(?i)url\(\s*['"]?(#[\w.-]+)['"]?\s*\)`)
	qualityValue    = regexp.MustCompile(`^[\w\s.,%#()+;-]+$`)
	qualityUnsafe   = regexp.MustCompile(`(?i)(?:url|src|image|image-set|expression|filter|cross-fade)\s*\(`)
	qualityComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	qualitySelector = regexp.MustCompile(`^[\w\s.,%#>*+~-]+$`)
	qualityKeyframe = regexp.MustCompile(`^@(?:-webkit-)?keyframes\s+[\w-]+$`)
)

func qualityNames(s string) map[string]bool {
	out := make(map[string]bool)
	for _, name := range strings.Fields(s) {
		out[name] = true
	}
	return out
}

// No escaped identifiers, URIs, CSS strings or markup. Fragment paints such as
// fill="url(#sky)" and semicolon-separated SMIL keyframes are retained.
func qualityPaintValue(value string) string {
	value = strings.TrimSpace(value)
	plain := value
	if strings.Contains(value, "(") {
		plain = qualityPaintRef.ReplaceAllString(value, "$1")
	}
	if !qualityValue.MatchString(plain) || qualityUnsafe.MatchString(plain) {
		return ""
	}
	if plain == value {
		return value
	}
	return qualityPaintRef.ReplaceAllString(value, "url($1)")
}

func qualityDeclarations(css string) string {
	var out strings.Builder
	for declaration := range strings.SplitSeq(css, ";") {
		prop, value, ok := strings.Cut(declaration, ":")
		prop = strings.TrimSpace(prop)
		if !ok || !(qualityPaint[prop] || qualityCSSProps[prop]) {
			continue
		}
		if value = qualityPaintValue(value); value != "" {
			out.WriteString(prop + ":" + value + ";")
		}
	}
	return out.String()
}

// Recognize only simple selector blocks, plus a single level of @keyframes.
// Reject nesting, imports and malformed CSS rather than returning raw styles.
func qualityStyles(css string) string {
	var out strings.Builder
	inKeyframes := false
	for {
		css = strings.TrimSpace(css)
		if css == "" && !inKeyframes {
			return out.String()
		}
		if inKeyframes && strings.HasPrefix(css, "}") {
			out.WriteByte('}')
			css, inKeyframes = css[1:], false
			continue
		}
		selector, rest, found := strings.Cut(css, "{")
		if !found {
			return ""
		}
		selector = strings.TrimSpace(selector)
		if !inKeyframes && qualityKeyframe.MatchString(selector) {
			out.WriteString(selector + "{")
			css, inKeyframes = rest, true
			continue
		}
		values, next, closed := strings.Cut(rest, "}")
		if !closed || strings.Contains(values, "{") {
			return ""
		}
		if qualitySelector.MatchString(selector) {
			if declarations := qualityDeclarations(values); declarations != "" {
				out.WriteString(selector + "{" + declarations + "}")
			}
		}
		css = next
	}
}

type qualityDrawing struct {
	sheets       strings.Builder
	elementCount int
	ids          map[string]*html.Node
}

func (d *qualityDrawing) addSheet(style *html.Node) {
	for child := range style.ChildNodes() {
		if child.Type == html.TextNode {
			d.sheets.WriteString(child.Data)
			d.sheets.WriteByte('\n')
		}
	}
}

func qualityAttribute(element string, attr html.Attribute) (string, string) {
	if attr.Key == "href" && (attr.Namespace == "" || attr.Namespace == "xlink") &&
		(element == "use" || element == "mpath" || strings.HasPrefix(element, "animate")) &&
		qualityFragment.MatchString(attr.Val) {
		return "href", attr.Val
	}
	if attr.Namespace != "" {
		return "", ""
	}
	switch {
	case attr.Key == "style":
		return attr.Key, qualityDeclarations(qualityComment.ReplaceAllString(attr.Val, ""))
	case qualityPaint[attr.Key] || qualityAttrs[attr.Key]:
		return attr.Key, qualityPaintValue(attr.Val)
	}
	return "", ""
}

// Copy only SVG geometry, without comments, text, links or metadata. Do not
// descend into unknown elements such as foreignObject or script.
func (d *qualityDrawing) copy(n *html.Node, depth int) (*html.Node, bool) {
	d.elementCount++
	if d.elementCount > 2000 || depth > 48 {
		return nil, false
	}
	clone := &html.Node{Type: html.ElementNode, Namespace: "svg", Data: n.Data}
	animationTarget := ""
	seen := make(map[string]bool, len(n.Attr))
	for _, a := range n.Attr {
		name, value := qualityAttribute(n.Data, a)
		// Legacy xlink:href and href may both be present. Emit only one.
		if value == "" || seen[name] {
			continue
		}
		seen[name] = true
		if name == "attributeName" {
			animationTarget = value
		}
		clone.Attr = append(clone.Attr, html.Attribute{Key: name, Val: value})
	}
	if (n.Data == "animateMotion" && animationTarget != "") ||
		((n.Data == "animate" || n.Data == "animateTransform") && !qualityPaint[animationTarget]) {
		return nil, true
	}
	for child := range n.ChildNodes() {
		if child.Type != html.ElementNode || child.Namespace != "svg" {
			continue
		}
		if child.Data == "style" {
			d.addSheet(child)
			continue
		}
		if !qualityShapes[child.Data] && !qualityTags[child.Data] {
			continue
		}
		c, ok := d.copy(child, depth+1)
		if !ok {
			return nil, false
		}
		if c != nil {
			clone.AppendChild(c)
		}
	}
	for _, a := range clone.Attr {
		if a.Key == "id" {
			if d.ids[a.Val] != nil {
				return nil, false
			}
			d.ids[a.Val] = clone
		}
	}
	return clone, true
}

func (d *qualityDrawing) displayable(svg *html.Node) bool {
	elements, animations := 4000, 160
	visible := false
	var visit func(*html.Node, int, bool) bool
	visit = func(n *html.Node, depth int, hidden bool) bool {
		elements--
		if strings.HasPrefix(n.Data, "animate") {
			animations--
		}
		if elements < 0 || animations < 0 || depth > 48 {
			return false
		}
		if !hidden && qualityShapes[n.Data] {
			visible = true
		}
		// A small source can expand into an unbounded tree of nested uses.
		if n.Data == "use" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					if target := d.ids[a.Val[1:]]; target != nil && !visit(target, depth+1, hidden) {
						return false
					}
				}
			}
		}
		for child := range n.ChildNodes() {
			if !visit(child, depth+1, hidden || n.Data == "defs" || n.Data == "mask" || n.Data == "clipPath") {
				return false
			}
		}
		return true
	}
	return visit(svg, 0, false) && visible
}

// sanitizeQualityAnimation is for the image-only viewer in qualityPreview.ts.
// Never serve the original model HTML to timeline viewers, even as a fallback.
func sanitizeQualityAnimation(raw string) string {
	if raw == "" || len(raw) > modelQualityTextLimit || strings.Count(raw, "<") > 6000 {
		return ""
	}
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return ""
	}
	d := qualityDrawing{ids: make(map[string]*html.Node)}
	var root *html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if root == nil && n.Namespace == "svg" && n.Data == "svg" {
			root = n
		}
		if n.Data == "style" && n.Namespace == "" && (n.Parent.Data == "head" || n.Parent.Data == "body") {
			d.addSheet(n)
		}
	}
	if root == nil {
		return ""
	}
	svg, ok := d.copy(root, 0)
	if !ok || !d.displayable(svg) || d.sheets.Len() > 65536 || strings.Count(d.sheets.String(), "{") > 512 {
		return ""
	}
	svg.Attr = append(svg.Attr, html.Attribute{Key: "xmlns", Val: "http://www.w3.org/2000/svg"})
	if css := qualityStyles(qualityComment.ReplaceAllString(d.sheets.String(), "")); css != "" {
		style := &html.Node{Type: html.ElementNode, Namespace: "svg", Data: "style"}
		style.AppendChild(&html.Node{Type: html.TextNode, Data: css})
		svg.InsertBefore(style, svg.FirstChild)
	}
	var buf strings.Builder
	if html.Render(&buf, svg) != nil || buf.Len() > modelQualityTextLimit {
		return ""
	}
	return buf.String()
}
