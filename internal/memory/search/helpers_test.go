package search

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"slices"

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

// errFake forces a driver operation to fail.
var errFake = errors.New("drivertest: forced failure")

// le32 returns the little-endian encoding of v, as ParseValue would produce.
func le32(v int32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, uint32(v))
	return b
}

// le64 returns the little-endian encoding of v.
func le64(v int64) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, uint64(v))
	return b
}

// lef32 returns the little-endian encoding of a float32.
func lef32(v float32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, math.Float32bits(v))
	return b
}

// regionData returns size zero bytes with writes applied at the given offsets.
func regionData(size int, writes map[int][]byte) []byte {
	buf := make([]byte, size)
	for off, val := range writes {
		copy(buf[off:], val)
	}
	return buf
}

// cloneCands returns a deep copy of m, so each subtest gets its own candidates.
func cloneCands(m map[uintptr][]byte) map[uintptr][]byte {
	out := make(map[uintptr][]byte, len(m))
	for k, v := range m {
		out[k] = bytes.Clone(v)
	}
	return out
}

// sortedAddrs returns the keys of m in ascending order.
func sortedAddrs(m map[uintptr][]byte) []uintptr {
	out := make([]uintptr, 0, len(m))
	for a := range m {
		out = append(out, a)
	}
	slices.Sort(out)
	return out
}
