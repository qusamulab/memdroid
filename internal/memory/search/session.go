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
	revision   uint64
	invalid    bool
	busy       bool
	cancel     context.CancelFunc
	identity   string
	truncated  bool
	mu         sync.Mutex
	pid        int
	valueType  ValueType
	drv        driver.Driver
	candidates map[uintptr][]byte
	active     bool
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

// SetDriver rebinds the session to a driver. Used after loading a session from
// disk, which cannot serialize a live connection.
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

// Searched reports whether a scan has run at all, regardless of how many
// matches it found. A search that returned nothing is a different situation
// from never having searched.
func (s *Session) Searched() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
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

// SetCandidates replaces the candidates using the current type.
func (s *Session) SetCandidates(c map[uintptr][]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replaceLocked(s.valueType, c)
}

// SetCandidatesAs replaces the type and candidates in one revision.
func (s *Session) SetCandidatesAs(vt ValueType, c map[uintptr][]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replaceLocked(vt, c)
}

func (s *Session) replaceLocked(vt ValueType, c map[uintptr][]byte) {
	s.invalidateLocked()
	s.valueType = vt
	s.candidates = c
	s.truncated = false
	s.active = true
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

func (s *Session) Truncated() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.truncated
}

// Export captures type, identity and candidates in one revision.
func (s *Session) Export() (int, ValueType, string, map[uintptr][]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pid, s.valueType, s.identity, cloneCandidates(s.candidates), s.truncated
}

func (s *Session) SetTruncated(value bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.truncated = value
}

func (s *Session) Driver() driver.Driver {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.drv
}
