package driver

import "testing"

func TestRegionFilterMatch(t *testing.T) {
	heap := Region{Start: 0x1000, End: 0x2000, Name: "[heap]"}
	stack := Region{Start: 0x2000, End: 0x3000, Name: "[stack]"}
	anon := Region{Start: 0x3000, End: 0x4000, Name: ""}
	lib := Region{Start: 0x4000, End: 0x5000, Name: "/system/lib64/libc.so"}

	cases := []struct {
		name   string
		region Region
		filter RegionFilter
		want   bool
	}{
		{"all accepts heap", heap, RegionFilter{Kind: RegionAll}, true},
		{"all accepts anon", anon, RegionFilter{Kind: RegionAll}, true},
		{"all accepts named lib", lib, RegionFilter{Kind: RegionAll}, true},
		{"all ignores custom bounds", lib, RegionFilter{Kind: RegionAll, Start: 0x9000, End: 0x9001}, true},

		{"heap accepts [heap]", heap, RegionFilter{Kind: RegionHeap}, true},
		{"heap rejects [stack]", stack, RegionFilter{Kind: RegionHeap}, false},
		{"heap rejects anon", anon, RegionFilter{Kind: RegionHeap}, false},

		{"stack accepts [stack]", stack, RegionFilter{Kind: RegionStack}, true},
		{"stack rejects [heap]", heap, RegionFilter{Kind: RegionStack}, false},

		{"anon accepts unnamed", anon, RegionFilter{Kind: RegionAnon}, true},
		{"anon rejects [heap]", heap, RegionFilter{Kind: RegionAnon}, false},
		{"anon rejects named lib", lib, RegionFilter{Kind: RegionAnon}, false},

		// RegionCustom keeps regions fully contained in [Start, End].
		{"custom strictly inside", heap, RegionFilter{Kind: RegionCustom, Start: 0x0, End: 0xFFFF}, true},
		{"custom exact bounds are inclusive", heap, RegionFilter{Kind: RegionCustom, Start: 0x1000, End: 0x2000}, true},
		{"custom start one byte too high", heap, RegionFilter{Kind: RegionCustom, Start: 0x1001, End: 0x2000}, false},
		{"custom end one byte too low", heap, RegionFilter{Kind: RegionCustom, Start: 0x1000, End: 0x1FFF}, false},
		{"custom region entirely below range", heap, RegionFilter{Kind: RegionCustom, Start: 0x5000, End: 0x6000}, false},
		{"custom region entirely above range", lib, RegionFilter{Kind: RegionCustom, Start: 0x0, End: 0x100}, false},
		{"custom partial overlap at the start", heap, RegionFilter{Kind: RegionCustom, Start: 0x1800, End: 0x2800}, false},
		{"custom partial overlap at the end", heap, RegionFilter{Kind: RegionCustom, Start: 0x0800, End: 0x1800}, false},
		{"custom empty range rejects everything", heap, RegionFilter{Kind: RegionCustom}, false},
		{"custom inverted range rejects", heap, RegionFilter{Kind: RegionCustom, Start: 0x3000, End: 0x1000}, false},
		{"custom zero-size region at start bound", Region{Start: 0x1000, End: 0x1000}, RegionFilter{Kind: RegionCustom, Start: 0x1000, End: 0x1000}, true},

		{"unknown filter value falls through to accept-all", lib, RegionFilter{Kind: 99}, true},
		{"negative filter value falls through to accept-all", lib, RegionFilter{Kind: -1}, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.filter.Match(c.region); got != c.want {
				t.Errorf("%+v.Match(%+v) = %v, want %v", c.filter, c.region, got, c.want)
			}
		})
	}
}

func TestRegionKindsAreDistinct(t *testing.T) {
	all := []RegionKind{RegionAll, RegionHeap, RegionStack, RegionAnon, RegionCustom}
	seen := make(map[RegionKind]bool, len(all))
	for _, f := range all {
		if seen[f] {
			t.Fatalf("duplicate RegionKind value %d", f)
		}
		seen[f] = true
	}
	if RegionAll != 0 {
		t.Errorf("RegionAll = %d, want 0 so the zero value means unfiltered", RegionAll)
	}
}
