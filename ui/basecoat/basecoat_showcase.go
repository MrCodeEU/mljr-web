//go:build showcase

package basecoat

import (
	"mljr-web/ui/registry"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

const cat = "basecoat"

func page(n ...g.Node) g.Node {
	return h.Div(h.Style("padding:1.5rem;min-height:18rem"), Scripts(), g.Group(n))
}

func init() {
	registry.Register(&registry.Component{
		Slug: "bc-tabs", Name: "Tabs (Basecoat)", Category: cat,
		Summary: "Pilot: Basecoat tablist with roving focus and arrow-key navigation, themed with the Swiss raised-key look.",
		Code: `basecoat.Tabs("demo", 0,
    basecoat.Tab{Label: "Account", Panel: h.P(g.Text("Account settings."))},
    basecoat.Tab{Label: "Password", Panel: h.P(g.Text("Change password."))},
)`,
		Render: func(map[string]string) g.Node {
			return page(Tabs("bc-demo-tabs", 0,
				Tab{Label: "Account", Panel: h.P(g.Text("Account settings."))},
				Tab{Label: "Password", Panel: h.P(g.Text("Change your password."))},
				Tab{Label: "Billing", Panel: h.P(g.Text("Invoices and plans."))},
			))
		},
	})
	registry.Register(&registry.Component{
		Slug: "bc-dialog", Name: "Dialog (Basecoat)", Category: cat,
		Summary: "Pilot: native <dialog> opened through Datastar (no inline handlers). Escape, backdrop click and close button dismiss it.",
		Code: `basecoat.Dialog(basecoat.DialogProps{
    ID: "demo", Trigger: "Open dialog", Title: "Edit profile", Description: "Make changes here.",
}, h.P(g.Text("Body")), nil)`,
		Render: func(map[string]string) g.Node {
			return page(Dialog(DialogProps{ID: "bc-demo-dialog", Trigger: "Open dialog", Title: "Edit profile",
				Description: "Make changes to your profile here."}, h.P(g.Text("Focus is trapped and Escape closes it.")), nil))
		},
	})
	registry.Register(&registry.Component{
		Slug: "bc-select", Name: "Select (Basecoat)", Category: cat,
		Summary: "Pilot: listbox select with typeahead and keyboard navigation; value lands in a hidden input for forms.",
		Code:    `basecoat.Select("fruit", "fruit", "Fruit", "Pick a fruit", "", basecoat.Option{Value: "apple", Label: "Apple"}, ...)`,
		Render: func(map[string]string) g.Node {
			return page(Select("bc-demo-select", "fruit", "Fruit", "Pick a fruit", "",
				Option{Value: "apple", Label: "Apple"}, Option{Value: "banana", Label: "Banana"},
				Option{Value: "cherry", Label: "Cherry"}, Option{Value: "grape", Label: "Grape"}))
		},
	})
	registry.Register(&registry.Component{
		Slug: "bc-dropdown-menu", Name: "Dropdown menu (Basecoat)", Category: cat,
		Summary: "Pilot: menu button with arrow-key navigation, Escape and outside-click dismissal.",
		Code: `basecoat.DropdownMenu("account", "Account",
    basecoat.MenuLabel("My account"), basecoat.MenuItem("Profile", "#"),
    basecoat.MenuSeparator(), basecoat.MenuItem("Log out", ""))`,
		Render: func(map[string]string) g.Node {
			return page(DropdownMenu("bc-demo-menu", "Account",
				MenuLabel("My account"), MenuItem("Profile", "#"), MenuItem("Settings", "#"),
				MenuSeparator(), MenuItem("Log out", "")))
		},
	})
	registry.Register(&registry.Component{
		Slug: "bc-accordion", Name: "Accordion (Basecoat)", Category: cat,
		Summary: "Pilot: native <details> sections, exclusive via the name attribute; no JavaScript needed for the toggle.",
		Code: `basecoat.Accordion("faq",
    basecoat.AccordionItem{Summary: "Is it accessible?", Body: h.P(g.Text("Yes.")), Open: true})`,
		Render: func(map[string]string) g.Node {
			return page(Accordion("bc-demo-accordion",
				AccordionItem{Summary: "Is it accessible?", Body: h.P(g.Text("Yes: native details and summary.")), Open: true},
				AccordionItem{Summary: "Is it styled?", Body: h.P(g.Text("Through our tokens, not Basecoat's."))},
				AccordionItem{Summary: "Does it need JavaScript?", Body: h.P(g.Text("No, the browser handles it."))}))
		},
	})
}
