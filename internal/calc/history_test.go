package calc

import "testing"

func TestHistoryPricesWeightedAndQuality(t *testing.T) {
	const day = int64(24 * 3600)
	pts := []HistPoint{
		// Thetford, quality 1, finest timescale 0: newest has only 10 sold (< 20), so
		// the next one is added (40 total) and the rest is ignored
		{City: "Thetford", Quality: 1, Timescale: 0, Ts: 1000000, Silver: 10000000, Amount: 10, SeenAt: 50}, // 10 sold at 100 silver each (total x10000)
		{City: "Thetford", Quality: 1, Timescale: 0, Ts: 1000000 - 3600, Silver: 36000000, Amount: 30, SeenAt: 50},
		{City: "Thetford", Quality: 1, Timescale: 0, Ts: 1000000 - 7200, Silver: 20000000, Amount: 20, SeenAt: 50},
		// older points: ignored, volume was already reached
		{City: "Thetford", Quality: 1, Timescale: 0, Ts: 1000000 - 2*day, Silver: 891000000, Amount: 99, SeenAt: 50},
		// coarser timescale: ignored because timescale 0 exists
		{City: "Thetford", Quality: 1, Timescale: 2, Ts: 1000000, Silver: 25000000, Amount: 5, SeenAt: 50},
		// other quality ignored when quality 1 exists
		{City: "Thetford", Quality: 3, Timescale: 0, Ts: 1000000, Silver: 35000000, Amount: 5, SeenAt: 50},
		// Lymhurst only has quality 2 -> used
		{City: "Lymhurst", Quality: 2, Timescale: 1, Ts: 5, Silver: 8000000, Amount: 4, SeenAt: 60},
		// zero price ignored entirely
		{City: "Martlock", Quality: 1, Timescale: 0, Ts: 5, Silver: 0, Amount: 4},
	}
	got := HistoryPrices(pts)
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	// (100*10 + 120*30) / 40 = 115: total silver / total items; age = newest point
	th := got[1]
	if th.City != "Thetford" || th.Offer != 115 || th.Request != 110 || th.OfferN != 40 || th.Latest != 115 || th.Mean24 != 110 || th.Lo24 != 100 || th.Hi24 != 120 || !th.Avg || th.OfferSeenAt != 1000000 {
		t.Fatalf("thetford: %+v", th)
	}
	ly := got[0]
	if ly.City != "Lymhurst" || ly.Offer != 200 || ly.OfferN != 4 || ly.OfferSeenAt != 5 {
		t.Fatalf("lymhurst: %+v", ly)
	}
}

func TestMergePricesOrdersWin(t *testing.T) {
	orders := []CityPrice{{City: "Thetford", Offer: 107, OfferN: 5}}
	hist := []CityPrice{{City: "Thetford", Offer: 99, Avg: true}, {City: "Martlock", Offer: 120, Request: 120, Avg: true}}
	got := MergePrices(orders, hist)
	if len(got) != 2 || got[1].City != "Thetford" || got[1].Offer != 107 || got[1].Avg || got[0].City != "Martlock" || !got[0].Avg {
		t.Fatalf("got %+v", got)
	}
}

func pt(ts, silver, amount int64) HistPoint {
	return HistPoint{City: "Martlock", Quality: 1, Timescale: 0, Ts: ts, Silver: silver * amount * 10000, Amount: amount, SeenAt: 7}
}

// A busy newest point stands alone; a quiet one borrows older points (max 3).
func TestHistoryPricesVolumeRule(t *testing.T) {
	// newest point already has 50 sold: it alone is the price
	got := HistoryPrices([]HistPoint{pt(300, 500, 50), pt(200, 100, 50), pt(100, 100, 50)})
	if len(got) != 1 || got[0].Offer != 500 || got[0].OfferN != 50 || got[0].OfferSeenAt != 300 {
		t.Fatalf("busy: %+v", got)
	}
	// 5 sold per point: needs the 3 newest (cap), not all 5
	got = HistoryPrices([]HistPoint{pt(100, 100, 5), pt(200, 200, 5), pt(300, 300, 5), pt(400, 400, 5), pt(500, 500, 5)})
	if len(got) != 1 || got[0].Offer != 400 || got[0].OfferN != 15 || got[0].OfferSeenAt != 500 {
		t.Fatalf("quiet: %+v", got)
	}
	// fewer points than the cap: all of them
	if g := HistoryPrices([]HistPoint{pt(100, 100, 5), pt(200, 200, 5)}); len(g) != 1 || g[0].Offer != 150 {
		t.Fatalf("two points: %+v", g)
	}
}

