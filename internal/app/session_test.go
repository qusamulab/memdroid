package app

import (
	"testing"

	"memdroid/internal/memory/search"
)

// --- value type / session interplay ---

func TestValueTypeWithoutSession(t *testing.T) {
	s, _ := newTestState()

	if got := s.GetValueType(); got != search.TypeInt32 {
		t.Fatalf("default GetValueType() = %v, want int32", got)
	}
	s.SetValueType(search.TypeFloat64)
	if got := s.GetValueType(); got != search.TypeFloat64 {
		t.Errorf("GetValueType() = %v, want float64", got)
	}
}

// Regression: SetValueType must reach the live session. Previously the state
// kept its own copy while the session searched at the old width, so a scan and
// the formatting of its results could disagree about the byte size.
func TestSetValueTypePropagatesIntoLiveSession(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 1, "app")
	sess := s.GetSession()

	if got := sess.Type(); got != search.TypeInt32 {
		t.Fatalf("new session type = %v, want int32", got)
	}

	s.SetValueType(search.TypeInt64)

	if got := sess.Type(); got != search.TypeInt64 {
		t.Errorf("session type = %v, want int64 — SetValueType did not propagate", got)
	}
	if got := s.GetValueType(); got != search.TypeInt64 {
		t.Errorf("GetValueType() = %v, want int64", got)
	}
}

// Regression: changing the type must discard candidates recorded at the old
// byte width.
func TestSetValueTypeDiscardsCandidates(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 1, "app")
	sess := seedSession(s, search.Saved{Candidates: map[uintptr][]byte{0x1000: {1, 0, 0, 0}, 0x1004: {2, 0, 0, 0}}})

	if !sess.HasCandidates() {
		t.Fatal("session should have candidates before the type change")
	}

	s.SetValueType(search.TypeFloat64)

	if sess.HasCandidates() {
		t.Error("candidates recorded at the old width must be discarded on a type change")
	}
	if got := sess.CandidateCount(); got != 0 {
		t.Errorf("CandidateCount() = %d, want 0", got)
	}
}

func TestSetValueTypeToSameTypeKeepsCandidates(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 1, "app")
	sess := seedSession(s, search.Saved{Candidates: map[uintptr][]byte{0x1000: {1, 0, 0, 0}}})

	s.SetValueType(search.TypeInt32) // already int32

	if !sess.HasCandidates() {
		t.Error("a no-op type change must not discard candidates")
	}
}

// Once a session exists it owns the type, so a type set directly on the session
// is what GetValueType reports.
func TestSessionOwnsValueType(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 1, "app")
	sess := s.GetSession()

	sess.SetType(search.TypeUint64)

	if got := s.GetValueType(); got != search.TypeUint64 {
		t.Errorf("GetValueType() = %v, want uint64 (session owns the type)", got)
	}
}

func TestStatusTracksActiveSession(t *testing.T) {
	s, _ := newTestState()
	s.SetValueType(search.TypeUint32)
	if got := s.Status(); got.PID != 0 || got.ValueType != search.TypeUint32 || s.GetSession() != nil {
		t.Fatalf("unexpected detached status: %+v", got)
	}
	mustAttach(t, s, 7, "app")
	seedSession(s, search.Saved{ValueType: search.TypeFloat32, Candidates: map[uintptr][]byte{0x1000: {0, 0, 0, 0}}, Truncated: true})
	want := Status{PID: 7, Summary: search.Summary{ValueType: search.TypeFloat32, Candidates: 1, Truncated: true}}
	if got := s.Status(); got != want {
		t.Fatalf("status = %+v, want %+v", got, want)
	}
	if _, _, err := s.Detach(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status(); got != (Status{Summary: search.Summary{ValueType: search.TypeFloat32}}) {
		t.Fatalf("unexpected status after detach: %+v", got)
	}
}

func TestCaptureReusesSessionUntilProcessChanges(t *testing.T) {
	s, _ := newTestState()
	mustAttach(t, s, 31337, "app")
	first := mustCapture(t, s)
	if first.Session == nil || first.Session.PID() != 31337 || mustCapture(t, s).Session != first.Session {
		t.Fatal("Capture did not reuse the session for the attached process")
	}
	s.SetValueType(search.TypeUint32)
	mustAttach(t, s, 99, "next")
	next := mustCapture(t, s)
	if next.Session == first.Session || next.Session.PID() != 99 || next.Session.Type() != search.TypeUint32 || next.Session != s.GetSession() {
		t.Fatal("new attachment did not receive a fresh session with the current type")
	}
}
