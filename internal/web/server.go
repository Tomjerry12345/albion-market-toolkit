// Package web serves the local order-list page and its JSON API. It only ever
// answers requests addressed to loopback (127.0.0.1 / localhost / ::1).
package web

import (
	"embed"
	"encoding/json"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/handlers"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/items"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/store"
)

//go:embed index.html
var assets embed.FS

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

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	b, err := assets.ReadFile("index.html")
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

// ---- naming helpers --------------------------------------------------------

func serverName(id int) string {
	for _, sv := range config.DefaultServers() {
		if sv.ID == id {
			return sv.Name
		}
	}
	return "?"
}

func locationName(id string) string {
	if id == "" {
		return "Lokasi tidak diketahui"
	}
	if n, ok := locations.Resolve(id); ok && n != "" {
		return n
	}
	return id
}

// placeOf is the label an order is grouped under: its city, or the location name
// when the location is outside the cities.
func placeOf(locationID string) string {
	if c, ok := locations.City(locationID); ok {
		return c
	}
	return locationName(locationID)
}

var qualityNames = map[int]string{1: "Normal", 2: "Good", 3: "Outstanding", 4: "Excellent", 5: "Masterpiece"}

func qualityName(q int) string {
	if n, ok := qualityNames[q]; ok {
		return n
	}
	return "Q" + strconv.Itoa(q)
}

// itemName is the display name of an item id ("" when items.txt is absent/unknown).
func (s *Server) itemName(id string) string {
	if s.d.Names == nil {
		return ""
	}
	return s.d.Names.Display(id)
}

// ---- status ----------------------------------------------------------------

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	snap := s.d.Snapshot()
	st := s.d.Stats()
	n, _ := s.d.Store.OrderCount()
	hn, _ := s.d.Store.HistoryCount()
	var last, lastCap int64
	if !snap.LastPacket.IsZero() {
		last = snap.LastPacket.Unix()
	}
	if !st.LastAt.IsZero() {
		lastCap = st.LastAt.Unix()
	}
	out := map[string]any{
		"now":          time.Now().Unix(),
		"listening":    snap.Listening,
		"serverName":   snap.ServerName,
		"locationId":   snap.LocationID,
		"locationName": snap.LocationName,
		"lastPacket":   last,
		"lastCapture":  lastCap,
		"lastKind":     st.LastKind,
		"session":      map[string]int64{"orders": st.Orders},
		"database":     map[string]int64{"orders": n, "history": hn},
		"namesLoaded":  s.d.Names != nil && s.d.Names.Loaded(),
		"namesCount":   0,
		"namesPath":    "",
		"dataDir":      s.d.DataDir,
		"error":        s.d.Err(),
		"logs":         s.d.Logs(),
	}
	if s.d.Names != nil {
		out["namesCount"] = s.d.Names.Count()
		out["namesPath"] = s.d.Names.Path()
	}
	writeJSON(w, out)
}

// ---- search & cities -------------------------------------------------------

// cityParam reads the optional ?city= filter. A city outside the known list is
// treated as "no filter" so a stale value never hides everything.
func cityParam(r *http.Request) string {
	c := strings.TrimSpace(r.URL.Query().Get("city"))
	for _, k := range locations.Cities {
		if strings.EqualFold(c, k) {
			return k
		}
	}
	return ""
}

// inCity reports whether a location id belongs to the city ("" = any location).
func inCity(locationID, city string) bool {
	if city == "" {
		return true
	}
	c, ok := locations.City(locationID)
	return ok && c == city
}

