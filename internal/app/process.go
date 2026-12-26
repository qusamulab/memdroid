package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"

	"memdroid/internal/driver"
)

// Keep the display name and saved-session identity together for each PID.
type attachment struct {
	name     string
	identity string
}

// processIdentifier is implemented by drivers that can detect PID reuse.
type processIdentifier interface {
	ProcessIdentity(pid int) (string, error)
}

// AttachedProcess is the public listing of an attachment.
type AttachedProcess struct {
	PID  int
	Name string
}

var (
	ErrProcessNotAttached = errors.New("pid is not attached")
	errClosing            = errors.New("application is closing")
)

// FindProcessByName returns all processes whose name contains substr.
func (s *State) FindProcessByName(substr string) ([]driver.ProcessInfo, error) {
	all, err := s.GetDriver().ListProcesses()
	if err != nil {
		return nil, err
	}
	var out []driver.ProcessInfo
	lower := strings.ToLower(substr)
	for _, p := range all {
		if strings.Contains(strings.ToLower(p.Name), lower) {
			out = append(out, p)
		}
	}
	return out, nil
}

// Attach pauses the target and publishes its PID and fresh search session as
// one state change. Both frontends use this operation.
func (s *State) Attach(pid int, name string) error {
	s.processMu.Lock()
	defer s.processMu.Unlock()
	if pid <= 0 {
		return fmt.Errorf("pid must be positive")
	}
	if s.closed {
		return errClosing
	}
	if err := s.drv.Attach(pid); err != nil {
		return err
	}
	identity, err := s.identify(pid)
	if err != nil {
		resumeErr := s.drv.Detach(pid)
		if resumeErr != nil {
			// The process is still paused. Track it so Close can retry.
			s.mu.Lock()
			pending := s.attached[pid]
			pending.name = name
			s.attached[pid] = pending
			s.mu.Unlock()
		}
		return errors.Join(err, resumeErr)
	}
	s.stopActive()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attached[pid] = attachment{name: name, identity: identity}
	s.activateLocked(pid)
	return nil
}

// identify returns a value that changes when pid is reused by another process.
// Without driver support it is unique, so saved candidates never match it.
func (s *State) identify(pid int) (string, error) {
	if d, ok := s.drv.(processIdentifier); ok {
		return d.ProcessIdentity(pid)
	}
	return rand.Text(), nil
}

// SwitchProcess activates an already attached process with a fresh session.
func (s *State) SwitchProcess(pid int) error {
	s.processMu.Lock()
	defer s.processMu.Unlock()
	s.mu.RLock()
	_, ok := s.attached[pid]
	s.mu.RUnlock()
	if !ok || s.closed {
		return ErrProcessNotAttached
	}
	s.stopActive()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activateLocked(pid)
	return nil
}

// activateLocked requires s.mu to be held for writing.
func (s *State) activateLocked(pid int) {
	s.pid = pid
	s.target = newTarget(s.drv, pid)
	s.newSessionLocked()
}

// deactivateLocked requires s.mu to be held for writing.
func (s *State) deactivateLocked() {
	s.pid, s.session, s.target = 0, nil, nil
}

// stopActive revokes the active target and joins its background work. It is
// called with processMu held, without holding the status lock.
func (s *State) stopActive() {
	s.mu.RLock()
	target, sess := s.target, s.session
	s.mu.RUnlock()
	if sess != nil {
		s.mu.Lock()
		s.valueType = sess.Type()
		s.mu.Unlock()
		sess.Invalidate()
	}
	if target != nil {
		target.lease.cancel()
	}
	s.Freezer.UnfreezeAll()
	s.Watcher.UnwatchAll()
	s.AlertWatcher.RemoveAll()
	if target != nil {
		target.lease.revoke()
	}
	s.UndoStack.Clear()
	s.snapshots.clear()
}

func (s *State) GetPID() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pid
}

// ListAttached returns every attached process, ordered by PID so the CLI's
// numbered selection list is stable between renders.
func (s *State) ListAttached() []AttachedProcess {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sortedAttachedLocked()
}

// Detach stops all background activity for the active process, detaches it, and
// promotes the next attached process (if any) to active. It returns the PID
// that was detached and the process now active, or 0 when none remains.
//
// The CLI and the HTTP API both need exactly this sequence; keeping it here
// stops the two paths from drifting apart.
func (s *State) Detach() (detached int, next AttachedProcess, err error) {
	s.processMu.Lock()
	defer s.processMu.Unlock()
	s.mu.RLock()
	pid := s.pid
	s.mu.RUnlock()
	if pid == 0 {
		return 0, AttachedProcess{}, nil
	}
	s.stopActive()
	if err := s.drv.Detach(pid); err != nil {
		s.mu.Lock()
		s.activateLocked(pid)
		s.mu.Unlock()
		return 0, AttachedProcess{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.attached, pid)
	remaining := s.sortedAttachedLocked()
	if len(remaining) == 0 {
		s.deactivateLocked()
		return pid, AttachedProcess{}, nil
	}
	s.activateLocked(remaining[0].PID)
	return pid, remaining[0], nil
}

// Close rejects future attachments, joins background work and resumes every
// attached process. Failures remain tracked so a subsequent Close can retry.
func (s *State) Close() error {
	s.processMu.Lock()
	defer s.processMu.Unlock()
	s.closed = true
	s.stopActive()
	var errs []error
	for _, p := range s.ListAttached() {
		if err := s.drv.Detach(p.PID); err != nil {
			errs = append(errs, fmt.Errorf("detach PID %d: %w", p.PID, err))
			continue
		}
		s.mu.Lock()
		delete(s.attached, p.PID)
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.deactivateLocked()
	s.mu.Unlock()
	return errors.Join(errs...)
}

// sortedAttachedLocked returns the attached processes ordered by PID. The
// caller must hold s.mu.
func (s *State) sortedAttachedLocked() []AttachedProcess {
	procs := make([]AttachedProcess, 0, len(s.attached))
	for pid, a := range s.attached {
		procs = append(procs, AttachedProcess{PID: pid, Name: a.name})
	}
	slices.SortFunc(procs, func(a, b AttachedProcess) int { return a.PID - b.PID })
	return procs
}
