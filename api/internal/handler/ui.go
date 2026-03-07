package handler

import (
	"io/fs"
	"net/http"
	"strings"
)

// UI serves the embedded React SPA with fallback to index.html
// for client-side routing.
type UI struct {
	assets   fs.FS
	handler  http.Handler
}

// NewUI creates a UI handler from the given filesystem (typically embed.FS).
func NewUI(assets fs.FS) *UI {
	fileServer := http.FileServer(http.FS(assets))

	ui := &UI{assets: assets}
	ui.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			ui.serveIndex(w, r)
			return
		}
		// Try to open the file; if it doesn't exist, serve index.html for SPA routing
		if _, err := assets.Open(path); err != nil {
			ui.serveIndex(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
	return ui
}

func (u *UI) serveIndex(w http.ResponseWriter, r *http.Request) {
	f, err := u.assets.Open("index.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.ServeContent(w, r, "index.html", stat.ModTime(), f.(readSeeker))
}

type readSeeker interface {
	Read(p []byte) (n int, err error)
	Seek(offset int64, whence int) (int64, error)
}

// ServeHTTP implements http.Handler.
func (u *UI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u.handler.ServeHTTP(w, r)
}
