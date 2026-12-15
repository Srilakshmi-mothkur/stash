package stash

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"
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
// Later the same response can be sent without running the handler, until
// ttl runs out. A ttl of 0 keeps it until ClearGroup clears it.
func (c *Cache) Cached(next http.Handler, group string, ttl time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		namespace := c.namespace(r)

		// Only GET requests are cached, since other methods change data and must
		// always run. A request with no namespace isn't cached either, or users
		// we can't tell apart would get each other's responses.
		if r.Method != http.MethodGet || namespace == "" {
			next.ServeHTTP(w, r)
			return
		}

		uri := key(r)

		// Headers have to be set before the status, and the status before
		// the body, or the client gets the wrong ones.
		if item, found := c.store.Get(namespace, group, uri); found {
			maps.Copy(w.Header(), item.Header)
			if matches(r.Header.Get("If-None-Match"), item.Header.Get("ETag")) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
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

		// The response has already gone out, so the ETag only goes on the
		// saved copy. A handler that set its own ETag keeps it.
		header := w.Header().Clone()
		if header.Get("ETag") == "" {
			header.Set("ETag", etag(rec.body.Bytes()))
		}

		c.store.Put(namespace, group, uri, Item{
			Status: rec.status,
			Header: header,
			Body:   rec.body.Bytes(),
		}, ttl)
	})
}

// etag returns a label for body that only changes when body changes, so a
// browser can ask whether its copy is still current.
func etag(body []byte) string {
	return fmt.Sprintf(`"%x"`, sha256.Sum256(body))
}

// matches reports whether the If-None-Match header names etag, which
// means the browser already has this exact version.
func matches(ifNoneMatch, etag string) bool {
	if etag == "" {
		return false
	}
	for _, tag := range strings.Split(ifNoneMatch, ",") {
		tag = strings.TrimSpace(tag)
		if tag == "*" || strings.TrimPrefix(tag, "W/") == strings.TrimPrefix(etag, "W/") {
			return true
		}
	}
	return false
}

// key builds the uri a response is saved under. The query is sorted and
// written in one standard form, so the same request finds the same saved
// response however its query was written.
func key(r *http.Request) string {
	k := r.Method + " " + r.URL.EscapedPath()
	if query := r.URL.Query().Encode(); query != "" {
		k += "?" + query
	}
	return k
}

// ClearGroup puts the cache in front of a handler that changes data. When
// the handler succeeds, the saved responses in the given groups are
// deleted for the request's namespace, so the next GET runs the handler
// again and gets fresh data.
func (c *Cache) ClearGroup(next http.Handler, groups ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &recorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)

		if !succeeded(rec.status) {
			return
		}
		if namespace := c.namespace(r); namespace != "" {
			c.store.DeleteGroup(namespace, groups...)
		}
	})
}

// succeeded reports whether status is a 2xx. A handler that writes
// nothing at all still sends a 200, so a status of 0 counts too.
func succeeded(status int) bool {
	return status == 0 || (status >= 200 && status < 300)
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
