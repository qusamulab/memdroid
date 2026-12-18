package server

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"memdroid/internal/app"
	"memdroid/internal/driver/drivertest"
)

// --- fake process layout -----------------------------------------------------
//
// A single 1 KiB "[heap]" region at 0x1000 holding a handful of known values at
// 4-byte aligned offsets. Everything else is zero, so the number of matches for
// each probe value below is exact.

const (
	heapBase = uintptr(0x1000)
	heapSize = 1024

	offInt32A = 0x10 // -> 0x1010
	offInt32B = 0x20 // -> 0x1020
	offInt32C = 0x30 // -> 0x1030
	offFloatA = 0x40 // -> 0x1040
	offFloatB = 0x50 // -> 0x1050
	offString = 0x80 // -> 0x1080

	probeInt32   = int32(1337)
	probeFloat32 = float32(2.5)
	probeString  = "MEMDROID"
)

func newHeap() []byte {
	data := make([]byte, heapSize)
	for _, off := range []int{offInt32A, offInt32B, offInt32C} {
		binary.LittleEndian.PutUint32(data[off:], uint32(probeInt32))
	}
	for _, off := range []int{offFloatA, offFloatB} {
		binary.LittleEndian.PutUint32(data[off:], math.Float32bits(probeFloat32))
	}
	copy(data[offString:], probeString)
	return data
}

// --- test harness ------------------------------------------------------------

// env is a fully wired server (real routing, real middleware, embedded static
// files) backed by the in-memory driver.
type env struct {
	t     *testing.T
	fake  *drivertest.Fake
	state *app.State
	srv   *Server
	mux   http.Handler
}

// newEnv builds a server exactly the way cmd does, so tests exercise routes(),
// only() and secure() rather than a hand-rolled mux.
func newEnv(t *testing.T, cfg Config) *env {
	t.Helper()
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	fake := drivertest.New(drivertest.Region{Start: heapBase, Name: "[heap]", Data: newHeap()})
	state := app.NewState(fake)

	srv, err := New(cfg, state, fake)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown() })

	return &env{t: t, fake: fake, state: state, srv: srv, mux: srv.http.Handler}
}

func (e *env) rec(method, path, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

// obj issues a request, asserts the status code and decodes a JSON object.
func (e *env) obj(method, path, body string, wantCode int) map[string]any {
	e.t.Helper()
	rec := e.rec(method, path, body)
	if rec.Code != wantCode {
		e.t.Fatalf("%s %s: status = %d, want %d (body: %s)", method, path, rec.Code, wantCode, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		e.t.Fatalf("%s %s: decode %q: %v", method, path, rec.Body.String(), err)
	}
	return out
}

// arr is obj for endpoints that return a top-level JSON array.
func (e *env) arr(method, path, body string, wantCode int) []any {
	e.t.Helper()
	rec := e.rec(method, path, body)
	if rec.Code != wantCode {
		e.t.Fatalf("%s %s: status = %d, want %d (body: %s)", method, path, rec.Code, wantCode, rec.Body.String())
	}
	var out []any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		e.t.Fatalf("%s %s: decode %q: %v", method, path, rec.Body.String(), err)
	}
	return out
}

// errMsg asserts a failing status and returns the "error" field.
func (e *env) errMsg(method, path, body string, wantCode int) string {
	e.t.Helper()
	return str(e.t, e.obj(method, path, body, wantCode), "error")
}

func (e *env) attach() {
	e.t.Helper()
	e.obj(http.MethodPost, "/api/process/attach", `{"pid":1,"name":"com.example.fake"}`, http.StatusOK)
}

// heapInt32 reads a 4-byte little-endian int from the fake process.
func (e *env) heapInt32(addr uintptr) int32 {
	e.t.Helper()
	b := e.fake.Bytes(addr, 4)
	if len(b) < 4 {
		e.t.Fatalf("read 0x%x: got %d bytes", addr, len(b))
	}
	return int32(binary.LittleEndian.Uint32(b))
}

// --- JSON field accessors ----------------------------------------------------

func num(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("field %q: want number, got %T (%v)", key, m[key], m[key])
	}
	return v
}

func str(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("field %q: want string, got %T (%v)", key, m[key], m[key])
	}
	return v
}

func boolean(t *testing.T, m map[string]any, key string) bool {
	t.Helper()
	v, ok := m[key].(bool)
	if !ok {
		t.Fatalf("field %q: want bool, got %T (%v)", key, m[key], m[key])
	}
	return v
}

func slice(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	v, ok := m[key].([]any)
	if !ok {
		t.Fatalf("field %q: want array, got %T (%v)", key, m[key], m[key])
	}
	return v
}

func object(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("want object, got %T (%v)", v, v)
	}
	return m
}
