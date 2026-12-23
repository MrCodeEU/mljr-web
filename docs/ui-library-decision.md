# Decision record: replace hand-maintained UI components with a library?

Status: decided 2026-12-23. Basecoat adopted; tabs, dropdown and modal migrated (PR #26). See "Outcome" at the end.

## Question

Many components in `ui/` have small bugs and cost maintenance time. Could a
library replace some of them, as long as it (a) works with this stack
(Go, gomponents, Datastar, Tailwind v4, strict CSP) and (b) can be styled to
match the Swiss theme? Should we also reconsider the stack (gostack, Django)?

## Constraints that decide it

From `agents.md` and `internal/web/security.go`:

- No runtime CDN, no telemetry; everything is served from `/static`.
- CSP: `script-src 'self' 'unsafe-eval'` plus sha256 hashes for inline
  scripts. No inline event handlers (`onclick=` is blocked).
- No `class=` / `Class(` in `ui/**` (`make guard-classes`): styling goes
  through `data-*` hooks and CSS partials.
- One Go module, Go renders HTML, Datastar patches it over SSE.

## Findings

### Django and gostack: rejected

Both replace the thing the repo is built on (Go + gomponents + Datastar).
Django adds a second language and runtime and would rewrite every page and
the deploy chain. GoStack (github.com/charledeon77/gostack-framework, Apache-2.0)
is a "batteries included" backend framework created in June 2026 with 3 stars.
We need none of its backend parts (ORM, queues, auth), and it does not address
the actual problem, which is UI components. Not worth a migration.

### Basecoat: viable, with one policy change

Basecoat (github.com/hunvreus/basecoat, MIT, 4.5k stars, last push today) is the
shadcn/ui design system as plain HTML, CSS and small vanilla JS.

Tested here (scratch page, packaged `basecoat-css@1.5.1`, served with a CSP
like ours: `script-src 'self' 'unsafe-eval'`, `style-src 'unsafe-inline'`):

- Tabs, select (value written to the hidden input), native `<dialog>`, card,
  input, switch, badge, alert: all work. No console errors, no CSP violations.
- The JS contains no `eval` or `new Function`, and it watches the DOM with a
  `MutationObserver`, so components inserted by Datastar SSE patches
  initialise themselves.
- Re-theming: the colours and radius are CSS variables. About ten overrides
  (`--radius: 0`, `--primary`, `--border`, ...) plus a hard offset shadow on
  the buttons gave a Swiss look. Behaviour was untouched.
- Size: `basecoat.cdn.min.css` is 329 KB with every component; `all.min.js` is
  79 KB. Compiled through our own Tailwind build, unused components drop out,
  and the JS can be loaded per component (22 files).
- Coverage: about 60 components (accordion, alert, avatar, badge, breadcrumb,
  button, calendar, card, carousel, checkbox, combobox, command, context menu,
  dialog, drawer, dropdown menu, hover card, input, menubar, navigation menu,
  popover, progress, radio, range, select, sheet, sidebar, switch, table, tabs,
  textarea, toast, tooltip, and more).

Costs and risks:

1. **It is class-based.** Components are `class="btn"`, `class="tabs"`, and
   the JS finds them by class. The `no class=` rule cannot hold for them.
   We would need an explicit exception: a single adapter package (for example
   `ui/basecoat`) that may use classes, with the guard still active for the
   rest of `ui/`.
2. **No Go templates.** The shipped templates are Nunjucks and Jinja. We would
   write gomponents wrappers ourselves. That is cheaper than maintaining the
   behaviour (focus handling, ARIA, keyboard, popovers), but it is not zero.
3. **Token names collide.** Basecoat uses `--accent`, `--muted`, `--border`;
   our theme uses the same names with other meanings (`--accent` is the block
   colour). The mapping has to be scoped to a wrapper element.
4. **Docs show inline handlers** (`onclick="...showModal()"`). Our CSP blocks
   them; the examples must be rewritten with listeners or `data-on:click`.
5. **Fast-moving** (1.5.x already). Pin the version and vendor the files.
6. Our Swiss signatures (ruler, plates, career map, mesh, charts, open map)
   have no Basecoat equivalent and stay custom: roughly half of the 112 (estimate)
   showcased components.

### Web Awesome (successor of Shoelace): not recommended

Web Awesome Core is MIT; Pro is a paid tier (Font Awesome blog and FAQ). It is
a set of web components with shadow DOM and its own runtime. Not tested here.
Concerns that remain unverified: CSP behaviour (inline styles, constructable
stylesheets), SSE-patched DOM, and how far shadow DOM limits our styling. Even
if those pass, shadow DOM makes "style it as we want" harder than CSS variables
on plain HTML, and it competes with the data-attribute convention.

### Other options looked at (2026-12-23)

Stars and dates are from the GitHub API on that day.

| Option | What it is | Fit |
|---|---|---|
| daisyUI | Tailwind plugin, 43k stars, MIT, class-based, ships no JavaScript | Behaviour comes from native `<dialog>`, `<details>` and the popover API, so there is no JS to go wrong. Fewer complex widgets (no real select or combobox). Still class-based. |
| Pico CSS | Classless CSS for semantic HTML, 16.8k stars, MIT | Fits the no-class rule, but it styles plain elements and has few widgets. Good for forms and typography, not for tabs or menus. |
| Franken UI | shadcn look on UIkit 3 and Lit, 2.6k stars, MIT | Heavier runtime (UIkit), class-based, last push in June. |
| Zag.js | Headless state machines (dialog, tabs, select, menu and more), 5.3k stars, MIT, active, has a vanilla wrapper | No markup or CSS of its own. It writes `data-*` attributes (`data-part`, `data-state`, `data-selected`), which matches our convention and the no-class rule. Costs: JS glue per component and a bundling step. |
| datastarui | shadcn port in Go/templ using Datastar, 163 stars, MIT, last push September | Closest to our runtime model, but templ, not gomponents, and a one-person project. Useful as a reference for Datastar-driven widgets. |
| ForgeUI, gsxui, dsx, alexisbcz/components | Small Go shadcn-style kits (0 to 75 stars) | Too young to depend on. |

Zag spike (20 minutes, tabs and dialog, bundled with esbuild to 79 KB, run under our CSP): tab switching, the dialog opening and Escape closing worked,
but three `Invalid value used as weak map key` errors came from my dialog glue
and arrow-key tab navigation did not move focus. I did not debug it. It shows
that Zag is workable but is not free: every component needs hand-written glue.

### Spike: alexisbcz/components (Go shadcn kit)

Chosen from the small Go kits because it is the only one that ships its own
behaviour in plain JavaScript (no Alpine, no templ). MIT, created October 2026,
0 stars, last push 2026-10-16, about 190 Go files, around 60 components, eight
shadcn style packs. A young project is not an exclusion criterion: if it is
abandoned we fork it, which is what maintaining our own components would be
anyway.

Tested in a scratch module (`/tmp` only, nothing in the repo) with a CSP like
ours. Tabs, dialog (Escape closes), select (value changes), dropdown menu and
accordion all worked, with zero console errors and CSP violations. Keyboard
arrows move focus in the tabs. Re-theming works through the shadcn CSS
variables: `--radius: 0`, our primary, border and background colours and a
hard offset shadow on `[data-slot=button]` gave a Swiss look.

Findings:

- **Rendering model differs.** It uses its own HTML builder (`libhtml`), not
  gomponents, so every call site would need an adapter, or components would be
  rendered to a string and wrapped in `g.Raw`.
- **Classes everywhere.** Styling is Tailwind utility classes
  (`h.Class(...)`), generated at render time from the shadcn style packs. The
  same adapter exception as for Basecoat is needed. It does add `data-slot`
  attributes, which are good hooks for our theme.
- **Go version.** The module requires Go 1.27.1; `go.mod` here says 1.26.4.
  Adopting it means a toolchain bump.
- **Tailwind scanning.** Our Tailwind build must scan the library's sources
  (via `@source`) so its classes are generated. In the test this produced a
  345 KB stylesheet before purging for production.
- **API is Radix-like and strict.** Examples: `lib.AsChild` is needed to put a
  `button` in a trigger (without it the trigger renders a button inside a
  button), accordion items need a `Value`. Both are in the docs; I got them
  wrong the first time.
- **Maturity.** One maintainer, one visible release line, five dependencies by
  the same author (`libhtml`, `cva`, `cn`, `icons`) plus `goja`. A fork would
  mean owning all of them.
- **Behaviour is the strong part**: Radix-derived focus management, typeahead,
  dismiss layers and floating positioning, which are exactly the pieces we get
  wrong in hand-written components.

Nothing found fits better than Basecoat on coverage and effort. Zag is the fallback if
the class exception is rejected.

## Recommendation

Pilot Basecoat for the generic interactive primitives only. Keep the Swiss
shell and the special components.

1. Allow classes in one adapter package; keep `guard-classes` on everything else.
2. Spike five components behind the adapter: tabs, dialog, select,
   dropdown menu, accordion. Theme them with a scoped token layer.
3. Compare against the current versions on three points: bugs found in
   a keyboard and screen-reader pass, lines of CSS/JS we no longer own, and
   how they look next to the raised-key buttons.
4. Only then decide whether to migrate the rest of the generic set
   (an estimate: about 30 of the 112).

If the exception to the class rule is not acceptable, the realistic
alternative is to keep the library as is and fix the known bugs one by one.

## Outcome (2026-12-23)

The owner chose Basecoat for the pilot (the Go shadcn kit and Zag were the
alternatives; neither was built into the repo). PR #26 delivered it:

- `ui/basecoat` is the only package under `ui/` allowed to use classes;
  `make guard-classes` skips it. Everything else keeps the data-attribute rule.
- `tools/basecoat/build.sh` builds the pinned `basecoat-css@1.5.1` into
  `ui/css/_basecoat.css` (generated) and vendors the scripts into each project
  that serves them (showcase, newsletter). Variables are renamed `--bc-*`;
  `_basecoat-theme.css` maps them onto our tokens and adds the raised-key skin.
- Side-by-side comparison in the showcase, same probes on old and new:
  - Tabs: old had no ARIA roles, no arrow keys and four tab stops; new has
    roles, arrows, Home/End and one tab stop.
  - Dropdown: old ignored Escape, Tab-away and arrow keys; new handles all.
  - Modal: old had no focus handling, trap, Escape or focus restore; new is a
    native `<dialog>` with all of them.
  - Select: the old native `<select>` is more robust (it has closed-state
    typeahead, which Basecoat lacks), so it stays for real use. The Basecoat
    select remains as the `bc-select` pilot for when a styled popup is needed.
  - Accordion: both are native `<details>`; no change.
- Migrated: `layout.Tabs`, `overlay.Dropdown` (newsletter is the only
  consumer) and `overlay.Modal`, with their Datastar implementations and CSS
  removed. `overlay.Modal` now owns its trigger button.
- Basecoat quirks to remember: the select trigger is `role=combobox` and needs
  an explicit accessible name; dialogs must open through Datastar because the
  CSP blocks the inline `onclick` its templates use; menu triggers sit inside
  a button, so they cannot be buttons themselves.

Open follow-ups: wire Basecoat into the homepage only if a widget needs it;
consider the remaining generic set (about 30 components, estimate) one family
at a time, using the same side-by-side probe before replacing each; the
newsletter's logged-in menus were not covered by a browser test.
