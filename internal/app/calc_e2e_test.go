package app

import "testing"

type calcQuote struct {
	City  string
	Price int64
}

type calcMissing struct{ ID, Need string }

type calcRow struct {
	Tier                              int
	Missing                           []calcMissing
	RawSell, RawBuy, RefSell, PrevBuy *calcQuote
	Fee, Revenue, Cost, PerCraft      int64
	Crafts                            float64
	SellRawTotal, RefineTotal         int64
	Baseline, Gain, GainPerRaw        int64
	Verdict                           string
}

type calcResp struct {
	NamesLoaded bool
	Priced      int
	Names       map[string]string
	Best        *struct {
		Family  string
		Tier    int
		Gain    int64
		RefCity string
	}
	Families []struct {
		ID, BonusCity string
		RRR           float64
		Rows          []calcRow
	}
}

func rowOf(r calcResp, tier int) calcRow {
	for _, row := range r.Families[0].Rows {
		if row.Tier == tier {
			return row
		}
	}
	return calcRow{}
}

// the player tours the cities and searches a few items in the Market
func tour(a *App) {
	inject(a, "1002", "T5_FIBER", []int64{700, 750}, []int64{600})    // Lymhurst: T5 fiber from 700
	inject(a, "3008", "T5_FIBER", []int64{900}, []int64{850})         // Martlock: T5 fiber from 900
	inject(a, "0007", "T4_CLOTH", []int64{1500}, nil)                 // Thetford: T4 cloth from 1500
	inject(a, "3005", "T4_CLOTH", []int64{1700}, nil)                 // Caerleon: T4 cloth from 1700
	inject(a, "2004", "T5_CLOTH", []int64{4000}, []int64{3800})       // Bridgewatch: T5 cloth
	inject(a, "3005", "T5_CLOTH", []int64{4400, 4600}, []int64{4200}) // Caerleon: T5 cloth from 4400
	inject(a, "0007", "T4_FIBER", []int64{300}, nil)                  // T4 fiber seen, but its cloth chain is incomplete
}

func TestCalcEndToEnd(t *testing.T) {
	a := newApp(t, "2002: T5_FIBER : Skyflower\n")
	h := a.Handler()
	tour(a)

	var r calcResp
	if rec := get(t, h, "127.0.0.1:8800", "/api/calc?fam=fiber&qty=100", &r); rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if len(r.Families) != 1 || r.Families[0].ID != "fiber" || r.Families[0].BonusCity != "Lymhurst" {
		t.Fatalf("resp = %+v", r)
	}
	if rrr := r.Families[0].RRR; rrr < 0.3670 || rrr > 0.3672 {
		t.Fatalf("RRR = %v, want 0.3671 (bonus city, no focus)", rrr)
	}
	if len(r.Families[0].Rows) != 7 {
		t.Fatalf("expected T2..T8, got %d rows", len(r.Families[0].Rows))
	}

	t5 := rowOf(r, 5)
	if t5.Verdict != "refine" || len(t5.Missing) != 0 {
		t.Fatalf("T5 = %+v", t5)
	}
	// best city per role: the lowest offer of each city is compared between cities
	if t5.RawSell.City != "Martlock" || t5.RawSell.Price != 900 || t5.RawBuy.City != "Lymhurst" || t5.RawBuy.Price != 700 ||
		t5.PrevBuy.City != "Thetford" || t5.PrevBuy.Price != 1500 ||
		t5.RefSell.City != "Caerleon" || t5.RefSell.Price != 4400 {
		t.Fatalf("T5 cities = raw %+v/%+v prev %+v ref %+v", t5.RawSell, t5.RawBuy, t5.PrevBuy, t5.RefSell)
	}
	// independent hand calculation: premium 4% + 2.5% setup, 36.71% return, fee 32x0.1125x3
	if t5.Fee != 11 || t5.Revenue != 4114 || t5.Cost != 2558 || t5.PerCraft != 1556 {
		t.Fatalf("T5 per craft = fee %d revenue %d cost %d perCraft %d", t5.Fee, t5.Revenue, t5.Cost, t5.PerCraft)
	}
	if t5.Crafts < 52.6 || t5.Crafts > 52.8 || t5.SellRawTotal != 84150 || t5.Baseline != 84150 {
		t.Fatalf("T5 totals = %+v", t5)
	}
	if t5.Gain < 81950 || t5.Gain > 81954 || t5.GainPerRaw != 820 {
		t.Fatalf("T5 gain = %d (per raw %d), want ~81952 (820)", t5.Gain, t5.GainPerRaw)
	}

	// T4: raw fiber and T4 cloth exist, T3 cloth is still missing -> says exactly what to open next
	t4 := rowOf(r, 4)
	if t4.Verdict != "none" || len(t4.Missing) != 1 || t4.Missing[0].ID != "T3_CLOTH" || t4.Missing[0].Need != "offer" {
		t.Fatalf("T4 = %+v", t4)
	}
	if t2 := rowOf(r, 2); t2.Verdict != "none" || len(t2.Missing) != 2 {
		t.Fatalf("T2 should be missing both prices: %+v", t2)
	}
	if r.Best == nil || r.Best.Family != "fiber" || r.Best.Tier != 5 || r.Best.RefCity != "Caerleon" {
		t.Fatalf("best = %+v", r.Best)
	}
	if r.Names["T5_FIBER"] != "Skyflower" || r.Priced != 4 {
		t.Fatalf("names/priced = %q / %d", r.Names["T5_FIBER"], r.Priced)
	}

	// "buy the raw" + focus changes the numbers consistently
	var buy calcResp
	get(t, h, "127.0.0.1:8800", "/api/calc?fam=fiber&gather=0&focus=1&qty=100", &buy)
	row := rowOf(buy, 5)
	if row.RawBuy.City != "Lymhurst" || row.SellRawTotal != 0 || row.Baseline != 70000 { // 100 raw bought at 700
		t.Fatalf("buy mode row = %+v", row)
	}
	if buy.Families[0].RRR < 0.5391 || buy.Families[0].RRR > 0.5393 {
		t.Fatalf("focus RRR = %v, want 0.5392", buy.Families[0].RRR)
	}
}

