package cli

import (
	"strconv"
	"strings"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

func setValueType(c *cmd) {
	names := search.ValueTypeNames()
	labels := make([]string, len(names))
	choices := make(map[string]string, len(names))
	for i, name := range names {
		key := strconv.Itoa(i + 1)
		labels[i] = key + "=" + name
		choices[key] = name
	}
	c.println("Types:", strings.Join(labels, "  "))
	vt, err := search.ParseValueType(choices[c.prompt("Type: ")])
	if err != nil {
		c.println("Invalid type")
		return
	}
	c.st.SetValueType(vt)
	c.println("Search session reset for new type")
}

func searchFiltered(c *cmd) {
	c.println("Region: 1=all  2=heap  3=stack  4=anon  5=custom range")
	var filter driver.RegionFilter
	var customStart, customEnd uintptr
	switch c.prompt("Region: ") {
	case "2":
		filter = driver.RegionHeap
	case "3":
		filter = driver.RegionStack
	case "4":
		filter = driver.RegionAnon
	case "5":
		filter = driver.RegionCustom
		var ok bool
		if customStart, ok = c.parseAddr("Start address (hex): "); !ok {
			return
		}
		if customEnd, ok = c.parseAddr("End address (hex): "); !ok {
			return
		}
	default:
		filter = driver.RegionAll
	}
	runValueSearch(c, filter, customStart, customEnd)
}

func showCandidates(c *cmd) {
	candidates, total, vt := c.Session.TypedPage(0, maxRows)
	for _, candidate := range candidates {
		c.printf("  0x%x = %s\n", candidate.Addr, search.FormatValue(candidate.Value, vt))
	}
	if total > len(candidates) {
		c.printf("  ... (%d total)\n", total)
	}
}

func searchValue(c *cmd) {
	runValueSearch(c, driver.RegionAll, 0, 0)
}

func runValueSearch(c *cmd, region driver.RegionFilter, start, end uintptr) {
	val, ok := c.parseValue("Value: ")
	if !ok {
		return
	}
	sess := c.Session
	if err := sess.SearchTyped(val, c.ValueType, region, start, end); err != nil {
		c.printf("Search failed: %v\n", err)
		return
	}
	summary := sess.Summary()
	c.printf("Found %d addresses\n", summary.Candidates)
	if summary.Truncated {
		c.println("Candidate limit reached; narrow the value or region.")
	}
}

func filterAction(mode search.FilterMode) action {
	return func(c *cmd) {
		var value []byte
		if mode == search.FilterValue {
			var ok bool
			if value, ok = c.parseValue("Value: "); !ok {
				return
			}
		}
		if err := c.Session.Filter(mode, value); err != nil {
			c.printf("Filter failed: %v\n", err)
			return
		}
		c.printf("Remaining: %d addresses\n", c.Session.CandidateCount())
	}
}

func resetSearch(c *cmd) {
	if c.Session != nil {
		c.Session.Reset()
	}
	c.println("Search session reset")
}

func searchByPattern(c *cmd) {
	pat, err := search.ParsePattern(c.prompt("Pattern (e.g. FF 00 ?? 01): "))
	if err != nil {
		c.printf("Invalid pattern: %v\n", err)
		return
	}
	result, err := c.Session.SearchPattern(pat)
	if err != nil {
		c.printf("Pattern search failed: %v\n", err)
		return
	}
	c.printScanResult(result)
}

func searchByString(enc search.StringEncoding) action {
	label := "String (UTF-8): "
	if enc == search.EncodingUTF16LE {
		label = "String (UTF-16LE): "
	}
	return func(c *cmd) {
		result, err := c.Session.SearchString(c.prompt(label), enc)
		if err != nil {
			c.printf("Search failed: %v\n", err)
			return
		}
		c.printScanResult(result)
	}
}

func (c *Console) printScanResult(result search.PatternResult) {
	for _, m := range result.Matches {
		c.printf("  Found at 0x%x\n", m.Addr)
	}
	c.printf("Total: %d results\n", len(result.Matches))
	if result.Truncated {
		c.printf("(stopped at the %d-result limit — narrow the pattern for more)\n", search.PatternMaxResults)
	}
}
