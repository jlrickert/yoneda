// Package ui serves yonedad's web interface: the shell every page is drawn
// in, the pages of the five workflows (most of them planned), the status
// page under /admin, and the static files under /static.
//
// Pages are server-rendered html/template files, embedded in the binary;
// there is no build step. A page is made of parts. A browser's first
// request gets a whole page, and after that htmx asks for the part that
// changes and puts it in place. With scripts off every page still works,
// whole. Every script and stylesheet is a file under /static, because the
// Content-Security-Policy yonedad sends allows nothing inline. A page is
// built only from the components the gallery shows (gallery.go).
//
// Nothing here is behind a sign-in yet, so no page shows anything
// sensitive or changes anything.
//
// DESIGN.md, at the repository's root, says how the interface is put
// together. The files: ui.go mounts the routes; pages.go lists every page;
// view.go holds what every page shares; each of the others holds the page
// its name says.
package ui

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jlrickert/yoneda/internal/migrations"
)

// embedded holds the templates and the static files, as a release has
// them.
//
//go:embed templates/*.html static
var embedded embed.FS

const (
	adminPath = "/admin"
	// GalleryPath is where the component gallery is served when it is on.
	GalleryPath = adminPath + "/components"
	// HomePath is where / leads: the first page of the Workspace workflow.
	HomePath = "/workspace/skills"
)

// Page is a page an extension adds under /admin.
type Page struct {
	// Extension is the name of the extension that owns the page.
	Extension string
	// Path is the page's address below /admin/ext/<Extension>. Empty means
	// that address itself.
	Path string
	// Title is the navigation label and the page heading.
	Title string
	// Planned marks a page that is not built yet, in the navigation and
	// under its heading.
	Planned bool
	// Body returns the page's content, which is placed inside the shell.
	Body func(r *http.Request) (template.HTML, error)
}

var segment = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidSegment reports whether s can be one part of an address: lower-case
// letters and digits in groups joined by single hyphens.
func ValidSegment(s string) bool { return segment.MatchString(s) }

// URL returns the page's address.
func (p Page) URL() string {
	u := adminPath + "/ext/" + p.Extension
	if p.Path != "" {
		u += "/" + p.Path
	}
	return u
}

// Options configures the interface.
type Options struct {
	// Version is yonedad's version string.
	Version string
	// Extensions names the build's extensions, in registration order.
	Extensions []string
	// Pages are the extensions' pages.
	Pages []Page
	// Ready reports whether the database answers. Nil means always ready.
	Ready func(context.Context) error
	// Migrations reads the state of the schema. Nil means unknown.
	Migrations func(context.Context) (migrations.Status, error)
	// Gallery serves the component gallery at GalleryPath, for people
	// developing the interface.
	Gallery bool
	// Source, when it is set, is read on every request in place of the
	// files embedded in the binary: templates/ and static/ at its root. It
	// is for people developing the interface, who then see a change to a
	// template, the stylesheet or a script by loading the page again.
	Source fs.FS
	// Logger receives what a page cannot show: why a check failed.
	Logger *slog.Logger
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
}

type handler struct {
	opts    Options
	log     *slog.Logger
	now     func() time.Time
	started time.Time
	pages   []page
	t       templates
	etags   map[string]string
	// files is where the templates and the static files are read from.
	// live says they are read again on every request.
	files  fs.FS
	live   bool
	status statusCache
}

// Mount returns the function that adds the interface's routes to a router.
// It fails when an extension's page cannot be served: a name or a path that
// is not an address, a page with no title or body, or two pages at one
// address.
func Mount(opts Options) (func(chi.Router), error) {
	h := &handler{opts: opts, log: opts.Logger, now: opts.Now}
	if h.log == nil {
		h.log = slog.New(slog.DiscardHandler)
	}
	if h.now == nil {
		h.now = time.Now
	}
	h.started = h.now()

	seen := map[string]bool{}
	for _, p := range opts.Pages {
		switch {
		case !ValidSegment(p.Extension):
			return nil, fmt.Errorf("ui: extension name %q cannot be part of an address", p.Extension)
		case p.Path != "" && !ValidSegment(p.Path):
			return nil, fmt.Errorf("ui: extension %s: page path %q cannot be part of an address", p.Extension, p.Path)
		case p.Title == "" || p.Body == nil:
			return nil, fmt.Errorf("ui: extension %s: page %q needs a title and a body", p.Extension, p.Path)
		case seen[p.URL()]:
			return nil, fmt.Errorf("ui: extension %s: two pages at %s", p.Extension, p.URL())
		}
		seen[p.URL()] = true
	}

	h.files = embedded
	if opts.Source != nil {
		h.files, h.live = opts.Source, true
	}
	// Parsed now even when they are read again on every request, so that a
	// source that is not the interface's files stops the server here.
	t, err := parseTemplates(h.files)
	if err != nil {
		return nil, err
	}
	h.t = t
	h.pages = h.allPages()

	static, err := h.staticFiles()
	if err != nil {
		return nil, fmt.Errorf("ui: read the static files: %w", err)
	}

	return func(r chi.Router) {
		r.Get("/static/*", static)
		r.Get("/", redirect(HomePath))
		for _, w := range workflows {
			if w.Home != w.Path {
				r.Get(w.Path, redirect(w.Home))
			}
		}
		for _, p := range h.pages {
			r.Get(p.Path, p.serve(h, p))
		}
	}, nil
}

func redirect(to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusSeeOther) }
}
