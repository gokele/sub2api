//go:build embed

package web

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

// HTMLCache manages the cached index.html with injected settings.
type HTMLCache struct {
	mu              sync.RWMutex
	pages           *htmlPages
	baseHTMLHash    string
	settingsVersion uint64
}

// SEERCAT-CUSTOM(seo): publish both variants and the crawler URLs as one
// snapshot. A settings change must invalidate all three together.
type htmlPages struct {
	internal CachedHTML
	home     *CachedHTML
	baseURL  string
}

// CachedHTML represents the cache state
type CachedHTML struct {
	Content []byte
	ETag    string
}

// NewHTMLCache creates a new HTML cache instance
func NewHTMLCache() *HTMLCache {
	return &HTMLCache{}
}

// SetBaseHTML initializes the cache with the base HTML template
func (c *HTMLCache) SetBaseHTML(baseHTML []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	hash := sha256.Sum256(baseHTML)
	c.baseHTMLHash = hex.EncodeToString(hash[:8]) // First 8 bytes for brevity
}

// Invalidate marks the cache as stale
func (c *HTMLCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.settingsVersion++
	c.pages = nil
}

func (c *HTMLCache) snapshot() (*htmlPages, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.pages, c.settingsVersion
}

// Get returns the cached HTML or nil if cache is stale
func (c *HTMLCache) Get() *CachedHTML {
	pages, _ := c.snapshot()
	if pages == nil {
		return nil
	}
	result := pages.internal
	return &result
}

// Set updates the cache with new rendered HTML
func (c *HTMLCache) Set(html []byte, settingsJSON []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pages = &htmlPages{internal: CachedHTML{Content: html, ETag: c.generateETag(settingsJSON)}}
}

// SEERCAT-CUSTOM(seo): the final HTML includes the configured frontend URL,
// which can change independently of the injected public settings.
func (c *HTMLCache) storePages(pages *htmlPages, version uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if version != c.settingsVersion {
		return // Settings changed during rendering; never repopulate with stale data.
	}
	pages.internal.ETag = c.generateETag(pages.internal.Content)
	if pages.home != nil {
		pages.home.ETag = c.generateETag(pages.home.Content)
	}
	c.pages = pages
}

func (c *HTMLCache) generateETag(data []byte) string {
	hash := sha256.Sum256(data)
	return `"` + c.baseHTMLHash + "-" + hex.EncodeToString(hash[:8]) + `"`
}
