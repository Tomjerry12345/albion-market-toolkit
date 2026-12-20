package calc

import (
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
)

// Sell side: when the best city is Caerleon, the second best city is attached.
func TestSellQuoteAltWhenCaerleonIsBest(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 1000, OfferN: 3},
		{City: "Martlock", Offer: 900, OfferN: 2},
		{City: "Lymhurst", Offer: 950, OfferN: 4},
	}
	q := sellQuote(ps, false, 1)
	if q.City != "Caerleon" || q.Price != 1000 {
		t.Fatalf("best = %+v", q)
	}
	if q.Alt == nil || q.Alt.City != "Lymhurst" || q.Alt.Price != 950 {
		t.Fatalf("alt = %+v, want Lymhurst 950", q.Alt)
	}
	if q.Alt.Alt != nil {
		t.Fatal("the alternative must not carry another alternative")
	}
}

// Instant sale walks the buy orders; the runner-up comes from the same side.
func TestSellQuoteAltInstant(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 9999, Request: 800, RequestN: 1},
		{City: "Bridgewatch", Offer: 1, Request: 700, RequestN: 1},
		{City: "Thetford", Offer: 1, Request: 750, RequestN: 1},
	}
	q := sellQuote(ps, true, 1)
	if q.City != "Caerleon" || q.Price != 800 {
		t.Fatalf("best = %+v", q)
	}
	if q.Alt == nil || q.Alt.City != "Thetford" || q.Alt.Price != 750 {
		t.Fatalf("alt = %+v, want Thetford 750", q.Alt)
	}
}

// Another city is best: nothing extra is shown.
func TestSellQuoteNoAltWhenCaerleonIsNotBest(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 900, OfferN: 3},
		{City: "Martlock", Offer: 1000, OfferN: 2},
	}
	if q := sellQuote(ps, false, 1); q.City != "Martlock" || q.Alt != nil {
		t.Fatalf("quote = %+v", q)
	}
}

// Caerleon is the only city with data: no alternative exists, Alt stays nil.
func TestSellQuoteNoAltWhenOnlyCaerleon(t *testing.T) {
	ps := []CityPrice{{City: "Caerleon", Offer: 900, OfferN: 3}}
	if q := sellQuote(ps, false, 1); q.City != "Caerleon" || q.Alt != nil {
		t.Fatalf("quote = %+v", q)
	}
}

// A city without a usable price on this side is never offered as the alternative.
func TestSellQuoteAltSkipsCitiesWithoutPrice(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 1000, OfferN: 1},
		{City: "Martlock", Offer: 0},
		{City: "Lymhurst", Offer: 800, OfferN: 1},
	}
	q := sellQuote(ps, false, 1)
	if q.Alt == nil || q.Alt.City != "Lymhurst" {
		t.Fatalf("alt = %+v", q.Alt)
	}
}

// Buy side: cheapest city is Caerleon, so the next cheapest is attached.
func TestBuyQuoteAltWhenCaerleonIsCheapest(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 100, OfferN: 5},
		{City: "Martlock", Offer: 130, OfferN: 5},
		{City: "Lymhurst", Offer: 120, OfferN: 5},
	}
	q := buyQuote(ps, 1)
	if q.City != "Caerleon" || q.Price != 100 {
		t.Fatalf("best = %+v", q)
	}
	if q.Alt == nil || q.Alt.City != "Lymhurst" || q.Alt.Price != 120 {
		t.Fatalf("alt = %+v, want Lymhurst 120", q.Alt)
	}
}

func TestBuyQuoteNoAltWhenCaerleonIsNotCheapest(t *testing.T) {
	ps := []CityPrice{
		{City: "Caerleon", Offer: 150, OfferN: 5},
		{City: "Martlock", Offer: 130, OfferN: 5},
	}
	if q := buyQuote(ps, 1); q.City != "Martlock" || q.Alt != nil {
		t.Fatalf("quote = %+v", q)
	}
}

// Alt is information only: the row keeps pricing with the best (Caerleon) quote.
func TestAltKeepsBestPriceInRow(t *testing.T) {
	base := map[string][]CityPrice{
		"T3_FIBER": {{City: "Lymhurst", Offer: 100, OfferN: 5, Request: 90, RequestN: 5}},
		"T2_CLOTH": {{City: "Martlock", Offer: 300, OfferN: 5}},
		"T3_CLOTH": {{City: "Martlock", Offer: 900, OfferN: 5}},
	}
	withCaer := map[string][]CityPrice{
		"T3_FIBER": base["T3_FIBER"],
		"T2_CLOTH": base["T2_CLOTH"],
		"T3_CLOTH": {base["T3_CLOTH"][0], {City: "Caerleon", Offer: 1200, OfferN: 5}},
	}
	set := DefaultSettings()
	set.Families = []string{Families[2].ID}
	row := func(m map[string][]CityPrice) Row {
		res := Compute(set, func(id string) []CityPrice { return m[id] })
		return res[0].Rows[1] // T3
	}
	r := row(withCaer)
	if r.RefSell == nil || r.RefSell.City != "Caerleon" || r.RefSell.Alt == nil || r.RefSell.Alt.City != "Martlock" {
		t.Fatalf("RefSell = %+v", r.RefSell)
	}
	if r.RefSell.Price != 1200 {
		t.Fatalf("price must stay the best (Caerleon) price, got %d", r.RefSell.Price)
	}
}

