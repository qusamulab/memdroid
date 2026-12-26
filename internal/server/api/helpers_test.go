package api

import "testing"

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

func assertCandidate(t *testing.T, item any, wantAddr, wantValue string) {
	t.Helper()
	m := object(t, item)
	if addr := str(t, m, "addr"); addr != wantAddr {
		t.Errorf("candidate addr = %q, want %q", addr, wantAddr)
	}
	if v := str(t, m, "value"); v != wantValue {
		t.Errorf("candidate %s value = %q, want %q", wantAddr, v, wantValue)
	}
}
