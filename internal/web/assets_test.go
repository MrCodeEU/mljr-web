package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
)

// Without cache headers every showcase preview iframe re-downloads CSS and JS.
func TestMountStaticCaching(t *testing.T) {
	e := echo.New()
	MountStatic(e, fstest.MapFS{"assets/static/app.css": {Data: []byte("a{}")}}, "", false)

	get := func(etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	first := get("")
	if got := first.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	if code := get(etag).Code; code != http.StatusNotModified {
		t.Fatalf("revalidation status = %d, want 304", code)
	}
}
