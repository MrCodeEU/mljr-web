package web

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// NewEcho returns an Echo instance pre-configured with logging, recovery,
// security headers, and gzip compression excluding SSE endpoints.
func NewEcho() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	// Caddy on the host proxies to the published container port, so the
	// direct peer is a private Docker address and Caddy writes the client
	// address into X-Forwarded-For (it trusts no upstream proxy, so a
	// client-sent value is dropped). Echo 4.16.3 ignores the header unless
	// an extractor is set; this one trusts only loopback, link-local and
	// private peers, so c.RealIP() is the visitor and not Caddy.
	e.IPExtractor = echo.ExtractIPFromXFFHeader()
	e.HidePort = true

	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogRemoteIP:  true,
		LogHost:      true,
		LogMethod:    true,
		LogURI:       true,
		LogUserAgent: true,
		LogStatus:    true,
		LogError:     true,
		LogLatency:   true,
		HandleError:  true,
		LogValuesFunc: func(_ echo.Context, v middleware.RequestLoggerValues) error {
			log.Printf("request remote_ip=%s host=%s method=%s uri=%s status=%d latency=%s error=%v user_agent=%q",
				v.RemoteIP, v.Host, v.Method, v.URI, v.Status, v.Latency, v.Error, v.UserAgent)
			return nil
		},
	}))
	e.Use(SecurityHeaders())
	e.Use(LocaleMiddleware())
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Skipper: func(c echo.Context) bool {
			p := c.Path()
			// SSE endpoints must not be buffered/compressed.
			return p == "/sse" || (len(p) >= 5 && p[:5] == "/sse/") || (len(p) >= 5 && p[:5] == "/api/")
		},
	}))
	return e
}
