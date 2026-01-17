package main

import (
	"cache-system/internal/cache"
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Cache System Examples ===\n")

	// Example 1: LRU Cache
	demonstrateLRU()

	// Example 2: LFU Cache
	demonstrateLFU()

	// Example 3: FIFO Cache
	demonstrateFIFO()

	// Example 4: Thread-Safe Cache
	demonstrateThreadSafe()

	// Example 5: Cache Factory
	demonstrateFactory()
}

func demonstrateLRU() {
	fmt.Println("--- LRU Cache Example ---")
	lruCache := cache.NewLRUCache(2)

	lruCache.Put("a", 1)
	lruCache.Put("b", 2)
	fmt.Printf("After putting a=1, b=2\n")

	val, found := lruCache.Get("a")
	fmt.Printf("Get 'a': value=%v, found=%v\n", val, found)

	lruCache.Put("c", 3) // Evicts "b" (least recently used)
	fmt.Printf("After putting c=3 (capacity=2, should evict 'b')\n")

	val, found = lruCache.Get("b")
	fmt.Printf("Get 'b': value=%v, found=%v (should be false)\n", val, found)

	val, found = lruCache.Get("a")
	fmt.Printf("Get 'a': value=%v, found=%v\n", val, found)

	val, found = lruCache.Get("c")
	fmt.Printf("Get 'c': value=%v, found=%v\n", val, found)

	fmt.Printf("Cache size: %d, capacity: %d\n", lruCache.Size(), lruCache.Capacity())
	fmt.Printf("Hit rate: %.2f\n\n", lruCache.HitRate())
}

func demonstrateLFU() {
	fmt.Println("--- LFU Cache Example ---")
	lfuCache := cache.NewLFUCache(2)

	lfuCache.Put("a", 1)
	lfuCache.Put("b", 2)
	fmt.Printf("After putting a=1, b=2\n")

	lfuCache.Get("a") // "a" now has frequency 2
	lfuCache.Get("a") // "a" now has frequency 3
	fmt.Printf("Accessed 'a' twice (frequency=3)\n")

	lfuCache.Put("c", 3) // Evicts "b" (frequency 1, least frequent)
	fmt.Printf("After putting c=3 (should evict 'b' with frequency 1)\n")

	val, found := lfuCache.Get("b")
	fmt.Printf("Get 'b': value=%v, found=%v (should be false)\n", val, found)

	val, found = lfuCache.Get("a")
	fmt.Printf("Get 'a': value=%v, found=%v\n", val, found)

	val, found = lfuCache.Get("c")
	fmt.Printf("Get 'c': value=%v, found=%v\n", val, found)

	fmt.Printf("Cache size: %d, capacity: %d\n", lfuCache.Size(), lfuCache.Capacity())
	fmt.Printf("Hit rate: %.2f\n\n", lfuCache.HitRate())
}

func demonstrateFIFO() {
	fmt.Println("--- FIFO Cache Example ---")
	fifoCache := cache.NewFIFOCache(2)

	fifoCache.Put("a", 1)
	fifoCache.Put("b", 2)
	fmt.Printf("After putting a=1, b=2\n")

	fifoCache.Get("a") // Doesn't affect eviction order
	fmt.Printf("Accessed 'a' (doesn't affect FIFO order)\n")

	fifoCache.Put("c", 3) // Evicts "a" (first in, first out)
	fmt.Printf("After putting c=3 (should evict 'a', the first in)\n")

	val, found := fifoCache.Get("a")
	fmt.Printf("Get 'a': value=%v, found=%v (should be false)\n", val, found)

	val, found = fifoCache.Get("b")
	fmt.Printf("Get 'b': value=%v, found=%v\n", val, found)

	val, found = fifoCache.Get("c")
	fmt.Printf("Get 'c': value=%v, found=%v\n", val, found)

	fmt.Printf("Cache size: %d, capacity: %d\n", fifoCache.Size(), fifoCache.Capacity())
	fmt.Printf("Hit rate: %.2f\n\n", fifoCache.HitRate())
}

func demonstrateThreadSafe() {
	fmt.Println("--- Thread-Safe Cache Example ---")
	baseCache := cache.NewLRUCache(100)
	threadSafeCache := cache.NewThreadSafeCache(baseCache)

	var wg sync.WaitGroup
	numGoroutines := 10

	// Simulate concurrent access
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				threadSafeCache.Put(key, j)
				threadSafeCache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	fmt.Printf("After concurrent operations with %d goroutines:\n", numGoroutines)
	fmt.Printf("Cache size: %d, capacity: %d\n", threadSafeCache.Size(), threadSafeCache.Capacity())
	fmt.Printf("Hit rate: %.2f\n\n", threadSafeCache.HitRate())
}

func demonstrateFactory() {
	fmt.Println("--- Cache Factory Example ---")

	// Create different cache types using factory
	lru := cache.NewCache(cache.LRU, 10)
	lfu := cache.NewCache(cache.LFU, 10)
	fifo := cache.NewCache(cache.FIFO, 10)

	// Use them
	lru.Put("test", "LRU value")
	lfu.Put("test", "LFU value")
	fifo.Put("test", "FIFO value")

	lruVal, _ := lru.Get("test")
	lfuVal, _ := lfu.Get("test")
	fifoVal, _ := fifo.Get("test")

	fmt.Printf("LRU cache: %v\n", lruVal)
	fmt.Printf("LFU cache: %v\n", lfuVal)
	fmt.Printf("FIFO cache: %v\n", fifoVal)

	// Create thread-safe cache using factory
	threadSafe := cache.NewThreadSafeCacheWithPolicy(cache.LRU, 100)
	threadSafe.Put("safe", "Thread-safe value")
	val, _ := threadSafe.Get("safe")
	fmt.Printf("Thread-safe cache: %v\n\n", val)

	fmt.Println("=== All Examples Completed ===")
}
