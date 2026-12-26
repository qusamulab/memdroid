package webui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
)

// Every browser entry point and transitive module import must survive embedding
// in the single binary with the MIME types that browsers require for modules.
func TestEmbeddedAssetGraph(t *testing.T) {
	handler, err := Handler([]string{"int32", "bytes"})
	if err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`(?:src|href)="(/[^"\s]+)"`)
	imports := regexp.MustCompile(`from ['"](\.{1,2}/[^'"]+)['"]`)
	visited := make(map[string]bool)
	var visit func(string)
	visit = func(url string) {
		t.Helper()
		if visited[url] {
			return
		}
		visited[url] = true
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, url, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: status %d", url, recorder.Code)
		}
		content := recorder.Body.String()
		if strings.HasSuffix(url, ".js") {
			if !strings.Contains(recorder.Header().Get("Content-Type"), "javascript") {
				t.Errorf("%s: invalid module MIME type", url)
			}
			for _, match := range imports.FindAllStringSubmatch(content, -1) {
				visit(path.Join(path.Dir(url), match[1]))
			}
		} else if url == "/styles.css" {
			if !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/css") {
				t.Error("invalid stylesheet MIME type")
			}
			names, err := fs.Glob(assets, "styles/*.css")
			if err != nil || len(names) == 0 {
				t.Fatalf("stylesheet sources: %v, %v", names, err)
			}
			for _, name := range names {
				data, err := assets.ReadFile(name)
				if err != nil || !strings.Contains(content, string(data)) {
					t.Errorf("missing stylesheet %s", name)
				}
			}
		} else if url == "/" {
			for _, match := range links.FindAllStringSubmatch(content, -1) {
				visit(match[1])
			}
		}
	}
	visit("/")
	if !visited["/styles.css"] || !visited["/js/app.js"] {
		t.Fatal("UI did not reference an external stylesheet and module entry point")
	}
	if err := fs.WalkDir(assets, "static", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && !visited["/"+strings.TrimPrefix(name, "static/")] {
			t.Errorf("embedded asset is unreachable: %s", name)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedPanelsAndValueTypes(t *testing.T) {
	handler, err := Handler([]string{"int32", "custom & type"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	page := rec.Body.String()
	if !strings.Contains(page, "<option>custom &amp; type</option>") || strings.Contains(page, "<option>bytes</option>") {
		t.Error("value type options do not match the supplied list")
	}
	ids := make(map[string]bool)
	for _, m := range regexp.MustCompile(`\bid="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if ids[m[1]] {
			t.Errorf("duplicate id %q", m[1])
		}
		ids[m[1]] = true
	}
	links := make(map[string]bool)
	for _, m := range regexp.MustCompile(`data-panel="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		links[m[1]] = true
		if !ids["panel-"+m[1]] {
			t.Errorf("navigation refers to missing panel %q", m[1])
		}
	}
	panels, err := fs.Glob(assets, "templates/panels/*.html")
	if err != nil || len(panels) == 0 {
		t.Fatalf("panel templates: %v, %v", panels, err)
	}
	for _, file := range panels {
		name := strings.TrimSuffix(path.Base(file), ".html")
		if !links[name] {
			t.Errorf("no navigation for %s", file)
		}
	}
}
