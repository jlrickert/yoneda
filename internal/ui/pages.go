package ui

import "net/http"

// The one list of pages. The routes, a workflow's tabs, the rails and the
// tests are all made from it, so they cannot differ.
//
// The addresses are provisional: they carry no namespace and no workspace
// name, because there are no accounts yet.

// workflow is one of the five areas of the interface. A page belongs to
// exactly one.
type workflow struct {
	Key, Title string
	// Path is the workflow's own address, and Home the page it leads to.
	Path, Home string
	// Bar puts the workflow in the bar along the bottom of a phone and in
	// the switcher's menu. The others are reached from the header's menu.
	Bar bool
	// Notes are rail sections that only say what will be listed there.
	Notes []railSection
}

var workflows = []workflow{
	{
		Key: "workspace", Title: "Workspace", Path: "/workspace", Home: HomePath, Bar: true,
		Notes: []railSection{
			{Title: "Pinned", Note: "What you pin in this workspace will be listed here."},
			{Title: "KEGs", Note: "The KEGs this workspace reads will be listed here."},
		},
	},
	{
		Key: "library", Title: "Library", Path: "/library", Home: "/library/workspaces", Bar: true,
		Notes: []railSection{
			{Title: "Namespaces", Note: "Your own namespace and the organizations you belong to will be listed here."},
		},
	},
	{
		Key: "explore", Title: "Explore", Path: "/explore", Home: "/explore/people", Bar: true,
		Notes: []railSection{
			{Title: "Sort", Note: "Ways to order what is public will be listed here."},
		},
	},
	{Key: "account", Title: "Account", Path: "/account", Home: "/account/profile"},
	{Key: "admin", Title: "Administration", Path: adminPath, Home: adminPath},
}

func workflowOf(key string) workflow {
	for _, w := range workflows {
		if w.Key == key {
			return w
		}
	}
	panic("ui: no workflow " + key)
}

// page is one page of the interface.
type page struct {
	Path, Title string
	// Workflow is the key of the workflow the page belongs to.
	Workflow string
	// Tab puts the page in its workflow's tabs, in the header. A page that
	// is not a tab is a row of the workflow's rail, under Group.
	Tab   bool
	Group string
	// Holds says what a planned page will hold. A page that is built has
	// none.
	Holds string
	// serve returns the page's handler.
	serve func(h *handler, p page) http.HandlerFunc
}

// Planned reports whether the page is not built yet.
func (p page) Planned() bool { return p.Holds != "" }

func planned(workflow, path, title, group, holds string) page {
	return page{Path: path, Title: title, Workflow: workflow, Tab: group == "", Group: group, Holds: holds, serve: servePlanned}
}

// allPages returns every page this server has: the core's, the gallery when
// it is on, and the extensions'.
func (h *handler) allPages() []page {
	const organization = "Organization"
	pages := []page{
		planned("workspace", HomePath, "Skills", "",
			"The skills this workspace uses, each with the log of what agents learned while using it."),
		planned("workspace", "/workspace/working-memory", "Working memory", "",
			"The scratch file of each conversation in this workspace."),
		planned("workspace", "/workspace/chats", "Chats", "",
			"The conversations held in this workspace, and a search over them."),
		planned("workspace", "/workspace/memory", "Memory", "",
			"The durable graph this workspace reads, and the drafts that wait for a person to apply them."),
		planned("workspace", "/workspace/settings", "Settings", "",
			"What this workspace sets: its defaults, its flights and its KEGs."),

		planned("library", "/library/workspaces", "Workspaces", "",
			"Your workspaces. A workspace is yours alone: it sets defaults, flights and KEGs across the namespaces you belong to."),
		planned("library", "/library/kegs", "KEGs", "",
			"The KEGs you can read, in your own namespace and in your organizations'."),
		planned("library", "/library/flights", "Flights", "",
			"The flights you can read, and the KEGs each one covers."),
		planned("library", "/library/skills", "Skills", "",
			"The skills of each namespace you belong to."),
		planned("library", "/library/organization/members", "Members", organization,
			"The people in an organization, and the role each one has."),
		planned("library", "/library/organization/groups", "Groups", organization,
			"An organization's groups of members."),
		planned("library", "/library/organization/policies", "Policies", organization,
			"The rules that say what a group may view and use."),
		planned("library", "/library/organization/grants", "Grants", organization,
			"What a person or a group was given outside a policy."),

		planned("explore", "/explore/people", "People", "",
			"The people with a public profile."),
		planned("explore", "/explore/namespaces", "Namespaces", "",
			"The public namespaces."),
		planned("explore", "/explore/kegs", "KEGs", "",
			"The public KEGs."),
		planned("explore", "/explore/flights", "Flights", "",
			"The public flights."),

		planned("account", "/account/profile", "Profile", "You",
			"Who you are here. Signing in is not built yet, so nobody is."),
		planned("account", "/account/preferences", "Preferences", "You",
			"What the interface remembers for you on every device. Until then, the appearance and the theme in the menu are remembered by this browser."),

		{Path: adminPath, Title: "Status", Workflow: "admin", Group: "Server", serve: serveStatus},
	}
	if h.opts.Gallery {
		pages = append(pages, page{Path: GalleryPath, Title: "Components", Workflow: "admin", Group: "Development", serve: serveGallery})
	}
	for _, ext := range h.opts.Pages {
		holds := ""
		if ext.Planned {
			holds = "This page is not built yet."
		}
		pages = append(pages, page{Path: ext.URL(), Title: ext.Title, Workflow: "admin", Group: ext.Extension, Holds: holds, serve: serveExtension(ext)})
	}
	return pages
}
