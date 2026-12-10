// Package web serves the React app (built by "npm run build" into web/dist).
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// files holds the web/dist folder, put inside the Go program when it is built.
// "all:" also takes files whose name starts with "." or "_".
// dist always has placeholder.txt, so the build works before the first "npm run build".
//
//go:embed all:dist
var files embed.FS

// Handler serves real files (js, css...) from dist, and index.html for any other path,
// so React Router can show the right page for /tv, /cashier, /zone, /admin.
func Handler() http.Handler {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err) // cannot happen: "dist" is in the embed line above
	}
	fileServer := http.FileServerFS(dist)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isFile(dist, r.URL.Path) {
			fileServer.ServeHTTP(w, r)
			return
		}
		serveIndex(w, dist)
	})
}

// isFile says if the path is a real file in dist (not a folder, not a page like /tv).
func isFile(dist fs.FS, path string) bool {
	info, err := fs.Stat(dist, strings.TrimPrefix(path, "/"))
	return err == nil && !info.IsDir()
}

// serveIndex sends index.html, or a short message if the frontend was not built yet.
func serveIndex(w http.ResponseWriter, dist fs.FS) {
	page, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		http.Error(w, "frontend not built: run \"npm run build\" in frontend/", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}
