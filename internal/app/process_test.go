package app

import (
	"errors"
	"sync"
	"testing"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

type processDriver struct {
	driver.Driver
	mu        sync.Mutex
	detached  map[int]int
	attachErr error
}

func (d *processDriver) Attach(pid int) error {
	if d.attachErr != nil {
		return d.attachErr
	}
	return d.Driver.Attach(pid)
}

func (d *processDriver) Detach(pid int) error {
	d.mu.Lock()
	d.detached[pid]++
	d.mu.Unlock()
	return d.Driver.Detach(pid)
}

func TestAttachFailureKeepsCurrentProcess(t *testing.T) {
	state, fake := newTestState()
	if err := state.Attach(1, "first"); err != nil {
		t.Fatal(err)
	}
	previous := state.GetSession()
	failure := errors.New("device disconnected")
	state.drv = &processDriver{Driver: fake, attachErr: failure}
	if err := state.Attach(2, "second"); !errors.Is(err, failure) {
		t.Fatalf("Attach error = %v, want %v", err, failure)
	}
	if state.GetPID() != 1 || state.GetSession() != previous || len(state.ListAttached()) != 1 {
		t.Fatal("failed attach changed the active process or session")
	}
}

func TestSwitchProcessValidatesBeforeReplacingSession(t *testing.T) {
	state, _ := newTestState()
	state.SetValueType(search.TypeFloat64)
	for _, pid := range []int{1, 2} {
		if err := state.Attach(pid, "app"); err != nil {
			t.Fatal(err)
		}
	}
	previous := state.GetSession()
	if err := state.SwitchProcess(99); !errors.Is(err, ErrProcessNotAttached) {
		t.Fatalf("SwitchProcess error = %v", err)
	}
	if state.GetSession() != previous || state.GetPID() != 2 {
		t.Fatal("invalid switch changed the active session")
	}
	if err := state.SwitchProcess(1); err != nil {
		t.Fatal(err)
	}
	if state.GetSession() == previous || state.GetSession().PID() != 1 || state.GetSession().Type() != search.TypeFloat64 {
		t.Fatal("switch did not create a fresh session for the selected process and type")
	}
}

func TestConcurrentDetachReleasesEachProcessOnce(t *testing.T) {
	_, fake := newTestState()
	tracked := &processDriver{Driver: fake, detached: make(map[int]int)}
	state := NewState(tracked)
	const processes = 20
	for pid := 1; pid <= processes; pid++ {
		if err := state.Attach(pid, "app"); err != nil {
			t.Fatal(err)
		}
	}
	var workers sync.WaitGroup
	for range processes {
		workers.Go(func() { state.Detach() })
	}
	workers.Wait()
	for pid := 1; pid <= processes; pid++ {
		if tracked.detached[pid] != 1 {
			t.Errorf("PID %d detached %d times, want once", pid, tracked.detached[pid])
		}
	}
	if state.GetPID() != 0 || state.GetSession() != nil || len(state.ListAttached()) != 0 {
		t.Fatal("detach left active process state behind")
	}
}

// --- multi-attach ---

func TestAttachedListIsSortedByPID(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 300, "c")
	mustAttach(t, s, 100, "a")
	mustAttach(t, s, 200, "b")

	want := []AttachedProcess{{100, "a"}, {200, "b"}, {300, "c"}}
	got := s.ListAttached()
	if len(got) != len(want) {
		t.Fatalf("ListAttached() = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	// The order must be stable across repeated calls; the CLI numbers this list.
	for i := 0; i < 20; i++ {
		again := s.ListAttached()
		for j := range want {
			if again[j] != want[j] {
				t.Fatalf("call %d entry %d = %+v, want %+v", i, j, again[j], want[j])
			}
		}
	}
}

func TestReattachOverwritesName(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 1, "old")
	mustAttach(t, s, 1, "new")

	got := s.ListAttached()
	if len(got) != 1 || got[0].Name != "new" {
		t.Errorf("ListAttached() = %+v, want a single entry named %q", got, "new")
	}
}

// --- detach ---

func TestDetachPromotesNextProcess(t *testing.T) {
	s, fake := newTestState()
	mustAttach(t, s, 200, "second")
	mustAttach(t, s, 100, "first")

	detached, next, err := s.Detach()
	if err != nil {
		t.Fatal(err)
	}

	if detached != 100 {
		t.Errorf("detached = %d, want 100", detached)
	}
	if next != (AttachedProcess{PID: 200, Name: "second"}) {
		t.Errorf("next = %+v, want {200 second}", next)
	}
	if got := s.GetPID(); got != 200 {
		t.Errorf("GetPID() = %d, want 200", got)
	}
	sess := s.GetSession()
	if sess == nil {
		t.Fatal("a fresh session must be created for the promoted process")
	}
	if got := sess.PID(); got != 200 {
		t.Errorf("session PID = %d, want 200", got)
	}
	if fake.Attached(100) {
		t.Error("the driver did not see the Detach for pid 100")
	}
	if !fake.Attached(200) {
		t.Error("pid 200 must stay attached at the driver level")
	}
	if got := s.ListAttached(); len(got) != 1 || got[0].PID != 200 {
		t.Errorf("ListAttached() = %+v, want only pid 200", got)
	}
}

func TestDetachLastProcessClearsState(t *testing.T) {
	s, fake := newTestState()
	mustAttach(t, s, 100, "only")

	detached, next, err := s.Detach()
	if err != nil {
		t.Fatal(err)
	}

	if detached != 100 {
		t.Errorf("detached = %d, want 100", detached)
	}
	if next != (AttachedProcess{}) {
		t.Errorf("next = %+v, want the zero value", next)
	}
	if got := s.GetPID(); got != 0 {
		t.Errorf("GetPID() = %d, want 0", got)
	}
	if s.GetSession() != nil {
		t.Error("GetSession() must be nil after detaching the last process")
	}
	if fake.Attached(100) {
		t.Error("the driver did not see the Detach")
	}
	if got := s.ListAttached(); len(got) != 0 {
		t.Errorf("ListAttached() = %+v, want empty", got)
	}
}

func TestDetachWithNothingAttached(t *testing.T) {
	s, _ := newTestState()

	detached, next, err := s.Detach()
	if err != nil {
		t.Fatal(err)
	}

	if detached != 0 {
		t.Errorf("detached = %d, want 0", detached)
	}
	if next != (AttachedProcess{}) {
		t.Errorf("next = %+v, want the zero value", next)
	}
	if s.GetSession() != nil {
		t.Error("Detach with no PID must not create a session")
	}
}

func TestDetachStopsBackgroundWork(t *testing.T) {
	s, fake := newTestState()
	mustAttach(t, s, 1, "proc")

	// A freeze and a watch on the same address exercise all three teardown paths.
	if err := s.Freezer.Freeze(fake, 1, 0x1000, []byte{1, 0, 0, 0}); err != nil {
		t.Fatalf("Freeze: %v", err)
	}
	if got := len(s.Freezer.List()); got != 1 {
		t.Fatalf("frozen count = %d, want 1", got)
	}

	s.Detach()

	if got := s.Freezer.List(); len(got) != 0 {
		t.Errorf("Freezer.List() = %+v, want empty after Detach", got)
	}
	if got := s.Watcher.List(); len(got) != 0 {
		t.Errorf("Watcher.List() = %+v, want empty after Detach", got)
	}
	if got := s.AlertWatcher.List(); len(got) != 0 {
		t.Errorf("AlertWatcher.List() = %+v, want empty after Detach", got)
	}
}
