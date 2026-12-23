package pages

import (
	"io"
	"strings"
	"testing"

	hpdata "mljr-web/projects/homepage/data"
	"mljr-web/projects/homepage/homelab"
)

func TestSubpagesSplit(t *testing.T) {
	var d hpdata.SiteData
	str := func(f func(*strings.Builder) error) string {
		var b strings.Builder
		if err := f(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	home := str(func(b *strings.Builder) error { return Home(d, "en", AnalyticsConfig{}, homelab.Sample()).Render(b) })
	lab := str(func(b *strings.Builder) error { return Lab("en", AnalyticsConfig{}).Render(b) })
	act := str(func(b *strings.Builder) error { return Activity(d, "de", AnalyticsConfig{}).Render(b) })

	notes := str(func(b *strings.Builder) error { return Notes("de", AnalyticsConfig{}).Render(b) })
	tools := str(func(b *strings.Builder) error { return Tools("en", AnalyticsConfig{}).Render(b) })
	for page, want := range map[string][]string{
		home:  {`href="/notes"`, `href="/tools"`},
		notes: {`<h1`, `href="/de/notes/zero-trust"`, `href="/de/tools"`},
		tools: {`<h1`, `href="https://regex.mljr.eu"`, `href="https://cron.mljr.eu"`, `href="https://codec.mljr.eu"`,
			`href="https://github.com/MrCodeEU/mljr-web/tree/main/projects/regex"`, `href="https://github.com/MrCodeEU/mljr-web/tree/main/projects/cron"`, `href="https://github.com/MrCodeEU/mljr-web/tree/main/projects/codec"`},
	} {
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Errorf("missing %q", w)
			}
		}
	}

	for _, id := range []string{"playground", "opensource", "activity", "under-the-hood"} {
		if strings.Contains(home, `<section id="`+id+`"`) {
			t.Errorf("home still renders section %q", id)
		}
	}
	for page, want := range map[string][]string{
		home: {`id="anschluesse"`, `href="/lab"`, `href="/activity"`},
		lab:  {`href="/activity"`, `id="playground"`, `id="under-the-hood"`, `<h1`},
		act:  {`href="/de/lab"`, `id="opensource"`, `<h1`},
	} {
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Errorf("missing %q", w)
			}
		}
	}
}

// The live tools are listed on /tools only, not in the project catalogue.
func TestHomeOmitsLiveTools(t *testing.T) {
	d := hpdata.SiteData{GitHub: []hpdata.Project{
		{ID: "plate", Name: "plate", Featured: true},
		{ID: "zz-tool", Name: "zz-tool", Topics: []string{"live-tool"}},
		{ID: "zz-featured-tool", Name: "zz-featured-tool", Featured: true, Topics: []string{"live-tool"}},
	}}
	var b strings.Builder
	if err := Home(d, "en", AnalyticsConfig{}, homelab.Sample()).Render(&b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(b.String()), "zz") {
		t.Error("home still lists a live tool")
	}
}

// The catalogue keeps plates and three small plates; the index of every
// project is on /works.
func TestWorksIndex(t *testing.T) {
	var d hpdata.SiteData
	for i, name := range []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta"} {
		d.GitHub = append(d.GitHub, hpdata.Project{ID: name, Name: name, Featured: i < 2})
	}
	render := func(n interface{ Render(w io.Writer) error }) string {
		var b strings.Builder
		if err := n.Render(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	home := render(Home(d, "en", AnalyticsConfig{}, homelab.Sample()))
	works := render(Works(d, "de", AnalyticsConfig{}))

	if strings.Contains(home, `class="idx-row"`) {
		t.Error("home still renders the folding index")
	}
	if !strings.Contains(home, `href="/works"`) {
		t.Error("catalogue does not link to /works")
	}
	if got := strings.Count(works, `class="idx-row"`); got != 8 {
		t.Errorf("/works lists %d projects, want 8", got)
	}
	for _, w := range []string{`<h1`, `href="/de/lab"`, `href="/de/tools"`} {
		if !strings.Contains(works, w) {
			t.Errorf("/works missing %q", w)
		}
	}
}
