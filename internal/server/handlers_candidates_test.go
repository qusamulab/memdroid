package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestSearchCandidatesWithoutSession(t *testing.T) {
	e := newEnv(t, Config{})

	got := e.obj(http.MethodGet, "/api/search/candidates", "", http.StatusOK)
	if total := num(t, got, "total"); total != 0 {
		t.Errorf("total = %v, want 0", total)
	}
	if ps := num(t, got, "page_size"); ps != defaultPageSize {
		t.Errorf("page_size = %v, want %d", ps, defaultPageSize)
	}
	if items := slice(t, got, "items"); len(items) != 0 {
		t.Errorf("items = %v, want empty", items)
	}
}

func TestSearchTypes(t *testing.T) {
	e := newEnv(t, Config{})

	got := e.obj(http.MethodGet, "/api/search/types", "", http.StatusOK)
	if cur := str(t, got, "current"); cur != "int32" {
		t.Errorf("current = %q, want %q", cur, "int32")
	}
	types := slice(t, got, "types")
	want := []string{"int32", "int64", "float32", "float64", "uint32", "uint64", "bytes"}
	if len(types) != len(want) {
		t.Fatalf("types = %v, want %d entries", types, len(want))
	}
	for i, w := range want {
		if types[i] != w {
			t.Errorf("types[%d] = %v, want %q", i, types[i], w)
		}
	}
}

func TestSearchSetType(t *testing.T) {
	e := newEnv(t, Config{})

	got := e.obj(http.MethodPost, "/api/search/type", `{"type":"uint64"}`, http.StatusOK)
	if !boolean(t, got, "ok") {
		t.Error("ok = false")
	}
	if vt := str(t, got, "value_type"); vt != "uint64" {
		t.Errorf("value_type = %q, want %q", vt, "uint64")
	}
	if cur := str(t, e.obj(http.MethodGet, "/api/search/types", "", http.StatusOK), "current"); cur != "uint64" {
		t.Errorf("current = %q, want %q", cur, "uint64")
	}
	if vt := str(t, e.obj(http.MethodGet, "/api/status", "", http.StatusOK), "value_type"); vt != "uint64" {
		t.Errorf("status value_type = %q, want %q", vt, "uint64")
	}
}

func TestSearchSetTypeRejectsBadInput(t *testing.T) {
	e := newEnv(t, Config{})

	tests := []struct {
		name    string
		body    string
		wantSub string
	}{
		{"missing type", `{}`, "type required"},
		{"empty type", `{"type":""}`, "type required"},
		{"unknown type", `{"type":"decimal"}`, `unknown value type "decimal"`},
		{"invalid JSON", `not json`, "invalid JSON body"},
		{"empty body", "", "invalid JSON body"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := e.errMsg(http.MethodPost, "/api/search/type", tc.body, http.StatusBadRequest)
			if !strings.Contains(msg, tc.wantSub) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.wantSub)
			}
		})
	}
}

// TestSetTypeDiscardsCandidates covers the other half of the type/session
// contract: candidates recorded at one width must not survive a type change.
func TestSetTypeDiscardsCandidates(t *testing.T) {
	e := newEnv(t, Config{})
	e.attach()
	e.obj(http.MethodPost, "/api/search/value", `{"value":"1337"}`, http.StatusOK)

	e.obj(http.MethodPost, "/api/search/type", `{"type":"int64"}`, http.StatusOK)

	status := e.obj(http.MethodGet, "/api/status", "", http.StatusOK)
	if vt := str(t, status, "value_type"); vt != "int64" {
		t.Errorf("value_type = %q, want %q", vt, "int64")
	}
	if c := num(t, status, "candidates"); c != 0 {
		t.Errorf("candidates = %v, want 0 after a type change", c)
	}
}
