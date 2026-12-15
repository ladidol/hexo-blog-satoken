package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"strings"
)

// Only index regular files from the built Vue tree, never the source tree.
func previewHandler(root, name string, api http.Handler) (http.Handler, error) {
	dist := filepath.Join(root, name, "dist")
	files := make(map[string]string)
	err := filepath.WalkDir(dist, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			rel, err := filepath.Rel(dist, file)
			if err != nil {
				return err
			}
			files["/"+filepath.ToSlash(rel)] = file
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("preview %s: %w", name, err)
	}
	index := files["/index.html"]
	if index == "" {
		return nil, fmt.Errorf("missing %s/index.html; build both frontends first", dist)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/api" || strings.HasPrefix(p, "/api/") {
			req := r.Clone(r.Context())
			req.URL.Path = strings.TrimPrefix(p, "/api")
			req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, "/api")
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}
			req.RequestURI = req.URL.RequestURI()
			api.ServeHTTP(w, req)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		file := files[p]
		if file == "" {
			// Vue history routes need index.html, but missing assets must still fail.
			if path.Ext(p) != "" {
				http.NotFound(w, r)
				return
			}
			file = index
		}
		if file == index {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFile(w, r, file)
	}), nil
}
