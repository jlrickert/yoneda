package ui

import (
	"html/template"
	"net/http"
)

// The component gallery: every component of the interface, in each of its
// states, on one page. It is the reference for anyone writing a page, an
// extension's included, and a test fails when the stylesheet has a class
// the gallery does not show. The data is made up and fixed.

type galleryRow struct {
	Name, Kind, Updated string
	State               shown
}

type galleryData struct {
	Rows []galleryRow
}

var gallerySample = galleryData{
	Rows: []galleryRow{
		{"release-checklist", "Skill", "2026-01-05", shown{"in use", "ok"}},
		{"meeting-notes", "Skill", "2026-01-04", shown{"needs review", "warn"}},
		{"old-import", "Skill", "2025-11-30", shown{"failed", "err"}},
	},
}

func serveGallery(h *handler, p page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := h.view(p)
		v.Action = &navItem{Title: "A page-head action", URL: GalleryPath + "#unit"}
		v.Detail = &detail{
			Kind: "Skill", Title: "release-checklist",
			Facts: []fact{{"Namespace", "example"}, {"Updated", "2026-01-05"}, {"Learnings", "12"}},
		}
		v.Data = gallerySample
		h.show(w, r, func(t templates) *template.Template { return t.gallery }, v)
	}
}
