package cli

import "memdroid/internal/memory/inspect"

func dump(c *cmd) {
	addr, size, ok := c.promptRegion()
	if !ok {
		return
	}
	path := c.promptDefault("Output file", inspect.DefaultDumpFile)
	if err := inspect.DumpRegion(c.Driver, c.PID, addr, size, path); err != nil {
		c.printf("Dump failed: %v\n", err)
		return
	}
	c.printf("Dumped %d bytes from 0x%x to %s\n", size, addr, path)
}

func snapshotDiff(c *cmd) {
	addr, size, ok := c.promptRegion()
	if !ok {
		return
	}
	c.println("Taking snapshot A...")
	snapA, err := inspect.TakeSnapshot(c.Driver, c.PID, addr, size)
	if err != nil {
		c.printf("Snapshot failed: %v\n", err)
		return
	}
	c.printf("Snapshot A: %d bytes at 0x%x\n", len(snapA.Data), addr)
	c.prompt("Make changes in the target process, then press Enter...")
	c.println("Taking snapshot B...")
	snapB, err := inspect.TakeSnapshot(c.Driver, c.PID, addr, size)
	if err != nil {
		c.printf("Snapshot failed: %v\n", err)
		return
	}
	diffs, err := inspect.DiffSnapshots(snapA, snapB)
	if err != nil {
		c.printf("Diff failed: %v\n", err)
		return
	}
	if len(diffs) == 0 {
		c.println("No differences found")
		return
	}
	c.printf("Found %d changed bytes:\n", len(diffs))
	for _, d := range diffs[:min(len(diffs), maxRows)] {
		c.printf("  0x%x (+0x%x): 0x%02x -> 0x%02x\n", d.Addr, d.Offset, d.Before, d.After)
	}
	if len(diffs) >= maxRows {
		c.printf("  ... (%d total)\n", len(diffs))
	}
	path := c.prompt("Save diff to file [empty = skip]: ")
	if path == "" {
		return
	}
	if err := inspect.WriteDiff(diffs, addr, path); err != nil {
		c.printf("Write failed: %v\n", err)
		return
	}
	c.printf("Diff saved to %s\n", path)
}

func showMaps(c *cmd) {
	regions, err := c.Driver.ReadMaps(c.PID)
	if err != nil {
		c.printf("Failed to read maps: %v\n", err)
		return
	}
	for _, r := range regions {
		name := r.Name
		if name == "" {
			name = "[anon]"
		}
		c.printf("  0x%x - 0x%x  (%d KB)  %s\n", r.Start, r.End, (r.End-r.Start)/1024, name)
	}
}
