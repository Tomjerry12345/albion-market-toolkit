package store

import (
	"path/filepath"
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestOrderQueries(t *testing.T) {
	s := open(t)
	a := market.Order{ID: 1, ItemTypeID: "T4_BAG", LocationID: "3005", QualityLevel: 1, UnitPriceSilver: 12000000, Amount: 2, AuctionType: market.AuctionOffer, Expires: "2999-01-01T00:00:00"}
	b := market.Order{ID: 2, ItemTypeID: "T4_BAG", LocationID: "0007", QualityLevel: 1, UnitPriceSilver: 11000000, Amount: 1, AuctionType: market.AuctionRequest}
	c := market.Order{ID: 3, ItemTypeID: "T5_BAG", LocationID: "3005", QualityLevel: 1, UnitPriceSilver: 99000000, Amount: 1, AuctionType: market.AuctionOffer}
	if err := s.SaveOrders(3, []market.Order{a, b, c}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.OrdersForItem("T4_BAG", 10)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	locs, err := s.OrderItemLocations(0)
	if err != nil || len(locs) != 3 { // (T4,3005) (T4,0007) (T5,3005)
		t.Fatalf("locs=%+v err=%v", locs, err)
	}
	if recent, _ := s.OrderItemLocations(1 << 40); len(recent) != 0 {
		t.Fatalf("nothing should be that recent: %+v", recent)
	}
	if n, _ := s.OrderCount(); n != 3 {
		t.Fatalf("count=%d", n)
	}
	if n, _ := s.PurgeOrders(1); n != 0 {
		t.Fatalf("purged %d recent rows", n)
	}
	if n, _ := s.PurgeOrders(1 << 40); n != 3 {
		t.Fatalf("purged %d, want 3", n)
	}
}

// A database written by an earlier version (other tables, same orders table)
// opens fine and keeps its data.
func TestOpenKeepsExistingTables(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`CREATE TABLE market_history (x INTEGER); INSERT INTO market_history VALUES (7);`); err != nil {
		t.Fatal(err)
	}
	s.SaveOrders(1, []market.Order{{ID: 9, ItemTypeID: "T4_BAG", LocationID: "3005", UnitPriceSilver: 1}})
	s.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	var n int
	if err := s2.db.QueryRow(`SELECT x FROM market_history`).Scan(&n); err != nil || n != 7 {
		t.Fatalf("legacy table lost: %v %d", err, n)
	}
	if c, _ := s2.OrderCount(); c != 1 {
		t.Fatalf("orders=%d", c)
	}
}

// Opening a price chart is logged even when the chart is empty, and old stored
// points still count as a check.
func TestHistoryChecks(t *testing.T) {
	s := open(t)
	pt := []market.History{{ItemAmount: 5, SilverAmount: 50000, Timestamp: 638000000000000000}}
	if err := s.SaveHistory(2, 100, "1002", 1, 0, pt); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveHistory(2, 101, "1002", 1, 0, nil); err != nil { // empty chart
		t.Fatal(err)
	}
	if err := s.SaveHistory(3, 102, "1002", 1, 0, nil); err != nil { // other server
		t.Fatal(err)
	}
	rows, err := s.HistoryChecks(2)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	for _, r := range rows {
		if r.SeenAt == 0 || r.LocationID != "1002" {
			t.Fatalf("bad row %+v", r)
		}
	}
	if all, _ := s.HistoryChecks(0); len(all) != 3 {
		t.Fatalf("all=%+v", all)
	}
}
