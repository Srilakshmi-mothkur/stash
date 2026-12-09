package stash

import "net/http"

// Item is one saved response
type Item struct {
	Status int
	Header http.Header
	Body   []byte
}

// Store is anything that can keep saved responses.
type Store interface {
	Get(key string) (Item, bool)
	Put(key string, item Item)
	Delete(key string)
}