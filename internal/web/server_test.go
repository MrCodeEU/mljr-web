package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestNewEchoAppliesSecurityHeaders(t *testing.T) {
	e := NewEcho()
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	headers := rec.Header()
	if got := headers.Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'none'") {
		t.Fatalf("Content-Security-Policy = %q, want none default-src", got)
	}
	if got := cspDirective(headers.Get("Content-Security-Policy"), "script-src"); strings.Contains(got, "'unsafe-inline'") {
		t.Fatalf("fallback script-src = %q, must not allow unsafe-inline", got)
	}
	if got := headers.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := headers.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want SAMEORIGIN", got)
	}
	if got := headers.Get("Cross-Origin-Opener-Policy"); got != "same-origin" {
		t.Fatalf("Cross-Origin-Opener-Policy = %q, want same-origin", got)
	}
	if got := headers.Get("Cross-Origin-Resource-Policy"); got != "same-origin" {
		t.Fatalf("Cross-Origin-Resource-Policy = %q, want same-origin", got)
	}
}

func TestRenderWritesHTMLResponse(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := Render(c, http.StatusCreated, h.Div(g.Text("hello"))); err != nil {
		t.Fatal(err)
	}

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get(echo.HeaderContentType); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want text/html; charset=utf-8", got)
	}
	if got := rec.Body.String(); got != "<div>hello</div>" {
		t.Fatalf("body = %q, want rendered div", got)
	}
}

func TestRenderToString(t *testing.T) {
	if got := RenderToString(h.Span(g.Text("ready"))); got != "<span>ready</span>" {
		t.Fatalf("RenderToString() = %q", got)
	}
}

func TestRealIPBehindCaddy(t *testing.T) {
	e := NewEcho()
	cases := []struct {
		name, peer, xff, want string
	}{
		// Caddy reaches the container through the Docker bridge and sets XFF.
		{"caddy via docker bridge", "172.18.0.1:40000", "203.0.113.7", "203.0.113.7"},
		// A client-sent value that Caddy appends to still yields the visitor.
		{"spoofed entry before caddy's", "172.18.0.1:40000", "198.51.100.1, 203.0.113.7", "203.0.113.7"},
		// A public peer is not a trusted proxy, so its XFF is ignored.
		{"direct public client", "203.0.113.9:5000", "198.51.100.1", "203.0.113.9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.peer
			req.Header.Set(echo.HeaderXForwardedFor, tc.xff)
			if got := e.NewContext(req, httptest.NewRecorder()).RealIP(); got != tc.want {
				t.Errorf("RealIP() = %q, want %q", got, tc.want)
			}
		})
	}
}