// The order rows of a real table (fiber -> cloth, 500 raw, no premium, sell
// order, bonus city). Each city has one readable order.
func caerleonTable() map[string][]CityPrice {
	o := func(city string, p int64) CityPrice { return CityPrice{City: city, Offer: p, OfferN: 1} }
	return map[string][]CityPrice{
		"T2_FIBER": {o("Lymhurst", 119)},
		"T2_CLOTH": {o("Caerleon", 60), o("Martlock", 30), o("Fort Sterling", 15)},
		"T3_FIBER": {o("Caerleon", 247), o("Lymhurst", 128)},
		"T3_CLOTH": {o("Caerleon", 299), o("Lymhurst", 227), o("Bridgewatch", 194)},
		"T4_FIBER": {o("Lymhurst", 199)},
		"T4_CLOTH": {o("Caerleon", 590), o("Thetford", 358),
			{City: "Lymhurst", Offer: 290, OfferN: 2, OfferDepth: []book.Entry{{Price: 290, Amount: 17}, {Price: 368, Amount: 150}}}},
		"T5_FIBER": {o("Caerleon", 450), o("Lymhurst", 409)},
		"T5_CLOTH": {o("Caerleon", 1822), o("Bridgewatch", 1227), o("Lymhurst", 1041)},
		"T6_FIBER": {o("Martlock", 960)},
		"T6_CLOTH": {o("Thetford", 3641)},
	}
}

func tableSettings(avoid bool) Settings {
	return Settings{Gather: true, BonusCity: true, Qty: 500, StationRate: 300, TargetMargin: 10,
		Families: []string{"fiber"}, AvoidRisky: avoid}
}

// AvoidRisky recomputes the table as if Caerleon did not exist: no quote may
// come from it, no alternative is needed, and the gains match a hand calculation.
func TestAvoidRiskyRecomputesWithoutCaerleon(t *testing.T) {
	m := caerleonTable()
	price := func(id string) []CityPrice { return m[id] }

	with := Compute(tableSettings(false), price)[0].Rows
	without := Compute(tableSettings(true), price)[0].Rows
	byTier := func(rows []Row, tier int) Row {
		for _, r := range rows {
			if r.Tier == tier {
				return r
			}
		}
		t.Fatalf("tier %d missing", tier)
		return Row{}
	}

	// sanity: the default table is the one the person saw (T4 looks profitable)
	if g := byTier(with, 4).Gain; g < 68000 || g > 70000 {
		t.Fatalf("T4 gain with Caerleon = %d", g)
	}

	for _, r := range without {
		for _, q := range []*Quote{r.RawSell, r.RawBuy, r.RefSell, r.PrevBuy, r.UpRawQuote, r.UpRefSell} {
			if q != nil && (q.City == RiskyCity || q.Alt != nil) {
				t.Fatalf("T%d still uses Caerleon: %+v", r.Tier, q)
			}
		}
		for _, c := range append(append([]string{}, r.RawNoData...), r.PrevNoData...) {
			if c == RiskyCity {
				t.Fatalf("T%d asks to check Caerleon first", r.Tier)
			}
		}
	}

	// hand calculation (see the conversation): gain per tier without Caerleon
	for tier, want := range map[int]int64{2: -32041, 3: 18154, 4: -13124, 5: 43312, 6: 79601} {
		got := byTier(without, tier).Gain
		tol := int64(60)
		if tier == 5 { // the Lymhurst depth is modelled approximately
			tol = 400
		}
		if d := got - want; d > tol || d < -tol {
			t.Errorf("T%d gain without Caerleon = %d, want %d (±%d)", tier, got, want, tol)
		}
	}
	// "refine and sell" loses at T4 without Caerleon, yet refining T4 and using it
	// to craft T5 still wins; likewise T5 -> T6 (gain over selling the raw).
	for tier, want := range map[int]int64{4: 105164, 5: 196285} {
		r := byTier(without, tier)
		tol := int64(60)
		if tier == 5 {
			tol = 600
		}
		if d := r.UpGain - want; !r.UpOK || d > tol || d < -tol {
			t.Errorf("T%d upgrade gain without Caerleon = %d (ok=%v), want %d (±%d)", tier, r.UpGain, r.UpOK, want, tol)
		}
		if r.Verdict != VerdictUpgrade {
			t.Errorf("T%d verdict = %q, want up", tier, r.Verdict)
		}
	}
	if v := byTier(without, 3).Verdict; v != VerdictRefine {
		t.Errorf("T3 verdict = %q, want refine (upgrading to T4 loses)", v)
	}
}

