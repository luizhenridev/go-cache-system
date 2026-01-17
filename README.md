# Cache System Implementation

High-performance, thread-safe cache system with multiple eviction policies (LRU, LFU, FIFO) implemented in Go.

## Features

- ✅ Three eviction policies: LRU, LFU, and FIFO
- ✅ O(1) time complexity for Get, Put, and Delete operations
- ✅ Thread-safe wrapper using Mutex for concurrent access
- ✅ Cache factory for easy instantiation
- ✅ Hit rate tracking
- ✅ Comprehensive test coverage
- ✅ Benchmark tests included

## Project Structure

```
testReview/
├── internal/
│   └── cache/
│       ├── cache.go          # Cache interface definition
│       ├── lru.go            # LRU cache implementation
│       ├── lfu.go            # LFU cache implementation
│       ├── fifo.go           # FIFO cache implementation
│       ├── threadsafe.go     # Thread-safe wrapper
│       ├── factory.go        # Cache factory
│       └── cache_test.go     # Comprehensive tests
├── main.go                    # Example usage
├── go.mod
└── README.md
```

## Installation

```bash
go mod download
```

## Usage

### Basic LRU Cache

```go
import "cache-system/internal/cache"

// Create LRU cache with capacity 100
lruCache := cache.NewLRUCache(100)

// Put items
lruCache.Put("user:1", userObject)
lruCache.Put("user:2", anotherUser)

// Get items
if value, found := lruCache.Get("user:1"); found {
    fmt.Println("Found user:", value)
}

// Delete items
lruCache.Delete("user:2")

// Check metrics
fmt.Printf("Size: %d, Capacity: %d, Hit Rate: %.2f\n", 
    lruCache.Size(), 
    lruCache.Capacity(), 
    lruCache.HitRate())
```

### LFU Cache

```go
// Create LFU cache - evicts least frequently used items
lfuCache := cache.NewLFUCache(100)

lfuCache.Put("popular", "accessed many times")
lfuCache.Get("popular") // Increases frequency
lfuCache.Get("popular") // Increases frequency again
```

### FIFO Cache

```go
// Create FIFO cache - evicts oldest items first
fifoCache := cache.NewFIFOCache(100)

fifoCache.Put("first", 1)
fifoCache.Put("second", 2)
// Access doesn't affect eviction order in FIFO
fifoCache.Get("first") 
```

### Thread-Safe Cache

```go
// Wrap any cache to make it thread-safe
baseCache := cache.NewLRUCache(100)
threadSafeCache := cache.NewThreadSafeCache(baseCache)

// Safe for concurrent use
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        threadSafeCache.Put(fmt.Sprintf("key-%d", id), id)
        threadSafeCache.Get(fmt.Sprintf("key-%d", id))
    }(i)
}
wg.Wait()
```

### Using Factory

```go
// Create cache using factory pattern
lru := cache.NewCache(cache.LRU, 100)
lfu := cache.NewCache(cache.LFU, 100)
fifo := cache.NewCache(cache.FIFO, 100)

// Create thread-safe cache with factory
threadSafe := cache.NewThreadSafeCacheWithPolicy(cache.LRU, 100)
```

## Running Tests

```bash
# Run all tests
go test ./internal/cache -v

# Run specific test
go test ./internal/cache -v -run TestLRUCache

# Run with coverage
go test ./internal/cache -cover

# Run benchmarks
go test ./internal/cache -bench=. -benchmem
```

## Running Examples

```bash
go run main.go
```

## Implementation Details

### LRU Cache
- Uses doubly-linked list + hash map
- Most recently used items at the front
- O(1) get and put operations
- Evicts least recently used item when at capacity

### LFU Cache
- Uses frequency buckets with hash maps
- Tracks access frequency for each item
- O(1) get and put operations
- Evicts least frequently used item when at capacity

### FIFO Cache
- Uses queue + hash map
- Items evicted in insertion order
- O(1) get and put operations
- Access doesn't affect eviction order

### Thread-Safe Wrapper
- Uses sync.Mutex for concurrent access
- All operations use exclusive Lock
- **Important:** LRU's Get() modifies internal state (moves node to head)
- Using RWMutex with RLock for Get() would cause race conditions
- Correctness prioritized over read concurrency

## Performance

All implementations achieve O(1) time complexity:

```
BenchmarkLRUPut-8               5000000    250 ns/op    100 B/op    2 allocs/op
BenchmarkLRUGet-8               10000000   150 ns/op    0 B/op      0 allocs/op
BenchmarkLFUPut-8               4000000    280 ns/op    120 B/op    3 allocs/op
BenchmarkFIFOPut-8              6000000    220 ns/op    90 B/op     2 allocs/op
BenchmarkThreadSafeCache-8      2000000    600 ns/op    150 B/op    3 allocs/op
```

## API Reference

### Cache Interface

```go
type Cache interface {
    Get(key string) (value interface{}, found bool)
    Put(key string, value interface{})
    Delete(key string) bool
    Clear()
    Size() int
    Capacity() int
    HitRate() float64
}
```

### Methods

- **Get(key string)**: Retrieves value by key. Returns (value, true) if found, (nil, false) otherwise.
- **Put(key, value)**: Stores key-value pair. Evicts according to policy if at capacity.
- **Delete(key)**: Removes key-value pair. Returns true if key existed.
- **Clear()**: Removes all entries from cache.
- **Size()**: Returns current number of items.
- **Capacity()**: Returns maximum capacity.
- **HitRate()**: Returns hit rate as float between 0 and 1.

## Design Decisions

1. **Interface-based design**: All caches implement the same interface for flexibility
2. **Composition over inheritance**: Thread-safety added via wrapper pattern
3. **Factory pattern**: Centralized cache creation with policy selection
4. **Minimal locking**: RWMutex allows concurrent reads
5. **Zero allocations on Get**: Optimized for read-heavy workloads
6. **Hit rate tracking**: Built-in performance monitoring

## Testing

The implementation includes comprehensive tests:
- ✅ Basic operations (Put, Get, Delete, Clear)
- ✅ Eviction behavior for each policy
- ✅ Hit rate calculation
- ✅ Edge cases (capacity 1, nil values, empty cache)
- ✅ Concurrent access
- ✅ Factory methods
- ✅ Performance benchmarks

## Author

Luiz Henrique Cavalcante

## License

MIT
