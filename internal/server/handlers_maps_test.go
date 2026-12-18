package server

import (
	"net/http"
	"testing"
)

func TestMapsList(t *testing.T) {
	e := newEnv(t, Config{})
	e.attach()

	got := e.arr(http.MethodGet, "/api/maps", "", http.StatusOK)
	if len(got) != 1 {
		t.Fatalf("maps = %d, want 1", len(got))
	}
	m := object(t, got[0])
	if start := str(t, m, "start"); start != "0x1000" {
		t.Errorf("start = %q, want %q", start, "0x1000")
	}
	if end := str(t, m, "end"); end != "0x1400" {
		t.Errorf("end = %q, want %q", end, "0x1400")
	}
	if size := num(t, m, "size"); size != heapSize {
		t.Errorf("size = %v, want %d", size, heapSize)
	}
	if name := str(t, m, "name"); name != "[heap]" {
		t.Errorf("name = %q, want %q", name, "[heap]")
	}
}
