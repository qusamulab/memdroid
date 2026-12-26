package search

import (
	"cmp"
	"slices"

	"memdroid/internal/driver"
)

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
