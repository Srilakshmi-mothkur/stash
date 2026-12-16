package memstore

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Srilakshmi-mothkur/stash"
)

func TestPutThenGet(t *testing.T) {
	store := New(0)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
	item, found := store.Get("ravi", "orders", "GET /orders")

	if !found {
		t.Fatal("expected to find the item, but it was missing")
	}
	if item.Status != 200 {
		t.Fatalf("expected status 200, got %d", item.Status)
	}
}

func TestNamespacesDontMix(t *testing.T) {
	store := New(0)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)

	if _, found := store.Get("priya", "orders", "GET /orders"); found {
		t.Fatal("priya should not see ravi's orders")
	}
}

func TestDelete(t *testing.T) {
	store := New(0)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200}, 0)
	store.Delete("ravi", "orders", "GET /orders")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected GET /orders to be gone")
	}
	if _, found := store.Get("ravi", "orders", "GET /orders?page=2"); !found {
		t.Fatal("expected GET /orders?page=2 to still be there")
	}
}

func TestDeleteGroup(t *testing.T) {
	store := New(0)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200}, 0)
	store.Put("ravi", "profile", "GET /profile", stash.Item{Status: 200}, 0)
	store.Put("priya", "orders", "GET /orders", stash.Item{Status: 200}, 0)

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
	store := New(0)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
	store.Put("ravi", "holdings", "GET /holdings", stash.Item{Status: 200}, 0)

	store.DeleteGroup("ravi", "orders", "holdings")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected ravi's orders to be gone")
	}
	if _, found := store.Get("ravi", "holdings", "GET /holdings"); found {
		t.Fatal("expected ravi's holdings to be gone")
	}
}

func TestSavedCopyCantChange(t *testing.T) {
	store := New(0)

	body := []byte("hello")
	header := http.Header{}
	header.Set("Content-Type", "text/plain")
	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200, Header: header, Body: body}, 0)

	// The caller changes its own body and header after saving.
	body[0] = 'J'
	header.Set("Content-Type", "text/html")

	item, _ := store.Get("ravi", "orders", "GET /orders")
	if string(item.Body) != "hello" {
		t.Fatalf("expected body hello, got %s", item.Body)
	}
	if got := item.Header.Get("Content-Type"); got != "text/plain" {
		t.Fatalf("expected Content-Type text/plain, got %s", got)
	}

	// Whoever got the item changes it.
	item.Body[0] = 'J'
	item.Header.Set("Content-Type", "text/html")

	item, _ = store.Get("ravi", "orders", "GET /orders")
	if string(item.Body) != "hello" {
		t.Fatalf("expected body hello after editing what Get returned, got %s", item.Body)
	}
	if got := item.Header.Get("Content-Type"); got != "text/plain" {
		t.Fatalf("expected Content-Type text/plain after editing what Get returned, got %s", got)
	}
}

// Checks nothing by itself. Run it with go test -race, which fails if the
// store is used without its lock.
func TestManyAtOnce(t *testing.T) {
	store := New(0)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
			store.Get("ravi", "orders", "GET /orders")
			store.Delete("ravi", "orders", "GET /orders")
			store.DeleteGroup("ravi", "orders")
		}()
	}

	wg.Wait()
}

// fakeClock makes store read the time from the returned clock, so a test
// can move time forward by hand instead of waiting.
func fakeClock(store *Store) *time.Time {
	clock := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return clock }
	return &clock
}

func TestExpires(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "prices", "GET /prices", stash.Item{Status: 200}, 30*time.Second)
	*clock = clock.Add(31 * time.Second)

	if _, found := store.Get("ravi", "prices", "GET /prices"); found {
		t.Fatal("expected the price to be gone after its ttl")
	}
}

func TestNotExpiredYet(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "prices", "GET /prices", stash.Item{Status: 200}, 30*time.Second)
	*clock = clock.Add(29 * time.Second)

	if _, found := store.Get("ravi", "prices", "GET /prices"); !found {
		t.Fatal("expected the price to still be there before its ttl")
	}
}

func TestNoTTLNeverExpires(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 0)
	*clock = clock.Add(365 * 24 * time.Hour)

	if _, found := store.Get("ravi", "orders", "GET /orders"); !found {
		t.Fatal("a response with no ttl should never run out")
	}
}

func TestEachEntryHasItsOwnTTL(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, time.Hour)
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200}, time.Second)
	*clock = clock.Add(2 * time.Second)

	if _, found := store.Get("ravi", "orders", "GET /orders?page=2"); found {
		t.Fatal("expected page 2 to be gone after its 1 second ttl")
	}
	if _, found := store.Get("ravi", "orders", "GET /orders"); !found {
		t.Fatal("page 1 has a 1 hour ttl and should still be there")
	}
}

func TestSavingDoesNotExtendOthers(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, 2*time.Second)
	for i := 0; i < 5; i++ {
		*clock = clock.Add(time.Second)
		store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200}, 2*time.Second)
	}

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("saving page 2 again and again should not keep page 1 alive")
	}
}

func TestSweepRemovesExpired(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, time.Minute)
	*clock = clock.Add(2 * time.Minute)
	store.sweep()

	if len(store.items) != 0 {
		t.Fatalf("got %d shelves after sweeping, want 0", len(store.items))
	}
}

func TestSweepKeepsFresh(t *testing.T) {
	store := New(0)
	clock := fakeClock(store)

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: 200}, time.Minute)
	store.Put("ravi", "orders", "GET /orders?page=2", stash.Item{Status: 200}, time.Hour)
	store.Put("ravi", "orders", "GET /orders?page=3", stash.Item{Status: 200}, 0)
	*clock = clock.Add(2 * time.Minute)
	store.sweep()

	if _, found := store.Get("ravi", "orders", "GET /orders?page=2"); !found {
		t.Error("sweep removed a response that still had time left")
	}
	if _, found := store.Get("ravi", "orders", "GET /orders?page=3"); !found {
		t.Error("sweep removed a response with no ttl")
	}
	if got := len(store.items[shelf{"ravi", "orders"}]); got != 2 {
		t.Errorf("got %d responses left, want 2", got)
	}
}

func TestCloseTwice(t *testing.T) {
	store := New(time.Millisecond)
	store.Close()
	store.Close()
}
