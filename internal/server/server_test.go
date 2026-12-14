package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/server"
)

func TestHealthz(t *testing.T) {
	h := server.New(server.Options{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "ok\n", rec.Body.String())
	require.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
	require.Contains(t, rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
}

func TestMountsAddRoutes(t *testing.T) {
	h := server.New(server.Options{Mounts: []func(chi.Router){
		func(r chi.Router) {
			r.Get("/extra", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("extra")) })
		},
	}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/extra", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "extra", rec.Body.String())
	// Mounted routes get the same security headers as built-in ones.
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
}

// Rule: /readyz answers 503 while the readiness check fails, and never says
// why: the cause stays in the log.
func TestReadyzReportsTheCheckWithoutItsCause(t *testing.T) {
	var failing error
	h := server.New(server.Options{Ready: func(context.Context) error { return failing }})
	get := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
		return rec
	}

	rec := get()
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "ready\n", rec.Body.String())

	failing = errors.New("db: connect to db.example.internal:5432: refused")
	rec = get()
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	require.Equal(t, "not ready\n", rec.Body.String())
}
