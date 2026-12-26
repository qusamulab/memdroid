package server

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"memdroid/internal/memory/search"
)

// The helpers below return a 400 apiError for invalid input, so handlers can
// pass their errors straight through.

// decodeJSON decodes the request body into a value of type T.
func decodeJSON[T any](r *http.Request) (T, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return v, badRequestf("invalid JSON body: %w", err)
	}
	return v, nil
}

// decodeOptionalJSON is decodeJSON, but an empty body yields the zero value.
func decodeOptionalJSON[T any](r *http.Request) (T, error) {
	v, err := decodeJSON[T](r)
	if errors.Is(err, io.EOF) {
		return v, nil
	}
	return v, err
}

// parseAddr parses an address in any base strconv recognises by prefix.
func parseAddr(s string) (uintptr, error) {
	if s == "" {
		return 0, badRequestf("addr required")
	}
	addr, err := strconv.ParseUint(s, 0, 64)
	if err != nil {
		return 0, badRequestf("invalid addr: %w", err)
	}
	return uintptr(addr), nil
}

// parseValue parses a typed value string.
func parseValue(s string, vt search.ValueType) ([]byte, error) {
	val, err := search.ParseValue(s, vt)
	if err != nil {
		return nil, badRequestf("invalid value: %w", err)
	}
	return val, nil
}

// checkSize validates a byte count against an inclusive upper bound.
func checkSize(size, maxSize int) error {
	if size <= 0 || size > maxSize {
		return badRequestf("size must be 1-%d", maxSize)
	}
	return nil
}

// parseInterval converts a millisecond count, using fallback when it is zero.
func parseInterval(ms int, fallback time.Duration) (time.Duration, error) {
	if ms == 0 {
		return fallback, nil
	}
	if ms < 0 || int64(ms) > math.MaxInt64/int64(time.Millisecond) {
		return 0, badRequestf("interval_ms must be positive")
	}
	return time.Duration(ms) * time.Millisecond, nil
}

// queryInt parses a query parameter as an int, returning def if absent/invalid
// or below minValue.
func queryInt(r *http.Request, key string, def, minValue int) int {
	if v, err := strconv.Atoi(r.URL.Query().Get(key)); err == nil && v >= minValue {
		return v
	}
	return def
}

// decodeAddr reads the {addr} body shared by the remove endpoints.
func decodeAddr(r *http.Request) (uintptr, error) {
	req, err := decodeJSON[struct {
		Addr string `json:"addr"`
	}](r)
	if err != nil {
		return 0, err
	}
	return parseAddr(req.Addr)
}

// decodeAddrString reads an {addr, value} body without interpreting the value.
func decodeAddrString(r *http.Request) (uintptr, string, error) {
	req, err := decodeJSON[struct {
		Addr  string `json:"addr"`
		Value string `json:"value"`
	}](r)
	if err != nil {
		return 0, "", err
	}
	addr, err := parseAddr(req.Addr)
	return addr, req.Value, err
}

// decodeAddrValue reads an {addr, value} body with a typed value.
func decodeAddrValue(r *http.Request, vt search.ValueType) (uintptr, []byte, error) {
	addr, value, err := decodeAddrString(r)
	if err != nil {
		return 0, nil, err
	}
	val, err := parseValue(value, vt)
	return addr, val, err
}

// removeByAddr is the endpoint for stopping one watch, alert or freeze.
func removeByAddr(remove func(uintptr) error) endpoint {
	return func(r *http.Request) (any, error) {
		addr, err := decodeAddr(r)
		if err != nil {
			return nil, err
		}
		if err := remove(addr); err != nil {
			return nil, badRequest(err)
		}
		return success(nil), nil
	}
}

// listAddrs is the endpoint for listing active watches, alerts or freezes.
func listAddrs(list func() []uintptr) endpoint {
	return func(*http.Request) (any, error) {
		return hexAddrs(list()), nil
	}
}
