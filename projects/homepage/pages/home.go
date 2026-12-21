package pages

import (
	"fmt"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	hpdata "mljr-web/projects/homepage/data"
	"mljr-web/projects/homepage/homelab"
	"mljr-web/ui/layout"
	"mljr-web/ui/overlay"
	"mljr-web/ui/special"
	"mljr-web/ui/swiss"
	"mljr-web/ui/token"
)

// homeSection is one row of the homepage sheet. Num is assigned in order so
// optional sections (live tools, Strava, papers) never leave gaps.
type homeSection struct {
	id, de, en string
	render     func(p swiss.SectionProps) g.Node
}

// sectionField gives some anchors a solid colour field, so the sheet carries
// large flat colour areas down the page instead of only at the top.
var sectionField = map[string]string{
	"projects": "second", "playground": "third", "experience": "block",
	"homelab": "second", "skills": "third", "contact": "ink",
}

func Home(d hpdata.SiteData, lang string, a AnalyticsConfig, hl homelab.Snapshot) g.Node {
	featured := d.FeaturedProjects()
	rest := d.AllProjects()
	if len(featured) == 0 {
		featured, rest = rest, nil
	}
	liveTools := d.LiveToolProjects()
	title := tr(lang, "Michael Reinegger — IT-Security-Engineer in Linz", "Michael Reinegger — IT Security Engineer, Linz")
	ogDescription := tr(lang,
		"Portfolio von Michael Reinegger: Dipl.-Ing. Netzwerke & IT-Sicherheit (JKU Linz), Go, selbst gehostete Infrastruktur, Projekte, Laufbahn und ein Zero-Trust-Homelab live.",
		"Portfolio of Michael Reinegger: Dipl.-Ing. in Networks & IT Security (JKU Linz), Go, self-hosted infrastructure, projects, career and a live zero-trust homelab.")
	ogURL := tr(lang, "https://mljr.eu/de/", "https://mljr.eu/")
	headExtra := sheetHead(lang, title, ogDescription, ogURL, a)

	all := []homeSection{
		{"hero", "Identität", "Identity", func(p swiss.SectionProps) g.Node { return heroSection(p, d, lang) }},
		{"projects", "Werkkatalog", "Catalogue", func(p swiss.SectionProps) g.Node { return catalogueSection(p, featured, rest, liveTools, lang) }},
		{"homelab", "Heimnetz", "Homelab", func(p swiss.SectionProps) g.Node { return homelabSection(p, hl, d.ContentFor(lang).Migration, lang) }},
		{"experience", "Laufbahn", "Career Network", func(p swiss.SectionProps) g.Node { return careerSection(p, d, lang) }},
		{"papers", "Schriften", "Papers", func(p swiss.SectionProps) g.Node { return papersSection(p, d, lang) }},
		{"skills", "Kompetenzen", "Skills", func(p swiss.SectionProps) g.Node { return skillsSection(p, d, lang) }},
		{"anschluesse", "Anschlüsse", "Connections", func(p swiss.SectionProps) g.Node { return connectionsSection(p, lang) }},
		{"contact", "Kontakt", "Contact", func(p swiss.SectionProps) g.Node { return contactSection(p, d.ContentFor(lang).Contact, lang) }},
	}
	nodes, items := renderSheet(all)
	nav := swiss.ColophonProps{
		Brand:     "mljr.eu",
		BrandSub:  "— Michael Reinegger · Linz (AT)",
		Items:     items,
		Primary:   sitePrimary(lang, true),
		Actions:   siteActions(lang),
		PageID:    "page",
		SkipLabel: tr(lang, "Zum Inhalt springen", "Skip to content"),
	}

	return layout.PageShell(
		layout.PageProps{
			Title:       title,
			Description: ogDescription,
			Theme:       token.ThemeSwiss,
			AutoMode:    true,
			LockTheme:   true,
			Mode:        token.ModeLight,
			HeadExtra:   headExtra,
			Lang:        lang,
		},
		special.ThemeToggleRoot(token.ThemeSwiss, token.ModeLight),
		swiss.Colophon(nav),
		h.Div(h.ID("page"),
			swiss.Page("sheet",
				special.LogoGrid(special.LogoGridProps{SlotID: "logo-slot", SheetID: "sheet", HeroID: "hero"}),
				h.Main(append([]g.Node{h.ID("main")}, nodes...)...),
			),
			siteFooter(lang),
		),
		swiss.Register(nav),
		overlay.Toaster(overlay.ToasterProps{}),
		overlay.Portal("portal"),
		h.Script(g.Raw(tabsJS)),
		h.Script(g.Raw(movedAnchorsJS)),
	)
}

// renderSheet numbers the sections in order, skipping empty ones, and returns
// them with their ruler entries.
func renderSheet(all []homeSection) (nodes []g.Node, items []swiss.NavItem) {
	for _, s := range all {
		num := fmt.Sprintf("%02d", len(items))
		n := s.render(swiss.SectionProps{ID: s.id, Num: num, Title: s.de, Sub: s.en, Field: sectionField[s.id], AnchorExtra: bauhausMark(len(items))})
		if n == nil {
			continue
		}
		nodes = append(nodes, n)
		items = append(items, swiss.NavItem{ID: s.id, Num: num, Label: s.de, Sub: s.en})
	}
	return nodes, items
}

// sheetHead is the <head> of every page built from homepage sections.
func sheetHead(lang, title, description, url string, a AnalyticsConfig) []g.Node {
	meta := func(k, name, content string) g.Node {
		return g.El("meta", g.Attr(k, name), g.Attr("content", content))
	}
	return append([]g.Node{
		g.El("style", g.Raw(homepageCSS+homeCSS+chartCSS+netCSS+careerMapCSS+leitstandCSS+hoodCSS+contactCSS+bewegungCSS+catalogueCSS+tabsCSS+labCSS+skillsCSS+connectionsCSS)),
		h.Script(h.Type("application/ld+json"), g.Raw(personJSONLD)),
		meta("property", "og:title", title),
		meta("property", "og:description", description),
		meta("property", "og:type", "website"),
		meta("property", "og:url", url),
		meta("property", "og:locale", tr(lang, "de_AT", "en_US")),
		meta("property", "og:image", "https://mljr.eu/assets/portfolio/mljr-web/0.webp"),
		meta("name", "twitter:card", "summary_large_image"),
		meta("name", "twitter:title", title),
		meta("name", "twitter:description", description),
		meta("name", "twitter:image", "https://mljr.eu/assets/portfolio/mljr-web/0.webp"),
	}, AnalyticsHead(a)...)
}

// personJSONLD tells search engines who the site is about (schema.org Person).
const personJSONLD = `{"@context":"https://schema.org","@type":"Person","name":"Michael Reinegger","url":"https://mljr.eu/","jobTitle":"IT Security Engineer","address":{"@type":"PostalAddress","addressLocality":"Linz","addressCountry":"AT"},"alumniOf":[{"@type":"CollegeOrUniversity","name":"Johannes Kepler University Linz"},{"@type":"HighSchool","name":"HTL Steyr"}],"knowsAbout":["IT Security","Go","Networks","Self-hosting"],"sameAs":["https://github.com/MrCodeEU","https://www.linkedin.com/in/mrcodeeu/"]}`
