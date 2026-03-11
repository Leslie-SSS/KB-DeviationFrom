package cache

import (
	"container/list"
	"sync"
	"time"
)

// entry represents a cache entry
type entry struct {
	key       string
	value     interface{}
	expiresAt time.Time
}

// LRUCache implements a thread-safe LRU cache with TTL
type LRUCache struct {
	mu        sync.RWMutex
	items     map[string]*list.Element
	evictList *list.List
	capacity  int
	ttl       time.Duration
}

// NewLRUCache creates a new LRU cache with the given capacity and TTL
func NewLRUCache(capacity int, ttl time.Duration) *LRUCache {
	return &LRUCache{
		items:     make(map[string]*list.Element),
		evictList: list.New(),
		capacity:  capacity,
		ttl:       ttl,
	}
}

// Set adds a key-value pair to the cache
func (c *LRUCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if key already exists
	if elem, ok := c.items[key]; ok {
		c.evictList.MoveToFront(elem)
		elem.Value.(*entry).value = value
		elem.Value.(*entry).expiresAt = time.Now().Add(c.ttl)
		return
	}

	// Add new entry
	ent := &entry{
		key:       key,
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	}
	elem := c.evictList.PushFront(ent)
	c.items[key] = elem

	// Evict if over capacity
	if c.evictList.Len() > c.capacity {
		c.evictOldest()
	}
}

// Get retrieves a value from the cache
func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		return nil, false
	}

	ent := elem.Value.(*entry)

	// Check if expired
	if time.Now().After(ent.expiresAt) {
		c.removeElement(elem)
		return nil, false
	}

	// Move to front (most recently used)
	c.evictList.MoveToFront(elem)
	return ent.value, true
}

// Delete removes a key from the cache
func (c *LRUCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[key]; ok {
		c.removeElement(elem)
	}
}

// Clear removes all items from the cache
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.evictList.Init()
}

// Len returns the number of items in the cache
func (c *LRUCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.evictList.Len()
}

// evictOldest removes the oldest entry
func (c *LRUCache) evictOldest() {
	elem := c.evictList.Back()
	if elem != nil {
		c.removeElement(elem)
	}
}

// removeElement removes an element from the cache
func (c *LRUCache) removeElement(elem *list.Element) {
	c.evictList.Remove(elem)
	ent := elem.Value.(*entry)
	delete(c.items, ent.key)
}

// CleanupExpired removes all expired entries
func (c *LRUCache) CleanupExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	count := 0

	for key, elem := range c.items {
		ent := elem.Value.(*entry)
		if now.After(ent.expiresAt) {
			c.removeElement(elem)
			delete(c.items, key)
			count++
		}
	}

	return count
}

// GetOrSet retrieves a value or sets it if not found
func (c *LRUCache) GetOrSet(key string, factory func() (interface{}, error)) (interface{}, error) {
	// Try to get first with read lock
	if val, ok := c.Get(key); ok {
		return val, nil
	}

	// Not found, create with write lock
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double check in case another goroutine created it
	if elem, ok := c.items[key]; ok {
		ent := elem.Value.(*entry)
		if time.Now().Before(ent.expiresAt) {
			c.evictList.MoveToFront(elem)
			return ent.value, nil
		}
	}

	// Create new value
	val, err := factory()
	if err != nil {
		return nil, err
	}

	// Add to cache
	ent := &entry{
		key:       key,
		value:     val,
		expiresAt: time.Now().Add(c.ttl),
	}
	elem := c.evictList.PushFront(ent)
	c.items[key] = elem

	// Evict if over capacity
	if c.evictList.Len() > c.capacity {
		c.evictOldest()
	}

	return val, nil
}

// Stats returns cache statistics
type Stats struct {
	Items    int
	Capacity int
}

// Stats returns current cache statistics
func (c *LRUCache) Stats() Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return Stats{
		Items:    c.evictList.Len(),
		Capacity: c.capacity,
	}
}
