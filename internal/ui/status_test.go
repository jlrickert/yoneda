package ui_test

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/migrations"
	"github.com/jlrickert/yoneda/internal/ui"
)

// Rule: the status page says what the server is and whether it can serve.
func TestStatusShowsTheServer(t *testing.T) {
	rec := get(t, ui.Options{
		Version: "1.2.3", Extensions: []string{"sample"},
		Migrations: func(context.Context) (migrations.Status, error) { return migrations.Status{Version: 7}, nil },
	}, "/admin")
	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	require.Contains(t, body, "<code>1.2.3</code>")
	require.Contains(t, body, `<span class="state ok">ready</span>`)
	require.Contains(t, body, `<span class="state ok">current, at version 7</span>`)
	require.Contains(t, body, "<code>sample</code>")
}

// Rule: the status page shows a state and never the cause of a failure.
// The page needs no sign-in, and an error can name a host or a role.
func TestStatusNeverShowsWhyACheckFailed(t *testing.T) {
	cause := errors.New("dial db.example.internal: password authentication failed for user owner")
	rec := get(t, ui.Options{
		Ready:      func(context.Context) error { return cause },
		Migrations: func(context.Context) (migrations.Status, error) { return migrations.Status{}, cause },
	}, "/admin")
	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	require.Contains(t, body, `<span class="state err">not ready</span>`)
	require.Contains(t, body, `<span class="state">unknown</span>`)
	require.NotContains(t, body, "example.internal")
	require.NotContains(t, body, "password")
}

// Rule: pending migrations are counted, as a warning.
func TestStatusCountsPendingMigrations(t *testing.T) {
	rec := get(t, ui.Options{
		Migrations: func(context.Context) (migrations.Status, error) { return migrations.Status{Pending: 2}, nil },
	}, "/admin")
	require.Contains(t, rec.Body.String(), `<span class="state warn">2 pending</span>`)
}

// Rule: however many people open the status page, the database is checked
// at most once every two seconds.
func TestStatusChecksAreShared(t *testing.T) {
	var checks atomic.Int32
	now := time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC)
	h := serve(t, ui.Options{
		Ready: func(context.Context) error { checks.Add(1); return nil },
		Now:   func() time.Time { return now },
	})
	for range 5 {
		require.Equal(t, http.StatusOK, ask(t, h, "/admin", nil).Code)
	}
	require.EqualValues(t, 1, checks.Load())

	now = now.Add(3 * time.Second)
	require.Contains(t, ask(t, h, "/admin", nil).Body.String(), "Checked at 2026-01-05 09:30:03 UTC")
	require.EqualValues(t, 2, checks.Load())
}
