package app

import (
	"errors"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

// Target is one coherent attachment snapshot for an API/CLI operation. Driver
// access is revoked by transitions even if PID numbers happen to be reused.
type Target struct {
	PID       int
	Driver    driver.Driver
	Session   *search.Session
	ValueType search.ValueType
}

// Capture fails when no process is attached. It creates the session if loading
// a file without candidates cleared it.
func (s *State) Capture() (Target, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pid <= 0 || s.target == nil || s.target.Context().Err() != nil {
		return Target{}, errors.New("not attached")
	}
	if s.session == nil {
		s.newSessionLocked()
	}
	return Target{PID: s.pid, Driver: s.target, Session: s.session, ValueType: s.session.Type()}, nil
}

// currentTargetLocked validates an operation before accessing shared data.
// The caller holds s.mu so a transition cannot replace the target meanwhile.
func (s *State) currentTargetLocked(t Target) bool {
	return s.target != nil && s.target == t.Driver && s.target.Context().Err() == nil
}
