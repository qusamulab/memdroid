package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"memdroid/internal/memory/search"
)

// decodeJSON decodes the request body into a value of type T. On failure it
// writes a 400 response and returns ok=false; callers must return immediately.
func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	return decodeBody[T](w, r, false)
}

func decodeBody[T any](w http.ResponseWriter, r *http.Request, optional bool) (T, bool) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	if err == nil || (optional && errors.Is(err, io.EOF)) {
		return v, true
	}
	writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
	return v, false
}

func parseHexAddr(s string) (uintptr, error) {
	v, err := strconv.ParseUint(s, 0, 64)
	return uintptr(v), err
}

// requireAddr parses a hex address, writing a 400 on failure.
func requireAddr(w http.ResponseWriter, s string) (uintptr, bool) {
	if s == "" {
		writeError(w, http.StatusBadRequest, "addr required")
		return 0, false
	}
	addr, err := parseHexAddr(s)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid addr: "+err.Error())
		return 0, false
	}
	return addr, true
}

// requireValue parses a typed value string, writing a 400 on failure.
func requireValue(w http.ResponseWriter, s string, vt search.ValueType) ([]byte, bool) {
	val, err := search.ParseValue(s, vt)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid value: %v", err))
		return nil, false
	}
	return val, true
}

// requireSize validates a byte count against an inclusive upper bound.
func requireSize(w http.ResponseWriter, size, maxSize int) bool {
	if size <= 0 || size > maxSize {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("size must be 1-%d", maxSize))
		return false
	}
	return true
}

// requireDuration parses a positive millisecond count into a Duration.
func requireDuration(w http.ResponseWriter, ms int, fallback time.Duration) (time.Duration, bool) {
	if ms == 0 {
		return fallback, true
	}
	if ms < 0 || int64(ms) > int64((1<<63-1)/time.Millisecond) {
		writeError(w, http.StatusBadRequest, "interval_ms must be positive")
		return 0, false
	}
	return time.Duration(ms) * time.Millisecond, true
}

// queryInt parses a query parameter as an int, returning def if absent/invalid
// or below minValue.
func queryInt(r *http.Request, key string, def, minValue int) int {
	if s := r.URL.Query().Get(key); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v >= minValue {
			return v
		}
	}
	return def
}

// removeAddress handles the shared {addr} request and errors for stopping
// an individual watch, alert or freeze.
func removeAddress(w http.ResponseWriter, r *http.Request, remove func(uintptr) error) {
	req, ok := decodeJSON[struct {
		Addr string `json:"addr"`
	}](w, r)
	if !ok {
		return
	}
	addr, ok := requireAddr(w, req.Addr)
	if !ok {
		return
	}
	if err := remove(addr); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, nil)
}

type addressValueRequest struct {
	Addr  string `json:"addr"`
	Value string `json:"value"`
}

func decodeAddressValue(w http.ResponseWriter, r *http.Request, vt search.ValueType) (uintptr, []byte, bool) {
	req, ok := decodeJSON[addressValueRequest](w, r)
	if !ok {
		return 0, nil, false
	}
	addr, ok := requireAddr(w, req.Addr)
	if !ok {
		return 0, nil, false
	}
	val, ok := requireValue(w, req.Value, vt)
	return addr, val, ok
}
