package driver

// Region represents a readable/writable memory-mapped region.
type Region struct {
	Start, End uintptr
	Name       string
}

// RegionKind is the category of regions a RegionFilter selects.
type RegionKind int

const (
	RegionAll    RegionKind = iota
	RegionHeap              // [heap]
	RegionStack             // [stack]
	RegionAnon              // anonymous (no name)
	RegionCustom            // fully contained in a custom address range
)

// RegionFilter restricts which memory regions are scanned. The zero value
// accepts every region.
type RegionFilter struct {
	Kind RegionKind
	// Start and End bound a RegionCustom filter; other kinds ignore them.
	Start, End uintptr
}

// Match reports whether r satisfies the filter.
func (f RegionFilter) Match(r Region) bool {
	switch f.Kind {
	case RegionHeap:
		return r.Name == "[heap]"
	case RegionStack:
		return r.Name == "[stack]"
	case RegionAnon:
		return r.Name == ""
	case RegionCustom:
		return r.Start >= f.Start && r.End <= f.End
	default:
		return true
	}
}
