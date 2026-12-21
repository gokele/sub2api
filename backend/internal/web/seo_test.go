//go:build embed

package web

// SEERCAT-CUSTOM(seo): exercise the actual embedded middleware without a browser.
import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type seoProvider struct {
	mockSettingsProvider
	url string
}

func (p *seoProvider) GetPublicSettingsForInjection(context.Context) (any, error) {
	p.called++
	return p, p.err
}

func (p *seoProvider) MarshalJSON() ([]byte, error) { return json.Marshal(p.settings) }
func (p *seoProvider) SEOFrontendURL() string       { return p.url }

func newSEOServer(t *testing.T, p *seoProvider) *FrontendServer {
	t.Helper()
	s, err := NewFrontendServer(p)
	require.NoError(t, err)
	s.baseHTML = []byte(`<html><head><title>SeerCat - 站点标题</title>
	<meta name="description" content="默认摘要 &amp; 更多" data-seercat-seo />
	</head><body><div id="app"></div></body></html>`)
	s.cache.SetBaseHTML(s.baseHTML)
	return s
}

func seoRequest(s *FrontendServer, path, etag, nonce string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, path, nil)
	c.Request.Host = "injected.example"
	c.Request.Header.Set("X-Forwarded-Host", "injected.example")
	c.Request.Header.Set("If-None-Match", etag)
	if nonce != "" {
		c.Set(middleware.CSPNonceKey, nonce)
	}
	s.Middleware()(c)
	c.Writer.WriteHeaderNow()
	return w
}

func TestSEOPublicAndInternalVariants(t *testing.T) {
	p := &seoProvider{url: "https://public.example/app/home/?secret=1#hash"}
	p.settings = map[string]string{"site_name": "SeerCat", "site_subtitle": "AI API Gateway Platform"}
	s := newSEOServer(t, p)
	login := seoRequest(s, "/login", "", "")
	internalTag := login.Header().Get("ETag")
	require.NotEmpty(t, internalTag)

	home := seoRequest(s, "/home?from=login", internalTag, "first")
	require.Equal(t, http.StatusOK, home.Code)
	homeTag := home.Header().Get("ETag")
	require.NotEmpty(t, homeTag)
	assert.NotEqual(t, internalTag, homeTag)
	assertNoStoreHTMLHeaders(t, home.Header())
	assert.Empty(t, home.Header().Get("X-Robots-Tag"))
	body := home.Body.String()
	assert.Equal(t, 1, strings.Count(body, `name="description"`))
	for _, want := range []string{
		`<title>SeerCat - 站点标题</title>`,
		`<meta name="description" content="默认摘要 &amp; 更多" data-seercat-seo>`,
		`<link rel="canonical" href="https://public.example/app/home" data-seercat-seo>`,
		`<meta property="og:url" content="https://public.example/app/home" data-seercat-seo>`,
		`<meta name="twitter:image" content="https://public.example/app/seer-preview.jpg" data-seercat-seo>`,
		`<meta property="og:image:width" content="1200"`, `<meta property="og:image:height" content="630"`,
		`<noscript><main><h1>SeerCat - 站点标题</h1><p>默认摘要 &amp; 更多</p>`,
	} {
		assert.Contains(t, body, want)
	}
	assert.Equal(t, 2, strings.Count(body, `nonce="first"`))
	for _, bad := range []string{"noindex", "injected.example", "secret=1", "#hash", NonceHTMLPlaceholder} {
		assert.NotContains(t, body, bad)
	}
	root := seoRequest(s, "/", homeTag, "second")
	require.Equal(t, http.StatusOK, root.Code)
	assert.Equal(t, homeTag, root.Header().Get("ETag"))
	assert.Equal(t, strings.ReplaceAll(body, `nonce="first"`, `nonce="second"`), root.Body.String())
	assert.Equal(t, http.StatusNotModified, seoRequest(s, "/", homeTag, "").Code)

	for _, path := range []string{"/", "/home"} {
		assert.Empty(t, seoRequest(s, path, "", "").Header().Get("X-Robots-Tag"))
	}
	for _, path := range []string{"/login", "/register", "/forgot-password", "/reset-password?token=abc", "/admin", "/dashboard", "/oauth/callback", "/index.html", "/unknown", "/home/"} {
		w := seoRequest(s, path, homeTag, "")
		assert.Equal(t, http.StatusOK, w.Code, path)
		assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"), path)
		assert.Equal(t, internalTag, w.Header().Get("ETag"), path)
		assert.Contains(t, w.Body.String(), `<meta name="robots" content="noindex" data-seercat-seo data-home-url="https://public.example/app/home">`)
		for _, bad := range []string{`name="description"`, "canonical", "og:", "twitter:", "application/ld+json", "<noscript>", "injected.example"} {
			assert.NotContains(t, w.Body.String(), bad, path)
		}
	}
	assert.Equal(t, 1, p.called)
}

