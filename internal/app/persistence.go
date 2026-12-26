package app

import (
	"fmt"

	"memdroid/internal/memory/search"
	"memdroid/internal/memory/store"
)

func (s *State) Save(path string) error {
	return store.SaveState(path, s.GetBookmarks().Entries(), s.GetSession())
}

// Load validates the whole file before publishing either its bookmarks or a
// live session. It returns the number of restored candidates.
func (s *State) Load(path string) (int, error) {
	s.processMu.Lock()
	defer s.processMu.Unlock()
	if s.closed {
		return 0, errClosing
	}
	bookmarks, session, err := store.LoadState(path)
	if err != nil {
		return 0, err
	}
	count := 0
	if session != nil {
		if err := s.bindSession(session); err != nil {
			return 0, err
		}
		count = session.CandidateCount()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session != nil {
		s.valueType = s.session.Type()
		s.session.Invalidate()
	}
	s.bookmarks.Replace(bookmarks)
	s.session = session
	if session != nil {
		s.valueType = session.Type()
	}
	return count, nil
}

// bindSession connects a loaded session to the active target. Candidates must
// belong to the same device, boot and process. The caller holds processMu.
func (s *State) bindSession(session *search.Session) error {
	s.mu.RLock()
	pid, target, identity := s.pid, s.target, s.attached[s.pid].identity
	s.mu.RUnlock()
	if pid == 0 || target == nil || session.PID() != pid || session.Identity() == "" || session.Identity() != identity {
		return fmt.Errorf("saved candidates do not match the attached process; attach the original process or start a new search")
	}
	// The PID may have been reused since it was attached.
	if d, ok := s.drv.(processIdentifier); ok {
		current, err := d.ProcessIdentity(pid)
		if err != nil {
			return err
		}
		if current != identity {
			return fmt.Errorf("attached process identity changed; reattach and search again")
		}
	}
	session.SetDriver(target)
	return nil
}
