package cache

import "sync/atomic"

type node struct {
	key   string
	value interface{}
	prev  *node
	next  *node
}

type LRUCache struct {
	capacity int
	size     int
	cache    map[string]*node
	head     *node
	tail     *node
	hits     int64
	misses   int64
}

func NewLRUCache(capacity int) *LRUCache {
	if capacity < 1 {
		capacity = 1
	}

	c := &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*node),
	}

	c.head = &node{}
	c.tail = &node{}
	c.head.next = c.tail
	c.tail.prev = c.head

	return c
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	if node, exists := c.cache[key]; exists {
		atomic.AddInt64(&c.hits, 1)
		c.moveToFront(node)
		return node.value, true
	}
	atomic.AddInt64(&c.misses, 1)
	return nil, false
}

func (c *LRUCache) Put(key string, value interface{}) {
	if node, exists := c.cache[key]; exists {

		node.value = value
		c.moveToFront(node)
		return
	}

	newNode := &node{
		key:   key,
		value: value,
	}

	c.cache[key] = newNode
	c.addToFront(newNode)
	c.size++

	if c.size > c.capacity {
		c.evictLRU()
	}
}

func (c *LRUCache) Delete(key string) bool {
	if node, exists := c.cache[key]; exists {
		c.removeNode(node)
		delete(c.cache, key)
		c.size--
		return true
	}
	return false
}

func (c *LRUCache) Clear() {
	c.cache = make(map[string]*node)
	c.head.next = c.tail
	c.tail.prev = c.head
	c.size = 0
	atomic.StoreInt64(&c.hits, 0)
	atomic.StoreInt64(&c.misses, 0)
}

func (c *LRUCache) Size() int {
	return c.size
}

func (c *LRUCache) Capacity() int {
	return c.capacity
}

func (c *LRUCache) HitRate() float64 {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	if total == 0 {
		return 0.0
	}
	return float64(hits) / float64(total)
}

func (c *LRUCache) moveToFront(node *node) {
	c.removeNode(node)
	c.addToFront(node)
}

func (c *LRUCache) addToFront(node *node) {
	node.next = c.head.next
	node.prev = c.head
	c.head.next.prev = node
	c.head.next = node
}

func (c *LRUCache) removeNode(node *node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *LRUCache) evictLRU() {
	lru := c.tail.prev
	if lru != c.head {
		c.removeNode(lru)
		delete(c.cache, lru.key)
		c.size--
	}
}
