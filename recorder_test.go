package stash

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecorderKeepsWhatHandlerWrote(t *testing.T) {
	client := httptest.NewRecorder()
	rec := &recorder{ResponseWriter: client}

	rec.Header().Set("Content-Type", "text/plain")
	rec.WriteHeader(http.StatusCreated)
	rec.Write([]byte("hel"))
	rec.Write([]byte("lo"))

	// The client still gets the full response.
	if client.Code != http.StatusCreated {
		t.Fatalf("client: expected status 201, got %d", client.Code)
	}
	if got := client.Body.String(); got != "hello" {
		t.Fatalf("client: expected body hello, got %s", got)
	}
	if got := client.Header().Get("Content-Type"); got != "text/plain" {
		t.Fatalf("client: expected Content-Type text/plain, got %s", got)
	}

	// And the recorder kept the same status and body.
	if rec.status != http.StatusCreated {
		t.Fatalf("recorder: expected status 201, got %d", rec.status)
	}
	if got := rec.body.String(); got != "hello" {
		t.Fatalf("recorder: expected body hello, got %s", got)
	}
}

func TestRecorderDefaultsTo200(t *testing.T) {
	rec := &recorder{ResponseWriter: httptest.NewRecorder()}

	rec.Write([]byte("hello"))

	if rec.status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.status)
	}
}
