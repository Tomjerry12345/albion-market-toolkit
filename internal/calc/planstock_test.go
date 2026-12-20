package calc

import "testing"

func TestPlanStockSalesBestPriceAndMostSold(t *testing.T) {
	set := DefaultSettings() // premium: 4% tax + 2.5% setup on sell orders
	prices := []CityPrice{
		{City: "Lymhurst", Offer: 100, OfferN: 5, OfferSeenAt: 50},
		{City: "Martlock", Offer: 120, OfferN: 2, OfferSeenAt: 60},
	}
	res := PlanResult{Verdict: PlanGo, Raw: PlanItem{ID: "T5_FIBER", Owned: 10}}
	now := int64(30000) * 86400
	got := PlanStockSales(set, res, 90, 0, func(string) []CityPrice { return prices },
		func(string) map[string][]DayPoint {
			return map[string][]DayPoint{"Lymhurst": {{Day: 29999, Volume: 50}}, "Martlock": {{Day: 29999, Volume: 5}}}
		}, now)
	if len(got) != 1 || len(got[0].Rows) != 2 {
		t.Fatalf("%+v", got)
	}
	r := got[0].Rows
	if r[0].City != "Martlock" || !r[0].BestPrice || r[0].MostSold || r[0].Net != 112 || r[0].Total != 1120 {
		t.Fatalf("martlock: %+v", r[0])
	}
	// cost 90 x 10 = 900; 1120 - 900
	if !r[0].BasisKnown || r[0].Profit != 220 || r[0].SellDays != 2 {
		t.Fatalf("martlock profit: %+v", r[0])
	}
	if r[1].City != "Lymhurst" || !r[1].MostSold || r[1].BestPrice || r[1].PerDay != 50 {
		t.Fatalf("lymhurst: %+v", r[1])
	}
}

func TestPlanStockSalesOnlyWhenNotComplete(t *testing.T) {
	res := PlanResult{Complete: true, Verdict: PlanGo, Raw: PlanItem{ID: "a", Owned: 5}}
	got := PlanStockSales(DefaultSettings(), res, 0, 0, func(string) []CityPrice { return []CityPrice{{City: "X", Offer: 10, OfferN: 1}} },
		func(string) map[string][]DayPoint { return nil }, 0)
	if len(got) != 0 {
		t.Fatalf("%+v", got)
	}
	res = PlanResult{Verdict: PlanStop, Raw: PlanItem{ID: "a", Owned: 5}}
	got = PlanStockSales(DefaultSettings(), res, 0, 0, func(string) []CityPrice { return []CityPrice{{City: "X", Offer: 10, OfferN: 1}} },
		func(string) map[string][]DayPoint { return nil }, 0)
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	res = PlanResult{Raw: PlanItem{ID: "a", Owned: 0}}
	if PlanStockSales(DefaultSettings(), res, 0, 0, func(string) []CityPrice { return nil }, func(string) map[string][]DayPoint { return nil }, 0) != nil {
		t.Fatal("no stock, no table")
	}
}
