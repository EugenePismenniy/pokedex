package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	interval time.Duration
	cache    map[string]cacheEntry
	mu       *sync.RWMutex
}

func (c Cache) Add(key string, val []byte) {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}

}

func (c Cache) Get(key string) ([]byte, bool) {

	c.mu.RLock()
	defer c.mu.RUnlock()

	if val, ok := c.cache[key]; ok {
		return val.val, ok
	}

	return []byte{}, false
}

func (c Cache) getExpKey() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var expKeys []string

	for k, v := range c.cache {
		if v.createdAt.Add(c.interval).Before(time.Now()) {
			expKeys = append(expKeys, k)
		}
	}

	return expKeys
}

func (c Cache) performCleanup() {

	expKeys := c.getExpKey()
	if len(expKeys) > 0 {

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, k := range expKeys {
			delete(c.cache, k)
		}
	}
}

func (c Cache) reapLoop() {

	ticker := time.NewTicker(c.interval)

	go func() {
		for range ticker.C {
			c.performCleanup()
		}
	}()
}

func NewCache(interval time.Duration) Cache {

	newCache := Cache{
		interval: interval,
		cache:    map[string]cacheEntry{},
		mu:       &sync.RWMutex{},
	}

	newCache.reapLoop()

	return newCache
}
