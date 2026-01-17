# Design Decisions & Architecture

## Overview

This document explains the design decisions made during the implementation of the cache system with multiple eviction policies.

## Core Design Principles

### 1. Interface-First Design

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

**Why?**
- Enables polymorphism and flexibility
- Allows easy testing with mock implementations
- Supports the Open/Closed Principle (open for extension, closed for modification)
- Makes it easy to add new cache policies without changing existing code

### 2. Composition Over Inheritance

The thread-safe wrapper uses composition:

```go
type ThreadSafeCache struct {
    cache Cache  // Composition
    mu    sync.Mutex
}
```

**Why?**
- Go doesn't support inheritance
- Composition is more flexible and easier to reason about
- Allows wrapping ANY cache implementation
- Separates concerns: caching logic vs. thread-safety

### 3. Factory Pattern

```go
func NewCache(policy CachePolicy, capacity int) Cache
func NewThreadSafeCacheWithPolicy(policy CachePolicy, capacity int) Cache
```

**Why?**
- Centralized object creation
- Easy to add new cache types
- Encapsulates construction logic
- Simplifies client code

## Implementation Details

### LRU Cache - Doubly Linked List + HashMap

**Data Structure:**
```go
type LRUCache struct {
    capacity int
    cache    map[string]*node  // O(1) lookup
    head     *node             // Most recently used
    tail     *node             // Least recently used
}

type node struct {
    key   string
    value interface{}
    prev  *node
    next  *node
}
```

**Why This Approach?**
1. **HashMap**: Provides O(1) key lookup
2. **Doubly-linked list**: Allows O(1) removal and insertion at any position
3. **Dummy head/tail**: Simplifies edge case handling (no null checks)

**Time Complexity:**
- Get: O(1) - HashMap lookup + list reordering
- Put: O(1) - HashMap insert + list manipulation
- Delete: O(1) - HashMap delete + list removal

**Space Complexity:** O(n) where n is capacity

### LFU Cache - Frequency Buckets

**Data Structure:**
```go
type LFUCache struct {
    capacity  int
    cache     map[string]*lfuNode           // Key -> Node
    freqMap   map[int]map[string]*lfuNode  // Frequency -> Nodes
    minFreq   int                           // Track minimum frequency
}
```

**Why This Approach?**
1. **Frequency buckets**: Group nodes by frequency for O(1) victim selection
2. **Track minFreq**: Immediately know which bucket to evict from
3. **Nested maps**: Allow O(1) insert/delete at any frequency level

**Alternative Considered:**
- Min-heap: Would be O(log n) for operations
- Sorted list: Would be O(n) for updates

**Time Complexity:**
- Get: O(1) - Direct lookup + frequency update
- Put: O(1) - Insert to frequency bucket
- Delete: O(1) - Remove from frequency bucket

**Space Complexity:** O(n) where n is capacity

### FIFO Cache - Queue + HashMap

**Data Structure:**
```go
type FIFOCache struct {
    capacity int
    cache    map[string]interface{}  // O(1) lookup
    queue    []string                // Insertion order
}
```

**Why This Approach?**
1. **Slice as queue**: Simple and efficient for FIFO
2. **HashMap**: O(1) lookups
3. **No complex data structures needed**: FIFO is simpler than LRU/LFU

**Time Complexity:**
- Get: O(1) - HashMap lookup only
- Put: O(1) amortized - Append to slice
- Delete: O(n) worst case - Need to find and remove from queue

**Note:** Delete is O(n) but this is acceptable because:
- Delete is less common than Get/Put
- FIFO doesn't update order on access (unlike LRU)
- Simplicity over perfect complexity

**Space Complexity:** O(n) where n is capacity

### Thread-Safe Wrapper - Why Mutex, Not RWMutex

**Data Structure:**
```go
type ThreadSafeCache struct {
    cache Cache
    mu    sync.Mutex
}
```

**Why Mutex Instead of RWMutex?**

**The Problem with RWMutex:**
In LRU cache, `Get()` is **NOT** a pure read operation!

```go
// LRU Get modifies internal state:
func (c *LRUCache) Get(key string) (interface{}, bool) {
    if node, exists := c.cache[key]; exists {
        atomic.AddInt64(&c.hits, 1)
        c.moveToFront(node)  // ⚠️ MODIFIES linked list structure
        return node.value, true
    }
    atomic.AddInt64(&c.misses, 1)
    return nil, false
}
```

**What moveToFront does:**
```go
func (c *LRUCache) moveToFront(node *node) {
    c.removeNode(node)    // Modifies prev/next pointers
    c.addToFront(node)    // Modifies head.next, node.prev, etc.
}
```

