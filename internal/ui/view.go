package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
)

// What every page shares: the data the shell is drawn from, and the one
// place that decides whether a request gets a whole page or its part.

// navItem is a link in the tabs, a rail, a menu or the bottom bar.
type navItem struct {
	Title, URL string
	// Current is the value of aria-current: "page" for the page itself,
	// "true" for the workflow it is in, empty otherwise.
	Current string
	Planned bool
}

// railSection is one group in the left rail: a heading over its rows, or
// over a note saying what will be listed there.
type railSection struct {
	Title string
	Items []navItem
	Note  string
}

// crumb is one step of where a page is. The last has no URL.
type crumb struct{ Title, URL string }

// fact is one line of a list of facts.
type fact struct{ Name, Value string }

// detail is the right rail: what it says about what is in main. Its
// anatomy is always the same: the kind of thing, its title, then facts.
type detail struct {
	Kind, Title string
	Facts       []fact
}

// Theme is a set of colors a person can choose.
type Theme struct{ Name, Title string }

// Themes returns the themes the stylesheet has colors for. The first is
// the default, and its name is empty.
func Themes() []Theme {
	return []Theme{
		{"", "Cortex"},
		{"synapse", "Synapse"},
		{"gyrus", "Gyrus"},
		{"dendrite", "Dendrite"},
		{"myelin", "Myelin"},
		{"limbic", "Limbic"},
		{"caldera", "Caldera"},
		{"topofold", "Topofold"},
		{"kanagawa-wave", "Kanagawa Wave"},
		{"kanagawa-dragon", "Kanagawa Dragon"},
	}
}

// view is what the shell and a page are drawn from.
type view struct {
	// Title is the page's heading and the start of the window's title.
	Title   string
	Planned bool
	Version string
	// Workspace names the workspace the switcher shows.
	Workspace string
	// Workflow is the title of the workflow the page is in.
	Workflow string
	// Workflows are the ones the bottom bar and the switcher's menu hold.
	Workflows []navItem
	// More are the workflows behind the header's menu.
	More     []navItem
	Tabs     []navItem
	Rail     []railSection
	Location []crumb
	// Detail is the right rail. Nil means the page has none.
	Detail *detail
	// Action is a link beside the page's heading. Nil means none.
	Action *navItem
	Themes []Theme
	// Data is the page's own.
	Data any
}

// view returns what the shell shows for a page.
func (h *handler) view(p page) view {
	w := workflowOf(p.Workflow)
	v := view{
		Title: p.Title, Planned: p.Planned(), Version: h.opts.Version,
		Workspace: "Personal", Workflow: w.Title, Themes: Themes(),
		Location: []crumb{{Title: w.Title, URL: w.Home}, {Title: p.Title}},
	}
	for _, other := range workflows {
		item := navItem{Title: other.Title, URL: other.Home}
		if other.Key == w.Key {
			item.Current = "true"
		}
		if other.Bar {
			v.Workflows = append(v.Workflows, item)
		} else {
			v.More = append(v.More, item)
		}
	}

	groups := map[string]int{}
	for _, q := range h.pages {
		if q.Workflow != w.Key {
			continue
		}
		item := navItem{Title: q.Title, URL: q.Path, Planned: q.Planned()}
		if q.Path == p.Path {
			item.Current = "page"
		}
		if q.Tab {
			v.Tabs = append(v.Tabs, item)
			continue
		}
		at, ok := groups[q.Group]
		if !ok {
			at = len(v.Rail)
			groups[q.Group] = at
			v.Rail = append(v.Rail, railSection{Title: q.Group})
		}
		v.Rail[at].Items = append(v.Rail[at].Items, item)
	}
	v.Rail = append(v.Rail, w.Notes...)
	return v
}

// templates holds a template set for each page. Each has the layout and
// the shared parts, and defines "content".
type templates struct {
	planned, status, gallery, extension *template.Template
}

func parseTemplates(files fs.FS) (templates, error) {
	base, err := template.ParseFS(files, "templates/layout.html", "templates/components.html")
	if err != nil {
		return templates{}, fmt.Errorf("ui: parse templates: %w", err)
	}
	var t templates
	for name, into := range map[string]**template.Template{
		"planned": &t.planned, "status": &t.status, "gallery": &t.gallery, "extension": &t.extension,
	} {
		set, err := base.Clone()
		if err == nil {
			set, err = set.ParseFS(files, "templates/"+name+".html")
		}
		if err != nil {
			return templates{}, fmt.Errorf("ui: parse the %s page: %w", name, err)
		}
		*into = set
	}
	return t, nil
}

// show sends a page: whole to a browser, and to htmx only the parts that
// change, which it puts in place. It is the only place that asks who is
// asking. A page restored from the browser's history is asked for by htmx
// and needs the whole of it.
func (h *handler) show(w http.ResponseWriter, r *http.Request, pick func(templates) *template.Template, v view) {
	set := h.t
	if h.live {
		// The files may have changed since the last request.
		var err error
		if set, err = parseTemplates(h.files); err != nil {
			h.log.Error("parse templates", "error", err)
			http.Error(w, "The page's template could not be read. The server's log says why.", http.StatusInternalServerError)
			return
		}
	}
	t := pick(set)
	name := "layout"
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
		name = "partial"
	}
	// Rendered first, so a failure is an error page and not half a page.
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, v); err != nil {
		h.log.Error("render page", "page", v.Title, "error", err)
		http.Error(w, "The page could not be shown.", http.StatusInternalServerError)
		return
	}
	head := w.Header()
	head.Set("Content-Type", "text/html; charset=utf-8")
	head.Set("Cache-Control", "no-store")
	head.Add("Vary", "HX-Request")
	_, _ = w.Write(buf.Bytes())
}

// servePlanned shows a page that has its place and is not built: its
// heading and one unit that says what it will hold. It never shows made-up
// data, a table or a form.
func servePlanned(h *handler, p page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := h.view(p)
		v.Data = p.Holds
		h.show(w, r, func(t templates) *template.Template { return t.planned }, v)
	}
}

// serveExtension shows an extension's page inside the shell.
func serveExtension(ext Page) func(h *handler, p page) http.HandlerFunc {
	return func(h *handler, p page) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			body, err := ext.Body(r)
			if err != nil {
				// The cause stays in the log.
				h.log.Error("extension page", "extension", ext.Extension, "path", ext.Path, "error", err)
				http.Error(w, "The page could not be shown.", http.StatusInternalServerError)
				return
			}
			v := h.view(p)
			v.Data = body
			h.show(w, r, func(t templates) *template.Template { return t.extension }, v)
		}
	}
}
