package book

import (
	"testing"
	"time"
)

func ord(side string, price int64, amt int, seen int64) Order {
	return Order{Server: 3, Place: "Caerleon", Quality: 1, Side: side, Price: price * 10000, Amount: amt, SeenAt: seen}
}

func TestSummarizeRangeMedianTop(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	rows := []Order{
		ord("offer", 1500, 1, 1_000_000), ord("offer", 1200, 2, 1_000_000),
		ord("offer", 1300, 5, 999_990), ord("offer", 1600, 1, 999_995),
		ord("request", 900, 4, 1_000_000), ord("request", 1000, 1, 1_000_000),
	}
	gs := Summarize(rows, 3, now)
	if len(gs) != 1 {
		t.Fatalf("groups = %d", len(gs))
	}
	g := gs[0]
	if g.Sell.Count != 4 || g.Sell.Min != 1200 || g.Sell.Max != 1600 || g.Sell.Median != 1400 {
		t.Fatalf("sell = %+v", g.Sell)
	}
	if len(g.Sell.Top) != 3 || g.Sell.Top[0].Price != 1200 || g.Sell.Top[0].Amount != 2 || g.Sell.Top[2].Price != 1500 {
		t.Fatalf("sell top (cheapest first, n=3) = %+v", g.Sell.Top)
	}
	if g.Buy.Count != 2 || g.Buy.Min != 900 || g.Buy.Max != 1000 || g.Buy.Top[0].Price != 1000 {
		t.Fatalf("buy (highest first) = %+v", g.Buy)
	}
	if g.Sell.SeenAt != 1_000_000 || g.Buy.SeenAt != 1_000_000 || g.SeenAt != 1_000_000 {
		t.Fatalf("seenAt = %d/%d/%d", g.Sell.SeenAt, g.Buy.SeenAt, g.SeenAt)
	}
}

func TestSummarizeIgnoresOldCapturesExpiredAndZeroPrice(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	seen := now.Unix()
	old := ord("offer", 100, 1, seen-3600) // earlier visit: outside the window
	cur := ord("offer", 2000, 1, seen)
	exp := ord("offer", 50, 1, seen)
	exp.Expires = "2026-12-01T00:00:00" // already expired
	live := ord("offer", 2100, 1, seen)
	live.Expires = "2026-12-20T00:00:00.0000000"
	zero := ord("offer", 0, 1, seen)
	gs := Summarize([]Order{old, cur, exp, live, zero}, 5, now)
	if len(gs) != 1 || gs[0].Sell.Count != 2 || gs[0].Sell.Min != 2000 || gs[0].Sell.Max != 2100 {
		t.Fatalf("got %+v", gs)
	}
}

func TestSummarizeSeparatesPlaceQualityServer(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	a := ord("offer", 1000, 1, 1_000_000)
	b := a
	b.Quality = 3
	c := a
	c.Place = "Thetford"
	d := a
	d.Server = 1
	if gs := Summarize([]Order{a, b, c, d}, 5, now); len(gs) != 4 {
		t.Fatalf("groups = %d, want 4", len(gs))
	}
	if gs := Summarize(nil, 5, now); len(gs) != 0 {
		t.Fatal("expected no groups")
	}
}
