package web

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"

	"mljr-web/ui/fonts"
)

// MountStatic serves a project's embedded assets/static under /static/ in prod,
// and the on-disk path under /static/ in dev (so tailwind --watch and edits
// land without rebuild).
func MountStatic(e *echo.Echo, embedded fs.FS, devPath string, dev bool) {
	if dev {
		e.Static("/static", devPath)
		return
	}
	sub, err := fs.Sub(embedded, "assets/static")
	if err != nil {
		panic(err)
	}
	e.GET("/static/*", echo.WrapHandler(http.StripPrefix("/static/", cached(sub))))
}

// cached serves fsys with a short cache lifetime and a content ETag. Embedded
// files have no modification time, so without these browsers cannot cache at
// all. The lifetime is short because the file names are not versioned.
func cached(fsys fs.FS) http.Handler {
	etags := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		etags[path] = `"` + hex.EncodeToString(sum[:8]) + `"`
		return nil
	})
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if etag, ok := etags[r.URL.Path]; ok {
			w.Header().Set("Cache-Control", "public, max-age=300")
			w.Header().Set("ETag", etag)
		}
		files.ServeHTTP(w, r)
	})
}

// MountFonts serves the shared web fonts (ui/fonts) under /fonts/ with a long
// cache lifetime; the file names are versioned by their fontsource release.
func MountFonts(e *echo.Echo) {
	fsrv := http.StripPrefix("/fonts/", http.FileServer(http.FS(fonts.FS)))
	e.GET("/fonts/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fsrv.ServeHTTP(w, r)
	})))
}

// MountLogos serves a project's logo variants (assets/static/img/logo) under
// /logo/, so the brand assets can be linked from other sites (e.g. mljr.eu/logo/Logo-h.png).
func MountLogos(e *echo.Echo, embedded fs.FS, devPath string, dev bool) {
	if dev {
		e.Static("/logo", devPath+"/img/logo")
		return
	}
	sub, err := fs.Sub(embedded, "assets/static/img/logo")
	if err != nil {
		panic(err)
	}
	e.GET("/logo/*", echo.WrapHandler(http.StripPrefix("/logo/", http.FileServer(http.FS(sub)))))
}

// MountDataAssets serves the mljr-data tree's assets/ directory (project
// screenshots, thesis PDFs, etc.) under /assets/. dataFile is the resolved
// HOMEPAGE_DATA_FILE path (<repo>/generated/site-data.json); assets/ is its
// sibling. This is plain filesystem serving in both dev and prod — content
// is synced onto disk at runtime, not embedded into the binary.
func MountDataAssets(e *echo.Echo, dataFile string) {
	assetsDir := filepath.Join(filepath.Dir(filepath.Dir(dataFile)), "assets")
	e.Static("/assets", assetsDir)
}

// IsDev reports whether the process is in dev mode.
func IsDev() bool { return os.Getenv("MLJR_ENV") != "prod" }
