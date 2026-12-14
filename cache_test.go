package stash_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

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
	store := memstore.New()
	cache := stash.New(store, userFromHeader)
	handler := cache.Cached("orders", http.HandlerFunc(ordersHandler))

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
	req := httptest.NewRequest(http.MethodGet, uri, nil)
	req.Header.Set("X-User", user)
	client := httptest.NewRecorder()
	handler.ServeHTTP(client, req)
	return client
}

func TestCachedSendsSavedResponse(t *testing.T) {
	calls := 0
	orders := func(w http.ResponseWriter, r *http.Request) {
		calls++
		ordersHandler(w, r)
	}
	cache := stash.New(memstore.New(), userFromHeader)
	handler := cache.Cached("orders", http.HandlerFunc(orders))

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
	cache := stash.New(memstore.New(), userFromHeader)
	handler := cache.Cached("orders", http.HandlerFunc(orders))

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
	store := memstore.New()
	cache := stash.New(store, userFromHeader)
	handler := cache.Cached("orders", countingHandler(&calls, func(w http.ResponseWriter) {
		w.Write([]byte("order placed"))
	}))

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
	cache := stash.New(memstore.New(), userFromHeader)
	handler := cache.Cached("orders", countingHandler(&calls, func(w http.ResponseWriter) {
		w.Write([]byte("orders"))
	}))

	get(handler, "", "/orders")
	get(handler, "", "/orders")

	if calls != 2 {
		t.Fatalf("expected the handler to run every time, it ran %d times", calls)
	}
}

func TestCachedSkipsErrors(t *testing.T) {
	calls := 0
	cache := stash.New(memstore.New(), userFromHeader)
	handler := cache.Cached("orders", countingHandler(&calls, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusNotFound)
	}))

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
	cache := stash.New(memstore.New(), userFromHeader)
	handler := cache.Cached("balance", countingHandler(&calls, func(w http.ResponseWriter) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Write([]byte("balance"))
	}))

	get(handler, "ravi", "/balance")
	get(handler, "ravi", "/balance")

	if calls != 2 {
		t.Fatalf("expected the handler to run every time, it ran %d times", calls)
	}
}
