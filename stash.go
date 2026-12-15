package stash

import (
	"net/http"
	"time"
)

// Item is one saved response
type Item struct {
	Status int
	Header http.Header
	Body   []byte
}

// Store is anything that can keep saved responses.
// A response is saved under a namespace, a group and its uri.
// A ttl of 0 on Put means the response is kept until it is deleted.
type Store interface {
	Get(namespace, group, uri string) (Item, bool)
	Put(namespace, group, uri string, item Item, ttl time.Duration)
	Delete(namespace, group, uri string)
	DeleteGroup(namespace string, groups ...string)
}
