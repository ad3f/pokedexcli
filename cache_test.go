package main

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// Test Add and Get
	key := "testKey"
	val := []byte("testValue")
	cache.Add(key, val)

	// Should be able to get the value immediately
	retrievedVal, found := cache.Get(key)
	if !found {
		t.Error("Expected to find key in cache")
	}
	if string(retrievedVal) != string(val) {
		t.Errorf("Expected %s, got %s", string(val), string(retrievedVal))
	}

	// Test cache length
	if cache.Len() != 1 {
		t.Errorf("Expected cache length 1, got %d", cache.Len())
	}
}

func TestCacheReap(t *testing.T) {
	const interval = 10 * time.Millisecond
	cache := NewCache(interval)

	// Add an entry
	key := "testKey"
	val := []byte("testValue")
	cache.Add(key, val)

	// Should be able to get it immediately
	_, found := cache.Get(key)
	if !found {
		t.Error("Expected to find key in cache")
	}

	// Wait for the entry to expire
	time.Sleep(interval + 5*time.Millisecond)

	// Should not be able to get it after expiration
	_, found = cache.Get(key)
	if found {
		t.Error("Expected key to be reaped from cache")
	}

	// Cache should be empty
	if cache.Len() != 0 {
		t.Errorf("Expected cache length 0, got %d", cache.Len())
	}
}
