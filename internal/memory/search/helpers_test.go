package search

import (
	"math"

	"memdroid/internal/driver"
)

// noLimit returns a limit no test reaches.
func noLimit() *scanLimit { return newScanLimit(math.MaxInt) }

// searchAll scans every region using the session's current type.
func searchAll(s *Session, target []byte) error {
	return s.Search(target, s.Type(), driver.RegionFilter{})
}

// seed installs candidates as if a scan had just found them.
func seed(s *Session, candidates map[uintptr][]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.candidates = candidates
	s.active = true
}

func matchAddrs(r PatternResult) []uintptr {
	out := make([]uintptr, len(r.Matches))
	for i, m := range r.Matches {
		out[i] = m.Addr
	}
	return out
}
