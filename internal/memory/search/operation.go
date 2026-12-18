package search

import (
	"context"
	"errors"
	"fmt"

	"memdroid/internal/driver"
)

var ErrSearchConflict = errors.New("search changed while operation was running; retry")
var ErrSearchBusy = errors.New("another search operation is running")

func (s *Session) invalidateLocked() {
	s.revision++
	if s.cancel != nil {
		s.cancel()
	}
}

// Invalidate permanently revokes a session when its attachment is replaced.
func (s *Session) Invalidate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalid = true
	s.invalidateLocked()
}

// scanOperation owns one session revision until finish releases the busy flag.
type scanOperation struct {
	s          *Session
	revision   uint64
	pid        int
	vt         ValueType
	drv        driver.Driver
	ctx        context.Context
	cancel     context.CancelFunc
	candidates map[uintptr][]byte
	truncated  bool
}

func (s *Session) begin(filter bool) (*scanOperation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.invalid {
		return nil, ErrSearchConflict
	}
	if s.busy {
		return nil, ErrSearchBusy
	}
	if s.drv == nil {
		return nil, fmt.Errorf("session has no driver")
	}
	if filter && !s.active {
		return nil, fmt.Errorf("no active search session")
	}
	if filter && len(s.candidates) == 0 {
		return nil, fmt.Errorf("no candidates remain to filter")
	}
	ctx, cancel := context.WithCancel(driver.Context(s.drv))
	s.busy = true
	s.cancel = cancel
	op := &scanOperation{
		s:         s,
		revision:  s.revision,
		pid:       s.pid,
		vt:        s.valueType,
		drv:       driver.WithContext(s.drv, ctx),
		ctx:       ctx,
		cancel:    cancel,
		truncated: s.truncated,
	}
	if filter {
		op.candidates = cloneCandidates(s.candidates)
	}
	return op, nil
}

func (op *scanOperation) finish() {
	op.cancel()
	op.s.mu.Lock()
	op.s.busy = false
	op.s.cancel = nil
	op.s.mu.Unlock()
}

func (op *scanOperation) commit(vt ValueType, c map[uintptr][]byte, truncated bool) error {
	s := op.s
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.invalid || s.revision != op.revision || op.ctx.Err() != nil {
		return ErrSearchConflict
	}
	s.valueType = vt
	s.candidates = c
	s.active = true
	s.truncated = truncated
	s.revision++
	return nil
}
