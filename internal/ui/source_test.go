package ui_test

import (
	"io/fs"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/ui"
)

// source returns the interface's own files, copied into memory where a
// test can change them as a person editing them would.
func source(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	require.NoError(t, fs.WalkDir(os.DirFS("."), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // a file of this package
		if err != nil {
			return err
		}
		files[path] = &fstest.MapFile{Data: data}
		return nil
	}))
	require.Contains(t, files, "templates/layout.html")
	return files
}

// Rule: with a source, a template changed between two requests changes the
// next page, and without one a page comes from the files in the binary.
func TestATemplateChangedInTheSourceShowsOnTheNextRequest(t *testing.T) {
	files := source(t)
	h := serve(t, ui.Options{Source: files})
	require.Contains(t, ask(t, h, "/workspace/skills", nil).Body.String(), "What this page will hold")

	files["templates/planned.html"] = &fstest.MapFile{Data: []byte(`{{define "content"}}<p>Edited just now.</p>{{end}}`)}
	body := ask(t, h, "/workspace/skills", nil).Body.String()
	require.Contains(t, body, "<p>Edited just now.</p>")
	require.NotContains(t, body, "What this page will hold")

	// The shell is a template too.
	layout := string(files["templates/layout.html"].Data)
	require.Contains(t, layout, "Skip to the content")
	files["templates/layout.html"] = &fstest.MapFile{Data: []byte(strings.Replace(layout, "Skip to the content", "Straight to the page", 1))}
	require.Contains(t, ask(t, h, "/workspace/skills", nil).Body.String(), "Straight to the page")

	embedded := serve(t, ui.Options{})
	require.Contains(t, ask(t, embedded, "/workspace/skills", nil).Body.String(), "What this page will hold")
}

// Rule: with a source, a static file changed between two requests is
// served changed, and the browser is told to keep nothing.
func TestAStaticFileChangedInTheSourceIsServedChanged(t *testing.T) {
	files := source(t)
	h := serve(t, ui.Options{Source: files})
	first := ask(t, h, "/static/app.css", nil)
	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, "no-store", first.Header().Get("Cache-Control"))
	require.Empty(t, first.Header().Get("ETag"))

	files["static/app.css"] = &fstest.MapFile{Data: []byte("body { color: var(--ink); }")}
	second := ask(t, h, "/static/app.css", nil)
	require.Equal(t, "body { color: var(--ink); }", second.Body.String())

	require.Equal(t, http.StatusNotFound, ask(t, h, "/static/fonts/", nil).Code)
}

// Rule: a template that cannot be parsed answers 500 without saying why,
// and the page is back on the request after it is fixed.
func TestABrokenTemplateInTheSourceDoesNotStopTheServer(t *testing.T) {
	files := source(t)
	good := files["templates/planned.html"]
	h := serve(t, ui.Options{Source: files})

	files["templates/planned.html"] = &fstest.MapFile{Data: []byte(`{{define "content"}}{{.NoSuch | nosuchfunction}}{{end}}`)}
	broken := ask(t, h, "/workspace/skills", nil)
	require.Equal(t, http.StatusInternalServerError, broken.Code)
	require.NotContains(t, broken.Body.String(), "nosuchfunction")

	files["templates/planned.html"] = good
	require.Equal(t, http.StatusOK, ask(t, h, "/workspace/skills", nil).Code)
}

// Rule: a source that does not hold the interface's files stops the server
// from starting.
func TestASourceWithoutTheInterfacesFilesIsRefused(t *testing.T) {
	_, err := ui.Mount(ui.Options{Source: fstest.MapFS{"readme.txt": &fstest.MapFile{Data: []byte("not it")}}})
	require.Error(t, err)

	files := source(t)
	for name := range files {
		if strings.HasPrefix(name, "static/") {
			delete(files, name)
		}
	}
	_, err = ui.Mount(ui.Options{Source: files})
	require.Error(t, err)
}
