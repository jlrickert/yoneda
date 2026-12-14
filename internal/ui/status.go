package ui

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"
)

// The status page, at /admin: what this server is and whether it can
// serve. It shows a state and never the cause of a failure, which goes to
// the log: the page is open to whoever reaches the listen address.

// statusShared is how long one check of the database answers every
// request. The page needs no sign-in, so its cost must not grow with the
// number of people who open it.
const statusShared = 2 * time.Second

// checkTimeout bounds one check.
const checkTimeout = 2 * time.Second

// shown is a state as a page shows it: words, and the variant of the
// state component.
type shown struct{ Text, Class string }

type statusData struct {
	Version, Started, Checked string
	Database, Schema          shown
	Extensions                []string
}

type statusCache struct {
	mu   sync.Mutex
	at   time.Time
	data statusData
}

func (h *handler) readStatus(ctx context.Context) statusData {
	h.status.mu.Lock()
	defer h.status.mu.Unlock()
	now := h.now()
	if !h.status.at.IsZero() && now.Sub(h.status.at) < statusShared {
		return h.status.data
	}
	// The check outlives the request that started it: its answer is for
	// everyone who asks in the next moments.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkTimeout)
	defer cancel()

	const stamp = "2006-01-02 15:04:05 UTC"
	d := statusData{
		Version: h.opts.Version, Started: h.started.UTC().Format(stamp), Checked: now.UTC().Format(stamp),
		Database: shown{"ready", "ok"}, Schema: shown{"unknown", ""},
		Extensions: h.opts.Extensions,
	}
	if h.opts.Ready != nil {
		if err := h.opts.Ready(ctx); err != nil {
			h.log.Warn("status: readiness check failed", "error", err)
			d.Database = shown{"not ready", "err"}
		}
	}
	if h.opts.Migrations != nil {
		switch st, err := h.opts.Migrations(ctx); {
		case err != nil:
			h.log.Warn("status: reading the schema failed", "error", err)
		case st.Pending > 0:
			d.Schema = shown{fmt.Sprintf("%d pending", st.Pending), "warn"}
		default:
			d.Schema = shown{fmt.Sprintf("current, at version %d", st.Version), "ok"}
		}
	}
	h.status.at, h.status.data = now, d
	return d
}

func serveStatus(h *handler, p page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := h.view(p)
		v.Data = h.readStatus(r.Context())
		h.show(w, r, func(t templates) *template.Template { return t.status }, v)
	}
}
