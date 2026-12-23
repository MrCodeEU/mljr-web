package layout

import (
	"mljr-web/ui/basecoat"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type Tab struct {
	Slug  string
	Label string
	Body  g.Node
}

type TabsProps struct {
	Signal  string // id prefix, unique per page (default "tab"); kept for source compatibility
	Default string // default active slug (defaults to first tab)
	Attrs   []g.Node
}

// Tabs renders an accessible tablist (Basecoat): roving focus, arrow keys,
// Home/End. The page needs basecoat scripts (layout.PageProps.Basecoat).
func Tabs(p TabsProps, tabs []Tab) g.Node {
	id := p.Signal
	if id == "" {
		id = "tab"
	}
	active := 0
	bt := make([]basecoat.Tab, len(tabs))
	for i, t := range tabs {
		if t.Slug == p.Default {
			active = i
		}
		bt[i] = basecoat.Tab{Label: t.Label, Panel: t.Body}
	}
	n := basecoat.Tabs(id, active, bt...)
	if len(p.Attrs) == 0 {
		return n
	}
	return h.Div(g.Group(p.Attrs), n)
}
