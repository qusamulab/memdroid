package search

import (
	"bytes"
	"fmt"
	"maps"
	"sync"
	"sync/atomic"

	"memdroid/internal/driver"
)

const (
	// scanWorkers limits concurrent ADB calls during parallel memory reads.
	scanWorkers = 8

	// Candidate budgets bound map overhead as well as retained payload.
	MaxCandidates     = 100000
	MaxCandidateBytes = 16 << 20

	// scanChunkBytes bounds how much of a region is held in memory at once.
	// Without it a single multi-gigabyte mapping, times scanWorkers, would
	// exhaust RAM; regions larger than this are read in overlapping chunks so
	// no match is lost at a boundary.
	scanChunkBytes = 32 << 20
)

// emitFunc records one match found by a scanFunc.
type emitFunc func(addr uintptr, val []byte)

// scanFunc examines buf, which holds the bytes mapped at address base, and
// reports every match through emit. Implementations must not retain buf.
type scanFunc func(buf []byte, base uintptr, emit emitFunc)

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

// scanLimit caps how many matches a scan collects across all workers.
type scanLimit struct {
	max int64
	n   atomic.Int64
}

func newScanLimit(n int) *scanLimit { return &scanLimit{max: int64(n)} }

func (l *scanLimit) reached() bool { return l.n.Load() >= l.max }

// reserve claims room for one match before it is copied, reporting false once
// the limit is reached.
func (l *scanLimit) reserve() bool {
	for {
		n := l.n.Load()
		if n >= l.max {
			return false
		}
		if l.n.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

// equalScan builds a scanFunc matching target at every stride-aligned offset.
func equalScan(target []byte, stride int) scanFunc {
	width := len(target)
	return func(buf []byte, base uintptr, emit emitFunc) {
		// Align to the absolute address rather than to the start of this
		// buffer, so a chunked read visits the same offsets a single read
		// would even when a later chunk begins on an unaligned address.
		start := int((uintptr(stride) - base%uintptr(stride)) % uintptr(stride))
		for i := start; i+width <= len(buf); i += stride {
			if bytes.Equal(buf[i:i+width], target) {
				emit(base+uintptr(i), buf[i:i+width])
			}
		}
	}
}

// scanRegions reads every region (in parallel, bounded by scanWorkers) and
// invokes scan on each buffer to collect matches. Regions smaller than width
// are skipped, and oversized regions are read in scanChunkBytes pieces that
// overlap by width-1 bytes so a match straddling a chunk boundary is still
// found. It is the shared engine behind value, byte-sequence and pattern scans.
//
// Workers stop once limit is reached, so the result may be a subset of all
// matches.
func scanRegions(drv driver.Driver, pid int, regions []driver.Region, width int, scan scanFunc, limit *scanLimit) map[uintptr][]byte {
	if width <= 0 {
		return map[uintptr][]byte{}
	}

	found := make(map[uintptr][]byte)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, scanWorkers)

	for _, r := range regions {
		if int(r.End-r.Start) < width {
			continue
		}
		if limit.reached() {
			break
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()

			local := make(map[uintptr][]byte)
			scanRegionChunked(drv, pid, r, width, scan, func(addr uintptr, val []byte) {
				if _, exists := local[addr]; !exists && limit.reserve() {
					local[addr] = bytes.Clone(val)
				}
			}, limit)

			mu.Lock()
			defer mu.Unlock()
			maps.Copy(found, local)
		})
	}
	wg.Wait()
	return found
}

// scanRegionChunked walks one region in bounded, overlapping pieces. A read
// failure ends the region: mappings can disappear or contain guard pages, and
// there is nothing useful to report for the remainder.
func scanRegionChunked(drv driver.Driver, pid int, r driver.Region, width int, scan scanFunc, emit emitFunc, limit *scanLimit) {
	size := int(r.End - r.Start)
	overlap := width - 1
	for off := 0; off < size; {
		if limit.reached() || driver.Context(drv).Err() != nil {
			return
		}
		n := min(scanChunkBytes, size-off)
		base := r.Start + uintptr(off)
		buf, err := drv.ReadRegion(pid, base, n)
		if err != nil || len(buf) < width {
			return
		}
		scan(buf, base, emit)

		if len(buf) < n {
			return // short read — end of the readable area
		}
		if off+n >= size {
			return // this chunk reached the end of the region
		}
		// Step back by overlap so a match spanning the boundary is still seen.
		advance := n - overlap
		if advance <= 0 {
			return // chunk smaller than the overlap; no forward progress possible
		}
		off += advance
	}
}
