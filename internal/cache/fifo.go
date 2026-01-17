package cache

import "sync/atomic"

type FIFOCache struct {
	capacity int
	cache    map[string]interface{}
	queue    []string
	hits     int64
	misses   int64
}

func NewFIFOCache(capacity int) *FIFOCache {
	if capacity < 1 {
		capacity = 1
	}

	return &FIFOCache{
		capacity: capacity,
		cache:    make(map[string]interface{}),
		queue:    make([]string, 0, capacity),
	}
}

func (c *FIFOCache) Get(key string) (interface{}, bool) {
	if value, exists := c.cache[key]; exists {
		atomic.AddInt64(&c.hits, 1)
		return value, true
	}
	atomic.AddInt64(&c.misses, 1)
	return nil, false
}

func (c *FIFOCache) Put(key string, value interface{}) {
	if _, exists := c.cache[key]; exists {
		c.cache[key] = value
		return
	}

	if len(c.cache) >= c.capacity {
		c.evictFirst()
	}

	c.cache[key] = value
	c.queue = append(c.queue, key)
}

func (c *FIFOCache) Delete(key string) bool {
	if _, exists := c.cache[key]; exists {
		delete(c.cache, key)
		c.removeFromQueue(key)
		return true
	}
	return false
}

func (c *FIFOCache) Clear() {
	c.cache = make(map[string]interface{})
	c.queue = make([]string, 0, c.capacity)
	atomic.StoreInt64(&c.hits, 0)
	atomic.StoreInt64(&c.misses, 0)
}

func (c *FIFOCache) Size() int {
	return len(c.cache)
}

func (c *FIFOCache) Capacity() int {
	return c.capacity
}

func (c *FIFOCache) HitRate() float64 {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	if total == 0 {
		return 0.0
	}
	return float64(hits) / float64(total)
}

func (c *FIFOCache) evictFirst() {
	if len(c.queue) > 0 {
		firstKey := c.queue[0]
		delete(c.cache, firstKey)
		c.queue = c.queue[1:]
	}
}

func (c *FIFOCache) removeFromQueue(key string) {
	for i, k := range c.queue {
		if k == key {
			c.queue = append(c.queue[:i], c.queue[i+1:]...)
			break
		}
	}
}
