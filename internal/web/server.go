// Package web serves the local order-list page and its JSON API. It only ever
// answers requests addressed to loopback (127.0.0.1 / localhost / ::1).
package web

import (
	"encoding/json"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/handlers"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/items"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/store"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Deps are the data sources the server reads from.
type Deps struct {
	Store    *store.Store
	Names    *items.Names // optional: only used to show display names
	Snapshot func() state.Snapshot
	Stats    func() handlers.Stats
	Err      func() string   // capture start error, "" if none
	Logs     func() []string // recent log lines
	DataDir  string
}

// Server is the HTTP handler.
type Server struct {
	d   Deps
	mux *http.ServeMux

	stabMu    sync.Mutex
	stabCache map[string]stabEntry
}

// New builds the handler.
func New(d Deps) http.Handler {
	s := &Server{d: d, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /{$}", s.index)
	s.mux.HandleFunc("GET /api/status", s.status)
	s.mux.HandleFunc("GET /api/cities", s.cities)
	s.mux.HandleFunc("GET /api/search", s.search)
	s.mux.HandleFunc("GET /api/orders/recent", s.ordersRecent)
	s.mux.HandleFunc("GET /api/orders/item", s.ordersItem)
	s.mux.HandleFunc("GET /api/craft", s.craftHandler)
	s.mux.HandleFunc("GET /api/direct", s.directHandler)
	s.mux.HandleFunc("GET /api/calc", s.calcHandler)
	s.mux.HandleFunc("GET /api/plan", s.planHandler)
	s.mux.HandleFunc("GET /api/mount", s.mountHandler)
	s.mux.HandleFunc("GET /api/trip", s.tripHandler)
	s.mux.HandleFunc("GET /api/stability", s.stabilityHandler)
	s.mux.HandleFunc("GET /api/checklist", s.checklistHandler)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !loopbackHost(r.Host) { // blocks DNS-rebinding style access
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Access-Control-Allow-Origin", "*") // read-only price data
		w.Header().Set("Cache-Control", "no-store")
	}
	s.mux.ServeHTTP(w, r)
}

func loopbackHost(hostport string) bool {
	h := hostport
	if hh, _, err := net.SplitHostPort(hostport); err == nil {
		h = hh
	}
	h = strings.Trim(h, "[]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func qint(r *http.Request, key string, def, min, max int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
