package overlay

import (
	"mljr-web/ui/basecoat"
	"mljr-web/ui/icon"

	g "maragu.dev/gomponents"
)

type DropdownItem struct {
	Label   string
	Href    string // if set, renders <a>; otherwise a menu item
	OnClick string // Datastar expression
	Icon    string // icon name (e.g. "lucide:edit")
	Content g.Node // overrides Icon+Label rendering when set (e.g. avatar + name row)
	Variant string // "danger" for destructive items
	Divider bool   // render a divider before this item
}

type DropdownProps struct {
	Signal string // id prefix, unique per page (default "dd")
	Align  string // "left" (default) | "right"
	Label  string // accessible name of the trigger; required for icon/avatar triggers
	Attrs  []g.Node
}

// Dropdown renders a trigger button and a Basecoat menu: arrow keys, Escape,
// outside click and Tab-away close it. trigger must not be interactive itself
// (it is placed inside the button). The page needs basecoat scripts
// (layout.PageProps.Basecoat).
func Dropdown(p DropdownProps, trigger g.Node, items ...DropdownItem) g.Node {
	id := p.Signal
	if id == "" {
		id = "dd"
	}
	nodes := make([]g.Node, 0, len(items)*2)
	for _, it := range items {
		if it.Divider {
			nodes = append(nodes, basecoat.MenuSeparator())
		}
		var ic g.Node
		if it.Icon != "" {
			ic = icon.Icon(it.Icon)
		}
		nodes = append(nodes, basecoat.Item(basecoat.ItemProps{
			Label: it.Label, Href: it.Href, Icon: ic, Content: it.Content,
			OnClick: it.OnClick, Danger: it.Variant == "danger",
		}))
	}
	align := ""
	if p.Align == "right" {
		align = "end"
	}
	return basecoat.DropdownMenuNode(id, trigger, "ghost", align, p.Label, nodes...)
}
