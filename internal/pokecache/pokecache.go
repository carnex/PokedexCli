package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Entries  map[string]CacheEntry
	mux      sync.Mutex
	interval time.Duration
}

type CacheEntry struct {
	createdAt time.Time
	Val       []byte
}

func NewCache(td time.Duration) *Cache {
	cache := &Cache{
		Entries: make(map[string]CacheEntry),
	}
	cache.interval = td
	go cache.reapLoop()
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.Entries[key] = CacheEntry{
		createdAt: time.Now(),
		Val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	var value []byte
	c.mux.Lock()
	defer c.mux.Unlock()
	_, ok := c.Entries[key]
	if !ok {
		return value, false
	}
	value = c.Entries[key].Val
	return value, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mux.Lock()
		for key, entry := range c.Entries {
			if time.Since(entry.createdAt) > c.interval {
				delete(c.Entries, key)
			}
		}
		c.mux.Unlock()
	}
}
