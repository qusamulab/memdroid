package search

import (
	"bytes"
	"slices"
)

// candidateWidth returns the byte width of the stored candidates: the type's
// fixed size, or for TypeBytes the length of an arbitrary candidate (all
// candidates from a single scan share a length). Returns 1 when empty.
func (s *Session) candidateWidth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if size := s.valueType.Size(); size != 0 {
		return size
	}
	for _, v := range s.candidates {
		return len(v)
	}
	return 1
}

func cloneCandidates(c map[uintptr][]byte) map[uintptr][]byte {
	out := make(map[uintptr][]byte, len(c))
	for a, v := range c {
		out[a] = bytes.Clone(v)
	}
	return out
}

// Snapshot returns a deep copy of the current address -> value map.
func (s *Session) Snapshot() map[uintptr][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneCandidates(s.candidates)
}

// Candidate is one address/value pair from a search result.
type Candidate struct {
	Addr  uintptr
	Value []byte
}

// Page returns a page sorted by address and the total candidate count.
func (s *Session) Page(offset, limit int) ([]Candidate, int) {
	page, total, _ := s.TypedPage(offset, limit)
	return page, total
}

// TypedPage returns the value type from the same revision as the page.
func (s *Session) TypedPage(offset, limit int) ([]Candidate, int, ValueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	page, total := s.pageLocked(offset, limit)
	return page, total, s.valueType
}

func (s *Session) pageLocked(offset, limit int) (page []Candidate, total int) {
	total = len(s.candidates)
	if offset < 0 {
		offset = 0
	}
	if offset >= total || limit <= 0 {
		return nil, total
	}

	addrs := make([]uintptr, 0, total)
	for addr := range s.candidates {
		addrs = append(addrs, addr)
	}
	slices.Sort(addrs)

	end := offset + min(limit, total-offset)
	page = make([]Candidate, 0, end-offset)
	for _, addr := range addrs[offset:end] {
		page = append(page, Candidate{Addr: addr, Value: bytes.Clone(s.candidates[addr])})
	}
	return page, total
}
