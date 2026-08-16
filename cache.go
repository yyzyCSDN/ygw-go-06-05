package reportdeadline

import "sync"

type ResultCache struct {
	mu      sync.RWMutex
	results map[string]Document
}

func NewResultCache() *ResultCache { return &ResultCache{results: make(map[string]Document)} }

func (c *ResultCache) Put(id string, document Document) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results[id] = document.Clone()
}

func (c *ResultCache) Get(id string) (Document, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	document, ok := c.results[id]
	return document.Clone(), ok
}
