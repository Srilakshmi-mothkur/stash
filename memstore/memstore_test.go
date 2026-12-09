package memstore

import (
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
