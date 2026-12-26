package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidSavedSessionLoadsNothing(t *testing.T) {
	for _, session := range []string{
		`{"pid":1,"value_type":999,"candidates":{}}`,
		`{"pid":0,"value_type":0,"candidates":{}}`,
		`{"pid":1,"value_type":0,"candidates":{"invalid":"AQAAAA=="}}`,
		`{"pid":1,"value_type":0,"candidates":{"0x1000":"AQ=="}}`,
	} {
		t.Run(session, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "state.json")
			data := `{"version":2,"bookmarks":[{"addr":4096,"label":"new","vtype":0}],"session":` + session + `}`
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if bookmarks, session, err := LoadState(path); err == nil || bookmarks != nil || session != nil {
				t.Fatalf("invalid session accepted: %v, %v, %v", bookmarks, session, err)
			}
		})
	}
}
func TestLegacyBookmarksRemainReadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"bookmarks":[{"addr":4096,"label":"saved","vtype":0}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	bookmarks, session, err := LoadState(path)
	if err != nil || len(bookmarks) != 1 || session != nil {
		t.Fatalf("LoadState = %v, %v, %v; want one bookmark and no session", bookmarks, session, err)
	}
}
