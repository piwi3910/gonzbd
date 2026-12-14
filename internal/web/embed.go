// Package web serves the React frontend that Vite builds into dist/.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Handler serves the built frontend, falling back to index.html for client-side
// routes. When the frontend has not been built, it says so instead of 404ing.
func Handler() http.Handler {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the embed path is a compile-time constant
	}
	return handler(sub)
}

// ServiceWorker is the file name of the push service worker. It is served
// from the root of the UI, so its scope is the whole app (and the base path
// the app is mounted under), and it is never cached: a browser checks it for
// changes at least daily, and a stale worker would keep an old click handler.
// The policy the app sets (CSP) allows it: worker-src falls back to child-src,
// which is 'self'.
const ServiceWorker = "sw.js"

// Manifest is the file name of the web app manifest (GONZBD-193). Its
// addresses are relative to itself, so it installs the app below any base
// path. A browser only accepts it as JSON, so it is never the index.html a
// missing file would fall back to.
const Manifest = "manifest.webmanifest"

// CSP is the Content-Security-Policy of the app's own pages. It limits only what a
// frame (and a worker) may load to gonzbd's own addresses, which is what keeps a
// plugin page, shown in a sandboxed frame, from navigating that frame to a page on
// another site and having it speak to the plugin bridge (GONZBD-198). Every other
// kind of load stays as it was.
const CSP = "frame-src 'self'; child-src 'self'"

func handler(sub fs.FS) http.Handler {
	files := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", CSP)
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if _, err := fs.Stat(sub, path); err == nil {
				switch path {
				case ServiceWorker:
					w.Header().Set("Cache-Control", "no-cache")
				case Manifest:
					w.Header().Set("Content-Type", "application/manifest+json")
					w.Header().Set("Cache-Control", "no-cache")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			http.Error(w, "frontend not built: run `make web`", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
}
