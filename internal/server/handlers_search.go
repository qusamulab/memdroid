package server

import (
	"context"
	"errors"
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

// parseRegionFilter maps the optional region selector in a search request.
func parseRegionFilter(name, start, end string) (driver.RegionFilter, error) {
	switch name {
	case "", "all":
		return driver.RegionFilter{Kind: driver.RegionAll}, nil
	case "heap":
		return driver.RegionFilter{Kind: driver.RegionHeap}, nil
	case "stack":
		return driver.RegionFilter{Kind: driver.RegionStack}, nil
	case "anon":
		return driver.RegionFilter{Kind: driver.RegionAnon}, nil
	case "custom":
		return parseCustomRegion(start, end)
	}
	return driver.RegionFilter{}, badRequestf("unknown region %s (use: all, heap, stack, anon, custom)", name)
}

func parseCustomRegion(startStr, endStr string) (driver.RegionFilter, error) {
	start, err := parseAddr(startStr)
	if err != nil {
		return driver.RegionFilter{}, err
	}
	end, err := parseAddr(endStr)
	if err != nil {
		return driver.RegionFilter{}, err
	}
	if end <= start {
		return driver.RegionFilter{}, badRequestf("region end must be greater than start")
	}
	return driver.RegionFilter{Kind: driver.RegionCustom, Start: start, End: end}, nil
}

func (h *handler) searchValue(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Value       string `json:"value"`
		Type        string `json:"type"`
		Region      string `json:"region"`
		RegionStart string `json:"region_start"`
		RegionEnd   string `json:"region_end"`
	}](r)
	if err != nil {
		return nil, err
	}

	vt := target.ValueType
	if req.Type != "" {
		if vt, err = search.ParseValueType(req.Type); err != nil {
			return nil, badRequest(err)
		}
	}
	val, err := parseValue(req.Value, vt)
	if err != nil {
		return nil, err
	}
	filter, err := parseRegionFilter(req.Region, req.RegionStart, req.RegionEnd)
	if err != nil {
		return nil, err
	}

	if err := target.Session.Search(val, vt, filter); err != nil {
		return nil, searchError("search", err)
	}
	return candidateCount(target.Session), nil
}

func (h *handler) searchPattern(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Pattern string `json:"pattern"`
	}](r)
	if err != nil {
		return nil, err
	}
	pattern, err := search.ParsePattern(req.Pattern)
	if err != nil {
		return nil, badRequest(err)
	}
	if len(pattern) > search.MaxPatternBytes {
		return nil, badRequestf("pattern exceeds candidate byte budget")
	}
	result, err := target.Session.SearchPattern(pattern)
	if err != nil {
		return nil, searchError("pattern search", err)
	}
	return patternCount(result), nil
}

func (h *handler) searchString(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Value    string `json:"value"`
		Encoding string `json:"encoding"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Value == "" {
		return nil, badRequestf("empty string")
	}
	enc, err := search.ParseStringEncoding(req.Encoding)
	if err != nil {
		return nil, badRequest(err)
	}
	if len(search.StringBytes(req.Value, enc)) > search.MaxPatternBytes {
		return nil, badRequestf("string exceeds candidate byte budget")
	}
	result, err := target.Session.SearchString(req.Value, enc)
	if err != nil {
		return nil, searchError("string search", err)
	}
	return patternCount(result), nil
}

func (h *handler) searchFilter(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Mode  string `json:"mode"`
		Value string `json:"value"`
	}](r)
	if err != nil {
		return nil, err
	}
	mode, err := search.ParseFilterMode(req.Mode)
	if err != nil {
		return nil, badRequest(err)
	}
	var value []byte
	if mode == search.FilterValue {
		if value, err = parseValue(req.Value, target.Session.Type()); err != nil {
			return nil, err
		}
	}
	if err := target.Session.Filter(mode, value); err != nil {
		if isSearchConflict(err) {
			return nil, conflict(err)
		}
		return nil, badRequest(err)
	}
	return candidateCount(target.Session), nil
}

func (h *handler) searchReset(*http.Request) (any, error) {
	if sess := h.state.GetSession(); sess != nil {
		sess.Reset()
	}
	return success(nil), nil
}

func candidateCount(sess *search.Session) fields {
	summary := sess.Summary()
	return fields{"candidates": summary.Candidates, "truncated": summary.Truncated}
}

// patternCount reports a result already committed to the captured session.
func patternCount(result search.PatternResult) fields {
	return fields{
		"count":      len(result.Matches),
		"candidates": len(result.Matches),
		"truncated":  result.Truncated,
	}
}

func isSearchConflict(err error) bool {
	return errors.Is(err, search.ErrSearchConflict) || errors.Is(err, search.ErrSearchBusy)
}

// searchError separates scans interrupted by another operation from failures.
func searchError(op string, err error) error {
	if isSearchConflict(err) || errors.Is(err, context.Canceled) {
		return conflict(err)
	}
	return failed(op, err)
}
