package api

import (
	"encoding/json"
	"maps"
	"net/http"
	"strconv"
)

func writeJSONStatus(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

// WriteError sends the {"error": msg} body used for every failed request.
func WriteError(w http.ResponseWriter, code int, msg string) {
	writeJSONStatus(w, code, map[string]string{"error": msg})
}

// fields is a JSON object built by a handler.
type fields map[string]any

// success is the result of an operation: {"ok": true} plus any extra fields.
func success(extra fields) fields {
	out := fields{"ok": true}
	maps.Copy(out, extra)
	return out
}

// hexAddr marshals a memory address as a "0x..." JSON string. Addresses appear
// in nearly every response; a dedicated type keeps the formatting in one place
// and out of the handlers.
type hexAddr uintptr

func (a hexAddr) MarshalJSON() ([]byte, error) {
	return []byte(`"` + a.String() + `"`), nil
}

func (a hexAddr) String() string { return FormatAddr(uintptr(a)) }

// FormatAddr renders an address the way the whole API spells it.
func FormatAddr(a uintptr) string {
	return "0x" + strconv.FormatUint(uint64(a), 16)
}

// hexAddrs converts a list of addresses for JSON output.
func hexAddrs(addrs []uintptr) []hexAddr {
	return convert(addrs, func(a uintptr) hexAddr { return hexAddr(a) })
}

// convert maps in to its wire form. The result is never nil, so an empty list
// is encoded as [] rather than null.
func convert[In, Out any](in []In, fn func(In) Out) []Out {
	out := make([]Out, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}
