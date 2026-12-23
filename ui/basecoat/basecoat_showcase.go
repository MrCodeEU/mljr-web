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
