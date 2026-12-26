package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"memdroid/internal/app"
	"memdroid/internal/driver/drivertest"
)

func TestOnlyRejectsWrongMethod(t *testing.T) {
	e := newEnv(t, Config{})

	tests := []struct {
		name      string
		method    string
		path      string
		wantAllow string
	}{
		{"POST to GET-only route", http.MethodPost, "/api/status", "GET, HEAD"},
		{"DELETE to GET-only route", http.MethodDelete, "/api/search/candidates", "GET, HEAD"},
		{"GET to POST-only route", http.MethodGet, "/api/search/reset", http.MethodPost},
		{"PUT to POST-only route", http.MethodPut, "/api/bookmark/add", http.MethodPost},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := e.rec(tc.method, tc.path, "")
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want 405 (body: %s)", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Allow"); got != tc.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tc.wantAllow)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["error"] != "method not allowed" {
				t.Errorf("error = %q, want %q", body["error"], "method not allowed")
			}
		})
	}
}

func TestOnlyAllowsCorrectMethod(t *testing.T) {
	e := newEnv(t, Config{})

	if rec := e.rec(http.MethodGet, "/api/status", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /api/status: status = %d, want 200", rec.Code)
	}
	// GET handlers also serve HEAD.
	if rec := e.rec(http.MethodHead, "/api/status", ""); rec.Code != http.StatusOK {
		t.Errorf("HEAD /api/status: status = %d, want 200", rec.Code)
	}
	// HEAD must not be silently accepted by POST-only routes.
	if rec := e.rec(http.MethodHead, "/api/search/reset", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("HEAD /api/search/reset: status = %d, want 405", rec.Code)
	}
	if rec := e.rec(http.MethodPost, "/api/search/reset", ""); rec.Code != http.StatusOK {
		t.Errorf("POST /api/search/reset: status = %d, want 200", rec.Code)
	}
}

func TestRoutesAreUniqueAndWellFormed(t *testing.T) {
	h := &handler{state: app.NewState(drivertest.New())}
	seen := make(map[string]bool)
	for _, rt := range h.routes() {
		if !strings.HasPrefix(rt.path, "/api/") {
			t.Errorf("route %q: want an /api/ prefix", rt.path)
		}
		if rt.method != http.MethodGet && rt.method != http.MethodPost {
			t.Errorf("route %q: unexpected method %q", rt.path, rt.method)
		}
		if rt.handler == nil {
			t.Errorf("route %q: nil handler", rt.path)
		}
		if seen[rt.path] {
			t.Errorf("route %q registered twice", rt.path)
		}
		seen[rt.path] = true
	}
}
