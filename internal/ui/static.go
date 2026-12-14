package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"
)

// The files under /static: the stylesheet, the scripts, the fonts, and the
// icon. They are embedded in the binary, unless the server was given a
// source to read them from on every request.

// staticFiles returns the handler for /static/. For the embedded files it
// records the entity tags it answers with.
func (h *handler) staticFiles() (http.HandlerFunc, error) {
	static, err := fs.Sub(h.files, "static")
	if err == nil {
		// A source may hold no such directory.
		_, err = fs.Stat(static, ".")
	}
	if err != nil {
		return nil, err
	}
	if !h.live {
		if h.etags, err = staticETags(static); err != nil {
			return nil, err
		}
	}
	files := http.StripPrefix("/static/", http.FileServerFS(static))
	return func(w http.ResponseWriter, r *http.Request) {
		// Files only: no directory listings.
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		if h.live {
			// The file may change before the next request: the browser
			// keeps nothing.
			w.Header().Set("Cache-Control", "no-store")
			files.ServeHTTP(w, r)
			return
		}
		// The browser revalidates on every use, and the entity tag turns an
		// unchanged file into a 304 with no body. Embedded files carry no
		// modification time to compare instead.
		w.Header().Set("Cache-Control", "no-cache")
		if tag, ok := h.etags[strings.TrimPrefix(r.URL.Path, "/static/")]; ok {
			w.Header().Set("ETag", tag)
		}
		files.ServeHTTP(w, r)
	}, nil
}

// staticETags returns an entity tag for every static file, keyed by its
// path. A tag is derived from the file's content, so it changes exactly
// when the file does.
func staticETags(static fs.FS) (map[string]string, error) {
	tags := map[string]string{}
	err := fs.WalkDir(static, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(static, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		tags[path] = `"` + hex.EncodeToString(sum[:16]) + `"`
		return nil
	})
	return tags, err
}
