package inspect

import (
	"bufio"
	"fmt"

	"memdroid/internal/driver"
)

// Snapshot holds a captured memory region for comparison.
type Snapshot struct {
	Addr uintptr
	Data []byte
}

// TakeSnapshot reads size bytes from addr and returns a Snapshot.
func TakeSnapshot(drv driver.Driver, pid int, addr uintptr, size int) (*Snapshot, error) {
	data, err := drv.ReadRegion(pid, addr, size)
	if err != nil {
		return nil, fmt.Errorf("snapshot 0x%x: %w", addr, err)
	}
	return &Snapshot{Addr: addr, Data: data}, nil
}

// DiffEntry represents a single byte difference between two snapshots.
type DiffEntry struct {
	Offset int
	Addr   uintptr
	Before byte
	After  byte
}

// DiffSnapshots compares two snapshots of the same base address and returns all
// differing bytes. Bytes past the end of the shorter snapshot are ignored.
func DiffSnapshots(a, b *Snapshot) ([]DiffEntry, error) {
	if a.Addr != b.Addr {
		return nil, fmt.Errorf("diff: base address mismatch (0x%x vs 0x%x)", a.Addr, b.Addr)
	}
	var diffs []DiffEntry
	for i := range min(len(a.Data), len(b.Data)) {
		if a.Data[i] != b.Data[i] {
			diffs = append(diffs, DiffEntry{
				Offset: i,
				Addr:   a.Addr + uintptr(i),
				Before: a.Data[i],
				After:  b.Data[i],
			})
		}
	}
	return diffs, nil
}

// WriteDiff writes a human-readable diff report to the given path.
func WriteDiff(diffs []DiffEntry, baseAddr uintptr, path string) error {
	return writeFile(path, func(w *bufio.Writer) {
		_, _ = fmt.Fprintf(w, "Snapshot diff: %d bytes changed (base: 0x%x)\n", len(diffs), baseAddr)
		_, _ = fmt.Fprintf(w, "%-18s  %-8s  %-6s  %-6s\n", "Address", "Offset", "Before", "After")
		_, _ = fmt.Fprintf(w, "%-18s  %-8s  %-6s  %-6s\n", "──────────────────", "────────", "──────", "──────")
		for _, d := range diffs {
			_, _ = fmt.Fprintf(w, "0x%016x  +0x%-5x  0x%02x    0x%02x\n", d.Addr, d.Offset, d.Before, d.After)
		}
	})
}
