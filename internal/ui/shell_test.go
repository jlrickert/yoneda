package ui_test

import (
	"errors"
	"html/template"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/ui"
)

// everything is a server with every page a server can have.
var everything = ui.Options{
	Version: "1.2.3", Gallery: true, Extensions: []string{"sample"},
	Pages: []ui.Page{
		{Extension: "sample", Title: "Overview", Body: sampleBody},
		{Extension: "sample", Path: "later", Title: "Later", Planned: true, Body: sampleBody},
	},
}

func sampleBody(*http.Request) (template.HTML, error) {
	return `<section class="unit"><div class="unit-body"><p>From the extension.</p></div></section>`, nil
}

// Rule: every page in the one list is served, and is in its workflow's
// tabs or in its rail, marked as the page it is.
func TestEveryPageHasAnAddressAndItsPlaceInTheNavigation(t *testing.T) {
	pages := ui.PagesFor(everything)
	require.NotEmpty(t, pages)
	h := serve(t, everything)
	seen := map[string]bool{}
	for _, p := range pages {
		require.False(t, seen[p.Path], "two pages at %s", p.Path)
		seen[p.Path] = true

		rec := ask(t, h, p.Path, nil)
		require.Equal(t, http.StatusOK, rec.Code, p.Path)
		body := rec.Body.String()
		require.Contains(t, body, "<title>"+p.Title+" - yoneda</title>", p.Path)
		require.Contains(t, body, "<h1>"+p.Title+"</h1>", p.Path)

		current := `<a href="` + p.Path + `" aria-current="page">` + p.Title
		place := between(t, body, `<aside class="rail" id="rail"`, `</aside>`)
		if p.Tab {
			place = between(t, body, `<div class="header-tabs" id="tabs">`, `</div>`)
		}
		require.Contains(t, place, current, "%s is not marked in its navigation", p.Path)
	}
}

// Rule: / and each workflow's own address lead to a page.
func TestTheRootAndEachWorkflowLeadToAPage(t *testing.T) {
	h := serve(t, everything)
	rec := ask(t, h, "/", nil)
	require.Equal(t, http.StatusSeeOther, rec.Code)
	require.Equal(t, ui.HomePath, rec.Header().Get("Location"))
	for from, to := range ui.WorkflowAddresses() {
		rec := ask(t, h, from, nil)
		if from == to {
			require.Equal(t, http.StatusOK, rec.Code, from)
			continue
		}
		require.Equal(t, http.StatusSeeOther, rec.Code, from)
		require.Equal(t, to, rec.Header().Get("Location"))
		require.Equal(t, http.StatusOK, ask(t, h, to, nil).Code, to)
	}
}

// Rule: a browser gets a whole page; htmx gets the page's part and the
// parts of the shell that say where the page is, with the same content. A
// page restored from the browser's history is whole again.
func TestAPageIsWholeForABrowserAndAPartForHTMX(t *testing.T) {
	h := serve(t, everything)
	for _, p := range ui.PagesFor(everything) {
		whole := ask(t, h, p.Path, nil)
		part := ask(t, h, p.Path, htmx)
		require.Equal(t, http.StatusOK, part.Code, p.Path)
		require.Contains(t, whole.Body.String(), "<!doctype html>")
		require.NotContains(t, part.Body.String(), "<!doctype html>", p.Path)
		require.NotContains(t, part.Body.String(), `class="shell"`, p.Path)
		require.Contains(t, part.Header().Values("Vary"), "HX-Request")

		main := between(t, whole.Body.String(), `<main id="main" tabindex="-1">`, `</main>`)
		require.Contains(t, part.Body.String(), strings.TrimSpace(main), "%s: the part differs from the page", p.Path)
		for _, id := range []string{"tabs", "rail", "detail", "bottom-bar"} {
			require.Contains(t, part.Body.String(), ` id="`+id+`" hx-swap-oob="innerHTML"`, p.Path)
		}

		restored := ask(t, h, p.Path, map[string]string{"HX-Request": "true", "HX-History-Restore-Request": "true"})
		require.Contains(t, restored.Body.String(), "<!doctype html>", p.Path)
	}
}

var (
	tableOrForm = regexp.MustCompile(`<(table|form|input|select|textarea)\b`)
)

