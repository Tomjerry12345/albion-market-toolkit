package web

import (
	"bytes"
	"embed"
	"net/http"
)

// The page is kept as separate files under ui/ and joined into one document
// when served, so the browser receives a single self-contained page.
//
//go:embed ui
var assets embed.FS

// jsFiles is the load order. All files share one <script>, so a new file must be
// listed here, after the files whose top-level variables it uses while loading.
var jsFiles = []string{
	"01-i18n-en.js",
	"02-i18n-server.js",
	"03-core.js",
	"04-state.js",
	"05-orders.js",
	"06-calc.js",
	"07-plan.js",
	"08-plan-market.js",
	"09-plan-detail.js",
	"10-mount.js",
	"11-stability.js",
	"12-trip.js",
	"13-stability-view.js",
	"14-checklist.js",
	"15-main-loop.js",
	"16-ui-sync.js",
	"17-lots.js",
	"18-events.js",
	"19-search.js",
	"20-craft.js",
	"21-start.js",
}

func buildPage() ([]byte, error) {
	page, err := assets.ReadFile("ui/index.html")
	if err != nil {
		return nil, err
	}
	css, err := assets.ReadFile("ui/style.css")
	if err != nil {
		return nil, err
	}
	var js bytes.Buffer
	for _, name := range jsFiles {
		b, err := assets.ReadFile("ui/js/" + name)
		if err != nil {
			return nil, err
		}
		js.Write(b)
	}
	page = bytes.Replace(page, []byte("/*CSS*/\n"), css, 1)
	return bytes.Replace(page, []byte("/*JS*/\n"), js.Bytes(), 1), nil
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	b, err := buildPage()
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}
