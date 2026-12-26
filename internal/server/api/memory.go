package api

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/memory/inspect"
	"memdroid/internal/memory/modify"
)

const (
	maxHexdumpBytes = 4096
	maxDumpBytes    = 256 << 20
)

func (h *handler) memoryModify(r *http.Request, target app.Target) (any, error) {
	addr, val, err := decodeAddrValue(r, target.ValueType)
	if err != nil {
		return nil, err
	}
	if err := h.state.UndoStack.WithUndo(target.Driver, target.PID, addr, val); err != nil {
		return nil, failed("modify", err)
	}
	return success(fields{"addr": hexAddr(addr), "undo_depth": h.state.UndoStack.Depth()}), nil
}

// memoryWriteString overwrites a string in place with raw UTF-8 bytes.
func (h *handler) memoryWriteString(r *http.Request, target app.Target) (any, error) {
	addr, value, err := decodeAddrString(r)
	if err != nil {
		return nil, err
	}
	if value == "" {
		return nil, badRequestf("value required")
	}
	if err := modify.WriteString(target.Driver, target.PID, addr, value); err != nil {
		return nil, failed("write string", err)
	}
	return success(fields{"addr": hexAddr(addr), "bytes": len(value)}), nil
}

func (h *handler) memoryUndo(*http.Request) (any, error) {
	if err := h.state.UndoStack.Undo(); err != nil {
		return nil, badRequest(err)
	}
	return success(fields{"undo_depth": h.state.UndoStack.Depth()}), nil
}

func (h *handler) memoryHexdump(r *http.Request, target app.Target) (any, error) {
	addr, err := parseAddr(r.URL.Query().Get("addr"))
	if err != nil {
		return nil, err
	}
	size := queryInt(r, "size", 0, 1)
	if err := checkSize(size, maxHexdumpBytes); err != nil {
		return nil, err
	}
	data, err := target.Driver.ReadRegion(target.PID, addr, size)
	if err != nil {
		return nil, failed("read region", err)
	}

	type line struct {
		Offset int     `json:"offset"`
		Addr   hexAddr `json:"addr"`
		Hex    string  `json:"hex"`
		ASCII  string  `json:"ascii"`
	}
	lines := convert(inspect.HexLines(addr, data), func(l inspect.HexLine) line {
		return line{Offset: l.Offset, Addr: hexAddr(l.Addr), Hex: l.Hex, ASCII: l.ASCII}
	})
	return fields{"addr": hexAddr(addr), "size": len(data), "hex_lines": lines}, nil
}

// memoryDump writes a region to a file on the host running memdroid.
func (h *handler) memoryDump(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Addr string `json:"addr"`
		Size int    `json:"size"`
		Path string `json:"path"`
	}](r)
	if err != nil {
		return nil, err
	}
	addr, err := parseAddr(req.Addr)
	if err != nil {
		return nil, err
	}
	if err := checkSize(req.Size, maxDumpBytes); err != nil {
		return nil, err
	}
	path, err := h.resolvePath(req.Path, inspect.DefaultDumpFile)
	if err != nil {
		return nil, err
	}
	if err := inspect.DumpRegion(target.Driver, target.PID, addr, req.Size, path); err != nil {
		return nil, failed("dump", err)
	}
	return success(fields{"path": path, "size": req.Size}), nil
}
