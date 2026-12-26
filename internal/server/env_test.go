package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"memdroid/internal/app"
	"memdroid/internal/driver/drivertest"
)

// env is a fully wired server: API, middleware and embedded static files.
type env struct {
	t   *testing.T
	mux http.Handler
}

// newEnv builds a server exactly the way cmd does.
func newEnv(t *testing.T, cfg Config) *env {
	t.Helper()
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	fake := drivertest.New(drivertest.Region{Start: 0x1000, Name: "[heap]", Data: make([]byte, 64)})
	srv, err := New(cfg, app.NewState(fake), fake)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown() })
	return &env{t: t, mux: srv.http.Handler}
}

func (e *env) rec(method, path, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, httptest.NewRequest(method, path, r))
	return rec
}

func (e *env) attach() {
	e.t.Helper()
	rec := e.rec(http.MethodPost, "/api/process/attach", `{"pid":1,"name":"com.example.fake"}`)
	if rec.Code != http.StatusOK {
		e.t.Fatalf("attach: status = %d (body: %s)", rec.Code, rec.Body.String())
	}
}
