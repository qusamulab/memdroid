package store

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"memdroid/internal/memory/search"
)

const (
	stateFilePerms = 0o600
	stateVersion   = 2
	maxStateBytes  = 64 << 20

	// DefaultStateFile is the filename used when the CLI or API is asked to
	// save/load without an explicit path.
	DefaultStateFile = "memdroid.json"
)

type savedBookmark struct {
	Addr  uint64 `json:"addr"`
	Label string `json:"label"`
	VType int    `json:"vtype"`
}

type savedSession struct {
	Identity   string            `json:"identity,omitempty"`
	Truncated  bool              `json:"truncated,omitempty"`
	PID        int               `json:"pid"`
	ValueType  int               `json:"value_type"`
	Candidates map[string][]byte `json:"candidates"`
}

type saveFile struct {
	Version   int             `json:"version"`
	Bookmarks []savedBookmark `json:"bookmarks"`
	Session   *savedSession   `json:"session,omitempty"`
}

// SaveState serializes bookmarks and the active search session, if any, to a
// JSON file.
func SaveState(path string, bookmarks []Bookmark, s *search.Session) error {
	sf := saveFile{Version: stateVersion}
	for _, b := range bookmarks {
		sf.Bookmarks = append(sf.Bookmarks, savedBookmark{
			Addr:  uint64(b.Addr),
			Label: b.Label,
			VType: int(b.VType),
		})
	}
	if s != nil {
		sf.Session = encodeSession(s.Export())
	}

	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, stateFilePerms)
}

// LoadState reads the bookmarks and the search session, which is nil when none
// was saved. The caller must bind a driver to the session before searching.
func LoadState(path string) ([]Bookmark, *search.Session, error) {
	sf, err := readStateFile(path)
	if err != nil {
		return nil, nil, err
	}
	bookmarks, err := decodeBookmarks(sf.Bookmarks)
	if err != nil {
		return nil, nil, err
	}
	if sf.Session == nil {
		return bookmarks, nil, nil
	}
	saved, err := decodeSession(sf.Session)
	if err != nil {
		return nil, nil, err
	}
	return bookmarks, search.Restore(saved), nil
}

func readStateFile(path string) (saveFile, error) {
	var sf saveFile
	f, err := os.Open(path)
	if err != nil {
		return sf, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxStateBytes+1))
	if err != nil {
		return sf, err
	}
	if len(data) > maxStateBytes {
		return sf, fmt.Errorf("state file exceeds 64 MiB")
	}
	if err := json.Unmarshal(data, &sf); err != nil {
		return sf, err
	}
	if sf.Version < 0 || sf.Version > stateVersion {
		return sf, fmt.Errorf("unsupported state file version %d (expected %d)", sf.Version, stateVersion)
	}
	return sf, nil
}

func decodeBookmarks(saved []savedBookmark) ([]Bookmark, error) {
	out := make([]Bookmark, 0, len(saved))
	for _, b := range saved {
		vt, err := decodeValueType(b.VType)
		if err != nil {
			return nil, err
		}
		out = append(out, Bookmark{Addr: uintptr(b.Addr), Label: b.Label, VType: vt})
	}
	return out, nil
}

// encodeSession returns nil when there are no candidates worth saving.
func encodeSession(s search.Saved) *savedSession {
	if len(s.Candidates) == 0 {
		return nil
	}
	out := &savedSession{
		PID:        s.PID,
		ValueType:  int(s.ValueType),
		Identity:   s.Identity,
		Truncated:  s.Truncated,
		Candidates: make(map[string][]byte, len(s.Candidates)),
	}
	for addr, val := range s.Candidates {
		out.Candidates["0x"+strconv.FormatUint(uint64(addr), 16)] = val
	}
	return out
}

// decodeSession checks the same limits a live search enforces, since the file
// may have been edited or produced elsewhere.
func decodeSession(s *savedSession) (search.Saved, error) {
	vt, err := decodeValueType(s.ValueType)
	if err != nil {
		return search.Saved{}, err
	}
	if s.PID <= 0 {
		return search.Saved{}, fmt.Errorf("saved session PID must be positive")
	}
	if len(s.Candidates) > search.MaxCandidates {
		return search.Saved{}, fmt.Errorf("saved candidate count exceeds limit")
	}
	totalBytes := 0
	candidates := make(map[uintptr][]byte, len(s.Candidates))
	for key, val := range s.Candidates {
		addr, err := strconv.ParseUint(key, 0, 64)
		if err != nil {
			return search.Saved{}, fmt.Errorf("invalid candidate address %q: %w", key, err)
		}
		if len(val) == 0 || (vt.Size() != 0 && len(val) != vt.Size()) {
			return search.Saved{}, fmt.Errorf("invalid candidate width at %s", key)
		}
		totalBytes += len(val)
		if totalBytes > search.MaxCandidateBytes {
			return search.Saved{}, fmt.Errorf("saved candidate bytes exceed limit")
		}
		candidates[uintptr(addr)] = val
	}
	return search.Saved{
		PID:        s.PID,
		ValueType:  vt,
		Identity:   s.Identity,
		Candidates: candidates,
		Truncated:  s.Truncated,
	}, nil
}

func decodeValueType(n int) (search.ValueType, error) {
	vt := search.ValueType(n)
	if !vt.Valid() {
		return 0, fmt.Errorf("unknown value type %q", vt)
	}
	return vt, nil
}
