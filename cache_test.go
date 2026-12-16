package stash_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Srilakshmi-mothkur/stash"
	"github.com/Srilakshmi-mothkur/stash/memstore"
)

// userFromHeader finds whose request it is from the X-User header.
func userFromHeader(r *http.Request) string {
	return r.Header.Get("X-User")
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ravi's orders"))
}

func TestCachedSavesResponse(t *testing.T) {
	store := memstore.New(0)
	cache := stash.New(store, userFromHeader)
	handler := cache.Cached(http.HandlerFunc(ordersHandler), "orders", 0)

	req := httptest.NewRequest(http.MethodGet, "/orders?page=2", nil)
	req.Header.Set("X-User", "ravi")
	client := httptest.NewRecorder()
	handler.ServeHTTP(client, req)

	// Ravi gets his response as normal.
	if got := client.Body.String(); got != "ravi's orders" {
		t.Fatalf("client: expected ravi's orders, got %s", got)
	}

	// And a copy is saved in the store.
	item, found := store.Get("ravi", "orders", "GET /orders?page=2")
	if !found {
		t.Fatal("expected the response to be saved")
	}
	if item.Status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", item.Status)
	}
	if got := item.Header.Get("Content-Type"); got != "text/plain" {
		t.Fatalf("expected Content-Type text/plain, got %s", got)
	}
	if got := string(item.Body); got != "ravi's orders" {
		t.Fatalf("expected body ravi's orders, got %s", got)
	}
}

// get sends a GET request for uri as the given user and returns what the
// client received.
func get(handler http.Handler, user, uri string) *httptest.ResponseRecorder {
	return send(handler, http.MethodGet, user, uri)
}

func TestCachedSendsSavedResponse(t *testing.T) {
	calls := 0
	orders := func(w http.ResponseWriter, r *http.Request) {
		calls++
		ordersHandler(w, r)
	}
	cache := stash.New(memstore.New(0), userFromHeader)
	handler := cache.Cached(http.HandlerFunc(orders), "orders", 0)

	first := get(handler, "ravi", "/orders?page=2")
	second := get(handler, "ravi", "/orders?page=2")

	if calls != 1 {
		t.Fatalf("expected the handler to run once, it ran %d times", calls)
	}
	for _, client := range []*httptest.ResponseRecorder{first, second} {
		if client.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", client.Code)
		}
		if got := client.Header().Get("Content-Type"); got != "text/plain" {
			t.Fatalf("expected Content-Type text/plain, got %s", got)
		}
		if got := client.Body.String(); got != "ravi's orders" {
			t.Fatalf("expected ravi's orders, got %s", got)
		}
	}
}

func TestCachedKeepsUsersApart(t *testing.T) {
	calls := 0
	orders := func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte(r.Header.Get("X-User") + "'s orders"))
	}
	cache := stash.New(memstore.New(0), userFromHeader)
	handler := cache.Cached(http.HandlerFunc(orders), "orders", 0)

	ravi := get(handler, "ravi", "/orders")
	priya := get(handler, "priya", "/orders")

	if calls != 2 {
		t.Fatalf("expected the handler to run once for each user, it ran %d times", calls)
	}
	if got := ravi.Body.String(); got != "ravi's orders" {
		t.Fatalf("ravi: expected ravi's orders, got %s", got)
	}
	if got := priya.Body.String(); got != "priya's orders" {
		t.Fatalf("priya: expected priya's orders, got %s", got)
	}
}

// countingHandler returns a handler that adds one to calls each time it
// runs, then lets respond write the response.
func countingHandler(calls *int, respond func(w http.ResponseWriter)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		respond(w)
	})
}

func TestCachedSkipsPost(t *testing.T) {
	calls := 0
	store := memstore.New(0)
	cache := stash.New(store, userFromHeader)
	counted := countingHandler(&calls, func(w http.ResponseWriter) {
		w.Write([]byte("order placed"))
	})
	handler := cache.Cached(counted, "orders", 0)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/orders", nil)
		req.Header.Set("X-User", "ravi")
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}

	if calls != 2 {
		t.Fatalf("expected the handler to run for every POST, it ran %d times", calls)
	}
	if _, found := store.Get("ravi", "orders", "POST /orders"); found {
		t.Fatal("a POST response should never be saved")
	}
}

func TestCachedSkipsUnknownUser(t *testing.T) {
	calls := 0
	cache := stash.New(memstore.New(0), userFromHeader)
	counted := countingHandler(&calls, func(w http.ResponseWriter) {
		w.Write([]byte("orders"))
	})
	handler := cache.Cached(counted, "orders", 0)

	get(handler, "", "/orders")
	get(handler, "", "/orders")

	if calls != 2 {
		t.Fatalf("expected the handler to run every time, it ran %d times", calls)
	}
}

