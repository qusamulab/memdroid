package app

import (
	"encoding/binary"
	"sync"
	"testing"

	"memdroid/internal/driver/drivertest"
	"memdroid/internal/memory/search"
)

func newTestState() (*State, *drivertest.Fake) {
	data := make([]byte, 64)
	fake := drivertest.New(drivertest.Region{Start: 0x1000, Name: "[heap]", Data: data})
	return NewState(fake), fake
}

func TestNewStateDefaults(t *testing.T) {
	s, _ := newTestState()
	if _, err := s.GetDriver().Peek(1, 0x1000, 4); err == nil {
		t.Fatal("unattached driver allowed memory access")
	}
	if got := s.GetPID(); got != 0 {
		t.Errorf("GetPID() = %d, want 0", got)
	}
	if got := s.GetValueType(); got != search.TypeInt32 {
		t.Errorf("GetValueType() = %v, want int32", got)
	}
	if s.GetSession() != nil {
		t.Error("GetSession() should be nil before any search")
	}
	if s.GetBookmarks() == nil {
		t.Error("GetBookmarks() must not be nil")
	}
	if s.Freezer == nil || s.UndoStack == nil || s.Watcher == nil || s.AlertWatcher == nil {
		t.Error("NewState must initialise every subsystem")
	}
	if got := s.ListAttached(); len(got) != 0 {
		t.Errorf("ListAttached() = %+v, want empty", got)
	}
}

func mustAttach(t *testing.T, s *State, pid int, name string) {
	t.Helper()
	if err := s.Attach(pid, name); err != nil {
		t.Fatal(err)
	}
}

func mustCapture(t *testing.T, s *State) Target {
	t.Helper()
	target, err := s.Capture()
	if err != nil {
		t.Fatal(err)
	}
	return target
}

// seedSession replaces the active session as if a scan had found saved's
// candidates.
func seedSession(s *State, saved search.Saved) *search.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved.PID, saved.Identity = s.pid, s.attached[s.pid].identity
	s.session = search.Restore(saved)
	s.session.SetDriver(s.target)
	return s.session
}

// --- concurrency ---

// TestStateConcurrentAccess exercises every mutating and reading path from many
// goroutines so `go test -race` catches a dropped lock.
func TestStateConcurrentAccess(t *testing.T) {
	s, _ := newTestState()

	const workers = 8
	const iterations = 200

	types := []search.ValueType{search.TypeInt32, search.TypeInt64, search.TypeFloat32, search.TypeUint64}

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			buf := make([]byte, 8)
			for i := 0; i < iterations; i++ {
				pid := w*1000 + i%7 + 1

				if err := s.Attach(pid, "proc"); err != nil {
					t.Error(err)
					return
				}
				_ = s.GetPID()
				_ = s.ListAttached()
				s.SetValueType(types[i%len(types)])
				_ = s.Status()
				_ = s.GetValueType()
				// Another worker may change the active target between these calls.
				if target, err := s.Capture(); err == nil {
					binary.LittleEndian.PutUint64(buf, uint64(i))
					_ = s.SetSnapshotFor(target, uintptr(w), buf)
					_, _ = s.SnapshotFor(target, uintptr(w))
				}
				if i%3 == 0 {
					_, _, _ = s.Detach()
				}

				s.GetBookmarks().Add(uintptr(i), "b", search.TypeInt32)
				_ = s.GetBookmarks().Len()

				_ = s.GetDriver()
			}
		}(w)
	}
	wg.Wait()

	if got := s.GetBookmarks().Len(); got != workers*iterations {
		t.Errorf("bookmark count = %d, want %d", got, workers*iterations)
	}
}

func TestStateConcurrentDetach(t *testing.T) {
	s, _ := newTestState()
	for pid := 1; pid <= 50; pid++ {
		mustAttach(t, s, pid, "proc")
	}

	// Concurrent frontends can keep requesting detaches until all processes
	// are released. Lifecycle operations serialize while status reads remain
	// available; the drain must finish without races.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500 && s.GetPID() != 0; j++ {
				s.Detach()
				_ = s.ListAttached()
			}
		}()
	}
	wg.Wait()

	if got := s.ListAttached(); len(got) != 0 {
		t.Errorf("ListAttached() = %+v, want empty after detaching everything", got)
	}
	if got := s.GetPID(); got != 0 {
		t.Errorf("GetPID() = %d, want 0", got)
	}
}

// Guard against the bookmark accessor handing out something other than the
// state's own list.
func TestGetBookmarksReturnsSharedList(t *testing.T) {
	s, _ := newTestState()
	s.GetBookmarks().Add(0x1000, "hp", search.TypeInt32)

	if got := s.GetBookmarks().Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}
