package server

import (
	"encoding/json"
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

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSONStatus(w, code, map[string]string{"error": msg})
}

func writeOK(w http.ResponseWriter, extra map[string]any) {
	out := map[string]any{"ok": true}
	for k, v := range extra {
		out[k] = v
	}
	writeJSON(w, out)
}

// hexAddr marshals a memory address as a "0x..." JSON string. Addresses appear
// in nearly every response; a dedicated type keeps the formatting in one place
// and out of the handlers.
type hexAddr uintptr

func (a hexAddr) MarshalJSON() ([]byte, error) {
	return []byte(`"` + a.String() + `"`), nil
}

func (a hexAddr) String() string {
	return "0x" + strconv.FormatUint(uint64(a), 16)
}

// hexAddrs converts a list of addresses for JSON output.
func hexAddrs(addrs []uintptr) []hexAddr {
	out := make([]hexAddr, len(addrs))
	for i, a := range addrs {
		out[i] = hexAddr(a)
	}
	return out
}

// serverError writes err as a 500 with op for context.
func serverError(w http.ResponseWriter, op string, err error) {
	writeError(w, http.StatusInternalServerError, op+": "+err.Error())
}