func TestCachedSkipsErrors(t *testing.T) {
	calls := 0
	cache := stash.New(memstore.New(0), userFromHeader)
	counted := countingHandler(&calls, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusNotFound)
	})
	handler := cache.Cached(counted, "orders", 0)

	get(handler, "ravi", "/orders/7")
	client := get(handler, "ravi", "/orders/7")

	if calls != 2 {
		t.Fatalf("expected the handler to run every time, it ran %d times", calls)
	}
	if client.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", client.Code)
	}
}

func TestCachedSkipsNoStore(t *testing.T) {
	calls := 0
	cache := stash.New(memstore.New(0), userFromHeader)
	counted := countingHandler(&calls, func(w http.ResponseWriter) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Write([]byte("balance"))
	})
	handler := cache.Cached(counted, "balance", 0)

	get(handler, "ravi", "/balance")
	get(handler, "ravi", "/balance")

	if calls != 2 {
		t.Fatalf("expected the handler to run every time, it ran %d times", calls)
	}
}

// send sends a request with the given method for uri as the given user and
// returns what the client received.
func send(handler http.Handler, method, user, uri string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, uri, nil)
	req.Header.Set("X-User", user)
	client := httptest.NewRecorder()
	handler.ServeHTTP(client, req)
	return client
}

// ordersRoutes returns a GET handler for orders that counts its runs in
// gets, and a POST handler that places an order and answers with status.
func ordersRoutes(cache *stash.Cache, gets *int, status int) (http.Handler, http.Handler) {
	list := cache.Cached(countingHandler(gets, func(w http.ResponseWriter) {
		w.Write([]byte("orders"))
	}), "orders", 0)
	place := cache.ClearGroup(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}), "orders")
	return list, place
}

func TestClearGroupClearsOnSuccess(t *testing.T) {
	gets := 0
	list, place := ordersRoutes(stash.New(memstore.New(0), userFromHeader), &gets, http.StatusCreated)

	get(list, "ravi", "/orders")
	send(place, http.MethodPost, "ravi", "/orders")
	get(list, "ravi", "/orders")

	if gets != 2 {
		t.Fatalf("expected the GET handler to run again after the order, it ran %d times", gets)
	}
}

func TestClearGroupKeepsOtherUsers(t *testing.T) {
	gets := 0
	list, place := ordersRoutes(stash.New(memstore.New(0), userFromHeader), &gets, http.StatusCreated)

	get(list, "ravi", "/orders")
	get(list, "priya", "/orders")
	send(place, http.MethodPost, "ravi", "/orders")
	get(list, "priya", "/orders")

	if gets != 2 {
		t.Fatalf("priya's orders should still be saved, the GET handler ran %d times", gets)
	}
}

func TestClearGroupKeepsOnFailure(t *testing.T) {
	gets := 0
	list, place := ordersRoutes(stash.New(memstore.New(0), userFromHeader), &gets, http.StatusInternalServerError)

	get(list, "ravi", "/orders")
	send(place, http.MethodPost, "ravi", "/orders")
	get(list, "ravi", "/orders")

	if gets != 1 {
		t.Fatalf("a failed order changes nothing, so the GET handler should run once, it ran %d times", gets)
	}
}

func TestClearGroupClearsWhenNothingWritten(t *testing.T) {
	gets := 0
	cache := stash.New(memstore.New(0), userFromHeader)
	list, _ := ordersRoutes(cache, &gets, http.StatusOK)
	cancel := cache.ClearGroup(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), "orders")

	get(list, "ravi", "/orders")
	send(cancel, http.MethodDelete, "ravi", "/orders/7")
	get(list, "ravi", "/orders")

	if gets != 2 {
		t.Fatalf("a delete that writes nothing still succeeded, the GET handler ran %d times", gets)
	}
}

func TestClearGroupClearsManyGroups(t *testing.T) {
	store := memstore.New(0)
	cache := stash.New(store, userFromHeader)
	place := cache.ClearGroup(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), "orders", "holdings")

	store.Put("ravi", "orders", "GET /orders", stash.Item{Status: http.StatusOK}, 0)
	store.Put("ravi", "holdings", "GET /holdings", stash.Item{Status: http.StatusOK}, 0)
	send(place, http.MethodPost, "ravi", "/orders")

	if _, found := store.Get("ravi", "orders", "GET /orders"); found {
		t.Fatal("expected orders to be cleared")
	}
	if _, found := store.Get("ravi", "holdings", "GET /holdings"); found {
		t.Fatal("expected holdings to be cleared")
	}
}

// countedOrders returns a cached orders handler that counts its runs in
// calls, and the store it saves into.
func countedOrders(calls *int) (http.Handler, *memstore.Store) {
	store := memstore.New(0)
	cache := stash.New(store, userFromHeader)
	counted := countingHandler(calls, func(w http.ResponseWriter) {
		w.Write([]byte("orders"))
	})
	return cache.Cached(counted, "orders", 0), store
}

