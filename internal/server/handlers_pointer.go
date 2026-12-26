package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/memory/pointer"
)

func (h *handler) pointerScan(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Addr      string `json:"addr"`
		MaxDepth  int    `json:"max_depth"`
		MaxOffset int    `json:"max_offset"`
	}](r)
	if err != nil {
		return nil, err
	}
	addr, err := parseAddr(req.Addr)
	if err != nil {
		return nil, err
	}
	if req.MaxOffset < 0 {
		return nil, badRequestf("max_offset must not be negative")
	}
	result, err := pointer.Scan(target.Driver, target.PID, addr, req.MaxDepth, uintptr(req.MaxOffset))
	if err != nil {
		return nil, failed("pointer scan", err)
	}

	type entry struct {
		Base       hexAddr `json:"base"`
		Label      string  `json:"label"`
		BaseOffset hexAddr `json:"base_offset"`
		Offsets    []int64 `json:"offsets"`
		Path       string  `json:"path"`
	}
	chains := convert(result.Chains, func(c pointer.Chain) entry {
		return entry{
			Base:       hexAddr(c.BaseAddr),
			Label:      c.BaseLabel,
			BaseOffset: hexAddr(c.BaseOffset),
			Offsets:    c.Offsets,
			Path:       pointer.FormatChain(c),
		}
	})
	return fields{"target": hexAddr(addr), "chains": chains}, nil
}

func (h *handler) pointerResolve(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Label      string  `json:"label"`
		BaseOffset string  `json:"base_offset"`
		Offsets    []int64 `json:"offsets"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Label == "" || len(req.Offsets) == 0 {
		return nil, badRequestf("label and offsets required")
	}
	chain := pointer.Chain{BaseLabel: req.Label, Offsets: req.Offsets}
	if req.BaseOffset != "" {
		if chain.BaseOffset, err = parseAddr(req.BaseOffset); err != nil {
			return nil, err
		}
	}
	resolved, err := pointer.ResolveChain(target.Driver, target.PID, chain)
	if err != nil {
		return nil, failed("resolve chain", err)
	}
	return fields{
		"resolved":    hexAddr(resolved),
		"label":       chain.BaseLabel,
		"base_offset": hexAddr(chain.BaseOffset),
		"offsets":     chain.Offsets,
		"path":        pointer.FormatChain(chain),
	}, nil
}
