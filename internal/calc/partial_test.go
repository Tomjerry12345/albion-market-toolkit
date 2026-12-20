package calc

import (
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
)

// Only your own order is readable (1 unit at 82); history says ~80.
func TestPartialBookUsesHistoryForRest(t *testing.T) {
	ord := []CityPrice{{City: "Caerleon", Offer: 82, OfferN: 1, OfferDepth: []book.Entry{{Price: 82, Amount: 1}}}}
	hist := []CityPrice{{City: "Caerleon", Offer: 80, Request: 78, OfferN: 50, RequestN: 50, Avg: true}}
	ps := MergePrices(ord, hist)
	q := buyQuote(ps, 100)
	if q == nil || q.Short != 0 || q.Est != 99 {
		t.Fatalf("want est 99 short 0, got %+v", q)
	}
	if want := int64(80); q.Price != want { // (82 + 99*80)/100 = 80.02
		t.Fatalf("price %d want %d", q.Price, want)
	}
}

// No history: old behaviour (short warning) stays.
func TestPartialBookNoHistoryStillShort(t *testing.T) {
	ord := []CityPrice{{City: "Caerleon", Offer: 82, OfferN: 1, OfferDepth: []book.Entry{{Price: 82, Amount: 1}}}}
	q := buyQuote(MergePrices(ord, nil), 100)
	if q == nil || q.Short != 99 || q.Est != 0 {
		t.Fatalf("got %+v", q)
	}
}

// Sell order with only your own (higher) order visible: price capped by history.
func TestSellOrderCappedByHistory(t *testing.T) {
	ord := []CityPrice{{City: "Caerleon", Offer: 60, OfferN: 1, OfferDepth: []book.Entry{{Price: 60, Amount: 1}}}}
	hist := []CityPrice{{City: "Caerleon", Offer: 55, Request: 52, Avg: true}}
	q := sellQuote(MergePrices(ord, hist), false, 100)
	if q == nil || q.Price != 52 || q.Est != 100 {
		t.Fatalf("got %+v", q)
	}
	// history higher than visible order: keep the visible (lower) price
	hist[0].Request = 70
	q = sellQuote(MergePrices(ord, hist), false, 100)
	if q.Price != 60 || q.Est != 0 {
		t.Fatalf("got %+v", q)
	}
}

// A side with no readable order (e.g. buy orders) falls back to history.
func TestMissingSideFromHistory(t *testing.T) {
	ord := []CityPrice{{City: "Caerleon", Offer: 60, OfferN: 1}}
	hist := []CityPrice{{City: "Caerleon", Offer: 55, Request: 52, RequestN: 9, Avg: true}}
	q := sellQuote(MergePrices(ord, hist), true, 10)
	if q == nil || q.Price != 52 || q.Est != 10 {
		t.Fatalf("got %+v", q)
	}
}

func TestOrderAndHistoryShownTogether(t *testing.T) {
	ord := []CityPrice{{City: "Caerleon", Offer: 82, OfferN: 1, OfferDepth: []book.Entry{{Price: 82, Amount: 1}}}}
	hist := []CityPrice{{City: "Caerleon", Offer: 80, Request: 78, OfferN: 50, RequestN: 40, Latest: 79, Mean24: 80, Lo24: 70, Hi24: 90, Avg: true}}
	ps := MergePrices(ord, hist)
	if q := buyQuote(ps, 100); q.Hist == nil || q.Hist.Price != 80 || q.Hist.Hi != 90 || q.Hist.Count != 50 {
		t.Fatalf("buy hist %+v", q.Hist)
	}
	if q := sellQuote(ps, false, 100); q.Hist == nil || q.Hist.Price != 78 {
		t.Fatalf("sell hist %+v", q.Hist)
	}
}

func TestProfitUsesHistoryAndIsMarkedEstimated(t *testing.T) {
	// T2 fiber -> cloth, only your own 1-unit offers readable in Caerleon
	mk := func(withHist bool) Row {
		price := func(id string) []CityPrice {
			var ord, hist []CityPrice
			switch id {
			case "T2_FIBER":
				ord = []CityPrice{{City: "Caerleon", Offer: 82, OfferN: 1, OfferDepth: []book.Entry{{Price: 82, Amount: 1}}, Request: 70, RequestN: 1, RequestDepth: []book.Entry{{Price: 70, Amount: 1}}}}
				hist = []CityPrice{{City: "Caerleon", Offer: 60, Request: 58, Avg: true}}
			case "T2_CLOTH":
				ord = []CityPrice{{City: "Caerleon", Offer: 200, OfferN: 1, OfferDepth: []book.Entry{{Price: 200, Amount: 1}}}}
				hist = []CityPrice{{City: "Caerleon", Offer: 260, Request: 250, Avg: true}}
			}
			if !withHist {
				hist = nil
			}
			return MergePrices(ord, hist)
		}
		set := DefaultSettings()
		set.Gather = false
		set.Families = []string{"fiber"}
		for _, fr := range Compute(set, price) {
			for _, r := range fr.Rows {
				if r.Tier == 2 {
					return r
				}
			}
		}
		t.Fatal("no row")
		return Row{}
	}
	with, without := mk(true), mk(false)
	if !with.Estimated || without.Estimated {
		t.Fatalf("estimated flags: with=%v without=%v", with.Estimated, without.Estimated)
	}
	if with.Gain <= without.Gain { // history prices the 99 other units cheaper than the lone 82 order
		t.Fatalf("gain with history %d should exceed %d", with.Gain, without.Gain)
	}
}