type searchHit struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	LastSeen int64  `json:"lastSeen"`
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	city := cityParam(r)
	hits := map[string]*searchHit{}
	if rows, err := s.d.Store.OrderItemLocations(0); err == nil {
		for _, it := range rows {
			if !inCity(it.LocationID, city) {
				continue
			}
			h := hits[it.Key]
			if h == nil {
				h = &searchHit{ID: it.Key, Name: s.itemName(it.Key)}
				hits[it.Key] = h
			}
			if it.LastSeen > h.LastSeen {
				h.LastSeen = it.LastSeen
			}
		}
	}
	out := []*searchHit{}
	for _, h := range hits {
		if q == "" || strings.Contains(strings.ToLower(h.ID), q) || strings.Contains(strings.ToLower(h.Name), q) {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen != out[j].LastSeen {
			return out[i].LastSeen > out[j].LastSeen
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > 25 {
		out = out[:25]
	}
	writeJSON(w, out)
}

type cityView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Items    int    `json:"items"`
	LastSeen int64  `json:"lastSeen"`
}

// cities lists every known city with how many items have orders there, so the
// page can offer a city filter (cities without data are listed with 0 items).
func (s *Server) cities(w http.ResponseWriter, _ *http.Request) {
	items := map[string]map[string]bool{}
	seen := map[string]int64{}
	if rows, err := s.d.Store.OrderItemLocations(0); err == nil {
		for _, it := range rows {
			c, ok := locations.City(it.LocationID)
			if !ok {
				continue
			}
			if items[c] == nil {
				items[c] = map[string]bool{}
			}
			items[c][it.Key] = true
			if it.LastSeen > seen[c] {
				seen[c] = it.LastSeen
			}
		}
	}
	out := make([]cityView, 0, len(locations.Cities))
	for _, c := range locations.Cities {
		out = append(out, cityView{ID: c, Name: c, Items: len(items[c]), LastSeen: seen[c]})
	}
	writeJSON(w, out)
}

// ---- orders ----------------------------------------------------------------

type groupView struct {
	book.Group
	ServerName  string `json:"serverName"`
	QualityName string `json:"qualityName"`
	IsCity      bool   `json:"isCity"` // Place is one of the known cities
}

type orderItemView struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	LastSeen int64       `json:"lastSeen"`
	Groups   []groupView `json:"groups"`
}

// bookOrders converts stored rows to book rows, keeping only the given city.
func bookOrders(rows []store.OrderRow, city string) []book.Order {
	out := make([]book.Order, 0, len(rows))
	for _, r := range rows {
		if !inCity(r.LocationID, city) {
			continue
		}
		out = append(out, book.Order{
			Server: r.ServerID, Place: placeOf(r.LocationID), Quality: r.Quality, Side: r.AuctionType,
			Price: r.PriceRaw, Amount: r.Amount, Expires: r.Expires, SeenAt: r.SeenAt,
		})
	}
	return out
}

func (s *Server) orderView(id string, n int, city string) (orderItemView, error) {
	rows, err := s.d.Store.OrdersForItem(id, 8000)
	if err != nil {
		return orderItemView{}, err
	}
	v := orderItemView{ID: id, Name: s.itemName(id), Groups: []groupView{}}
	for _, g := range book.Summarize(bookOrders(rows, city), n, time.Now()) {
		if g.SeenAt > v.LastSeen {
			v.LastSeen = g.SeenAt
		}
		isCity := false
		for _, c := range locations.Cities {
			if c == g.Place {
				isCity = true
			}
		}
		v.Groups = append(v.Groups, groupView{Group: g, ServerName: serverName(g.Server), QualityName: qualityName(g.Quality), IsCity: isCity})
	}
	return v, nil
}

func (s *Server) ordersRecent(w http.ResponseWriter, r *http.Request) {
	n := qint(r, "n", 5, 1, 50)
	limit := qint(r, "limit", 6, 1, 30)
	minutes := qint(r, "minutes", 30, 1, 24*60)
	city := cityParam(r)
	locs, err := s.d.Store.OrderItemLocations(time.Now().Add(-time.Duration(minutes) * time.Minute).Unix())
	if err != nil {
		fail(w, err)
		return
	}
	last := map[string]int64{}
	for _, it := range locs {
		if inCity(it.LocationID, city) && it.LastSeen > last[it.Key] {
			last[it.Key] = it.LastSeen
		}
	}
	keys := make([]string, 0, len(last))
	for k := range last {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if last[keys[i]] != last[keys[j]] {
			return last[keys[i]] > last[keys[j]]
		}
		return keys[i] < keys[j]
	})
	out := []orderItemView{}
	for _, k := range keys {
		if len(out) >= limit {
			break
		}
		v, err := s.orderView(k, n, city)
		if err != nil {
			fail(w, err)
			return
		}
		if len(v.Groups) > 0 {
			out = append(out, v)
		}
	}
	writeJSON(w, out)
}

func (s *Server) ordersItem(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id wajib", http.StatusBadRequest)
		return
	}
	v, err := s.orderView(id, qint(r, "n", 5, 1, 50), cityParam(r))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, v)
}
