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
	"i18n-en.js",
	"i18n-server.js",
	"core.js",
	"state.js",
	"orders.js",
	"calc.js",
	"plan.js",
	"plan-market.js",
	"plan-detail.js",
	"mount.js",
	"stability.js",
	"trip.js",
	"stability-view.js",
	"checklist.js",
	"main-loop.js",
	"ui-sync.js",
	"lots.js",
	"events.js",
	"search.js",
	"craft.js",
	"start.js",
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
