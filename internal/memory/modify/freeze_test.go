package modify

import (
	"testing"

	"memdroid/internal/driver/drivertest"
	"memdroid/internal/memory/poller"
	"memdroid/internal/memory/search"
)

func TestFreezeAllRejectsTooManyCandidatesBeforeStarting(t *testing.T) {
	d := drivertest.New()
	candidates := make(map[uintptr][]byte)
	for i := range poller.MaxTasks + 1 {
		candidates[uintptr(i)] = []byte{1, 0, 0, 0}
	}
	s := search.Restore(search.Saved{PID: 1, ValueType: search.TypeInt32, Candidates: candidates})
	f := NewFreezer()
	defer f.UnfreezeAll()
	n, err := f.FreezeAllCandidates(d, s)
	if err == nil || n != 0 || len(f.List()) != 0 {
		t.Fatalf("count=%d err=%v tasks=%v", n, err, f.List())
	}
}
func TestFreezeRejectsOversizedValue(t *testing.T) {
	f := NewFreezer()
	defer f.UnfreezeAll()
	if err := f.Freeze(drivertest.New(), 1, 0x1000, make([]byte, (64<<10)+1)); err == nil {
		t.Fatal("oversized freeze accepted")
	}
}
