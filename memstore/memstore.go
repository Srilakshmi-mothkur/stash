// Package memstore keeps saved responses in memory.
package memstore

import (
	"bytes"
	"sync"

	"github.com/Srilakshmi-mothkur/stash"
)

// shelf is where the responses of one namespace and group are kept.
// It is a struct and not the two joined into one string, so two different
// pairs can never end up with the same label.
type shelf struct {
	namespace string
	group     string
}

// Store holds the saved responses, one map of uris per shelf.
// The lock lets many requests read at once, but a write waits until it
// has the store to itself.
type Store struct {
	mu    sync.RWMutex
	items map[shelf]map[string]stash.Item
}

var _ stash.Store = (*Store)(nil)

// New returns an empty store.
func New() *Store {
	return &Store{
		items: make(map[shelf]map[string]stash.Item),
	}
}

// Get looks up a saved response. A shelf that was never made reads as
// empty, so there is no need to check for it first.
func (s *Store) Get(namespace, group, uri string) (stash.Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, found := s.items[shelf{namespace, group}][uri]
	return clone(item), found
}

// Put saves a response. The shelf is made the first time something is
// put on it, since writing to a map that was never made crashes.
func (s *Store) Put(namespace, group, uri string, item stash.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sh := shelf{namespace, group}
	if s.items[sh] == nil {
		s.items[sh] = make(map[string]stash.Item)
	}
	s.items[sh][uri] = clone(item)
}

// Delete removes a saved response. Nothing happens if it is not there.
// An empty shelf is removed too, so they don't pile up.
func (s *Store) Delete(namespace, group, uri string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sh := shelf{namespace, group}
	delete(s.items[sh], uri)
	if len(s.items[sh]) == 0 {
		delete(s.items, sh)
	}
}

// DeleteGroup removes every saved response in the given groups of one
// namespace. Other namespaces keep theirs, even for the same group.
func (s *Store) DeleteGroup(namespace string, groups ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, group := range groups {
		delete(s.items, shelf{namespace, group})
	}
}

// clone gives back a copy that shares no memory with the original, so
// changing one never changes the other. Put and Get both use it, since
// the caller may reuse or edit its body and headers later.
func clone(item stash.Item) stash.Item {
	return stash.Item{
		Status: item.Status,
		Header: item.Header.Clone(),
		Body:   bytes.Clone(item.Body),
	}
}
