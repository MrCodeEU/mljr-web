package basecoat

import (
	"strings"
	"testing"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func render(t *testing.T, n g.Node) string {
	t.Helper()
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestTabsWiresAriaAndInitialPanel(t *testing.T) {
	out := render(t, Tabs("t", 1, Tab{"One", h.P(g.Text("a"))}, Tab{"Two", h.P(g.Text("b"))}))
	for _, want := range []string{
		`class="tabs"`, `role="tablist"`, `id="t-tab-1"`, `aria-controls="t-panel-2"`,
		`aria-selected="true" tabindex="0">Two`, `aria-selected="false" tabindex="-1">One`,
		`id="t-panel-1" aria-labelledby="t-tab-1" tabindex="0" hidden`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, `id="t-panel-2" aria-labelledby="t-tab-2" tabindex="0" hidden`) {
		t.Error("active panel must not be hidden")
	}
}

func TestDialogUsesNoInlineHandlers(t *testing.T) {
	out := render(t, Dialog(DialogProps{ID: "d", Trigger: "Open", Title: "T", Description: "D"}, h.P(g.Text("x")), nil))
	if strings.Contains(out, " onclick=") || strings.Contains(out, " onpointerdown=") {
		t.Errorf("inline handler blocked by CSP: %s", out)
	}
	for _, want := range []string{`<dialog class="dialog" id="d"`, `aria-labelledby="d-title"`, `data-on:click="document.getElementById(&#39;d&#39;).showModal()"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestSelectSelectedAndLabel(t *testing.T) {
	out := render(t, Select("s", "fruit", "Fruit", "Pick", "b", Option{"a", "Apple"}, Option{"b", "Banana"}))
	for _, want := range []string{`aria-label="Fruit"`, `<span>Banana</span>`, `value="b"`, `data-value="b" aria-selected="true"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if !strings.Contains(render(t, Select("s", "f", "Fruit", "Pick", "", Option{"a", "Apple"})), `<span>Pick</span>`) {
		t.Error("placeholder not shown without a selection")
	}
}

func TestMenuAndAccordion(t *testing.T) {
	out := render(t, DropdownMenu("m", "Menu", MenuItem("Go", "/x"), MenuSeparator(), MenuItem("Out", "")))
	for _, want := range []string{`class="dropdown-menu"`, `role="menu"`, `<a tabindex="-1" href="/x" role="menuitem">Go</a>`, `<hr role="separator">`, `<div role="menuitem">Out</div>`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	acc := render(t, Accordion("a", AccordionItem{Summary: "S", Body: g.Text("b"), Open: true}, AccordionItem{Summary: "T", Body: g.Text("c")}))
	if strings.Count(acc, `name="a"`) != 2 || strings.Count(acc, " open") != 1 {
		t.Errorf("accordion grouping/open wrong: %s", acc)
	}
}

func TestScriptsOrder(t *testing.T) {
	out := render(t, Scripts())
	if strings.Index(out, "basecoat.min.js") > strings.Index(out, "tabs.min.js") || strings.Contains(out, "<script>") {
		t.Errorf("core script must come first and all must be external: %s", out)
	}
}

func TestItemVariants(t *testing.T) {
	out := render(t, Item(ItemProps{Label: "Delete", Icon: h.Span(g.Text("i")), Danger: true, OnClick: "go()"}))
	for _, want := range []string{`role="menuitem"`, `data-variant="danger"`, `data-on:click="go()"`, `<span>i</span>Delete`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	row := render(t, Item(ItemProps{Href: "/g", Content: h.B(g.Text("row")), Label: "ignored"}))
	if strings.Contains(row, "ignored") || !strings.Contains(row, "<b>row</b>") {
		t.Errorf("Content must replace Icon+Label: %s", row)
	}
}

func TestDropdownNodeAlignAndLabel(t *testing.T) {
	out := render(t, DropdownMenuNode("m", h.Span(g.Text("av")), "ghost", "end", "Account", MenuItem("x", "")))
	for _, want := range []string{`data-variant="ghost"`, `aria-label="Account"`, `data-align="end"`, `<span>av</span>`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestDialogSizeAndOptionalDescription(t *testing.T) {
	out := render(t, Dialog(DialogProps{ID: "d", Trigger: "Open", Title: "T", Size: "lg"}, nil, nil))
	if !strings.Contains(out, `data-size="lg"`) || strings.Contains(out, "aria-describedby") {
		t.Errorf("size/description wrong: %s", out)
	}
}
