package stash

import (
	"maps"
	"net/http"
	"strings"
)

// Cache saves responses of handlers so they can be sent again without
// running the handler.
type Cache struct {
	store     Store
	namespace func(r *http.Request) string
}

// New returns a cache that keeps responses in store. namespace tells the
// cache whose request it is, so responses of different users never mix.
func New(store Store, namespace func(r *http.Request) string) *Cache {
	return &Cache{store: store, namespace: namespace}
}

// Cached puts the cache in front of a handler. The first time a request
// comes in, the handler runs and its response is saved under the
// request's namespace, the given group and the request's method and uri.
// Later the same response can be sent without running the handler.
func (c *Cache) Cached(group string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		namespace := c.namespace(r)

		// Only GET requests are cached, since other methods change data and must
		// always run. A request with no namespace isn't cached either, or users
		// we can't tell apart would get each other's responses.
		if r.Method != http.MethodGet || namespace == "" {
			next.ServeHTTP(w, r)
			return
		}

		uri := r.Method + " " + r.URL.RequestURI()

		// Headers have to be set before the status, and the status before
		// the body, or the client gets the wrong ones.
		if item, found := c.store.Get(namespace, group, uri); found {
			maps.Copy(w.Header(), item.Header)
			w.WriteHeader(item.Status)
			w.Write(item.Body)
			return
		}

		rec := &recorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)

		// Errors are often short lived, so only a 200 is saved. The handler can
		// also say no-store to keep a response from ever being saved.
		if rec.status != http.StatusOK || noStore(w.Header()) {
			return
		}

		c.store.Put(namespace, group, uri, Item{
			Status: rec.status,
			Header: w.Header(),
			Body:   rec.body.Bytes(),
		})
	})
}

// noStore reports whether the handler set Cache-Control: no-store, which
// means the response must never be saved.
func noStore(header http.Header) bool {
	for _, part := range strings.Split(header.Get("Cache-Control"), ",") {
		if strings.EqualFold(strings.TrimSpace(part), "no-store") {
			return true
		}
	}
	return false
}