// A long book (51 orders) is the whole market: what it cannot cover is missing
// supply, not something history may fill in at its (lower) average.
func TestFullBookShortfallIsNotFilledFromHistory(t *testing.T) {
	depth := []book.Entry{{Price: 96, Amount: 60}, {Price: 100, Amount: 40}}
	ord := []CityPrice{{City: "Fort Sterling", Offer: 96, OfferN: 51, OfferDepth: depth}}
	hist := []CityPrice{{City: "Fort Sterling", Offer: 87, Request: 85, OfferN: 141, RequestN: 141, Avg: true}}
	q := buyQuote(MergePrices(ord, hist), 200)
	// 100 units are readable (60 at 96, 40 at 100); the other 100 are short and
	// priced at the last order, 100: (5760 + 4000 + 10000) / 200 = 98.8
	if q == nil || q.Short != 100 || q.Est != 0 || q.Price != 99 {
		t.Fatalf("full book: %+v", q)
	}
	// the same shortfall on a thin book (your own order only) still uses history
	thin := []CityPrice{{City: "Fort Sterling", Offer: 96, OfferN: 2, OfferDepth: depth}}
	q = buyQuote(MergePrices(thin, hist), 200)
	if q == nil || q.Short != 0 || q.Est != 100 {
		t.Fatalf("thin book: %+v", q)
	}
	// selling instantly into a long list of buy orders: the units beyond them are short
	bids := []book.Entry{{Price: 86, Amount: 50}, {Price: 85, Amount: 50}}
	ord = []CityPrice{{City: "Fort Sterling", Offer: 96, OfferN: 5, Request: 86, RequestN: 19, RequestDepth: bids}}
	q = sellQuote(MergePrices(ord, hist), true, 300)
	if q == nil || q.Short != 200 || q.Est != 0 {
		t.Fatalf("sell into full bids: %+v", q)
	}
}

// Thin book (your own order only) in a city where history shows only 25 items
// sold a day: history cannot vouch for 9,942 more units.
func TestHistoryVouchesOnlyForItsVolume(t *testing.T) {
	ord := []CityPrice{{City: "Thetford", Offer: 99, OfferN: 1, OfferDepth: []book.Entry{{Price: 99, Amount: 1}}}}
	hist := []CityPrice{{City: "Thetford", Offer: 102, Request: 100, OfferN: 25, RequestN: 25, Vol24: 25, Avg: true}}
	q := buyQuote(MergePrices(ord, hist), 9943)
	// 1 readable + 25 vouched by history; 9,917 unproven, priced at 102
	if q == nil || q.Est != 25 || q.Short != 9917 {
		t.Fatalf("thin city, big amount: %+v", q)
	}
	// a small amount is fully covered: 1 readable + 24 from history
	q = buyQuote(MergePrices(ord, hist), 25)
	if q == nil || q.Short != 0 || q.Est != 24 {
		t.Fatalf("small amount: %+v", q)
	}
	// unknown volume keeps the old behaviour (no limit)
	hist[0].Vol24 = 0
	q = buyQuote(MergePrices(ord, hist), 9943)
	if q == nil || q.Short != 0 || q.Est != 9942 {
		t.Fatalf("unknown volume: %+v", q)
	}
}

// The unproven units are never priced below the last readable order when buying.
func TestUnprovenUnitsNotCheaperThanLastOrder(t *testing.T) {
	depth := []book.Entry{{Price: 150, Amount: 10}}
	ord := []CityPrice{{City: "Martlock", Offer: 150, OfferN: 2, OfferDepth: depth}}
	hist := []CityPrice{{City: "Martlock", Offer: 90, Request: 85, OfferN: 5, RequestN: 5, Vol24: 5, Avg: true}}
	q := buyQuote(MergePrices(ord, hist), 100)
	// 10 at 150, 5 vouched at 90, 85 unproven at max(90,150) = 150: (1500 + 450 + 12750) / 100
	if q == nil || q.Est != 5 || q.Short != 85 || q.Price != 147 {
		t.Fatalf("%+v", q)
	}
}

// A real, deep book short of the amount beats a thin city history cannot vouch for.
func TestVerifiedBookRanksAboveUnprovenHistory(t *testing.T) {
	deep := []book.Entry{{Price: 135, Amount: 7000}}
	martlock := CityPrice{City: "Martlock", Offer: 135, OfferN: 51, OfferDepth: deep}
	thetford := CityPrice{City: "Thetford", Offer: 99, OfferN: 1, OfferDepth: []book.Entry{{Price: 99, Amount: 1}}}
	hist := []CityPrice{{City: "Thetford", Offer: 102, Request: 100, OfferN: 25, RequestN: 25, Vol24: 25, Avg: true}}
	q := buyQuote(MergePrices([]CityPrice{martlock, thetford}, hist), 9943)
	if q == nil || q.City != "Martlock" {
		t.Fatalf("want Martlock first, got %+v", q)
	}
}

// History averages carry the items sold in 24 h so they can be limited later.
func TestHistoryPricesCarryVolume24(t *testing.T) {
	var pts []HistPoint
	for i := int64(0); i < 5; i++ {
		pts = append(pts, HistPoint{City: "Thetford", Quality: 1, Timescale: 0, Ts: 100000 - i*3600, Silver: 10 * 100 * 10000, Amount: 10, SeenAt: 1})
	}
	got := HistoryPrices(pts)
	if len(got) != 1 || got[0].Vol24 != 50 {
		t.Fatalf("%+v", got)
	}
}