func TestCachedSortsQuery(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders?page=2&sort=date")
	get(handler, "ravi", "/orders?sort=date&page=2")

	if calls != 1 {
		t.Fatalf("the same query in a different order should be one response, the handler ran %d times", calls)
	}
}

func TestCachedSameSpaces(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/search?q=blue%20shirt")
	get(handler, "ravi", "/search?q=blue+shirt")

	if calls != 1 {
		t.Fatalf("%%20 and + are both a space, the handler ran %d times", calls)
	}
}

func TestCachedDifferentQuery(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders?page=2")
	get(handler, "ravi", "/orders?page=3")

	if calls != 2 {
		t.Fatalf("different pages should be saved apart, the handler ran %d times", calls)
	}
}

func TestCachedNoQuery(t *testing.T) {
	calls := 0
	handler, store := countedOrders(&calls)

	get(handler, "ravi", "/orders")

	if _, found := store.Get("ravi", "orders", "GET /orders"); !found {
		t.Fatal("expected the response to be saved under GET /orders")
	}
}

// getIfNoneMatch sends a GET like a browser that already has the version
// labelled etag.
func getIfNoneMatch(handler http.Handler, user, uri, etag string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, uri, nil)
	req.Header.Set("X-User", user)
	req.Header.Set("If-None-Match", etag)
	client := httptest.NewRecorder()
	handler.ServeHTTP(client, req)
	return client
}

func TestCachedSendsETag(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders")
	hit := get(handler, "ravi", "/orders")

	if hit.Header().Get("ETag") == "" {
		t.Fatal("expected a saved response to carry an ETag")
	}
}

func TestCachedSends304(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders")
	tag := get(handler, "ravi", "/orders").Header().Get("ETag")
	client := getIfNoneMatch(handler, "ravi", "/orders", tag)

	if client.Code != http.StatusNotModified {
		t.Fatalf("expected status 304, got %d", client.Code)
	}
	if client.Body.Len() != 0 {
		t.Fatalf("a 304 should have no body, got %s", client.Body.String())
	}
	if calls != 1 {
		t.Fatalf("expected the handler to run once, it ran %d times", calls)
	}
}

func TestCachedWrongETag(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders")
	client := getIfNoneMatch(handler, "ravi", "/orders", `"old-version"`)

	if client.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", client.Code)
	}
	if got := client.Body.String(); got != "orders" {
		t.Fatalf("expected the full body, got %s", got)
	}
}

func TestCachedETagStable(t *testing.T) {
	calls := 0
	handler, store := countedOrders(&calls)

	get(handler, "ravi", "/orders")
	before := get(handler, "ravi", "/orders").Header().Get("ETag")

	store.DeleteGroup("ravi", "orders")
	get(handler, "ravi", "/orders")
	after := get(handler, "ravi", "/orders").Header().Get("ETag")

	if before != after {
		t.Fatalf("the same body should keep the same ETag, got %s then %s", before, after)
	}
}

func TestCachedETagList(t *testing.T) {
	calls := 0
	handler, _ := countedOrders(&calls)

	get(handler, "ravi", "/orders")
	tag := get(handler, "ravi", "/orders").Header().Get("ETag")

	for _, ifNoneMatch := range []string{
		`"old-version", ` + tag,
		"W/" + tag,
		"*",
	} {
		client := getIfNoneMatch(handler, "ravi", "/orders", ifNoneMatch)
		if client.Code != http.StatusNotModified {
			t.Fatalf("If-None-Match %s: expected status 304, got %d", ifNoneMatch, client.Code)
		}
	}
}

func TestCachedKeepsHandlerETag(t *testing.T) {
	cache := stash.New(memstore.New(0), userFromHeader)
	handler := cache.Cached(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"version-7"`)
		w.Write([]byte("orders"))
	}), "orders", 0)

	get(handler, "ravi", "/orders")
	hit := get(handler, "ravi", "/orders")

	if got := hit.Header().Get("ETag"); got != `"version-7"` {
		t.Fatalf("expected the handler's own ETag, got %s", got)
	}
}

// ttlStore is a memory store that also notes the ttl of the last Put, so
// a test can check what the cache passed on.
type ttlStore struct {
	*memstore.Store
	lastTTL time.Duration
}

func (s *ttlStore) Put(namespace, group, uri string, item stash.Item, ttl time.Duration) {
	s.lastTTL = ttl
	s.Store.Put(namespace, group, uri, item, ttl)
}

func TestCachedPassesTTL(t *testing.T) {
	store := &ttlStore{Store: memstore.New(0)}
	cache := stash.New(store, userFromHeader)
	handler := cache.Cached(http.HandlerFunc(ordersHandler), "prices", 30*time.Second)

	get(handler, "ravi", "/prices")

	if store.lastTTL != 30*time.Second {
		t.Fatalf("expected the response to be saved with a 30s ttl, got %s", store.lastTTL)
	}
}
