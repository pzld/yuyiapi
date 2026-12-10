//go:build embed

package web

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

// HTMLCache holds all index variants for one public settings snapshot.
type HTMLCache struct {
	mu      sync.RWMutex
	pages   *indexPages
	version uint64
}

type indexPage struct {
	content []byte
	etag    string
}

type indexPages struct {
	index indexPage
	home  map[string]indexPage
}

func (p *indexPages) page(locale string) indexPage {
	if home, ok := p.home[locale]; ok {
		return home
	}
	return p.index
}

func NewHTMLCache() *HTMLCache {
	return &HTMLCache{}
}

func (c *HTMLCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.version++
	c.pages = nil
}

func (c *HTMLCache) Get() (*indexPages, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.pages, c.version
}

func (c *HTMLCache) Set(version uint64, index, settingsJSON []byte) *indexPages {
	pages := &indexPages{index: newIndexPage(index), home: renderHomePages(index, settingsJSON)}
	c.mu.Lock()
	defer c.mu.Unlock()
	if version == c.version && c.pages == nil {
		c.pages = pages
	}
	return c.pages
}

func newIndexPage(content []byte) indexPage {
	hash := sha256.Sum256(content)
	return indexPage{content: content, etag: `"` + hex.EncodeToString(hash[:16]) + `"`}
}
