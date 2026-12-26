package search

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"

	"memdroid/internal/driver"
)

// FilterMode selects which candidates survive a filter pass.
type FilterMode int

const (
	FilterChanged FilterMode = iota
	FilterUnchanged
	FilterIncreased
	FilterDecreased
	FilterValue
)

// filterModeNames is indexed by FilterMode.
var filterModeNames = [...]string{
	FilterChanged:   "changed",
	FilterUnchanged: "unchanged",
	FilterIncreased: "increased",
	FilterDecreased: "decreased",
	FilterValue:     "value",
}

// ParseFilterMode converts a string name to FilterMode.
func ParseFilterMode(s string) (FilterMode, error) {
	if i := slices.Index(filterModeNames[:], s); i >= 0 {
		return FilterMode(i), nil
	}
	return 0, fmt.Errorf("unknown filter mode %q", s)
}

func (m FilterMode) valid() bool {
	return m >= 0 && int(m) < len(filterModeNames)
}

func (m FilterMode) String() string {
	if !m.valid() {
		return "unknown"
	}
	return filterModeNames[m]
}

// keep reports whether a candidate that changed from prev to cur survives.
// Only FilterValue uses target.
func (m FilterMode) keep(cur, prev, target []byte, vt ValueType) bool {
	switch m {
	case FilterChanged:
		return !bytes.Equal(cur, prev)
	case FilterUnchanged:
		return bytes.Equal(cur, prev)
	case FilterIncreased:
		return CompareValues(cur, prev, vt) > 0
	case FilterDecreased:
		return CompareValues(cur, prev, vt) < 0
	case FilterValue:
		return bytes.Equal(cur, target)
	}
	return false
}

// Filter narrows the candidate list by re-reading current values and applying mode.
// For FilterValue, pass the target bytes; otherwise target may be nil.
func (s *Session) Filter(mode FilterMode, target []byte) error {
	if !mode.valid() {
		return fmt.Errorf("invalid filter mode %d", mode)
	}
	op, err := s.begin(true)
	if err != nil {
		return err
	}
	defer op.finish()
	if mode == FilterValue && len(target) == 0 {
		return fmt.Errorf("filter %q requires a target value", mode)
	}

	regions, err := op.drv.ReadMaps(op.pid)
	if err != nil {
		return fmt.Errorf("filter: read maps: %w", err)
	}
	slices.SortFunc(regions, func(a, b driver.Region) int { return cmp.Compare(a.Start, b.Start) })

	next := make(map[uintptr][]byte, len(op.candidates))
	reader := windowReader{drv: op.drv, pid: op.pid, regions: regions}
	for _, addr := range sortedKeys(op.candidates) {
		if op.ctx.Err() != nil {
			return ErrSearchConflict
		}
		prev := op.candidates[addr]
		size := len(prev)
		if op.vt != TypeBytes {
			size = op.vt.Size()
		}
		cur, ok := reader.read(addr, size)
		if ok && mode.keep(cur, prev, target, op.vt) {
			next[addr] = bytes.Clone(cur)
		}
	}
	return op.commit(op.vt, next, op.truncated)
}

// windowReader serves reads at ascending addresses from bulk region reads. It
// retains one window of at most scanChunkBytes, so filtering a candidate in a
// multi-gigabyte mapping never allocates the whole mapping.
type windowReader struct {
	drv     driver.Driver
	pid     int
	regions []driver.Region // sorted by Start

	region int // index of the region buf was read from
	base   uintptr
	buf    []byte
}

// read returns size bytes at addr, valid until the next call. An address the
// window cannot serve is read individually; ok is false if that fails too.
func (w *windowReader) read(addr uintptr, size int) (data []byte, ok bool) {
	if region := regionIndex(w.regions, addr); region >= 0 {
		if !w.covers(region, addr, size) {
			n := min(scanChunkBytes, int(w.regions[region].End-addr))
			w.region, w.base = region, addr
			w.buf, _ = w.drv.ReadRegion(w.pid, addr, n)
		}
		if w.covers(region, addr, size) {
			off := int(addr - w.base)
			return w.buf[off : off+size], true
		}
	}
	data, err := w.drv.Peek(w.pid, addr, size)
	return data, err == nil && len(data) == size
}

func (w *windowReader) covers(region int, addr uintptr, size int) bool {
	return w.region == region && addr >= w.base && addr-w.base+uintptr(size) <= uintptr(len(w.buf))
}

// regionIndex returns the index of the region containing addr, or -1. The
// regions must be sorted by Start.
func regionIndex(regions []driver.Region, addr uintptr) int {
	i, exact := slices.BinarySearchFunc(regions, addr, func(r driver.Region, a uintptr) int {
		return cmp.Compare(r.Start, a)
	})
	if exact {
		return i
	}
	// i is the first region starting after addr, so only its predecessor can
	// contain addr.
	if i > 0 && addr < regions[i-1].End {
		return i - 1
	}
	return -1
}
