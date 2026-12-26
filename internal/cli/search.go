package cli

import (
	"fmt"
	"strconv"
	"strings"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

func setValueType(c *cmd) {
	names := search.ValueTypeNames()
	labels := make([]string, len(names))
	for i, name := range names {
		labels[i] = fmt.Sprintf("%d=%s", i+1, name)
	}
	c.println("Types:", strings.Join(labels, "  "))
	n, err := strconv.Atoi(c.prompt("Type: "))
	vt := search.ValueType(n - 1)
	if err != nil || !vt.Valid() {
		c.println("Invalid type")
		return
	}
	c.st.SetValueType(vt)
	c.println("Search session reset for new type")
}

func searchFiltered(c *cmd) {
	c.println("Region: 1=all  2=heap  3=stack  4=anon  5=custom range")
	var filter driver.RegionFilter
	switch c.prompt("Region: ") {
	case "2":
		filter.Kind = driver.RegionHeap
	case "3":
		filter.Kind = driver.RegionStack
	case "4":
		filter.Kind = driver.RegionAnon
	case "5":
		filter.Kind = driver.RegionCustom
		var ok bool
		if filter.Start, ok = c.promptAddr("Start address (hex): "); !ok {
			return
		}
		if filter.End, ok = c.promptAddr("End address (hex): "); !ok {
			return
		}
	}
	runValueSearch(c, filter)
}

func showCandidates(c *cmd) {
	candidates, total, vt := c.Session.Page(0, maxRows)
	for _, candidate := range candidates {
		c.printf("  0x%x = %s\n", candidate.Addr, search.FormatValue(candidate.Value, vt))
	}
	if total > len(candidates) {
		c.printf("  ... (%d total)\n", total)
	}
}

func searchValue(c *cmd) {
	runValueSearch(c, driver.RegionFilter{})
}

func runValueSearch(c *cmd, filter driver.RegionFilter) {
	val, ok := c.promptValue("Value: ")
	if !ok {
		return
	}
	if err := c.Session.Search(val, c.ValueType, filter); err != nil {
		c.printf("Search failed: %v\n", err)
		return
	}
	summary := c.Session.Summary()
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
			if value, ok = c.promptValue("Value: "); !ok {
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
