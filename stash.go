package stash

import "net/http"

// Item is one saved response
type Item struct {
	Status int
	Header http.Header
	Body   []byte
}

// Store is anything that can keep saved responses.
// A response is saved under a namespace, a group and its uri.
type Store interface {
	Get(namespace, group, uri string) (Item, bool)
	Put(namespace, group, uri string, item Item)
	Delete(namespace, group, uri string)
	DeleteGroup(namespace string, groups ...string)
}
