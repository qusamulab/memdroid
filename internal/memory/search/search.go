package search

import (
	"fmt"

	"memdroid/internal/driver"
)

// Candidate budgets bound map overhead as well as retained payload.
const (
	MaxCandidates     = 100000
	MaxCandidateBytes = 16 << 20
)

// Search scans the regions accepted by filter for target, encoded as vt, and
// replaces the session's type and candidates once the scan succeeds.
func (s *Session) Search(target []byte, vt ValueType, filter driver.RegionFilter) error {
	op, err := s.begin(false)
	if err != nil {
		return err
	}
	defer op.finish()

	all, err := op.drv.ReadMaps(op.pid)
	if err != nil {
		return err
	}
	var regions []driver.Region
	for _, r := range all {
		if filter.Match(r) {
			regions = append(regions, r)
		}
	}

	// Fixed-width types are scanned on their natural alignment (as Cheat Engine
	// does); a byte sequence can start anywhere, so it uses stride 1.
	width, stride := vt.Size(), vt.Size()
	if vt == TypeBytes {
		width, stride = len(target), 1
	}
	if len(target) == 0 || len(target) != width {
		return fmt.Errorf("target width does not match the active type")
	}
	maxFound := min(MaxCandidates, MaxCandidateBytes/width)
	if maxFound == 0 {
		return fmt.Errorf("search value exceeds candidate byte budget")
	}

	// Look for one match past the budget to tell a full result from a cut one.
	found := scanRegions(op.drv, op.pid, regions, width, equalScan(target, stride), newScanLimit(maxFound+1))
	truncated := len(found) > maxFound
	if truncated {
		for addr := range found {
			delete(found, addr)
			break
		}
	}
	return op.commit(vt, found, truncated)
}
