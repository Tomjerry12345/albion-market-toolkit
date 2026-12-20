package handlers

import (
	"path/filepath"
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/store"
)

func setup(t *testing.T) (*Orders, *store.Store, *state.State) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := state.New()
	st.SetServer(&config.Server{ID: 3, Name: "Europe"})
	return NewOrders(st, db, nil), db, st
}

func TestOrdersStoredWithLocationAndSideFallback(t *testing.T) {
	o, db, st := setup(t)
	st.SetLocation(state.Location{ID: "3005", Name: "Caerleon"})
	o.handle([]string{
		`{"Id":1,"ItemTypeId":"T4_BAG","LocationId":"0007","QualityLevel":1,"UnitPriceSilver":12340000,"Amount":3,"AuctionType":"offer","Expires":"2999-01-01T00:00:00"}`,
		`{"Id":2,"ItemTypeId":"T4_BAG","QualityLevel":1,"UnitPriceSilver":11000000,"Amount":1}`, // no location, no side
		`{not json`,
		`{"Id":3,"ItemTypeId":"","UnitPriceSilver":1}`, // no item
	}, market.AuctionRequest, true)
	rows, err := db.OrdersForItem("T4_BAG", 10)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	by := map[int64]store.OrderRow{}
	for _, r := range rows {
		by[r.PriceRaw] = r
	}
	if r := by[12340000]; r.LocationID != "0007" || r.AuctionType != "offer" || r.ServerID != 3 || r.Amount != 3 {
		t.Fatalf("explicit order: %+v", r)
	}
	if r := by[11000000]; r.LocationID != "3005" || r.AuctionType != "request" {
		t.Fatalf("fallback order: %+v", r)
	}
	if s := o.Stats(); s.Orders != 2 || s.LastKind != "orders" || s.LastAt.IsZero() {
		t.Fatalf("stats=%+v", s)
	}
}

// Seeing the same order again refreshes it instead of duplicating it.
func TestOrderUpsert(t *testing.T) {
	o, db, _ := setup(t)
	order := func(price int) []string {
		return []string{`{"Id":42,"ItemTypeId":"T4_BAG","LocationId":"3005","QualityLevel":1,"UnitPriceSilver":` +
			itoa(price) + `,"Amount":3,"AuctionType":"offer"}`}
	}
	o.handle(order(12340000), market.AuctionOffer, true)
	o.handle(order(10000000), market.AuctionOffer, true)
	n, _ := db.OrderCount()
	rows, _ := db.OrdersForItem("T4_BAG", 5)
	if n != 1 || rows[0].PriceRaw != 10000000 {
		t.Fatalf("count=%d rows=%+v", n, rows)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
