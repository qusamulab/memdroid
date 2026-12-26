package api

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/memory/inspect"
)

// maxSnapshotRegionBytes bounds one snapshot; app.State bounds their total.
const maxSnapshotRegionBytes = 16 << 20

func (h *handler) snapshotTake(r *http.Request, target app.Target) (any, error) {
	addr, size, err := decodeSnapshotRegion(r)
	if err != nil {
		return nil, err
	}
	data, err := target.Driver.ReadRegion(target.PID, addr, size)
	if err != nil {
		return nil, failed("read region", err)
	}
	if err := h.state.SetSnapshotFor(target, addr, data); err != nil {
		return nil, conflict(err)
	}
	return success(fields{"addr": hexAddr(addr), "size": len(data)}), nil
}

func (h *handler) snapshotDiff(r *http.Request, target app.Target) (any, error) {
	addr, size, err := decodeSnapshotRegion(r)
	if err != nil {
		return nil, err
	}
	prev, err := h.state.SnapshotFor(target, addr)
	if err != nil {
		return nil, conflict(err)
	}
	if prev == nil {
		return nil, badRequestf("no snapshot taken for this address — call /api/snapshot/take first")
	}
	cur, err := target.Driver.ReadRegion(target.PID, addr, size)
	if err != nil {
		return nil, failed("read region", err)
	}

	diffs, err := inspect.DiffSnapshots(
		&inspect.Snapshot{Addr: addr, Data: prev},
		&inspect.Snapshot{Addr: addr, Data: cur},
	)
	if err != nil {
		return nil, failed("diff", err)
	}

	type entry struct {
		Addr   hexAddr `json:"addr"`
		Offset int     `json:"offset"`
		Before int     `json:"before"`
		After  int     `json:"after"`
	}
	out := convert(diffs, func(d inspect.DiffEntry) entry {
		return entry{Addr: hexAddr(d.Addr), Offset: d.Offset, Before: int(d.Before), After: int(d.After)}
	})
	return fields{"total": len(out), "diffs": out}, nil
}

// decodeSnapshotRegion reads the {addr, size} body shared by the snapshot
// endpoints.
func decodeSnapshotRegion(r *http.Request) (addr uintptr, size int, err error) {
	req, err := decodeJSON[struct {
		Addr string `json:"addr"`
		Size int    `json:"size"`
	}](r)
	if err != nil {
		return 0, 0, err
	}
	if addr, err = parseAddr(req.Addr); err != nil {
		return 0, 0, err
	}
	return addr, req.Size, checkSize(req.Size, maxSnapshotRegionBytes)
}