// Selling instantly to buy orders uses the highest REQUEST and no setup fee.
func TestCalcInstantSell(t *testing.T) {
	a := newApp(t, "")
	tour(a)
	var r calcResp
	get(t, a.Handler(), "127.0.0.1:8800", "/api/calc?fam=fiber&instant=1&qty=100", &r)
	t5 := rowOf(r, 5)
	if t5.Verdict == "none" {
		t.Fatalf("T5 = %+v", t5)
	}
	// refined: highest buy order is Caerleon's 4200; raw (gather) valued at Lymhurst's 600 / Martlock's 850 -> 850
	if t5.RefSell.City != "Caerleon" || t5.RefSell.Price != 4200 || t5.RawSell.City != "Martlock" || t5.RawSell.Price != 850 {
		t.Fatalf("T5 sells = ref %+v raw %+v", t5.RefSell, t5.RawSell)
	}
	if t5.Revenue != 4032 { // 4200 x (1 - 0.04): no setup fee when selling instantly
		t.Fatalf("revenue = %d, want 4032", t5.Revenue)
	}
	// T4 cloth has only offers captured -> selling it instantly needs buy orders
	if t4 := rowOf(r, 4); t4.Verdict != "none" {
		t.Fatalf("T4 = %+v", t4)
	}
}

// The calculator no longer needs items.txt: orders carry the item ids.
func TestCalcWorksWithoutItemsTxt(t *testing.T) {
	a := newApp(t, "")
	inject(a, "0007", "T2_ORE", []int64{10}, nil)
	inject(a, "0007", "T2_METALBAR", []int64{60}, nil)
	var r calcResp
	get(t, a.Handler(), "127.0.0.1:8800", "/api/calc?fam=ore&qty=100", &r)
	if r.NamesLoaded {
		t.Fatal("items.txt is not loaded in this test")
	}
	if row := rowOf(r, 2); row.Verdict != "refine" || row.Gain <= 0 {
		t.Fatalf("T2 = %+v", row)
	}
}

func TestCalcNothingCapturedYet(t *testing.T) {
	a := newApp(t, "")
	var r calcResp
	get(t, a.Handler(), "127.0.0.1:8800", "/api/calc", &r)
	if r.Best != nil || r.Priced != 0 || len(r.Families) != 5 {
		t.Fatalf("empty db: %+v", r)
	}
	for _, f := range r.Families {
		for _, row := range f.Rows {
			if row.Verdict != "none" || len(row.Missing) == 0 {
				t.Fatalf("%s T%d should list missing orders: %+v", f.ID, row.Tier, row)
			}
		}
	}
}
