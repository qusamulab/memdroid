// Package webui serves the browser interface embedded in the memdroid binary.
package webui

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"time"
)

//go:embed static templates styles
var assets embed.FS

// Handler builds the page and stylesheet once at startup. Splitting the source
// into panels and styles does not add requests or require a frontend build.
func Handler(valueTypes []string) (http.Handler, error) {
	page, err := template.ParseFS(assets, "templates/index.html", "templates/panels/*.html")
	if err != nil {
		return nil, err
	}
	var index bytes.Buffer
	if err := page.Execute(&index, struct{ ValueTypes []string }{valueTypes}); err != nil {
		return nil, err
	}

	var css bytes.Buffer
	// Preserve the cascade, with responsive overrides last.
	for _, name := range []string{"base", "layout", "components", "activity", "responsive"} {
		part, err := assets.ReadFile("styles/" + name + ".css")
		if err != nil {
			return nil, err
		}
		css.Write(part)
	}

	static, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, err
	}
	files := http.FileServer(http.FS(static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index.Bytes()))
		case "/styles.css":
			http.ServeContent(w, r, "styles.css", time.Time{}, bytes.NewReader(css.Bytes()))
		default:
			files.ServeHTTP(w, r)
		}
	}), nil
}
