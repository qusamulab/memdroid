package search

import (
	"slices"
	"testing"

	"memdroid/internal/driver"
	"memdroid/internal/driver/drivertest"
)

func TestSearchFixedWidthAlignment(t *testing.T) {
	const base = 0x1000
	target := le32(0x11223344)

	cases := []struct {
		name      string
		vt        ValueType
		offset    int // where the value is planted inside the region
		target    []byte
		wantAddrs []uintptr
	}{
		{
			name:      "int32 at an aligned offset is found",
			vt:        TypeInt32,
			offset:    8,
			target:    target,
			wantAddrs: []uintptr{base + 8},
		},
		{
			name:      "int32 at an unaligned offset is skipped",
			vt:        TypeInt32,
			offset:    2,
			target:    target,
			wantAddrs: nil,
		},
		{
			name:      "bytes scan finds the same unaligned value",
			vt:        TypeBytes,
			offset:    2,
			target:    target,
			wantAddrs: []uintptr{base + 2},
		},
		{
			name:      "bytes scan finds an aligned value too",
			vt:        TypeBytes,
			offset:    8,
			target:    target,
			wantAddrs: []uintptr{base + 8},
		},
		{
			name:      "int64 at an 8-aligned offset is found",
			vt:        TypeInt64,
			offset:    16,
			target:    le64(-2),
			wantAddrs: []uintptr{base + 16},
		},
		{
			name:      "int64 at a 4-aligned but not 8-aligned offset is skipped",
			vt:        TypeInt64,
			offset:    12,
			target:    le64(-2),
			wantAddrs: nil,
		},
		{
			name:      "float32 is found",
			vt:        TypeFloat32,
			offset:    4,
			target:    lef32(1.5),
			wantAddrs: []uintptr{base + 4},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := drivertest.New(drivertest.Region{
				Start: base,
				Name:  "[heap]",
				Data:  regionData(64, map[int][]byte{c.offset: c.target}),
			})
			s := NewSession(1, c.vt, f)

			if err := searchAll(s, c.target); err != nil {
				t.Fatalf("Search: %v", err)
			}
			got := sortedAddrs(s.Snapshot())
			if !slices.Equal(got, c.wantAddrs) {
				t.Errorf("Search addrs = %#x, want %#x", got, c.wantAddrs)
			}
		})
	}
}

func TestSearchMultipleMatchesAndValues(t *testing.T) {
	const base = 0x2000
	f := drivertest.New(drivertest.Region{
		Start: base,
		Name:  "[heap]",
		Data: regionData(32, map[int][]byte{
			0:  le32(7),
			8:  le32(7),
			12: le32(9),
			20: le32(7),
		}),
	})
	s := NewSession(1, TypeInt32, f)

	if err := searchAll(s, le32(7)); err != nil {
		t.Fatalf("Search: %v", err)
	}

	want := []uintptr{base, base + 8, base + 20}
	snap := s.Snapshot()
	if got := sortedAddrs(snap); !slices.Equal(got, want) {
		t.Fatalf("Search addrs = %#x, want %#x", got, want)
	}
	for _, addr := range want {
		if got, want := FormatValue(snap[addr], TypeInt32), "7"; got != want {
			t.Errorf("value at 0x%x = %s, want %s", addr, got, want)
		}
	}
	if !s.HasCandidates() {
		t.Errorf("HasCandidates() = false after a successful search")
	}
	if got, want := s.CandidateCount(), 3; got != want {
		t.Errorf("CandidateCount() = %d, want %d", got, want)
	}
}

func TestSearchUsesBulkRegionReads(t *testing.T) {
	// A scan must be one ReadRegion per (small) region, never a Peek per address.
	f := drivertest.New(
		drivertest.Region{Start: 0x1000, Name: "[heap]", Data: regionData(64, map[int][]byte{0: le32(5)})},
		drivertest.Region{Start: 0x2000, Name: "[stack]", Data: regionData(64, nil)},
	)
	s := NewSession(1, TypeInt32, f)
	if err := searchAll(s, le32(5)); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got, want := f.RegionReads, 2; got != want {
		t.Errorf("RegionReads = %d, want %d (one bulk read per region)", got, want)
	}
	if got := f.Peeks; got != 0 {
		t.Errorf("Peeks = %d, want 0 during a bulk scan", got)
	}
}

