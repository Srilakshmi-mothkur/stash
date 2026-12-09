package memstore

import (
	"sync"
	"testing"

	"github.com/Srilakshmi-mothkur/stash"
)

func TestPutThenGet(t *testing.T) {
	store := New()

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})
	item, found := store.Get("ravi", "orders", "GET /orders")

	if !found {
		t.Fatal("expected to find the item, but it was missing")
	}
	if item.Status != 200 {
		t.Fatalf("expected status 200, got %d", item.Status)
	}
}

func TestNamespacesDontMix(t *testing.T) {
	store := New()

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})

	if _, found := store.Get("priya", "orders", "GET /orders"); found {
		t.Fatal("priya should not see ravi's orders")
	}
}

func TestDelete(t *testing.T) {
	store := New()

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200})
	store.Delete("ravi", "orders", "GET /orders")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected GET /orders to be gone")
	}
	if _, found := store.Get("ravi", "orders", "GET /orders?page=2"); !found {
		t.Fatal("expected GET /orders?page=2 to still be there")
	}
}

func TestDeleteGroup(t *testing.T) {
	store := New()

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200})
	store.Put("ravi", "profile", "GET /profile", stash.Item{Status: 200})
	store.Put("priya", "orders", "GET /orders", stash.Item{Status: 200})

	store.DeleteGroup("ravi", "orders")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected ravi's GET /orders to be gone")
	}
	if _, found := store.Get("ravi", "orders", "GET /orders?page=2"); found {
		t.Fatal("expected ravi's GET /orders?page=2 to be gone")
	}
	if _, found := store.Get("ravi", "profile", "GET /profile"); !found {
		t.Fatal("expected ravi's profile to still be there")
	}
	if _, found := store.Get("priya", "orders", "GET /orders"); !found {
		t.Fatal("expected priya's orders to still be there")
	}
}

func TestDeleteManyGroups(t *testing.T) {
	store := New()

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})
	store.Put("ravi", "holdings", "GET /holdings", stash.Item{Status: 200})

	store.DeleteGroup("ravi", "orders", "holdings")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected ravi's orders to be gone")
	}
	if _, found := store.Get("ravi", "holdings", "GET /holdings"); found {
		t.Fatal("expected ravi's holdings to be gone")
	}
}

// Checks nothing by itself. Run it with go test -race, which fails if the
// store is used without its lock.
func TestManyAtOnce(t *testing.T) {
	store := New()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200})
			store.Get("ravi", "orders", "GET /orders")
			store.Delete("ravi", "orders", "GET /orders")
			store.DeleteGroup("ravi", "orders")
		}()
	}

	wg.Wait()
}
