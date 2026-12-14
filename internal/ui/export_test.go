package ui

// PageInfo is what a test may know of a page in the one list.
type PageInfo struct {
	Path, Title, Workflow string
	Tab, Planned          bool
}

// PagesFor returns the pages a server with these options has.
func PagesFor(opts Options) []PageInfo {
	h := &handler{opts: opts}
	var out []PageInfo
	for _, p := range h.allPages() {
		out = append(out, PageInfo{Path: p.Path, Title: p.Title, Workflow: p.Workflow, Tab: p.Tab, Planned: p.Planned()})
	}
	return out
}

// WorkflowAddresses returns each workflow's own address and the page it
// leads to.
func WorkflowAddresses() map[string]string {
	out := map[string]string{}
	for _, w := range workflows {
		out[w.Path] = w.Home
	}
	return out
}
