package cli

import (
	"fmt"
	"strconv"
	"strings"

	"memdroid/internal/memory/pointer"
)

func pointerScan(c *cmd) {
	addr, ok := c.parseAddr("Target address (hex): ")
	if !ok {
		return
	}
	depthStr := c.prompt("Max depth [default: 5]: ")
	maxDepth := pointer.DefaultMaxDepth
	if depthStr != "" {
		if v, err := strconv.Atoi(depthStr); err == nil && v > 0 {
			maxDepth = v
		}
	}
	offsetStr := c.prompt(fmt.Sprintf("Max offset [default: 0x%x]: ", pointer.DefaultMaxOffset))
	maxOffset := uintptr(pointer.DefaultMaxOffset)
	if offsetStr != "" {
		if v, err := strconv.ParseUint(offsetStr, 0, 64); err == nil {
			maxOffset = uintptr(v)
		}
	}
	c.println("Scanning... (this may take a while)")
	result, err := pointer.Scan(c.Driver, c.PID, addr, maxDepth, maxOffset)
	if err != nil {
		c.printf("Pointer scan failed: %v\n", err)
		return
	}
	if len(result.Chains) == 0 {
		c.println("No pointer chains found")
		return
	}
	c.printf("Found %d chains:\n", len(result.Chains))
	for i, chain := range result.Chains {
		c.printf("  [%d] %s\n", i+1, pointer.FormatChain(chain))
	}
}

func pointerResolve(c *cmd) {
	label := c.prompt("Module name (e.g. libil2cpp.so): ")
	if label == "" {
		c.println("Module name required")
		return
	}
	var baseOffset uintptr
	if s := c.prompt("Base offset (hex, e.g. 0x1234): "); s != "" {
		v, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 64)
		if err != nil {
			c.println("Invalid base offset")
			return
		}
		baseOffset = uintptr(v)
	}
	offsetsStr := c.prompt("Offsets (comma-separated hex, e.g. 0x10,0x20,0x8): ")
	if offsetsStr == "" {
		c.println("Offsets required")
		return
	}
	offsets, err := parseOffsetList(offsetsStr)
	if err != nil {
		c.println(err)
		return
	}
	chain := pointer.Chain{
		BaseLabel:  label,
		BaseOffset: baseOffset,
		Offsets:    offsets,
	}
	resolved, err := pointer.ResolveChain(c.Driver, c.PID, chain)
	if err != nil {
		c.printf("Resolve failed: %v\n", err)
		return
	}
	c.printf("Resolved address: 0x%x\n", resolved)
}

func parseOffsetList(s string) ([]int64, error) {
	parts := strings.Split(s, ",")
	offsets := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.ParseInt(p, 0, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid offset %q: %w", p, err)
		}
		offsets = append(offsets, v)
	}
	return offsets, nil
}