// Rule: a planned page says so and shows nothing made up: no table and no
// form.
func TestAPlannedPageSaysSoAndShowsNothingMadeUp(t *testing.T) {
	h := serve(t, everything)
	planned := 0
	for _, p := range ui.PagesFor(everything) {
		main := between(t, ask(t, h, p.Path, nil).Body.String(), `<main id="main" tabindex="-1">`, `</main>`)
		if !p.Planned {
			head := between(t, main, `<header class="page-head">`, `</header>`)
			require.NotContains(t, head, "This page is not built yet.", p.Path)
			continue
		}
		planned++
		require.Contains(t, main, `<p class="planned">Planned. This page is not built yet.</p>`, p.Path)
		require.NotRegexp(t, tableOrForm, main, p.Path)
	}
	require.Positive(t, planned)
}

// Rule: a page with nothing to say beside itself has an empty right rail,
// with not even a space in it: the stylesheet gives main the room by that.
func TestThePagesRailIsEmptyUnlessThePageHasOne(t *testing.T) {
	h := serve(t, everything)
	empty := `<aside class="rail detail" id="detail" data-drawer aria-label="Details"></aside>`
	require.Contains(t, ask(t, h, "/admin", nil).Body.String(), empty)
	require.Contains(t, ask(t, h, "/admin", htmx).Body.String(), `<aside id="detail" hx-swap-oob="innerHTML"></aside>`)
	require.NotContains(t, ask(t, h, ui.GalleryPath, nil).Body.String(), empty)
}

// Rule: an extension's page is served inside the shell at
// /admin/ext/<extension>, and listed in the administration's rail under
// the extension's name.
func TestAnExtensionsPageIsServedAndListed(t *testing.T) {
	h := serve(t, everything)
	rec := ask(t, h, "/admin/ext/sample", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "From the extension.")
	require.Contains(t, rec.Body.String(), `class="shell"`)

	rail := between(t, ask(t, h, "/admin", nil).Body.String(), `<aside class="rail" id="rail"`, `</aside>`)
	require.Contains(t, rail, "<h2>sample</h2>")
	require.Contains(t, rail, `<a href="/admin/ext/sample">Overview</a>`)
	require.Contains(t, rail, `<a href="/admin/ext/sample/later">Later <span class="planned">planned</span></a>`)
}

// Rule: a page that cannot be served stops the server from starting, and a
// page that fails says nothing of why.
func TestAnExtensionsPageThatCannotBeServed(t *testing.T) {
	body := sampleBody
	for name, pages := range map[string][]ui.Page{
		"a name that is not an address": {{Extension: "Not/OK", Title: "T", Body: body}},
		"a path that is not an address": {{Extension: "sample", Path: "a/b", Title: "T", Body: body}},
		"no title":                      {{Extension: "sample", Body: body}},
		"no body":                       {{Extension: "sample", Title: "T"}},
		"two pages at one address":      {{Extension: "sample", Title: "T", Body: body}, {Extension: "sample", Title: "U", Body: body}},
	} {
		_, err := ui.Mount(ui.Options{Pages: pages})
		require.Error(t, err, name)
	}

	failing := ui.Options{Pages: []ui.Page{{Extension: "sample", Title: "T", Body: func(*http.Request) (template.HTML, error) {
		return "", errors.New("db.example.internal refused the connection")
	}}}}
	rec := get(t, failing, "/admin/ext/sample")
	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.NotContains(t, rec.Body.String(), "example.internal")
}

// Rule: static files are served with an entity tag and never as a listing.
func TestStaticFilesHaveAnEntityTagAndNoListing(t *testing.T) {
	h := serve(t, ui.Options{})
	rec := ask(t, h, "/static/app.css", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	tag := rec.Header().Get("ETag")
	require.NotEmpty(t, tag)
	require.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusNotModified, ask(t, h, "/static/app.css", map[string]string{"If-None-Match": tag}).Code)
	require.Equal(t, http.StatusNotFound, ask(t, h, "/static/fonts/", nil).Code)
}

// between returns what is in s after the first start and before the next
// end.
func between(t *testing.T, s, start, end string) string {
	t.Helper()
	_, after, ok := strings.Cut(s, start)
	require.True(t, ok, "no %q", start)
	inner, _, ok := strings.Cut(after, end)
	require.True(t, ok, "no %q after %q", end, start)
	return inner
}
