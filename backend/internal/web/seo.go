//go:build embed

package web

// SEERCAT-CUSTOM(seo): search metadata for embedded SPA deployments.
import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const defaultSiteName = "SeerCat"

type seoSettings struct {
	Name        string `json:"site_name"`
	Subtitle    string `json:"site_subtitle"`
	HomeContent string `json:"home_content"`
	Compact     bool   `json:"compact_home_enabled"`
	BackendOnly bool   `json:"backend_mode_enabled"`
}

type frontendURLProvider interface {
	SEOFrontendURL() string
}

// Only match our static template's description. Vite may change whitespace
// and insert attributes; keep the title suffix and default copy in index.html.
var (
	descriptionTag     = regexp.MustCompile(`<meta\s+[^>]*\bname="description"[^>]*>`)
	descriptionContent = regexp.MustCompile(`\bcontent="([^"]*)"`)
)

func (s *FrontendServer) buildPages(ctx context.Context) *htmlPages {
	if s.settings == nil {
		return nil
	}
	settings, err := s.settings.GetPublicSettingsForInjection(ctx)
	if err != nil || settings == nil {
		return nil
	}
	data, err := json.Marshal(settings)
	if err != nil || bytes.Equal(data, []byte("null")) {
		return nil
	}
	var cfg seoSettings
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil
	}
	base := s.injectSettings(data)
	pages := &htmlPages{}
	if !cfg.BackendOnly {
		cfg.Name = strings.TrimSpace(cfg.Name)
		if cfg.Name == "" {
			cfg.Name = defaultSiteName
		}
		var frontendURL string
		if provider, ok := settings.(frontendURLProvider); ok {
			frontendURL = provider.SEOFrontendURL()
		}
		pages.baseURL = publicBaseURL(frontendURL, cfg.Name)
		pages.home = &CachedHTML{Content: cfg.homeHTML(base, pages.baseURL)}
	}
	pages.internal.Content = noIndexHTML(base, pages.baseURL)
	return pages
}

// The cache is shared by all hosts. Only use the administrator's public URL,
// never Host, X-Forwarded-Host or any other request-derived value.
func publicBaseURL(raw, name string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" && name == defaultSiteName {
		return "https://www.seercat.com"
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip, err := netip.ParseAddr(host); err == nil {
		if !ip.IsGlobalUnicast() || ip.IsPrivate() {
			return ""
		}
	} else if !strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ""
	}
	u.RawQuery, u.Fragment, u.ForceQuery = "", "", false
	return strings.TrimSuffix(strings.TrimRight(u.String(), "/"), "/home")
}

func noIndexHTML(base []byte, baseURL string) []byte {
	meta := `<meta name="robots" content="noindex" data-seercat-seo`
	if baseURL != "" {
		meta += ` data-home-url="` + html.EscapeString(baseURL+"/home") + `"`
	}
	return withSEOHead(base, meta+`>`)
}

func withSEOHead(base []byte, tags string) []byte {
	base = descriptionTag.ReplaceAll(base, nil)
	return bytes.Replace(base, []byte("</head>"), []byte(tags+"</head>"), 1)
}

func (cfg seoSettings) homeHTML(base []byte, baseURL string) []byte {
	_, after, _ := bytes.Cut(base, []byte("<title>"))
	titleText, _, _ := bytes.Cut(after, []byte("</title>"))
	title := html.UnescapeString(string(titleText))
	desc := strings.TrimSpace(cfg.Subtitle)
	switch desc {
	case "", "Subscription to API Conversion Platform", "AI API Gateway Platform":
		desc = ""
		if match := descriptionContent.FindSubmatch(descriptionTag.Find(base)); match != nil {
			desc = html.UnescapeString(string(match[1]))
		}
	}

	var tags strings.Builder
	meta := func(key, value string) {
		if value == "" {
			return
		}
		attr := "name"
		if strings.HasPrefix(key, "og:") {
			attr = "property"
		}
		tags.WriteString(`<meta ` + attr + `="` + key + `" content="` + html.EscapeString(value) + `" data-seercat-seo>`)
	}
	meta("description", desc)
	meta("og:type", "website")
	meta("og:site_name", cfg.Name)
	meta("og:title", title)
	meta("og:description", desc)
	meta("twitter:title", title)
	meta("twitter:description", desc)
	website := map[string]string{
		"@context": "https://schema.org", "@type": "WebSite",
		"name": cfg.Name, "description": desc,
	}
	if baseURL != "" {
		canonical := baseURL + "/home"
		tags.WriteString(`<link rel="canonical" href="` + html.EscapeString(canonical) + `" data-seercat-seo>`)
		meta("og:url", canonical)
		website["url"] = canonical
	}
	if baseURL != "" && cfg.Name == defaultSiteName {
		image := baseURL + "/seer-preview.jpg"
		meta("og:image", image)
		meta("og:image:width", "1200")
		meta("og:image:height", "630")
		meta("twitter:card", "summary_large_image")
		meta("twitter:image", image)
	} else {
		meta("twitter:card", "summary")
	}

	// json.Marshal escapes <, > and & inside strings, including </script>.
	structured, _ := json.Marshal(website)
	tags.WriteString(`<script type="application/ld+json" data-seercat-seo nonce="` + NonceHTMLPlaceholder + `">` + string(structured) + `</script>`)
	page := withSEOHead(base, tags.String())
	if strings.TrimSpace(cfg.HomeContent) == "" && !cfg.Compact {
		content := `<noscript><main><h1>` + html.EscapeString(title) + `</h1><p>` + html.EscapeString(desc) +
			`</p><p>请开启 JavaScript 以使用本站功能。</p></main></noscript>`
		page = bytes.Replace(page, []byte("</body>"), []byte(content+"</body>"), 1)
	}
	return page
}

func serveCrawlerDocument(c *gin.Context, baseURL string) {
	applyHTMLNoCacheHeaders(c.Writer.Header())
	if c.Request.URL.Path == "/robots.txt" {
		// Crawlers must be allowed to see the noindex directives on SPA routes.
		robots := "User-agent: *\nAllow: /\n"
		if baseURL != "" {
			robots += "Sitemap: " + baseURL + "/sitemap.xml\n"
		}
		c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(robots))
	} else {
		xml := `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
		if baseURL != "" {
			xml += "<url><loc>" + html.EscapeString(baseURL+"/home") + "</loc></url>"
		}
		c.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(xml+"</urlset>"))
	}
	c.Abort()
}