func TestSearchSkipsRegionsSmallerThanTheType(t *testing.T) {
	f := drivertest.New(
		drivertest.Region{Start: 0x1000, Name: "[heap]", Data: []byte{1, 2}},
		drivertest.Region{Start: 0x2000, Name: "[heap]", Data: regionData(8, map[int][]byte{0: le64(3)})},
	)
	s := NewSession(1, TypeInt64, f)
	if err := searchAll(s, le64(3)); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got, want := f.RegionReads, 1; got != want {
		t.Errorf("RegionReads = %d, want %d (the 2-byte region must be skipped)", got, want)
	}
	if got, want := sortedAddrs(s.Snapshot()), []uintptr{0x2000}; !slices.Equal(got, want) {
		t.Errorf("Search addrs = %#x, want %#x", got, want)
	}
}

func TestSearchReadErrorYieldsNoCandidates(t *testing.T) {
	f := drivertest.New(drivertest.Region{
		Start: 0x1000, Name: "[heap]", Data: regionData(64, map[int][]byte{0: le32(5)}),
	})
	f.ReadErr = errFake
	s := NewSession(1, TypeInt32, f)

	// A region that cannot be read is skipped, not fatal.
	if err := searchAll(s, le32(5)); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got := s.CandidateCount(); got != 0 {
		t.Errorf("CandidateCount() = %d, want 0 when every region read fails", got)
	}
}

func TestSearchEmptyByteTarget(t *testing.T) {
	f := drivertest.New(drivertest.Region{Start: 0x1000, Name: "[heap]", Data: regionData(16, nil)})
	s := NewSession(1, TypeBytes, f)
	if err := searchAll(s, nil); err == nil {
		t.Fatal("empty target must be rejected")
	}
	if got := s.CandidateCount(); got != 0 {
		t.Errorf("CandidateCount() = %d, want 0 for a zero-width target", got)
	}
}

// --- region filters ----------------------------------------------------------

func TestSearchFiltersRegions(t *testing.T) {
	const size = 64
	newFake := func() *drivertest.Fake {
		return drivertest.New(
			drivertest.Region{Start: 0x1000, Name: "[heap]", Data: regionData(size, map[int][]byte{0: le32(11)})},
			drivertest.Region{Start: 0x2000, Name: "[stack]", Data: regionData(size, map[int][]byte{0: le32(11)})},
			drivertest.Region{Start: 0x3000, Name: "", Data: regionData(size, map[int][]byte{0: le32(11)})},
			drivertest.Region{Start: 0x4000, Name: "/system/lib/libc.so", Data: regionData(size, map[int][]byte{0: le32(11)})},
		)
	}

	cases := []struct {
		name        string
		filter      driver.RegionFilter
		wantAddrs   []uintptr
		wantRegions int
	}{
		{"all", driver.RegionFilter{Kind: driver.RegionAll}, []uintptr{0x1000, 0x2000, 0x3000, 0x4000}, 4},
		{"heap", driver.RegionFilter{Kind: driver.RegionHeap}, []uintptr{0x1000}, 1},
		{"stack", driver.RegionFilter{Kind: driver.RegionStack}, []uintptr{0x2000}, 1},
		{"anon", driver.RegionFilter{Kind: driver.RegionAnon}, []uintptr{0x3000}, 1},
		{"custom range covers stack and anon", driver.RegionFilter{Kind: driver.RegionCustom, Start: 0x2000, End: 0x3040}, []uintptr{0x2000, 0x3000}, 2},
		{"custom range covers nothing", driver.RegionFilter{Kind: driver.RegionCustom, Start: 0x9000, End: 0x9100}, nil, 0},
		{"custom range must fully contain the region", driver.RegionFilter{Kind: driver.RegionCustom, Start: 0x1000, End: 0x1020}, nil, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			s := NewSession(1, TypeInt32, f)

			if err := s.Search(le32(11), TypeInt32, c.filter); err != nil {
				t.Fatalf("Search: %v", err)
			}
			if got := sortedAddrs(s.Snapshot()); !slices.Equal(got, c.wantAddrs) {
				t.Errorf("addrs = %#x, want %#x", got, c.wantAddrs)
			}
			if got := f.RegionReads; got != c.wantRegions {
				t.Errorf("RegionReads = %d, want %d (only matching regions may be read)", got, c.wantRegions)
			}
		})
	}
}
