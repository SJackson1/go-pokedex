package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data map[string]cacheEntry
	mu   sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	newCache := Cache{
		data: make(map[string]cacheEntry, 0),
	}
	go reapLoop(interval, &newCache)
	return &newCache
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheEntry{
		val:       value,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.data[key]
	if ok != true {
		return nil, false
	}
	return value.val, true
}

func reapLoop(interval time.Duration, c *Cache) {
	timeTicker := time.NewTicker(interval)
	for range timeTicker.C {
		c.mu.Lock()
		for key, value := range c.data {
			if time.Since(value.createdAt) > interval {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}
