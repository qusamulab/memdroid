package search

import (
	"bytes"
	"maps"
	"slices"
)

// Candidate is one address/value pair from a search result.
type Candidate struct {
	Addr  uintptr
	Value []byte
}

func cloneCandidates(c map[uintptr][]byte) map[uintptr][]byte {
	out := make(map[uintptr][]byte, len(c))
	for a, v := range c {
		out[a] = bytes.Clone(v)
	}
	return out
}

func sortedKeys(c map[uintptr][]byte) []uintptr {
	keys := slices.AppendSeq(make([]uintptr, 0, len(c)), maps.Keys(c))
	slices.Sort(keys)
	return keys
}

// Snapshot returns a deep copy of the current address -> value map.
func (s *Session) Snapshot() map[uintptr][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneCandidates(s.candidates)
}

// Page returns one page of candidates sorted by address, the total candidate
// count, and the value type from the same revision.
func (s *Session) Page(offset, limit int) (page []Candidate, total int, vt ValueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	total, vt = len(s.candidates), s.valueType
	offset = max(offset, 0)
	if offset >= total || limit <= 0 {
		return nil, total, vt
	}

	end := offset + min(limit, total-offset)
	page = make([]Candidate, 0, end-offset)
	for _, addr := range sortedKeys(s.candidates)[offset:end] {
		page = append(page, Candidate{Addr: addr, Value: bytes.Clone(s.candidates[addr])})
	}
	return page, total, vt
}
