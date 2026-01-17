package cache

type CachePolicy int

const (
	LRU CachePolicy = iota
	LFU
	FIFO
)

func NewCache(policy CachePolicy, capacity int) Cache {
	switch policy {
	case LRU:
		return NewLRUCache(capacity)
	case LFU:
		return NewLFUCache(capacity)
	case FIFO:
		return NewFIFOCache(capacity)
	default:
		return NewLRUCache(capacity)
	}
}

func NewThreadSafeCacheWithPolicy(policy CachePolicy, capacity int) Cache {
	baseCache := NewCache(policy, capacity)
	return NewThreadSafeCache(baseCache)
}