// With Caerleon as the only city of an item the item has no price at all.
func TestAvoidRiskyOnlyCaerleonMeansMissing(t *testing.T) {
	m := map[string][]CityPrice{"T2_FIBER": {{City: "Caerleon", Offer: 100, OfferN: 1}}}
	rows := Compute(tableSettings(true), func(id string) []CityPrice { return m[id] })[0].Rows
	if rows[0].Verdict != VerdictNoPrice || len(rows[0].Missing) == 0 {
		t.Fatalf("row = %+v", rows[0])
	}
}

func buyUpSettings() Settings {
	s := tableSettings(true)
	s.BuyUpRaw = true
	return s
}

// Buying the next-tier raw costs more than valuing it at its sell price (no tax
// is paid on a purchase, so the "opportunity cost" is lower by the sales cost).
func TestBuyUpRawCostsMoreThanOpportunityCost(t *testing.T) {
	m := caerleonTable()
	price := func(id string) []CityPrice { return m[id] }
	opp := Compute(tableSettings(true), price)[0].Rows
	buy := Compute(buyUpSettings(), price)[0].Rows
	for _, tier := range []int{4, 5} {
		var o, b Row
		for i := range opp {
			if opp[i].Tier == tier {
				o, b = opp[i], buy[i]
			}
		}
		if !b.UpOK || b.UpRawQuote.Alt != nil {
			t.Fatalf("T%d: %+v", tier, b.UpRawQuote)
		}
		// extra cost = need x price x sales cost (0.105 here)
		extra := b.UpRawNeed * float64(b.UpRawQuote.Price) * 0.105
		if d := float64(o.UpGain-b.UpGain) - extra; d > 150 || d < -150 {
			t.Errorf("T%d: gain %d -> %d, extra cost %.0f, off by %.0f", tier, o.UpGain, b.UpGain, extra, d)
		}
	}
	want := map[int]int64{4: 54274, 5: 90112} // hand calculation
	for _, r := range buy {
		if w, ok := want[r.Tier]; ok {
			tol := int64(150)
			if r.Tier == 5 {
				tol = 700 // the Lymhurst depth is modelled approximately
			}
			if d := r.UpGain - w; d > tol || d < -tol {
				t.Errorf("T%d upgrade gain with bought raw = %d, want %d (±%d)", r.Tier, r.UpGain, w, tol)
			}
		}
	}
}

// The limit is the break-even price of the next-tier raw: at the limit the upgrade
// just stops beating the alternatives, 5% above it it clearly loses.
func TestBuyUpRawLimitIsBreakEven(t *testing.T) {
	for _, tier := range []int{4, 5} {
		m := caerleonTable()
		price := func(id string) []CityPrice { return m[id] }
		var base Row
		for _, r := range Compute(buyUpSettings(), price)[0].Rows {
			if r.Tier == tier {
				base = r
			}
		}
		lim := base.UpLimits.NextRawMax
		if lim <= base.UpRawQuote.Price || base.UpLimits.NextRawTarget > lim {
			t.Fatalf("T%d limits max=%d target=%d current=%d", tier, lim, base.UpLimits.NextRawTarget, base.UpRawQuote.Price)
		}
		at := func(p int64) Row {
			rawID := base.UpRawID
			m[rawID] = []CityPrice{{City: "Lymhurst", Offer: p, OfferN: 1}}
			for _, r := range Compute(buyUpSettings(), price)[0].Rows {
				if r.Tier == tier {
					return r
				}
			}
			return Row{}
		}
		margin := func(r Row) int64 { // how far the weaker bar is from being reached
			return min(r.UpGain, r.UpVsRefine)
		}
		if g := margin(at(lim)); g < -int64(base.UpRawNeed)*2 || g > int64(base.UpRawNeed)*2 {
			t.Errorf("T%d at limit %d: weaker margin = %d, want ~0", tier, lim, g)
		}
		if g := margin(at(lim + lim/20)); g >= 0 {
			t.Errorf("T%d 5%% above the limit still wins: %d", tier, g)
		}
		if g := margin(at(lim - lim/20)); g <= 0 {
			t.Errorf("T%d 5%% below the limit does not win: %d", tier, g)
		}
	}
}

// Without BuyUpRaw nothing changes in gather mode and no limit is reported.
func TestBuyUpRawOffKeepsOpportunityCost(t *testing.T) {
	m := caerleonTable()
	price := func(id string) []CityPrice { return m[id] }
	for _, r := range Compute(tableSettings(true), price)[0].Rows {
		if r.UpLimits.NextRawMax != 0 || r.UpLimits.NextRawTarget != 0 {
			t.Fatalf("T%d reports a next-raw limit although the raw is not bought", r.Tier)
		}
	}
}
