package stash

import (
	"bytes"
	"net/http"
)

// recorder sits between a handler and the real response writer. Everything
// the handler writes still goes out to the client, and the recorder keeps
// a copy of the status and body so the response can be saved afterwards.
type recorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

// WriteHeader notes the status before passing it on. Only the first call
// counts, the same as the real writer.
func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

// Write keeps a copy of the body before passing it on. A handler that
// writes without calling WriteHeader first gets a 200, so we note that too.
func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
