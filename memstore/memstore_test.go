package memstore

import (
	"sync"
	"testing"

	"github.com/Srilakshmi-mothkur/stash"
)

func TestPutThenGet(t *testing.T) {
	store := New()

	store.Put("GET /orders", stash.Item{Status: 200})
	item, found := store.Get("GET /orders")

	if !found {
		t.Fatal("expected to find the item, but it was missing")
	}
	if item.Status != 200 {
		t.Fatalf("expected status 200, got %d", item.Status)
	}
}

func TestDelete(t *testing.T) {
	store := New()

	store.Put("GET /orders", stash.Item{Status: 200})
	store.Put("GET /profile", stash.Item{Status: 200})
	store.Delete("GET /orders")

	if _, found := store.Get("GET /orders"); found {
		t.Fatal("expected GET /orders to be gone")
	}
	if _, found := store.Get("GET /profile"); !found {
		t.Fatal("expected GET /profile to still be there")
	}
}

func TestManyAtOnce(t *testing.T) {
	store := New()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			store.Put("GET /orders", stash.Item{Status: 200})
			store.Get("GET /orders")
			store.Delete("GET /orders")
		}()
	}

	wg.Wait()
}
