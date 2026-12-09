// Package memstore keeps saved responses in memory.
package memstore

import (
	"sync"

	"github.com/Srilakshmi-mothkur/stash"
)

// Store holds the saved responses in a map.
// The lock lets many requests use it at the same time.
type Store struct {
	mu    sync.RWMutex
	items map[string]stash.Item
}

var _ stash.Store = (*Store)(nil)

// New returns an empty store.
func New() *Store {
	return &Store{
		items: make(map[string]stash.Item),
	}
}

// Get looks up a saved response by its key.
func (s *Store) Get(key string) (stash.Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, found := s.items[key]
	return item, found
}

// Put saves a response under a key.
func (s *Store) Put(key string, item stash.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[key] = item
}

// Delete removes a saved response. Nothing happens if the key is not there.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, key)
}
