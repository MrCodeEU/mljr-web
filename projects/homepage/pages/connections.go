package pages

import (
	"fmt"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	hpdata "mljr-web/projects/homepage/data"
	"mljr-web/ui/layout"
	"mljr-web/ui/overlay"
	"mljr-web/ui/special"
	"mljr-web/ui/swiss"
	"mljr-web/ui/token"
)

// Anschlüsse: the homepage section that leads to the subpages, and the
// subpages themselves. They are fixed pages, not project data.

// connection is one subpage reachable from the homepage.
type connection struct {
	path, de, en, textDE, textEN string
}

var connections = []connection{
	{"/lab", "Labor", "Kinetic Lab", "Spielbare Experimente und wie diese Seite gebaut ist.", "Playable experiments and how this site is built."},
	{"/activity", "Protokoll", "Activity log", "Training und Open-Source-Aktivität.", "Training and open-source activity."},
	{"/notes", "Notizen", "Notes", "Feldnotizen aus dem Homelab und aus Projekten.", "Field notes from the homelab and from projects."},
	{"/tools", "Werkzeuge", "Tools", "Kleine Werkzeuge, direkt im Browser benutzbar.", "Small tools you can use right in the browser."},
}

// works is /works: the index of every project. It is a page of its own, not
// one of the Anschlüsse tracks, because the catalogue links to it.
var works = connection{"/works", "Alle Werke", "All works", "Alle Projekte als Verzeichnis, mit Bildern und Links.", "Every project as an index, with images and links."}

func (c connection) href(lang string) string { return tr(lang, "/de"+c.path, c.path) }

func connectionsSection(p swiss.SectionProps, lang string) g.Node {
	rows := make([]g.Node, len(connections))
	for i := range connections {
		rows[i] = connectionRow(i, lang)
	}
	return rowSection(p, rows)
}

func connectionRow(i int, lang string) g.Node {
	c := connections[i]
	return row(fmt.Sprintf("%s %d", tr(lang, "Gleis", "Track"), i+1), tr(lang, c.de, c.en), tr(lang, c.textDE, c.textEN), c.href(lang), "→")
}

// row is one large clickable line: underlined name plus an arrow.
func row(label, name, text, href, arrow string) g.Node {
	return h.Li(rowLink(label, name, text, href, arrow))
}

func rowLink(label, name, text, href, arrow string) g.Node {
	return h.A(h.Class("conn-row"), h.Href(href),
		h.Span(h.Class("conn-track"), g.Text(label)),
		h.Span(h.Class("conn-name"), g.Text(name)),
		h.Span(h.Class("conn-text"), g.Text(text)),
		h.Span(h.Class("conn-arrow"), g.Attr("aria-hidden", "true"), g.Text(arrow)),
	)
}

// toolRow opens the running tool; a second link beside it shows its code.
func toolRow(id, name, text, lang string) g.Node {
	return h.Li(h.Class("conn-tool"),
		rowLink(id, name, text, "https://"+id+".mljr.eu", "↗"),
		h.A(h.Class("conn-source"), h.Href("https://github.com/MrCodeEU/mljr-web/tree/main/projects/"+id),
			g.Attr("target", "_blank"), g.Attr("rel", "noopener noreferrer"),
			g.Attr("aria-label", tr(lang, "Quellcode von ", "Source code of ")+name),
			g.Text(tr(lang, "Quellcode", "Source")+" ↗")),
	)
}

func rowSection(p swiss.SectionProps, rows []g.Node) g.Node {
	return swiss.Section(p, h.Ul(h.Class("conn"), g.Attr("data-noscatter", ""), g.Group(rows)))
}

// Notes is /notes: the index of field notes.
func Notes(lang string, a AnalyticsConfig) g.Node {
	rows := []g.Node{
		row("OpenZiti", tr(lang, "Von Tailscale zu OpenZiti", "From Tailscale to OpenZiti"),
			tr(lang, "Wie das Homelab auf ein Zero-Trust-Overlay umgezogen ist.", "How the homelab moved to a zero-trust overlay."),
			tr(lang, "/de/notes/zero-trust", "/notes/zero-trust"), "→"),
	}
	return subSheet(connections[2], lang, a, []homeSection{
		{"notes", "Feldnotizen", "Field notes", func(p swiss.SectionProps) g.Node { return rowSection(p, rows) }},
	})
}

