package refcache

import (
	"testing"
	"time"
)

func TestCacheGetSetDeleteAndExpiry(t *testing.T) {
	cache := New[string](time.Minute)
	now := time.Unix(1000, 0)
	cache.now = func() time.Time { return now }

	if _, ok := cache.Get("missing"); ok {
		t.Fatal("missing key should not hit")
	}
	cache.Set("code", "value")
	if got, ok := cache.Get("code"); !ok || got != "value" {
		t.Fatalf("get = %q, %v; want value, true", got, ok)
	}
	cache.Delete("code")
	if _, ok := cache.Get("code"); ok {
		t.Fatal("deleted key should not hit")
	}

	cache.Set("code", "value")
	now = now.Add(2 * time.Minute)
	if _, ok := cache.Get("code"); ok {
		t.Fatal("expired key should not hit")
	}
}

func TestCacheClear(t *testing.T) {
	cache := New[int](time.Minute)
	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Clear()
	if _, ok := cache.Get("a"); ok {
		t.Fatal("cleared key should not hit")
	}
}