func TestSEOBrandingAndEscaping(t *testing.T) {
	p := &seoProvider{url: "https://custom.example"}
	name, summary := `A & "</title><script>oops</script>`, `</script><script>oops</script> & <img>`
	p.settings = map[string]string{"site_name": name, "site_subtitle": summary}
	s := newSEOServer(t, p)
	body := seoRequest(s, "/", "", "unique").Body.String()
	assert.Contains(t, body, "<title>"+html.EscapeString(name)+" - 站点标题</title>")
	assert.Contains(t, body, `name="description" content="`+html.EscapeString(summary)+`"`)
	assert.NotContains(t, body, "<script>oops")
	assert.NotContains(t, body, "seer-preview.jpg")
	assert.NotContains(t, body, "SeerCat")
	_, after, ok := strings.Cut(body, `<script type="application/ld+json" data-seercat-seo nonce="unique">`)
	require.True(t, ok)
	data, _, ok := strings.Cut(after, "</script>")
	require.True(t, ok)
	var website map[string]string
	require.NoError(t, json.Unmarshal([]byte(data), &website))
	assert.Equal(t, "WebSite", website["@type"])
	assert.Equal(t, name, website["name"])
	assert.Equal(t, summary, website["description"])
	assert.Equal(t, "https://custom.example/home", website["url"])

	for _, settings := range []map[string]any{
		{"site_name": "Sub2API", "home_content": "Custom home"},
		{"site_name": "Sub2API", "compact_home_enabled": true},
	} {
		p.settings, p.url = settings, ""
		s.InvalidateCache()
		body := seoRequest(s, "/", "", "").Body.String()
		assert.Contains(t, body, "<title>Sub2API - 站点标题</title>")
		assert.NotContains(t, body, "canonical")
		assert.NotContains(t, body, "seercat.com")
		assert.NotContains(t, body, "<noscript>")
	}
}

func TestSEOCrawlerDocuments(t *testing.T) {
	p := &seoProvider{}
	p.settings = map[string]string{"site_subtitle": "Subscription to API Conversion Platform"}
	s := newSEOServer(t, p)
	robots := seoRequest(s, "/robots.txt", "", "")
	assert.Contains(t, robots.Header().Get("Content-Type"), "text/plain")
	assert.Equal(t, "User-agent: *\nAllow: /\nSitemap: https://www.seercat.com/sitemap.xml\n", robots.Body.String())
	sitemap := seoRequest(s, "/sitemap.xml", "", "")
	assert.Contains(t, sitemap.Header().Get("Content-Type"), "application/xml")
	assert.Equal(t, 1, strings.Count(sitemap.Body.String(), "<url>"))
	assert.Contains(t, sitemap.Body.String(), "<loc>https://www.seercat.com/home</loc>")
	assertNoStoreHTMLHeaders(t, sitemap.Header())
	initial := seoRequest(s, "/home", "", "")
	assert.Contains(t, initial.Body.String(), `name="description" content="默认摘要 &amp; 更多"`)
	p.url = "https://new.example"
	s.InvalidateCache()
	updated := seoRequest(s, "/home", initial.Header().Get("ETag"), "")
	assert.Equal(t, http.StatusOK, updated.Code)
	assert.NotEqual(t, initial.Header().Get("ETag"), updated.Header().Get("ETag"))
	assert.Contains(t, updated.Body.String(), "https://new.example/home")

	p.settings = map[string]bool{"backend_mode_enabled": true}
	s.InvalidateCache()
	for _, path := range []string{"/", "/home"} {
		w := seoRequest(s, path, "", "")
		assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"))
		assert.Contains(t, w.Body.String(), `name="robots" content="noindex"`)
		assert.NotContains(t, w.Body.String(), "https://new.example")
		assert.NotContains(t, w.Body.String(), "data-home-url")
	}
	assert.NotContains(t, seoRequest(s, "/robots.txt", "", "").Body.String(), "Sitemap:")
	assert.NotContains(t, seoRequest(s, "/sitemap.xml", "", "").Body.String(), "<url>")
}

