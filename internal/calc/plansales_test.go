package calc

import "testing"

func TestPlanSalesSortedWithProfitAndVolume(t *testing.T) {
	set := DefaultSettings() // premium: 4% tax, sell order adds 2.5% setup
	prices := []CityPrice{
		{City: "Lymhurst", Offer: 1000, OfferN: 5, OfferSeenAt: 50},
		{City: "Martlock", Offer: 1200, OfferN: 2, OfferSeenAt: 60},
		{City: "Thetford", Offer: 900, OfferN: 9, OfferSeenAt: 40},
	}
	res := PlanResult{Target: 10, Verdict: PlanGo, FeeTotal: 500, Capital: 6000,
		RefSell: &Quote{City: "Martlock"}}
	now := int64(30000) * 86400
	days := map[string][]DayPoint{
		"Martlock": {{Day: 29999, Volume: 4}, {Day: 29998, Volume: 6}, {Day: 29997, Volume: 8}},
		"Lymhurst": {{Day: 29990, Volume: 100}},
	}
	got := PlanSales(set, res, prices, days, now, 0)
	if len(got) != 3 || got[0].City != "Martlock" || got[1].City != "Lymhurst" || got[2].City != "Thetford" {
		t.Fatalf("order: %+v", got)
	}
	m := got[0]
	// 1200 x 0.935 = 1122 net per unit; 10 units = 11220; profit 11220 - 500 - 6000
	if m.Net != 1122 || m.RevenueTotal != 11220 || !m.ProfitOK || m.Profit != 4720 || !m.Chosen {
		t.Fatalf("martlock: %+v", m)
	}
	// price for the 10% target margin: (500 + 6000 x 1.1) / (10 x 0.935) = 759.4, rounded up;
	// 1200 may fall 36.7%
	if !m.FloorOK || m.FloorPrice != 760 || m.FloorMargin != 10 || m.FloorRoomPct != 36.7 {
		t.Fatalf("martlock floor: %+v", m)
	}
	if !m.HasVolume || m.PerDay != 6 || m.VolDays != 3 || m.VolAgeDays != 1 || m.SellDays != 1.7 {
		t.Fatalf("martlock volume: %+v", m)
	}
	if l := got[1]; !l.HasVolume || l.PerDay != 100 || l.VolAgeDays != 10 || l.Chosen {
		t.Fatalf("lymhurst: %+v", l)
	}
	if th := got[2]; th.HasVolume || th.PerDay != 0 || th.SellDays != 0 {
		t.Fatalf("thetford has no history: %+v", th)
	}
}

func TestPlanSalesNoProfitWhenPlanIncomplete(t *testing.T) {
	set := DefaultSettings()
	res := PlanResult{Target: 10, Verdict: PlanNone, Missing: []Missing{{ID: "x", Need: NeedOffer}}}
	got := PlanSales(set, res, []CityPrice{{City: "Lymhurst", Offer: 1000, OfferN: 1}}, nil, 0, 0)
	if len(got) != 1 || got[0].ProfitOK || got[0].Profit != 0 || got[0].Net != 935 {
		t.Fatalf("%+v", got)
	}
}

func TestPlanSalesInstantUsesBuyOrders(t *testing.T) {
	set := DefaultSettings()
	set.SellInstant = true
	prices := []CityPrice{
		{City: "Lymhurst", Offer: 1000, OfferN: 5, Request: 800, RequestN: 3, RequestSeenAt: 7},
		{City: "Thetford", Offer: 900, OfferN: 1}, // nobody buys here: not listed
	}
	got := PlanSales(set, PlanResult{Target: 1, Verdict: PlanGo}, prices, nil, 0, 0)
	if len(got) != 1 || got[0].City != "Lymhurst" || got[0].Price != 800 || got[0].Net != 768 {
		t.Fatalf("%+v", got)
	}
}

