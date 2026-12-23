package layout

import (
	"mljr-web/ui/basecoat"
	"mljr-web/ui/token"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type PageProps struct {
	Title       string
	Description string
	Theme       token.Theme // default swissbrut
	Mode        token.Mode  // default light
	CSSPath     string      // default /static/app.css
	JSPath      string      // default /static/datastar.js
	HeadExtra   []g.Node
	BodyAttrs   []g.Node
	Lang        string // BCP-47 language code for <html lang>, default "en"
	// LockTheme ignores a theme stored in localStorage, so a site that ships a
	// single theme isn't overridden by a visitor's old choice. Mode still persists.
	LockTheme bool
	// Basecoat loads the Basecoat behaviour scripts (tabs, menus, selects); set it on
	// pages that render layout.Tabs, overlay.Dropdown or basecoat widgets. The
	// project must serve /static/basecoat/.
	Basecoat bool
	// AutoMode follows prefers-color-scheme when the visitor has no stored mode.
	AutoMode bool
}

// PageShell renders the full HTML document. The pre-paint inline script reads
// localStorage to set data-theme/data-mode on <html> before first paint so the
// chosen theme survives reloads without FOUC.
func PageShell(p PageProps, body ...g.Node) g.Node {
	if p.Theme == "" {
		p.Theme = token.ThemeSwissBrut
	}
	if p.Mode == "" {
		p.Mode = token.ModeLight
	}
	if p.CSSPath == "" {
		p.CSSPath = "/static/app.css?v=20261121-swiss"
	}
	if p.JSPath == "" {
		p.JSPath = "/static/datastar.js"
	}
	if p.Lang == "" {
		p.Lang = "en"
	}

	// Pre-paint: read localStorage, set data-theme/data-mode on <html>,
	// expose values as window.__mljr* so Datastar signal seeds can read them.
	readTheme := `t=localStorage.getItem('mljr-theme')||t;`
	if p.LockTheme {
		readTheme = ""
	}
	autoMode := ""
	if p.AutoMode {
		autoMode = `if(!localStorage.getItem('mljr-mode')&&window.matchMedia&&matchMedia('(prefers-color-scheme: dark)').matches)m='dark';`
	}
	prepaint := `(function(){var t='` + string(p.Theme) + `',m='` + string(p.Mode) + `';try{` + readTheme + autoMode + `m=localStorage.getItem('mljr-mode')||m;}catch(e){}var r=document.documentElement;r.setAttribute('data-theme',t);r.setAttribute('data-mode',m);window.__mljrTheme=t;window.__mljrMode=m;})();`

	return g.Group{
		g.Raw("<!doctype html>"),
		h.HTML(
			h.Lang(p.Lang),
			g.Attr("data-theme", string(p.Theme)),
			g.Attr("data-mode", string(p.Mode)),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.Meta(h.Name("viewport"), h.Content("width=device-width,initial-scale=1")),
				h.TitleEl(g.Text(p.Title)),
				g.If(p.Description != "",
					h.Meta(h.Name("description"), h.Content(p.Description))),
				h.Link(h.Rel("icon"), h.Href("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 64 64'%3E%3Crect width='64' height='64' fill='%23e9473f'/%3E%3Cpath d='M14 46V18h8l10 15 10-15h8v28h-8V31L32 46 22 31v15z' fill='%23fffaf0'/%3E%3C/svg%3E")),
				h.Link(h.Rel("stylesheet"), h.Href(p.CSSPath)),
				// Pre-paint runs synchronously (no defer/async) to set
				// <html data-*> and window.__mljr* before first paint and
				// before Datastar initializes. Datastar must be type=module
				// (the v1.0.2 bundle uses ES module export{}).
				h.Script(g.Raw(prepaint)),
				h.Script(h.Type("module"), h.Src(p.JSPath)),
				g.If(p.Basecoat, basecoat.Scripts()),
				g.Group(p.HeadExtra),
			),
			h.Body(
				g.Group(p.BodyAttrs),
				g.Group(body),
			),
		),
	}
}