func TestSEOFailureIsNotCached(t *testing.T) {
	p := &seoProvider{}
	p.err = errors.New("temporarily unavailable")
	s := newSEOServer(t, p)
	w := seoRequest(s, "/home", "", "")
	assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"))
	assert.Empty(t, w.Header().Get("ETag"))
	assert.Contains(t, w.Body.String(), `name="robots" content="noindex"`)
	assert.NotContains(t, w.Body.String(), "canonical")
	assert.NotContains(t, w.Body.String(), `name="description"`)
	p.err, p.settings = nil, map[string]any{}
	assert.Contains(t, seoRequest(s, "/home", "", "").Body.String(), "https://www.seercat.com/home")
}

func TestSEOPublicBaseURL(t *testing.T) {
	for _, raw := range []string{"ftp://example.org", "//example.org", "https://user:password@example.org", "http://localhost:8080", "http://10.0.0.1", "http://[::1]", "http://127.0.0.1", "http://internal", "http://server.local"} {
		assert.Empty(t, publicBaseURL(raw, "SeerCat"), raw)
	}
	assert.Equal(t, "http://public.example:8080", publicBaseURL("http://public.example:8080/?x=1#test", "Other"))
}

func TestSEOConcurrentInvalidation(t *testing.T) {
	cache := NewHTMLCache()
	_, before := cache.snapshot()
	cache.Invalidate()
	_, after := cache.snapshot()
	updated := &htmlPages{internal: CachedHTML{Content: []byte("updated")}}
	cache.storePages(updated, after)
	cache.storePages(&htmlPages{home: &CachedHTML{Content: []byte("stale")}}, before)
	current, _ := cache.snapshot()
	assert.Same(t, updated, current)
}

// SEERCAT-CUSTOM(seo): legacy mode must not serve a raw index.html when
// resolving embedded files and local overrides.
func TestSEOLegacyFallback(t *testing.T) {
	router := gin.New()
	router.Use(ServeEmbeddedFrontend())
	for _, path := range []string{"/", "/index.html", "/home", "/login"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, w.Code, path)
		assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"), path)
		assert.Contains(t, w.Body.String(), `name="robots" content="noindex"`, path)
		assertNoStoreHTMLHeaders(t, w.Header())
	}
}

func TestSEOEmbeddedTemplate(t *testing.T) {
	p := &seoProvider{}
	p.settings = map[string]string{"site_name": "SeerCat"}
	s, err := NewFrontendServer(p)
	require.NoError(t, err)
	home := seoRequest(s, "/", "", "unit")
	assert.Contains(t, home.Body.String(), "<title>SeerCat - 多模型 AI API 中转站</title>")
	assert.Equal(t, 1, strings.Count(home.Body.String(), `name="description"`))
	assert.Contains(t, home.Body.String(), `<meta name="description" content="通过一个 API`)
	assert.Contains(t, home.Body.String(), `<meta property="og:image" content="https://www.seercat.com/seer-preview.jpg"`)
	assert.NotContains(t, seoRequest(s, "/admin", "", "").Body.String(), `name="description"`)
	preview := seoRequest(s, "/seer-preview.jpg", "", "")
	assert.Equal(t, http.StatusOK, preview.Code)
	assert.Equal(t, "image/jpeg", preview.Header().Get("Content-Type"))
	for _, path := range []string{"/api/v1/admin", "/v1/responses", "/health", "/responses"} {
		w := seoRequest(s, path, "", "")
		assert.Empty(t, w.Header().Get("X-Robots-Tag"))
		assert.Empty(t, w.Body.String())
	}
}
