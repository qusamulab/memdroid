package search

import (
	"bytes"
	"slices"
	"testing"

	"memdroid/internal/driver"
	"memdroid/internal/driver/drivertest"
)

func TestEqualScan(t *testing.T) {
	target := []byte{0xAA, 0xBB}

	cases := []struct {
		name    string
		buf     []byte
		base    uintptr
		stride  int
		wantHit []uintptr
	}{
		{
			name:    "stride 1 finds unaligned matches",
			buf:     []byte{0x00, 0xAA, 0xBB, 0x00, 0xAA, 0xBB},
			base:    0x100,
			stride:  1,
			wantHit: []uintptr{0x101, 0x104},
		},
		{
			name:    "stride 2 from an aligned base skips odd offsets",
			buf:     []byte{0x00, 0xAA, 0xBB, 0x00, 0xAA, 0xBB},
			base:    0x100,
			stride:  2,
			wantHit: []uintptr{0x104},
		},
		{
			// Alignment is computed from the absolute address, so an odd base
			// shifts the scanned offsets by one and a different match is seen.
			name:    "stride is measured against the absolute address, not the buffer",
			buf:     []byte{0x00, 0xAA, 0xBB, 0x00, 0xAA, 0xBB},
			base:    0x101,
			stride:  2,
			wantHit: []uintptr{0x102},
		},
		{
			name:    "match at the very end of the buffer",
			buf:     []byte{0x00, 0x00, 0xAA, 0xBB},
			base:    0x200,
			stride:  2,
			wantHit: []uintptr{0x202},
		},
		{
			name:    "buffer shorter than the target yields nothing",
			buf:     []byte{0xAA},
			base:    0x300,
			stride:  1,
			wantHit: nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []uintptr
			equalScan(target, c.stride)(c.buf, c.base, func(addr uintptr, val []byte) {
				if !bytes.Equal(val, target) {
					t.Errorf("emitted value %x at 0x%x, want %x", val, addr, target)
				}
				got = append(got, addr)
			})
			slices.Sort(got)
			if !slices.Equal(got, c.wantHit) {
				t.Errorf("equalScan hits = %#x, want %#x", got, c.wantHit)
			}
		})
	}
}

// --- chunked scanning --------------------------------------------------------

// indexScan is a cheap scanFunc used to exercise scanRegionChunked's overlap
// handling over a region larger than scanChunkBytes without paying for a
// byte-by-byte comparison of 32 MiB.
func indexScan(target []byte) scanFunc {
	return func(buf []byte, base uintptr, emit emitFunc) {
		for off := 0; off+len(target) <= len(buf); {
			i := bytes.Index(buf[off:], target)
			if i < 0 {
				return
			}
			emit(base+uintptr(off+i), buf[off+i:off+i+len(target)])
			off += i + 1
		}
	}
}

func TestScanRegionChunkedFindsStraddlingMatch(t *testing.T) {
	const (
		base   = uintptr(0x40000000)
		extra  = 4096
		size   = scanChunkBytes + extra
		marker = "STRADDLE"
	)
	target := []byte(marker)

	cases := []struct {
		name   string
		offset int
	}{
		{"before the first chunk boundary", scanChunkBytes - 2*len(marker)},
		{"straddling the first chunk boundary", scanChunkBytes - len(marker)/2},
		{"ending exactly on the chunk boundary", scanChunkBytes - len(marker)},
		{"starting exactly on the chunk boundary", scanChunkBytes},
		{"in the trailing chunk", scanChunkBytes + extra/2},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := make([]byte, size)
			copy(data[c.offset:], target)
			f := drivertest.New(drivertest.Region{Start: base, Name: "[heap]", Data: data})
			regions, err := f.ReadMaps(1)
			if err != nil {
				t.Fatalf("ReadMaps: %v", err)
			}

			found := scanRegions(f, 1, regions, len(target), indexScan(target), noLimit())

			want := []uintptr{base + uintptr(c.offset)}
			if got := sortedAddrs(found); !slices.Equal(got, want) {
				t.Fatalf("match addrs = %#x, want %#x", got, want)
			}
			if got := found[want[0]]; !bytes.Equal(got, target) {
				t.Errorf("match value = %q, want %q", got, target)
			}
			if f.RegionReads < 2 {
				t.Errorf("RegionReads = %d, want at least 2 chunk reads for a %d-byte region", f.RegionReads, size)
			}
		})
	}
}

func TestScanRegionChunkedStopsOnReadError(t *testing.T) {
	f := drivertest.New(drivertest.Region{
		Start: 0x1000, Name: "[heap]", Data: regionData(64, map[int][]byte{0: le32(1)}),
	})
	f.ReadErr = errFake

	emitted := 0
	scanRegionChunked(f, 1, driver.Region{Start: 0x1000, End: 0x1040}, 4,
		equalScan(le32(1), 4),
		func(uintptr, []byte) { emitted++ },
		noLimit(),
	)
	if emitted != 0 {
		t.Errorf("emitted %d matches after a read error, want 0", emitted)
	}
	if got, want := f.RegionReads, 1; got != want {
		t.Errorf("RegionReads = %d, want %d (the region must be abandoned)", got, want)
	}
}

func TestScanRegionsZeroWidth(t *testing.T) {
	f := drivertest.New(drivertest.Region{Start: 0x1000, Name: "[heap]", Data: regionData(16, nil)})
	regions, _ := f.ReadMaps(1)
	got := scanRegions(f, 1, regions, 0, equalScan(nil, 1), noLimit())
	if len(got) != 0 {
		t.Errorf("scanRegions with width 0 = %v, want empty", got)
	}
	if f.RegionReads != 0 {
		t.Errorf("RegionReads = %d, want 0 for a zero-width scan", f.RegionReads)
	}
}

func TestScanLimit(t *testing.T) {
	l := newScanLimit(3)
	for i := range 3 {
		if l.reached() {
			t.Errorf("reached() = true at %d/3", i)
		}
		if !l.reserve() {
			t.Errorf("reserve() = false at %d/3", i)
		}
	}
	if !l.reached() {
		t.Errorf("reached() = false at 3/3")
	}
	if l.reserve() {
		t.Errorf("reserve() = true past the limit")
	}
}
