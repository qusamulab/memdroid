package app

import "memdroid/internal/memory/search"

// GetValueType returns the active value type. Once a search session exists the
// session owns the type, so that a scan and the formatting of its results can
// never disagree about the byte width.
func (s *State) GetValueType() search.ValueType {
	return s.Status().ValueType
}

// SetValueType changes the active value type, propagating it to the live
// session. Changing the type discards existing candidates, since they were
// recorded at a different width.
func (s *State) SetValueType(vt search.ValueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.valueType = vt
	if s.session != nil {
		s.session.SetType(vt)
	}
}

func (s *State) GetSession() *search.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.session
}

// newSessionLocked binds a fresh session to the active attachment. The caller
// holds s.mu and has already invalidated any previous session.
func (s *State) newSessionLocked() {
	s.session = search.NewSession(s.pid, s.valueType, s.target)
	s.session.SetIdentity(s.attached[s.pid].identity)
}

// Status is the read-only portion of the active target shared by both UIs.
type Status struct {
	PID int
	search.Summary
}

// Status does not create a session or perform device I/O.
func (s *State) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := search.Summary{ValueType: s.valueType}
	if s.session != nil {
		summary = s.session.Summary()
	}
	return Status{PID: s.pid, Summary: summary}
}