// Real rows captured in Fort Sterling (AlbionId, total silver x 10000, items sold):
// the stored value is the TOTAL of the bucket, so the unit price is total / items.
func TestHistoryPricesRealCapturedRows(t *testing.T) {
	cases := []struct {
		silver, amount, want int64
	}{
		{54020000, 146, 37},       // 370000 / 10000
		{281190000, 273, 103},     // 1030000 / 10000
		{1741740000, 462, 377},    // 3770000 / 10000
		{212760000, 1277, 17},     // 166600 / 10000 = 16.66
		{39834340000, 1147, 3473}, // 34729000 / 10000
	}
	for _, c := range cases {
		got := HistoryPrices([]HistPoint{{City: "Fort Sterling", Quality: 1, Timescale: 0, Ts: 1797073200, Silver: c.silver, Amount: c.amount, SeenAt: 1}})
		if len(got) != 1 || got[0].Offer != c.want || got[0].OfferN != int(c.amount) {
			t.Errorf("silver %d / %d items: got %+v, want %d", c.silver, c.amount, got, c.want)
		}
	}
	// two buckets: 370000 x 146 and 374811 x 370 -> (54020000 + 138680000) / 516 / 10000
	got := HistoryPrices([]HistPoint{
		{City: "Fort Sterling", Quality: 1, Timescale: 0, Ts: 1797073200, Silver: 54020000, Amount: 5},
		{City: "Fort Sterling", Quality: 1, Timescale: 0, Ts: 1797069600, Silver: 138680000, Amount: 370},
	})
	// the newest bucket has only 5 items (< 20), so the older one is added: 192700000 / 375 / 10000
	if len(got) != 1 || got[0].Offer != 51 || got[0].OfferN != 375 {
		t.Errorf("two buckets: %+v", got)
	}
}

// The Bridgewatch case: the newest point (125, a rush of sales into buy orders)
// is far below the day's usual 175. Buying must not be priced at 125.
func TestHistoryPricesConservativeSpread(t *testing.T) {
	const base = 1797073200
	pts := []HistPoint{{City: "Bridgewatch", Quality: 1, Timescale: 0, Ts: base, Silver: 125 * 415 * 10000, Amount: 415}}
	for i := int64(1); i <= 23; i++ { // 23 more hourly points at 175
		pts = append(pts, HistPoint{City: "Bridgewatch", Quality: 1, Timescale: 0, Ts: base - i*3600, Silver: 175 * 100 * 10000, Amount: 100})
	}
	pts = append(pts, HistPoint{City: "Bridgewatch", Quality: 1, Timescale: 0, Ts: base - 25*3600, Silver: 900 * 100 * 10000, Amount: 100}) // older than 24 h
	got := HistoryPrices(pts)
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	c := got[0]
	// 24 h mean = (125*415 + 175*2300) / 2715 = 167.4
	if c.Latest != 125 || c.Mean24 != 167 || c.Offer != 167 || c.Request != 125 || c.Lo24 != 125 || c.Hi24 != 175 {
		t.Fatalf("estimate = %+v", c)
	}
	ps := []CityPrice{c}
	if q := buyQuote(ps, 50); q.Price != 167 || q.Latest != 125 || q.Lo != 125 || q.Hi != 175 {
		t.Fatalf("buy quote = %+v", q)
	}
	for _, instant := range []bool{false, true} { // selling: the lower value in both modes
		if q := sellQuote(ps, instant, 50); q.Price != 125 {
			t.Fatalf("sell (instant=%v) = %+v", instant, q)
		}
	}
	// a live order is untouched by all this
	live := []CityPrice{{City: "Bridgewatch", Offer: 193, OfferN: 3, Request: 125, RequestN: 3}}
	if q := buyQuote(live, 1); q.Price != 193 {
		t.Fatalf("live buy = %+v", q)
	}
	if q := sellQuote(live, false, 1); q.Price != 193 {
		t.Fatalf("live sell order = %+v", q)
	}
}