// Tools is /tools: the small apps running on their own subdomains.
func Tools(lang string, a AnalyticsConfig) g.Node {
	rows := []g.Node{
		toolRow("regex", "Regex Lab", tr(lang, "Reguläre Ausdrücke live testen.", "Test regular expressions live."), lang),
		toolRow("cron", "Cron Explorer", tr(lang, "Cron-Ausdrücke lesen und die nächsten Läufe sehen.", "Read cron expressions and preview the next runs."), lang),
		toolRow("codec", "Codec", tr(lang, "Hashes sowie Base64-, URL- und HTML-Kodierung.", "Hashes plus Base64, URL and HTML encoding."), lang),
	}
	return subSheet(connections[3], lang, a, []homeSection{
		{"tools", "Im Browser", "In the browser", func(p swiss.SectionProps) g.Node { return rowSection(p, rows) }},
	})
}

const connectionsCSS = `
/* subpage intro: share the column lines of the sections below it */
main > .conn-intro { margin: 0; }
.conn-intro .sub-head { padding-left: var(--swiss-pad); }
.conn-intro .bh { display: none; }
.conn-intro h1 { margin: 0 0 .5rem; font-size: clamp(2.2rem, 1rem + 3vw, 4rem); font-weight: 900; line-height: .95; letter-spacing: -.035em; }
@media (max-width: 1024px) { .conn-intro .sub-body { padding-inline: var(--swiss-pad); } }
.conn { grid-column: 1 / -1; list-style: none; margin: 0; padding: 0; }
.conn li + li { border-top: 1px solid var(--ink); }
.conn-row { display: grid; grid-template-columns: 6rem minmax(10rem, 18rem) minmax(0, 1fr) auto; gap: 1.5rem; align-items: center; padding: 1.5rem var(--swiss-pad); color: inherit; text-decoration: none; }
.conn-track { font-family: var(--font-mono); font-size: .75rem; font-weight: 700; text-transform: uppercase; }
.conn-name { font-size: clamp(1.5rem, 3vw, 2.5rem); font-weight: 900; letter-spacing: -0.03em; line-height: 1; text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: .2em; }
.conn-arrow { font-size: 2.5rem; font-weight: 900; line-height: 1; }
.conn-row:hover, .conn-row:focus-visible { background: var(--act); color: var(--act-fg); }
.conn-row:focus-visible { outline: 3px solid var(--accent); outline-offset: -3px; }
.conn-tool { display: grid; grid-template-columns: minmax(0, 1fr) auto; }
.conn-source { display: flex; align-items: center; padding: 0 var(--swiss-pad); border-left: 1px solid var(--ink); color: inherit; font-family: var(--font-mono); font-size: .75rem; font-weight: 700; text-transform: uppercase; text-decoration: underline; text-underline-offset: .2em; }
.conn-source:hover, .conn-source:focus-visible { background: var(--act); color: var(--act-fg); }
.conn-source:focus-visible { outline: 3px solid var(--accent); outline-offset: -3px; }
@media (max-width: 768px) {
  .conn-tool { grid-template-columns: minmax(0, 1fr); }
  .conn-source { justify-content: flex-start; padding-block: .75rem; border-left: 0; border-top: 1px dashed var(--ink); }
  .conn-row { grid-template-columns: minmax(0, 1fr) auto; row-gap: .5rem; }
  .conn-track, .conn-name, .conn-text { grid-column: 1; }
  .conn-arrow { grid-column: 2; grid-row: 1 / span 3; }
}
`

// movedAnchorsJS keeps old links working: the server never sees the fragment,
// so sections that moved to a subpage are forwarded in the browser.
const movedAnchorsJS = `(function(){
  var to = {'#playground':'/lab','#under-the-hood':'/lab','#opensource':'/activity','#activity':'/activity'}[location.hash];
  if (to) location.replace((document.documentElement.lang === 'de' ? '/de' : '') + to + location.hash);
})();`

