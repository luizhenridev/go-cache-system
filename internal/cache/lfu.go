package cache

import "sync/atomic"

type lfuNode struct {
	key   string
	value interface{}
	freq  int
}

type LFUCache struct {
	capacity int
	size     int
	cache    map[string]*lfuNode
	freqMap  map[int]map[string]*lfuNode
	minFreq  int
	hits     int64
	misses   int64
}

func NewLFUCache(capacity int) *LFUCache {
	if capacity < 1 {
		capacity = 1
	}

	return &LFUCache{
		capacity: capacity,
		cache:    make(map[string]*lfuNode),
		freqMap:  make(map[int]map[string]*lfuNode),
		minFreq:  0,
	}
}

func (c *LFUCache) Get(key string) (interface{}, bool) {
	if node, exists := c.cache[key]; exists {
		atomic.AddInt64(&c.hits, 1)
		c.increaseFreq(node)
		return node.value, true
	}
	atomic.AddInt64(&c.misses, 1)
	return nil, false
}

func (c *LFUCache) Put(key string, value interface{}) {
	if node, exists := c.cache[key]; exists {

		node.value = value
		c.increaseFreq(node)
		return
	}

	if c.size >= c.capacity {
		c.evictLFU()
	}

	newNode := &lfuNode{
		key:   key,
		value: value,
		freq:  1,
	}

	c.cache[key] = newNode

	if c.freqMap[1] == nil {
		c.freqMap[1] = make(map[string]*lfuNode)
	}
	c.freqMap[1][key] = newNode

	c.minFreq = 1
	c.size++
}

func (c *LFUCache) Delete(key string) bool {
	if node, exists := c.cache[key]; exists {
		if c.freqMap[node.freq] != nil {
			delete(c.freqMap[node.freq], key)
			if len(c.freqMap[node.freq]) == 0 {
				delete(c.freqMap, node.freq)
			}
		}

		delete(c.cache, key)
		c.size--

		if c.size == 0 {
			c.minFreq = 0
		}

		return true
	}
	return false
}

func (c *LFUCache) Clear() {
	c.cache = make(map[string]*lfuNode)
	c.freqMap = make(map[int]map[string]*lfuNode)
	c.size = 0
	c.minFreq = 0
	atomic.StoreInt64(&c.hits, 0)
	atomic.StoreInt64(&c.misses, 0)
}

func (c *LFUCache) Size() int {
	return c.size
}

func (c *LFUCache) Capacity() int {
	return c.capacity
}

func (c *LFUCache) HitRate() float64 {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	if total == 0 {
		return 0.0
	}
	return float64(hits) / float64(total)
}

func (c *LFUCache) increaseFreq(node *lfuNode) {
	oldFreq := node.freq

	if c.freqMap[oldFreq] != nil {
		delete(c.freqMap[oldFreq], node.key)

		if len(c.freqMap[oldFreq]) == 0 {
			delete(c.freqMap, oldFreq)
			if c.minFreq == oldFreq {
				c.minFreq++
			}
		}
	}

	node.freq++

	if c.freqMap[node.freq] == nil {
		c.freqMap[node.freq] = make(map[string]*lfuNode)
	}
	c.freqMap[node.freq][node.key] = node
}

func (c *LFUCache) evictLFU() {
	if c.size == 0 {
		return
	}

	minFreqNodes := c.freqMap[c.minFreq]
	if len(minFreqNodes) == 0 {
		return
	}

	var victimKey string
	for key := range minFreqNodes {
		victimKey = key
		break
	}

	delete(minFreqNodes, victimKey)
	if len(minFreqNodes) == 0 {
		delete(c.freqMap, c.minFreq)
	}

	delete(c.cache, victimKey)
	c.size--
}
