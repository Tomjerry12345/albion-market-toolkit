package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/photon"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/phototest"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
)

func get(t *testing.T, h http.Handler, host, path string, out any) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "http://"+host+path, nil)
	req.Host = host
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if out != nil && rec.Code == 200 {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s: bad json: %v\n%s", path, err, rec.Body.String())
		}
	}
	return rec
}

func newApp(t *testing.T, itemsTxt string) *App {
	t.Helper()
	dir := t.TempDir()
	if itemsTxt != "" {
		if err := os.WriteFile(filepath.Join(dir, "items.txt"), []byte(itemsTxt), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, err := New(Options{DataDir: dir, Config: config.Default()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Stop)
	a.State.SetServer(&config.Server{ID: 3, Name: "Europe"})
	a.State.SetLocation(state.Location{ID: "3005", Name: "Caerleon"})
	return a
}

// orderJSON is one order as the game serializes it inside an auction response.
func orderJSON(id int, item, loc, side string, price int64, amt int) string {
	b, _ := json.Marshal(map[string]any{"Id": id, "ItemTypeId": item, "LocationId": loc, "QualityLevel": 1,
		"UnitPriceSilver": price * 10000, "Amount": amt, "AuctionType": side, "Expires": "2999-01-01T00:00:00"})
	return string(b)
}

var nextOrderID = 1000

// inject simulates the market answering a search for item in loc: one response
// with the sell orders (offers) and one with the buy orders (requests).
func inject(a *App, loc, item string, offers, requests []int64) {
	var off, req []string
	for _, p := range offers {
		nextOrderID++
		off = append(off, orderJSON(nextOrderID, item, loc, "offer", p, 2))
	}
	for _, p := range requests {
		nextOrderID++
		req = append(req, orderJSON(nextOrderID, item, loc, "request", p, 4))
	}
	if len(off) > 0 {
		a.Inject(phototest.ResponsePacket(byte(photon.OpAuctionGetOffers), 0, map[byte]any{
			253: int16(photon.OpAuctionGetOffers), 0: off}))
	}
	if len(req) > 0 {
		a.Inject(phototest.ResponsePacket(byte(photon.OpAuctionGetRequests), 0, map[byte]any{
			253: int16(photon.OpAuctionGetRequests), 0: req}))
	}
}

func TestEndToEndOrdersAndCityFilter(t *testing.T) {
	a := newApp(t, "944: T4_BAG : Adept's Bag\n")
	h := a.Handler()

	// the player searches the same item in Caerleon, then in Lymhurst
	inject(a, "3005", "T4_BAG", []int64{1500, 1200, 1300, 1600, 1250, 1400}, []int64{900, 1000})
	inject(a, "1002", "T4_BAG", []int64{2000, 2100}, []int64{1800})

	type side struct {
		Count            int
		Min, Max, Median int64
		Top              []struct {
			Price  int64
			Amount int
		}
	}
	type group struct {
		Place, QualityName, ServerName string
		IsCity                         bool
		Sell, Buy                      side
	}
	var all struct {
		ID, Name string
		Groups   []group
	}
	get(t, h, "127.0.0.1:8800", "/api/orders/item?id=T4_BAG&n=3", &all)
	if all.Name != "Adept's Bag" || len(all.Groups) != 2 {
		t.Fatalf("all cities = %+v", all)
	}

	var cae struct{ Groups []group }
	get(t, h, "127.0.0.1:8800", "/api/orders/item?id=T4_BAG&n=3&city=Caerleon", &cae)
	if len(cae.Groups) != 1 {
		t.Fatalf("caerleon = %+v", cae)
	}
	g := cae.Groups[0]
	if g.Place != "Caerleon" || !g.IsCity || g.QualityName != "Normal" || g.ServerName != "Europe" {
		t.Fatalf("group = %+v", g)
	}
	if g.Sell.Count != 6 || g.Sell.Min != 1200 || g.Sell.Max != 1600 || g.Sell.Median != 1350 {
		t.Fatalf("sell = %+v", g.Sell)
	}
	if len(g.Sell.Top) != 3 || g.Sell.Top[0].Price != 1200 || g.Sell.Top[1].Price != 1250 || g.Sell.Top[0].Amount != 2 {
		t.Fatalf("sell top3 (cheapest first) = %+v", g.Sell.Top)
	}
	if g.Buy.Count != 2 || g.Buy.Min != 900 || g.Buy.Max != 1000 || g.Buy.Top[0].Price != 1000 {
		t.Fatalf("buy (highest first) = %+v", g.Buy)
	}

	var lym struct{ Groups []group }
	get(t, h, "127.0.0.1:8800", "/api/orders/item?id=T4_BAG&city=Lymhurst", &lym)
	if len(lym.Groups) != 1 || lym.Groups[0].Place != "Lymhurst" || lym.Groups[0].Sell.Min != 2000 || lym.Groups[0].Buy.Max != 1800 {
		t.Fatalf("lymhurst = %+v", lym)
	}
	var none struct{ Groups []group }
	get(t, h, "127.0.0.1:8800", "/api/orders/item?id=T4_BAG&city=Martlock", &none)
	if len(none.Groups) != 0 {
		t.Fatalf("martlock should have no orders: %+v", none)
	}

	// the automatic list shows what was just captured, and honours the filter
	var recent []struct {
		ID, Name string
		Groups   []group
	}
	get(t, h, "127.0.0.1:8800", "/api/orders/recent", &recent)
	if len(recent) != 1 || recent[0].ID != "T4_BAG" || len(recent[0].Groups) != 2 {
		t.Fatalf("recent = %+v", recent)
	}
	get(t, h, "127.0.0.1:8800", "/api/orders/recent?city=Lymhurst", &recent)
	if len(recent) != 1 || len(recent[0].Groups) != 1 {
		t.Fatalf("recent lymhurst = %+v", recent)
	}
	get(t, h, "127.0.0.1:8800", "/api/orders/recent?city=Martlock", &recent)
	if len(recent) != 0 {
		t.Fatalf("recent martlock = %+v", recent)
	}

	// search by id or display name, filtered by city
	var hits []struct{ ID, Name string }
	get(t, h, "127.0.0.1:8800", "/api/search?q=adept&city=Caerleon", &hits)
	if len(hits) != 1 || hits[0].ID != "T4_BAG" || hits[0].Name != "Adept's Bag" {
		t.Fatalf("search caerleon = %+v", hits)
	}
	get(t, h, "127.0.0.1:8800", "/api/search?q=t4_&city=Martlock", &hits)
	if len(hits) != 0 {
		t.Fatalf("search martlock = %+v", hits)
	}

	// city list with item counts
	var cities []struct {
		ID    string
		Items int
	}
	get(t, h, "127.0.0.1:8800", "/api/cities", &cities)
	counts := map[string]int{}
	for _, c := range cities {
		counts[c.ID] = c.Items
	}
	if len(cities) != 7 || counts["Caerleon"] != 1 || counts["Lymhurst"] != 1 || counts["Martlock"] != 0 {
		t.Fatalf("cities = %+v", cities)
	}

	// status reports the order count (6+2 in Caerleon, 2+1 in Lymhurst)
	var st struct {
		Database, Session map[string]int64
		LastKind          string
	}
	get(t, h, "127.0.0.1:8800", "/api/status", &st)
	if st.Database["orders"] != 11 || st.Session["orders"] != 11 || st.LastKind != "orders" {
		t.Fatalf("status = %+v", st)
	}
}

// Orders carry their own market, so nothing depends on knowing where you stand.
func TestOrdersNeedNoLocation(t *testing.T) {
	a := newApp(t, "")
	a.State.SetLocation(state.Location{}) // location unknown
	inject(a, "0007", "T5_ORE", []int64{500}, nil)
	var v struct{ Groups []struct{ Place string } }
	get(t, a.Handler(), "127.0.0.1:8800", "/api/orders/item?id=T5_ORE", &v)
	if len(v.Groups) != 1 || v.Groups[0].Place != "Thetford" {
		t.Fatalf("groups = %+v", v)
	}
}

func TestRemovedEndpointsAreGone(t *testing.T) {
	a := newApp(t, "")
	h := a.Handler()
	for _, p := range []string{"/api/history/recent", "/api/history/item?id=T4_BAG", "/api/gold", "/api/emv/recent"} {
		if rec := get(t, h, "127.0.0.1:8800", p, nil); rec.Code != 404 && rec.Code != 405 {
			t.Errorf("%s -> %d, want 404", p, rec.Code)
		}
	}
}

func TestOnlyLoopbackHostsAreServed(t *testing.T) {
	a := newApp(t, "")
	h := a.Handler()
	for _, host := range []string{"127.0.0.1:8800", "localhost:8800", "[::1]:8800"} {
		if rec := get(t, h, host, "/api/status", nil); rec.Code != 200 {
			t.Errorf("%s -> %d", host, rec.Code)
		}
	}
	for _, host := range []string{"evil.example.com", "192.168.1.5:8800", "evil.com:8800"} {
		if rec := get(t, h, host, "/api/status", nil); rec.Code != 403 {
			t.Errorf("%s -> %d, want 403", host, rec.Code)
		}
	}
	if rec := get(t, h, "127.0.0.1:8800", "/", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Albion Market Toolkit") {
		t.Errorf("index not served: %d", rec.Code)
	}
}