// Lab is /lab: the playable experiments and the code behind the site.
func Lab(lang string, a AnalyticsConfig) g.Node {
	return subSheet(connections[0], lang, a, []homeSection{
		{"playground", "Labor", "Kinetic Lab", func(p swiss.SectionProps) g.Node { return labSection(p, lang) }},
		{"under-the-hood", "Maschinenraum", "Under the Hood", func(p swiss.SectionProps) g.Node { return codeShowcaseSection(p, lang) }},
	})
}

// Works is /works: every project in one folding index. The live tools are on
// /tools and not repeated here.
func Works(d hpdata.SiteData, lang string, a AnalyticsConfig) g.Node {
	projects := append(d.FeaturedProjects(), d.AllProjects()...)
	return subSheet(works, lang, a, []homeSection{
		{"works", "Verzeichnis", "Index", func(p swiss.SectionProps) g.Node {
			p.Note = fmt.Sprintf(tr(lang, "%d Projekte. Zeile anklicken für Bilder, Text und Links.", "%d projects. Click a row for images, text and links."), len(projects))
			return swiss.Section(p, swiss.GalleryScript(), projectIndex(projects, lang))
		}},
	})
}

// Activity is /activity: open-source and training numbers.
func Activity(d hpdata.SiteData, lang string, a AnalyticsConfig) g.Node {
	return subSheet(connections[1], lang, a, []homeSection{
		{"opensource", "Quelltext", "Open Source", func(p swiss.SectionProps) g.Node { return githubSection(p, d, lang) }},
		{"activity", "Bewegung", "Training", func(p swiss.SectionProps) g.Node { return stravaSection(p, d, lang) }},
	})
}

func subSheet(c connection, lang string, a AnalyticsConfig, all []homeSection) g.Node {
	home := tr(lang, "/de/", "/")
	name, text := tr(lang, c.de, c.en), tr(lang, c.textDE, c.textEN)
	title := name + " - Michael Reinegger"
	// every subpage ends with the other tracks, so none is a dead end
	all = append(all, homeSection{"anschluesse", "Anschlüsse", "Connections", func(p swiss.SectionProps) g.Node {
		var rows []g.Node
		for i, other := range connections {
			if other.path != c.path {
				rows = append(rows, connectionRow(i, lang))
			}
		}
		return rowSection(p, rows)
	}})
	back := struct{ anchor, de, en string }{"#anschluesse", "Anschlüsse", "Connections"}
	if c.path == works.path {
		back = struct{ anchor, de, en string }{"#projects", "Werkkatalog", "Catalogue"}
	}
	nodes, items := renderSheet(all)
	nav := swiss.ColophonProps{
		BrandHref: home,
		Brand:     "mljr.eu",
		BrandSub:  "— " + name,
		Items:     items,
		Primary:   sitePrimary(lang, false),
		Actions:   siteActions(lang),
		PageID:    "page",
		SkipLabel: tr(lang, "Zum Inhalt springen", "Skip to content"),
	}
	return layout.PageShell(
		layout.PageProps{
			Title:       title,
			Description: text,
			Theme:       token.ThemeSwiss,
			AutoMode:    true,
			LockTheme:   true,
			Mode:        token.ModeLight,
			Lang:        lang,
			HeadExtra:   sheetHead(lang, title, text, "https://mljr.eu"+c.href(lang), a),
		},
		special.ThemeToggleRoot(token.ThemeSwiss, token.ModeLight),
		swiss.Colophon(nav),
		h.Div(h.ID("page"),
			swiss.Page("sheet",
				h.Main(h.ID("main"), g.Attr("aria-label", name),
					h.Div(h.Class("sub-page conn-intro"),
						subHead(home+back.anchor, tr(lang, back.de, back.en), 3),
						h.Div(h.Class("sub-body"),
							h.H1(g.Text(name)),
							h.P(h.Class("sub-lede"), g.Text(text)),
						),
					),
					g.Group(nodes),
				),
			),
			siteFooter(lang),
		),
		swiss.Register(nav),
		overlay.Toaster(overlay.ToasterProps{}),
		overlay.Portal("portal"),
		h.Script(g.Raw(tabsJS)),
	)
}
