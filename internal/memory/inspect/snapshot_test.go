package inspect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffSnapshotsAndWriteDiff(t *testing.T) {
	before := &Snapshot{Addr: 0x1000, Data: []byte{1, 2, 3, 4}}
	after := &Snapshot{Addr: 0x1000, Data: []byte{1, 9, 3}} // the last byte is not compared

	diffs, err := DiffSnapshots(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0] != (DiffEntry{Offset: 1, Addr: 0x1001, Before: 2, After: 9}) {
		t.Fatalf("diffs = %+v", diffs)
	}

	path := filepath.Join(t.TempDir(), "out.diff")
	if err := WriteDiff(diffs, 0x1000, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Snapshot diff: 1 bytes changed (base: 0x1000)\n",
		"0x0000000000001001  +0x1      0x02    0x09\n",
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("report is missing %q:\n%s", want, data)
		}
	}

	if _, err := DiffSnapshots(before, &Snapshot{Addr: 0x2000}); err == nil {
		t.Error("snapshots of different addresses were compared")
	}
}
