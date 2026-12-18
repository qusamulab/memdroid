package app

import (
	"bytes"
	"testing"
)

// --- snapshots ---

func TestStateSnapshotRoundTrip(t *testing.T) {
	s, _ := newTestState()
	if _, err := s.SnapshotFor(Target{}, 0x1000); err == nil {
		t.Fatal("accepted an empty target")
	}
	if err := s.SetSnapshotFor(Target{}, 0x1000, nil); err == nil {
		t.Fatal("stored a snapshot without a target")
	}
	mustAttach(t, s, 1, "app")
	target := mustCapture(t, s)
	if got, err := s.SnapshotFor(target, 0x1000); err != nil || got != nil {
		t.Fatalf("unknown snapshot = %v, %v", got, err)
	}
	src := []byte{1, 2, 3, 4}
	if err := s.SetSnapshotFor(target, 0x1000, src); err != nil {
		t.Fatal(err)
	}
	src[0] = 0xff
	if got, err := s.SnapshotFor(target, 0x1000); err != nil || !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("snapshot after modifying source = %v, %v", got, err)
	}
}

func TestSnapshotStoreOverwriteReplaces(t *testing.T) {
	st := newSnapshotStore(1024)

	st.set(0x10, []byte{1, 2, 3, 4, 5, 6})
	st.set(0x10, []byte{9, 9})

	got := st.get(0x10)
	if len(got) != 2 || got[0] != 9 {
		t.Errorf("get(0x10) = %v, want [9 9]", got)
	}
	if len(st.data) != 1 {
		t.Errorf("data has %d entries, want 1", len(st.data))
	}
	if len(st.order) != 1 {
		t.Errorf("order has %d entries, want 1 (overwrite must not accumulate)", len(st.order))
	}
	if st.bytes != 2 {
		t.Errorf("bytes = %d, want 2 (the old size must be subtracted)", st.bytes)
	}
}

func TestSnapshotStoreEvictsOldestOverCap(t *testing.T) {
	// Small cap so the test stays cheap; production uses maxSnapshotBytes.
	st := newSnapshotStore(10)

	st.set(0x1, make([]byte, 6))
	st.set(0x2, make([]byte, 6)) // 12 > 10 -> evict 0x1

	if got := st.get(0x1); got != nil {
		t.Errorf("get(0x1) = %v, want nil (evicted)", got)
	}
	if got := st.get(0x2); len(got) != 6 {
		t.Errorf("get(0x2) has %d bytes, want 6", len(got))
	}
	if st.bytes != 6 {
		t.Errorf("bytes = %d, want 6", st.bytes)
	}

	// Insertion order is what decides eviction: 0x2 is now the oldest.
	st.set(0x3, make([]byte, 6))
	if got := st.get(0x2); got != nil {
		t.Errorf("get(0x2) = %v, want nil (evicted)", got)
	}
	if got := st.get(0x3); len(got) != 6 {
		t.Errorf("get(0x3) has %d bytes, want 6", len(got))
	}
}

func TestSnapshotStoreKeepsSingleOversizedEntry(t *testing.T) {
	st := newSnapshotStore(4)

	st.set(0x1, make([]byte, 100))

	if got := st.get(0x1); len(got) != 100 {
		t.Errorf("get(0x1) has %d bytes, want 100 — the only entry must survive", len(got))
	}
}

func TestSnapshotStoreReinsertRefreshesAge(t *testing.T) {
	st := newSnapshotStore(10)

	st.set(0x1, make([]byte, 4))
	st.set(0x2, make([]byte, 4))
	st.set(0x1, make([]byte, 4)) // 0x1 becomes the newest
	st.set(0x3, make([]byte, 4)) // 12 > 10 -> evict the oldest, which is 0x2

	if got := st.get(0x2); got != nil {
		t.Errorf("get(0x2) = %v, want nil (oldest after 0x1 was refreshed)", got)
	}
	if st.get(0x1) == nil || st.get(0x3) == nil {
		t.Error("0x1 and 0x3 must both be retained")
	}
}

func TestSnapshotStoreEmptyValue(t *testing.T) {
	st := newSnapshotStore(10)
	st.set(0x1, nil)
	if got := st.get(0x1); len(got) != 0 {
		t.Errorf("get(0x1) = %v, want empty", got)
	}
	if st.bytes != 0 {
		t.Errorf("bytes = %d, want 0", st.bytes)
	}
}
