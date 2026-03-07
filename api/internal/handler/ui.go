package handler

import (
	"io/fs"
	"net/http"
	"strings"
)

// UI serves the embedded React SPA with fallback to index.html
// for client-side routing.
type UI struct {
	handler http.Handler
}

// NewUI creates a UI handler from the given filesystem (typically embed.FS).
func NewUI(assets fs.FS) *UI {
	fileServer := http.FileServer(http.FS(assets))

	return &UI{
		handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// If the path contains a dot, serve it directly (static asset).
			// Otherwise, serve index.html for SPA client-side routing.
			path := r.URL.Path
			if path == "/" || !strings.Contains(path, ".") {
				r.URL.Path = "/index.html"
			}
			fileServer.ServeHTTP(w, r)
		}),
	}
}

// ServeHTTP implements http.Handler.
func (u *UI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u.handler.ServeHTTP(w, r)
}
