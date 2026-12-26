package search

import (
	"context"
	"sync"

	"memdroid/internal/driver"
)

// Session holds the current search state for a single attached process.
//
// Every field is guarded by mu; nothing is exported directly. The session owns
// the active ValueType, so callers cannot end up searching with one width while
// formatting results with another. Long-running scans (Search/Filter) do their
// ADB I/O without holding the lock and only take it to swap in the finished
// result, so concurrent CLI/HTTP access never observes a half-built candidate
// map.
type Session struct {
	mu       sync.Mutex
	pid      int
	identity string // ties saved candidates to one process lifetime
	drv      driver.Driver

	valueType  ValueType
	candidates map[uintptr][]byte
	truncated  bool // candidates are only part of all matches
	active     bool // a scan has completed, even if it found nothing

	// See operation.go.
	revision uint64
	invalid  bool
	busy     bool
	cancel   context.CancelFunc
}

func NewSession(pid int, vt ValueType, drv driver.Driver) *Session {
	return &Session{pid: pid, valueType: vt, drv: drv}
}

// PID returns the process this session searches.
func (s *Session) PID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pid
}

// Type returns the value type all candidates in this session are stored as.
func (s *Session) Type() ValueType {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.valueType
}

// SetType changes the active value type. Candidates recorded under a different
// byte width are meaningless afterwards, so they are discarded — a type change
// always starts a fresh search.
func (s *Session) SetType(vt ValueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.valueType == vt {
		return
	}
	s.resetLocked()
	s.valueType = vt
}

// SetDriver rebinds the session to a driver, as after Restore.
func (s *Session) SetDriver(drv driver.Driver) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidateLocked()
	s.drv = drv
}

// HasCandidates reports whether a scan has run and left at least one match.
func (s *Session) HasCandidates() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active && len(s.candidates) > 0
}

func (s *Session) CandidateCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.candidates)
}

func (s *Session) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resetLocked()
}

func (s *Session) resetLocked() {
	s.invalidateLocked()
	s.candidates = nil
	s.active = false
	s.truncated = false
}

// Summary contains the display fields of a single session revision.
type Summary struct {
	ValueType  ValueType
	Candidates int
	Truncated  bool
}

func (s *Session) Summary() Summary {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Summary{ValueType: s.valueType, Candidates: len(s.candidates), Truncated: s.truncated}
}

func (s *Session) SetIdentity(identity string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.identity = identity
}

func (s *Session) Identity() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.identity
}

// Saved is the part of a session that survives a restart.
type Saved struct {
	PID        int
	ValueType  ValueType
	Identity   string
	Candidates map[uintptr][]byte
	Truncated  bool
}

// Export copies the saved fields from a single revision.
func (s *Session) Export() Saved {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Saved{
		PID:        s.pid,
		ValueType:  s.valueType,
		Identity:   s.identity,
		Candidates: cloneCandidates(s.candidates),
		Truncated:  s.truncated,
	}
}

// Restore rebuilds a session from its saved fields, taking ownership of the
// candidates. A live connection is not saved, so the caller must bind one with
// SetDriver before searching.
func Restore(saved Saved) *Session {
	return &Session{
		pid:        saved.PID,
		valueType:  saved.ValueType,
		identity:   saved.Identity,
		candidates: saved.Candidates,
		truncated:  saved.Truncated,
		active:     true,
	}
}