func TestPlanSalesAvoidsCaerleon(t *testing.T) {
	set := DefaultSettings()
	set.AvoidRisky = true
	prices := []CityPrice{{City: "Caerleon", Offer: 2000, OfferN: 1}, {City: "Lymhurst", Offer: 1000, OfferN: 1}}
	got := PlanSales(set, PlanResult{Target: 1, Verdict: PlanGo}, prices, nil, 0, 0)
	if len(got) != 1 || got[0].City != "Lymhurst" {
		t.Fatalf("%+v", got)
	}
}

func TestPlanSalesFloorPrice(t *testing.T) {
	set := DefaultSettings() // target margin 10%
	prices := []CityPrice{{City: "Lymhurst", Offer: 1000, OfferN: 1}}
	// 9100 x 1.1 / (10 x 0.935) = 1070.6 -> 1071: the 1000 price is already 7.1% short of it
	res := PlanResult{Target: 10, Verdict: PlanGo, Capital: 9100}
	if g := PlanSales(set, res, prices, nil, 0, 0)[0]; !g.FloorOK || g.FloorPrice != 1071 || g.FloorRoomPct != -7.1 {
		t.Fatalf("floor: %+v", g)
	}
	// margin 0 = break-even: 9100 / 9.35 = 973.3 -> 974
	zero := set
	zero.TargetMargin = 0
	if g := PlanSales(zero, res, prices, nil, 0, 0)[0]; g.FloorPrice != 974 || g.FloorMargin != 0 || g.FloorRoomPct != 2.6 {
		t.Fatalf("break-even: %+v", g)
	}
	// instant sale pays no setup fee: 9400 x 1.1 / (10 x 0.96) = 1077.1 -> 1078
	set.SellInstant = true
	prices[0].Request, prices[0].RequestN = 800, 1
	res.Capital = 9400
	if g := PlanSales(set, res, prices, nil, 0, 0)[0]; g.FloorPrice != 1078 || g.FloorRoomPct != -34.8 {
		t.Fatalf("instant: %+v", g)
	}
	// no floor while the plan's costs are unknown
	if g := PlanSales(set, PlanResult{Target: 10, Verdict: PlanNone, Missing: []Missing{{ID: "x"}}}, prices, nil, 0, 0)[0]; g.FloorOK {
		t.Fatalf("incomplete: %+v", g)
	}
}

func TestPlanSalesFloorWithRelists(t *testing.T) {
	set := DefaultSettings() // 10% margin, premium, sell order: 4% tax + 2.5% setup
	prices := []CityPrice{{City: "Martlock", Offer: 1200, OfferN: 2}}
	res := PlanResult{Target: 10, Verdict: PlanGo, FeeTotal: 500, Capital: 6000}
	one := PlanSales(set, res, prices, nil, 0, 0)[0]
	if one.FloorPrice != 760 || one.FloorRelists != 0 {
		t.Fatalf("placed once: %+v", one)
	}
	// 3 more orders = 3 more setup fees: (500 + 6600) / (10 x (1 - 0.04 - 0.025 x 4)) = 825.6
	three := PlanSales(set, res, prices, nil, 0, 3)[0]
	if three.FloorPrice != 826 || three.FloorRelists != 3 || three.FloorRoomPct != 31.2 {
		t.Fatalf("3 relists: %+v", three)
	}
	// the profit and net of the first listing do not move
	if three.Profit != one.Profit || three.Net != one.Net {
		t.Fatalf("profit moved: %+v vs %+v", three, one)
	}
	// an instant sale has no setup fee to pay again
	set.SellInstant = true
	prices[0].Request, prices[0].RequestN = 1100, 1
	a := PlanSales(set, res, prices, nil, 0, 0)[0]
	b := PlanSales(set, res, prices, nil, 0, 5)[0]
	if a.FloorPrice != b.FloorPrice || b.FloorRelists != 0 {
		t.Fatalf("instant: %+v vs %+v", a, b)
	}
	// so many fees that nothing is left of the price: no floor
	set.SellInstant = false
	if g := PlanSales(set, res, prices, nil, 0, 50)[0]; g.FloorOK {
		t.Fatalf("no floor expected: %+v", g)
	}
}
