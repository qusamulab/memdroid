package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testToken = "s3cr3t-token"

func TestSecureRejectsMissingCredentials(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})

	for _, path := range []string{"/api/status", "/api/search/candidates", "/ws/watch"} {
		t.Run(path, func(t *testing.T) {
			rec := e.rec(http.MethodGet, path, "")
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 (body: %s)", rec.Code, rec.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["error"] != "unauthorized" {
				t.Errorf("error = %q, want %q", body["error"], "unauthorized")
			}
		})
	}
}

func TestSecureRejectsWrongCredentials(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})

	tests := []struct {
		name string
		mod  func(*http.Request)
	}{
		{"wrong query token", func(r *http.Request) { r.URL.RawQuery = "token=nope" }},
		{"wrong cookie", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "mdtoken", Value: "nope"}) }},
		{"wrong bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }},
		{"token as prefix", func(r *http.Request) { r.URL.RawQuery = "token=" + testToken + "x" }},
		{"empty bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer ") }},
		{"non-bearer scheme", func(r *http.Request) { r.Header.Set("Authorization", "Basic "+testToken) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
			tc.mod(req)
			rec := httptest.NewRecorder()
			e.mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 (body: %s)", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestSecureAcceptsEveryCredentialForm(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})

	tests := []struct {
		name string
		mod  func(*http.Request)
	}{
		{"query parameter", func(r *http.Request) { r.URL.RawQuery = "token=" + testToken }},
		{"cookie", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "mdtoken", Value: testToken}) }},
		{"bearer header", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+testToken) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
			tc.mod(req)
			rec := httptest.NewRecorder()
			e.mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
			}
		})
	}
}

// TestSecureSetsCookieFromQuery covers the hand-off that lets the browser UI
// keep working after the first ?token= navigation.
func TestSecureSetsCookieFromQuery(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})

	rec := e.rec(http.MethodGet, "/api/status?token="+testToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var found *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "mdtoken" {
			found = c
		}
	}
	if found == nil {
		t.Error("no mdtoken cookie set")
		return
	}
	if found.Value != testToken {
		t.Errorf("cookie value = %q, want %q", found.Value, testToken)
	}
	if !found.HttpOnly {
		t.Error("cookie is not HttpOnly")
	}
	if found.Path != "/" {
		t.Errorf("cookie path = %q, want %q", found.Path, "/")
	}
	if found.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie SameSite = %v, want Strict", found.SameSite)
	}
}

// TestSecureLeavesStaticUnprotected pins the deliberate carve-out: only /api/
// and /ws/ need a credential, so the UI shell can load and then present one.
func TestSecureLeavesStaticUnprotected(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})

	t.Run("/", func(t *testing.T) {
		rec := e.rec(http.MethodGet, "/", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if rec.Body.Len() == 0 {
			t.Error("empty body")
		}
	})

	// http.FileServer canonicalises /index.html to / with a 301. What matters
	// here is that it is served rather than challenged for a token.
	t.Run("/index.html", func(t *testing.T) {
		rec := e.rec(http.MethodGet, "/index.html", "")
		if rec.Code != http.StatusMovedPermanently {
			t.Fatalf("status = %d, want 301 (FileServer redirect to /)", rec.Code)
		}
	})
	// A path that merely looks like the API prefix is still static.
	if rec := e.rec(http.MethodGet, "/apiary", ""); rec.Code == http.StatusUnauthorized {
		t.Error("/apiary was treated as protected")
	}
}

func TestSecureDisabledWithoutToken(t *testing.T) {
	e := newEnv(t, Config{})

	for _, path := range []string{"/", "/api/status", "/api/search/candidates"} {
		if rec := e.rec(http.MethodGet, path, ""); rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200 (body: %s)", path, rec.Code, rec.Body.String())
		}
	}
}

// TestSecureCapsBodySize covers the MaxBytesReader wrapper.
func TestSecureCapsBodySize(t *testing.T) {
	e := newEnv(t, Config{})
	e.attach()

	huge := `{"value":"` + strings.Repeat("1", maxBodyBytes+16) + `"}`
	rec := e.rec(http.MethodPost, "/api/search/value", huge)
	if rec.Code == http.StatusOK {
		t.Fatalf("oversized body accepted (body: %s)", rec.Body.String())
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
}

// TestWebSocketAuth needs a real listener: x/net/websocket hijacks the
// connection, which an httptest.ResponseRecorder cannot do.
func TestWebSocketAuth(t *testing.T) {
	e := newEnv(t, Config{Token: testToken})
	ts := httptest.NewServer(e.mux)
	t.Cleanup(ts.Close)

	get := func(t *testing.T, url string) int {
		t.Helper()
		resp, err := ts.Client().Get(url)
		if err != nil {
			t.Fatalf("GET %s: %v", url, err)
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}

	if code := get(t, ts.URL+"/ws/watch"); code != http.StatusUnauthorized {
		t.Errorf("unauthenticated /ws/watch: status = %d, want 401", code)
	}
	// With a valid token the request reaches the WebSocket handler, which
	// rejects the (non-handshake) request itself — the point is that it is no
	// longer a 401.
	if code := get(t, ts.URL+"/ws/watch?token="+testToken); code == http.StatusUnauthorized {
		t.Error("authenticated /ws/watch: still 401")
	}
}

func TestWebSocketOriginCheck(t *testing.T) {
	e := newEnv(t, Config{})
	ts := httptest.NewServer(e.mux)
	t.Cleanup(ts.Close)

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/ws/watch", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://evil.example.com")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /ws/watch: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if !strings.Contains(body["error"], "cross-origin") {
		t.Errorf("error = %q, want it to mention cross-origin", body["error"])
	}
}

func TestSameOrigin(t *testing.T) {
	tests := []struct {
		name       string
		origin     string
		listenAddr string
		host       string
		want       bool
	}{
		{"identical host", "http://example.com:9000", "0.0.0.0:9000", "example.com:9000", true},
		{"identical loopback host", "http://127.0.0.1:8080", "127.0.0.1:8080", "127.0.0.1:8080", true},
		{"localhost alias of listen port", "http://localhost:8080", "0.0.0.0:8080", "192.168.1.5:8080", true},
		{"127.0.0.1 alias of listen port", "http://127.0.0.1:8080", "0.0.0.0:8080", "192.168.1.5:8080", true},
		{"ipv6 loopback alias of listen port", "http://[::1]:8080", ":8080", "192.168.1.5:8080", true},
		{"foreign origin", "http://evil.example.com", ":8080", "127.0.0.1:8080", false},
		{"right host wrong port", "http://127.0.0.1:9999", ":8080", "127.0.0.1:8080", false},
		{"https scheme same host", "https://127.0.0.1:8080", ":8080", "127.0.0.1:8080", true},
		{"unparseable origin", "://nope", ":8080", "127.0.0.1:8080", false},
		{"listen addr without port", "http://localhost:8080", "not-an-addr", "127.0.0.1:8080", false},
		{"empty origin host", "", ":8080", "127.0.0.1:8080", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sameOrigin(tc.origin, tc.listenAddr, tc.host); got != tc.want {
				t.Errorf("sameOrigin(%q, %q, %q) = %v, want %v", tc.origin, tc.listenAddr, tc.host, got, tc.want)
			}
		})
	}
}
