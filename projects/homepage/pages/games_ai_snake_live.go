package pages

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	"mljr-web/internal/i18n"
	"mljr-web/ui"
	"mljr-web/ui/layout"
	"mljr-web/ui/special"
	"mljr-web/ui/token"
)

// AISnakeStreamPath is the SSE endpoint feeding the shared AI snake game.
const AISnakeStreamPath = "/api/snake-ai/stream"

// AISnakeLive is the shared, server-side AI snake: one game, every visitor watches the same state.
func AISnakeLive(lang string, a AnalyticsConfig) g.Node {
	t := func(key string) string { return i18n.T(lang, key) }
	stat := func(labelKey, expr string) g.Node {
		return h.Div(h.Class("snake-live-stat"),
			h.Span(h.Class("snake-live-label"), g.Text(t(labelKey))),
			h.Strong(ui.Text(expr)),
		)
	}
	status := func(value, key string) g.Node {
		return h.Span(h.Class("snake-live-status"), g.Attr("data-status", value),
			ui.Show("$snake.status === '"+value+"'"), g.Text(t(key)))
	}
	return layout.PageShell(
		layout.PageProps{
			Title:       "AI Snake Live - Michael Reinegger",
			Description: "One snake game running on the server, played by a tiny neural network, watched live by everyone on the page.",
			Theme:       token.ThemeSwiss,
			AutoMode:    true,
			LockTheme:   true,
			Mode:        token.ModeLight,
			Lang:        lang,
			HeadExtra:   append([]g.Node{g.El("style", g.Raw(homepageCSS+gameCSS+aiSnakeLiveCSS+gameDescCSS))}, AnalyticsHead(a)...),
		},
		special.ThemeToggleRoot(token.ThemeSwiss, token.ModeLight),
		siteNavbar(lang),
		h.Main(h.ID("main"), h.Class("game-page sub-page"),
			subHead(tr(lang, "/de/lab", "/lab"), tr(lang, "Labor", "Lab"), 1,
				h.H1(g.Text("AI Snake Live")),
				h.P(h.Class("game-lede"), g.Text(t("games.ai_snake_live.lede"))),
			),
			h.Div(h.Class("game-shell sub-body"),
				h.Div(h.Class("snake-live"),
					ui.Signals(`{snake:{}}`),
					g.Attr("data-init", "@get('"+AISnakeStreamPath+"')"),
					g.Attr("data-effect", "window.snakeLiveRender && window.snakeLiveRender($snake)"),
					h.Div(h.Class("snake-live-stats"),
						stat("games.ai_snake_live.score", "$snake.score"),
						stat("games.ai_snake_live.best", "$snake.best"),
						stat("games.ai_snake_live.games", "$snake.games"),
						stat("games.ai_snake_live.viewers", "$snake.viewers"),
						status("playing", "games.ai_snake_live.status_playing"),
						status("dead", "games.ai_snake_live.status_dead"),
						status("complete", "games.ai_snake_live.status_complete"),
					),
					h.Canvas(h.ID("ai-snake-live-canvas")),
					h.Div(h.Class("snake-live-net"),
						h.H2(g.Text(t("games.ai_snake_live.net_title"))),
						h.Canvas(h.ID("ai-snake-live-net")),
						h.P(h.Class("snake-live-note"), g.Text(t("games.ai_snake_live.net_caption"))),
						h.P(h.Class("snake-live-note"), g.Text(t("games.ai_snake_live.note"))),
						h.P(h.A(h.Href("/games/ai-snake"), g.Text(t("games.ai_snake_live.classic_link")))),
					),
				),
			),
		),
		aiSnakeLiveDescriptionSection(lang),
		siteFooter(lang),
		// Loaded before the stream's first frame; defined as a global the Datastar effect calls.
		h.Script(h.Src("/static/games/ai-snake-live/renderer.js")),
	)
}

const aiSnakeLiveCSS = `
.snake-live {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-4);
  margin-bottom: var(--sp-4);
}
.snake-live-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: center;
  gap: var(--sp-2) var(--sp-6);
  width: min(100%, 800px);
}
.snake-live-label {
  color: var(--muted);
  font-size: .8rem;
  text-transform: uppercase;
  letter-spacing: .08em;
  margin-right: var(--sp-2);
}
.snake-live-status {
  margin-left: auto;
  font-weight: 800;
}
.snake-live-status[data-status="playing"] { color: var(--accent); }
.snake-live canvas {
  width: min(100%, 800px);
  aspect-ratio: 1;
  display: block;
  background: var(--surface);
  border: var(--bw-2) solid var(--line);
  image-rendering: pixelated;
}
.snake-live-note { color: var(--muted); }
.snake-live-net {
  width: min(100%, 800px);
}
.snake-live-net h2 { font-size: 1.1rem; margin-bottom: var(--sp-2); }
.snake-live-net canvas {
  width: 100%;
  aspect-ratio: 800 / 260;
  display: block;
  background: var(--surface);
  border: var(--bw-2) solid var(--line);
}
/* wide (e.g. embedded in the homepage lab): board left, network and notes right */
@media (min-width: 900px) {
  .snake-live { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); align-items: start; gap: var(--sp-4) var(--sp-6); }
  .snake-live-stats { grid-column: 1 / -1; width: 100%; justify-content: flex-start; }
  .snake-live canvas#ai-snake-live-canvas { width: 100%; }
  .snake-live-net { width: 100%; }
}
`

func aiSnakeLiveDescriptionSection(lang string) g.Node {
	return gameDescriptionSection(lang, "games.ai_snake_live.desc_title",
		[]string{"games.ai_snake_live.desc_p1", "games.ai_snake_live.desc_p2", "games.ai_snake_live.desc_p3",
			"games.ai_snake_live.desc_p4", "games.ai_snake_live.desc_p5", "games.ai_snake_live.desc_p6",
			"games.ai_snake_live.desc_p7", "games.ai_snake_live.desc_p8"},
		aiSnakeLiveDiagram(), "games.ai_snake_live.desc_diagram_caption")
}

// aiSnakeLiveDiagram contrasts a hard-cornered shortest path with the staircase the teacher picks.
func aiSnakeLiveDiagram() g.Node {
	return g.El("svg",
		g.Attr("viewBox", "0 0 260 220"),
		g.Attr("xmlns", "http://www.w3.org/2000/svg"),
		gridLines(260, 220, 24),
		g.El("path", g.Attr("d", "M20 190 L20 40 L212 40"),
			g.Attr("style", "stroke:var(--muted);stroke-width:2.5;fill:none;stroke-dasharray:6 5;stroke-linejoin:round")),
		g.El("path", g.Attr("d", "M20 190 L20 166 L44 166 L44 142 L68 142 L68 118 L92 118 L92 94 L116 94 L116 70 L140 70 L140 46 L212 46 L212 40"),
			g.Attr("style", "stroke:#78b4ff;stroke-width:2.5;fill:none;stroke-linejoin:round")),
		g.El("rect", g.Attr("x", "206"), g.Attr("y", "34"), g.Attr("width", "12"), g.Attr("height", "12"),
			g.Attr("style", "fill:var(--accent)")),
	)
}
