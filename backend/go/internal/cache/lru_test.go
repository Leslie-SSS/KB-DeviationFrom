package cache

import (
	"testing"
	"time"
)

func TestNewLRUCache(t *testing.T) {
	cache := NewLRUCache(100, time.Minute)
	if cache == nil {
		t.Fatal("expected cache to be created")
	}
	if cache.capacity != 100 {
		t.Errorf("expected capacity 100, got %d", cache.capacity)
	}
}

func TestSetAndGet(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	cache.Set("key1", "value1")
	value, ok := cache.Get("key1")

	if !ok {
		t.Error("expected key1 to exist")
	}
	if value != "value1" {
		t.Errorf("expected value1, got %v", value)
	}
}

func TestGetNonExistent(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	_, ok := cache.Get("nonexistent")
	if ok {
		t.Error("expected nonexistent key to return false")
	}
}

func TestTTLExpiration(t *testing.T) {
	cache := NewLRUCache(10, 100*time.Millisecond)

	cache.Set("key1", "value1")

	// Should exist immediately
	_, ok := cache.Get("key1")
	if !ok {
		t.Error("expected key1 to exist immediately")
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be expired
	_, ok = cache.Get("key1")
	if ok {
		t.Error("expected key1 to be expired")
	}
}

func TestEviction(t *testing.T) {
	cache := NewLRUCache(2, time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3") // Should evict key1

	_, ok := cache.Get("key1")
	if ok {
		t.Error("expected key1 to be evicted")
	}

	_, ok = cache.Get("key2")
	if !ok {
		t.Error("expected key2 to exist")
	}

	_, ok = cache.Get("key3")
	if !ok {
		t.Error("expected key3 to exist")
	}
}

func TestLRUEvictionOrder(t *testing.T) {
	cache := NewLRUCache(2, time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	// Access key1 to make it recently used
	cache.Get("key1")

	// Add new item - should evict key2 (least recently used)
	cache.Set("key3", "value3")

	_, ok := cache.Get("key1")
	if !ok {
		t.Error("expected key1 to exist (recently accessed)")
	}

	_, ok = cache.Get("key2")
	if ok {
		t.Error("expected key2 to be evicted")
	}
}

func TestUpdateExistingKey(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key1", "value2")

	value, ok := cache.Get("key1")
	if !ok {
		t.Error("expected key1 to exist")
	}
	if value != "value2" {
		t.Errorf("expected value2, got %v", value)
	}
}

func TestGetOrSet(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	callCount := 0
	loader := func() (interface{}, error) {
		callCount++
		return "loaded", nil
	}

	// First call should load
	value, err := cache.GetOrSet("key1", loader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "loaded" {
		t.Errorf("expected loaded, got %v", value)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}

	// Second call should use cache
	value, err = cache.GetOrSet("key1", loader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "loaded" {
		t.Errorf("expected loaded, got %v", value)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call (cached), got %d", callCount)
	}
}

func TestDelete(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	cache.Set("key1", "value1")
	cache.Delete("key1")

	_, ok := cache.Get("key1")
	if ok {
		t.Error("expected key1 to be deleted")
	}
}

func TestClear(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Clear()

	_, ok1 := cache.Get("key1")
	_, ok2 := cache.Get("key2")

	if ok1 || ok2 {
		t.Error("expected all keys to be cleared")
	}
}

func TestLen(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	if cache.Len() != 0 {
		t.Errorf("expected len 0, got %d", cache.Len())
	}

	cache.Set("key1", "value1")
	if cache.Len() != 1 {
		t.Errorf("expected len 1, got %d", cache.Len())
	}

	cache.Set("key2", "value2")
	if cache.Len() != 2 {
		t.Errorf("expected len 2, got %d", cache.Len())
	}
}

func TestStats(t *testing.T) {
	cache := NewLRUCache(10, time.Minute)

	cache.Set("key1", "value1")
	stats := cache.Stats()

	if stats.Items != 1 {
		t.Errorf("expected 1 item, got %d", stats.Items)
	}
	if stats.Capacity != 10 {
		t.Errorf("expected capacity 10, got %d", stats.Capacity)
	}
}

func TestCleanupExpired(t *testing.T) {
	cache := NewLRUCache(10, 50*time.Millisecond)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Cleanup should remove expired entries
	count := cache.CleanupExpired()
	if count != 2 {
		t.Errorf("expected 2 expired entries, got %d", count)
	}

	if cache.Len() != 0 {
		t.Errorf("expected 0 items after cleanup, got %d", cache.Len())
	}
}

func TestConcurrentAccess(t *testing.T) {
	cache := NewLRUCache(100, time.Minute)
	done := make(chan bool)

	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(n int) {
			for j := 0; j < 100; j++ {
				cache.Set(string(rune(n*100+j)), n*100+j)
			}
			done <- true
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func(n int) {
			for j := 0; j < 100; j++ {
				cache.Get(string(rune(n*100 + j)))
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}
}

// Benchmark tests
func BenchmarkSet(b *testing.B) {
	cache := NewLRUCache(10000, time.Minute)
	for i := 0; i < b.N; i++ {
		cache.Set(string(rune(i)), i)
	}
}

func BenchmarkGet(b *testing.B) {
	cache := NewLRUCache(10000, time.Minute)
	for i := 0; i < 10000; i++ {
		cache.Set(string(rune(i)), i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(string(rune(i % 10000)))
	}
}
