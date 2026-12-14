package ui_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/ui"
)

// serve returns the interface a server with these options has.
func serve(t *testing.T, opts ui.Options) http.Handler {
	t.Helper()
	mount, err := ui.Mount(opts)
	require.NoError(t, err)
	r := chi.NewRouter()
	mount(r)
	return r
}

// get asks for a page as a browser does.
func get(t *testing.T, opts ui.Options, path string) *httptest.ResponseRecorder {
	t.Helper()
	return ask(t, serve(t, opts), path, nil)
}

// ask asks a handler for a page, with the headers given.
func ask(t *testing.T, h http.Handler, path string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// htmx is what htmx sends once the shell is loaded.
var htmx = map[string]string{"HX-Request": "true"}
