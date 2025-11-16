package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	key := "test-key"
	val := []byte("test data")

	cache.Add(key, val)

	result, found := cache.Get(key)
	if !found {
		t.Error("Expected to find key in cache")
	}

	if string(result) != string(val) {
		t.Errorf("Expected %s, got %s", val, result)
	}
}

func TestGetNotFound(t *testing.T) {
	cache := NewCache(5 * time.Second)

	_, found := cache.Get("nonexistant-key")
	if found {
		t.Error("Expected key not to be found")
	}
}

func TestReapLoop(t *testing.T) {
	interval := 10 * time.Millisecond
	cache := NewCache(interval)

	key := "test-key"
	val := []byte("test data")

	cache.Add(key, val)

	_, found := cache.Get(key)
	if !found {
		t.Error("Expected to find key before reap")
	}

	time.Sleep(10 * time.Millisecond)

	_, found = cache.Get(key)
	if found {
		t.Error("Expected key to be reaped after interval")
	}
}

func TestReapLoopMultipleEntries(t *testing.T) {
	interval := 10 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("key1", []byte("val1"))

	time.Sleep(5 * time.Millisecond)

	cache.Add("key2", []byte("val2"))

	time.Sleep(interval)

	_, found := cache.Get("key1")
	if found {
		t.Error("Expected key1 to be reaped")
	}

	_, found = cache.Get("key2")
	if !found {
		t.Error("Expected key2 to still be cached")
	}
}

func TestCacheConcurrency(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)

	done := make(chan bool)

	go func() {
		for range 100 {
			cache.Add("key", []byte("val"))
		}
		done <- true
	}()

	go func() {
		for range 100 {
			cache.Get("key")
		}
		done <- true
	}()

	<-done
	<-done
}