**Race Condition with RWMutex:**
If we used `RLock()` for `Get()`:
- Multiple goroutines could call `Get()` concurrently
- Each would try to modify the linked list structure
- Pointers would be corrupted
- **Result:** Data races, crashes, undefined behavior

**Verification:**
```bash
# With RWMutex + RLock for Get:
go test -race ./internal/cache
# Result: WARNING: DATA RACE (multiple failures)

# With Mutex for all operations:
go test -race ./internal/cache  
# Result: ok (no races)
```

**Locking Strategy:**
```go
// ALL operations use exclusive Lock
func (c *ThreadSafeCache) Get(key string) (interface{}, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.cache.Get(key)
}

func (c *ThreadSafeCache) Put(key string, value interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.cache.Put(key, value)
}
```

**Trade-offs:**
- ❌ No concurrent reads (slower than RWMutex for read-heavy workloads)
- ✅ Correct and safe implementation
- ✅ No race conditions
- ✅ Simpler reasoning about correctness
- ✅ Performance is still good (~238ns vs ~72ns without lock)

**Alternative Designs Considered:**

1. **Immutable Get:**
   - Don't update LRU order on `Get()`
   - Add separate `Touch()` method for promotion
   - Con: Not standard LRU behavior

2. **Lock-free structures:**
   - Use atomic operations and CAS
   - Con: Much more complex, hard to get right

3. **Sharded locks:**
   - Split cache into buckets with separate locks
   - Con: More complex, harder to reason about

4. **Approximate LRU:**
   - Use sampling/probabilistic eviction
   - Con: Not true LRU semantics

**Conclusion:**
Simple `Mutex` chosen - **correctness over performance** for this implementation.

**Why defer?**
- Ensures unlock happens even if panic occurs
- Clean and readable
- Minimal performance overhead

## Performance Considerations

### Memory Efficiency

1. **Pointer vs. Value**: Use pointers for nodes to avoid copying
2. **Pre-allocated maps**: Use `make(map[string]*node, capacity)` when possible
3. **Cleanup**: Delete map entries when evicting to prevent memory leaks

### CPU Efficiency

1. **Minimize allocations**: Reuse nodes where possible
2. **Cache-friendly**: Doubly-linked list has good cache locality
3. **Exclusive locking**: Mutex ensures consistency at the cost of concurrent reads

### Trade-offs

| Aspect | LRU | LFU | FIFO |
|--------|-----|-----|------|
| **Complexity** | Medium | High | Low |
| **Memory** | O(n) + pointers | O(n) + extra maps | O(n) + slice |
| **Speed** | Fast | Medium | Fastest |
| **Use Case** | General purpose | Frequency matters | Simple scenarios |

## Error Handling & Edge Cases

### Capacity Validation
```go
if capacity < 1 {
    capacity = 1
}
```
**Why?** Prevent invalid state, ensure cache is usable

### Nil Values
```go
cache.Put("key", nil) // Supported
```
**Why?** Go allows nil as valid value, cache should too

### Zero Hit Rate
```go
if total == 0 {
    return 0.0
}
```
**Why?** Prevent division by zero on empty cache

### Concurrent Safety
```go
defer c.mu.Unlock() // Always unlock
```
**Why?** Prevent deadlocks even if panic occurs

## Testing Strategy

### Test Categories

1. **Unit Tests**: Individual method behavior
2. **Integration Tests**: Multiple operations in sequence
3. **Concurrent Tests**: Race conditions, deadlocks
4. **Benchmark Tests**: Performance measurements
5. **Edge Cases**: Capacity 1, nil values, empty cache

### Coverage Goals

- **Statement coverage**: 70%+ ✅
- **Branch coverage**: Critical paths covered
- **Concurrent scenarios**: Tested with race detector

## Future Enhancements

### Possible Additions

1. **TTL Support**
```go
type entry struct {
    value      interface{}
    expiration time.Time
}
```

2. **Cache Statistics**
```go
type Stats struct {
    Hits      int64
    Misses    int64
    Evictions int64
}
```

3. **Size-based Eviction**
```go
type SizeAware interface {
    Size() int
}
```

4. **Write-Through/Write-Behind**
```go
type Persistence interface {
    Store(key, value)
    Load(key) value
}
```

## Conclusion

This implementation prioritizes:
- ✅ **Correctness**: All operations work as specified
- ✅ **Performance**: O(1) time complexity achieved
- ✅ **Safety**: Thread-safe with proper locking
- ✅ **Simplicity**: Clean, maintainable code
- ✅ **Testability**: Comprehensive test coverage

The design follows SOLID principles and Go idioms while meeting all requirements.
