package cache

import (
	"fmt"
	"sync"
	"testing"
)

func TestLRUCache(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("a", 1)
	cache.Put("b", 2)

	if val, ok := cache.Get("a"); !ok || val != 1 {
		t.Errorf("Expected a=1, got %v", val)
	}

	cache.Put("c", 3)
	if _, ok := cache.Get("b"); ok {
		t.Error("Expected b to be evicted")
	}

	if val, ok := cache.Get("a"); !ok || val != 1 {
		t.Errorf("Expected a=1, got %v", val)
	}
	if val, ok := cache.Get("c"); !ok || val != 3 {
		t.Errorf("Expected c=3, got %v", val)
	}

	if cache.Size() != 2 {
		t.Errorf("Expected size 2, got %d", cache.Size())
	}
	if cache.Capacity() != 2 {
		t.Errorf("Expected capacity 2, got %d", cache.Capacity())
	}

	if !cache.Delete("a") {
		t.Error("Expected delete to return true")
	}
	if cache.Size() != 1 {
		t.Errorf("Expected size 1 after delete, got %d", cache.Size())
	}

	cache.Clear()
	if cache.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", cache.Size())
	}
}

func TestLRUCacheHitRate(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("a", 1)
	cache.Get("a")
	cache.Get("b")
	cache.Get("a")

	expectedHitRate := 2.0 / 3.0
	hitRate := cache.HitRate()
	if hitRate != expectedHitRate {
		t.Errorf("Expected hit rate %.2f, got %.2f", expectedHitRate, hitRate)
	}
}

func TestFIFOCache(t *testing.T) {
	cache := NewFIFOCache(2)

	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("a")

	cache.Put("c", 3)
	if _, ok := cache.Get("a"); ok {
		t.Error("Expected a to be evicted")
	}

	if val, ok := cache.Get("b"); !ok || val != 2 {
		t.Errorf("Expected b=2, got %v", val)
	}
	if val, ok := cache.Get("c"); !ok || val != 3 {
		t.Errorf("Expected c=3, got %v", val)
	}
}

func TestLFUCache(t *testing.T) {
	cache := NewLFUCache(2)

	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("a")
	cache.Get("a")

	cache.Put("c", 3)
	if _, ok := cache.Get("b"); ok {
		t.Error("Expected b to be evicted")
	}

	if val, ok := cache.Get("a"); !ok || val != 1 {
		t.Errorf("Expected a=1, got %v", val)
	}
	if val, ok := cache.Get("c"); !ok || val != 3 {
		t.Errorf("Expected c=3, got %v", val)
	}
}

func TestThreadSafeCache(t *testing.T) {
	baseCache := NewLRUCache(100)
	cache := NewThreadSafeCache(baseCache)

	var wg sync.WaitGroup
	numGoroutines := 10
	numOperations := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				cache.Put(key, j)
			}
		}(i)
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()

	if cache.Size() > cache.Capacity() {
		t.Errorf("Cache size %d exceeds capacity %d", cache.Size(), cache.Capacity())
	}
}

func TestCacheFactory(t *testing.T) {
	tests := []struct {
		policy CachePolicy
		name   string
	}{
		{LRU, "LRU"},
		{LFU, "LFU"},
		{FIFO, "FIFO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := NewCache(tt.policy, 10)
			if cache == nil {
				t.Errorf("Factory returned nil for %s", tt.name)
			}

			cache.Put("test", 123)
			if val, ok := cache.Get("test"); !ok || val != 123 {
				t.Errorf("Factory cache %s basic operations failed", tt.name)
			}
		})
	}
}

func TestThreadSafeCacheFactory(t *testing.T) {
	cache := NewThreadSafeCacheWithPolicy(LRU, 10)

	cache.Put("test", 123)
	if val, ok := cache.Get("test"); !ok || val != 123 {
		t.Error("Thread-safe factory cache basic operations failed")
	}
}

func TestUpdateExistingKey(t *testing.T) {
	tests := []struct {
		name  string
		cache Cache
	}{
		{"LRU", NewLRUCache(2)},
		{"LFU", NewLFUCache(2)},
		{"FIFO", NewFIFOCache(2)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cache.Put("a", 1)
			tt.cache.Put("a", 2)

			if val, ok := tt.cache.Get("a"); !ok || val != 2 {
				t.Errorf("Expected a=2 after update, got %v", val)
			}

			if tt.cache.Size() != 1 {
				t.Errorf("Expected size 1, got %d", tt.cache.Size())
			}
		})
	}
}

func TestEdgeCases(t *testing.T) {
	cache := NewLRUCache(1)
	cache.Put("a", 1)
	cache.Put("b", 2)

	if _, ok := cache.Get("a"); ok {
		t.Error("Expected a to be evicted with capacity 1")
	}
	if val, ok := cache.Get("b"); !ok || val != 2 {
		t.Error("Expected b to remain with capacity 1")
	}

	if cache.Delete("nonexistent") {
		t.Error("Delete should return false for non-existent key")
	}

	emptyCache := NewLRUCache(10)
	if _, ok := emptyCache.Get("test"); ok {
		t.Error("Get should return false on empty cache")
	}

	if emptyCache.HitRate() != 0.0 {
		t.Error("Hit rate should be 0 on empty cache")
	}
}

func TestNilValues(t *testing.T) {
	cache := NewLRUCache(2)

	cache.Put("nil", nil)
	if val, ok := cache.Get("nil"); !ok || val != nil {
		t.Error("Cache should handle nil values correctly")
	}
}

func BenchmarkLRUPut(b *testing.B) {
	cache := NewLRUCache(1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1000)
		cache.Put(key, i)
	}
}

func BenchmarkLRUGet(b *testing.B) {
	cache := NewLRUCache(1000)
	for i := 0; i < 1000; i++ {
		cache.Put(fmt.Sprintf("key-%d", i), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(fmt.Sprintf("key-%d", i%1000))
	}
}

func BenchmarkLFUPut(b *testing.B) {
	cache := NewLFUCache(1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1000)
		cache.Put(key, i)
	}
}

func BenchmarkFIFOPut(b *testing.B) {
	cache := NewFIFOCache(1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1000)
		cache.Put(key, i)
	}
}

func BenchmarkThreadSafeCache(b *testing.B) {
	cache := NewThreadSafeCache(NewLRUCache(1000))
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key-%d", i%1000)
			cache.Put(key, i)
			cache.Get(key)
			i++
		}
	})
}
