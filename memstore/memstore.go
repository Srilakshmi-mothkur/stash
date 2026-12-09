// Package memstore keeps saved responses in memory.
package memstore

import "github.com/Srilakshmi-mothkur/stash"

// Store holds the saved responses in a map.
type Store struct {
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
	item, found := s.items[key]
	return item, found
}

// Put saves a response under a key.
func (s *Store) Put(key string, item stash.Item) {
	s.items[key] = item
}
