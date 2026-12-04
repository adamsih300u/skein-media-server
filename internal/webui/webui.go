// Package webui serves the Skein web client, built by `make web` into
// ./dist and embedded in the binary so one image ships everything.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Prefix is where the client is mounted.
const Prefix = "/web/"

//go:embed all:dist
var dist embed.FS

// Register mounts the client at /web/ and redirects / to it.
func Register(mux *http.ServeMux) {
	sub, _ := fs.Sub(dist, "dist")
	mux.Handle("GET "+Prefix, http.StripPrefix(Prefix, spa(sub)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, Prefix, http.StatusFound)
	})
}

// spa serves real files, and index.html for client-side routes.
func spa(root fs.FS) http.Handler {
	files := http.FileServerFS(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name != "" && name != "." && exists(root, name) {
			if strings.HasPrefix(name, "assets/") {
				// Vite fingerprints asset names, so they never change.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		index, err := fs.ReadFile(root, "index.html")
		if err != nil {
			http.Error(w, "web client not built: run `make web`", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}

func exists(root fs.FS, name string) bool {
	st, err := fs.Stat(root, name)
	return err == nil && !st.IsDir()
}
