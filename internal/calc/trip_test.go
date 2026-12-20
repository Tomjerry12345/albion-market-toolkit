package calc

import (
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
)

func depth(price int64, amount int) []book.Entry { return []book.Entry{{Price: price, Amount: amount}} }

func tripPrices(m map[string][]CityPrice) PriceFn {
	return func(id string) []CityPrice { return m[id] }
}

func rawSet() Settings {
	s := DefaultSettings()
	s.Families = []string{"fiber"}
	return s
}

// Two raws: T4 weighs 0.51 kg, T5 0.76 kg. Per kg the cheap T4 wins even though
// a T5 item earns more silver per piece.
func TestTripRanksBySilverPerTripAndFillsByWeight(t *testing.T) {
	prices := map[string][]CityPrice{
		"T4_FIBER": {
			{City: "Lymhurst", Offer: 100, OfferN: 3},
			{City: "Martlock", Offer: 140, OfferN: 3},
		},
		"T5_FIBER": {
			{City: "Lymhurst", Offer: 300, OfferN: 3},
			{City: "Martlock", Offer: 360, OfferN: 3},
		},
	}
	set := rawSet()
	in := TripInput{CapacityKg: 51, MinTier: 4, MaxTier: 5, From: "Lymhurst", To: "Martlock"}
	res, err := Trip(set, in, tripPrices(prices), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rank) != 2 {
		t.Fatalf("rank: %+v", res.Rank)
	}
	// net = 140 * (1 - 0.065) = 130.9 -> 131 ; profit/unit 31 ; 100 units fit in 51 kg
	r4 := res.Rank[0]
	if r4.Tier != 4 || r4.Units != 100 || r4.NetUnit != 131 || r4.ProfitUnit != 31 || r4.Profit != 3100 || r4.Limit != LimitKg {
		t.Fatalf("T4: %+v", r4)
	}
	// T5: net 337 (360*0.935=336.6) ; profit/unit 37 ; 51/0.76 = 67 units -> 2479
	r5 := res.Rank[1]
	if r5.Tier != 5 || r5.Units != 67 || r5.ProfitUnit != 37 || r5.Profit != 2479 {
		t.Fatalf("T5: %+v", r5)
	}
	if r4.ProfitKg <= r5.ProfitKg {
		t.Fatalf("T4 should earn more per kg: %v vs %v", r4.ProfitKg, r5.ProfitKg)
	}
	// mixed load: T4 first (better per kg) takes all the weight
	if res.Route == nil || len(res.Route.Lines) != 1 || res.Route.Lines[0].Tier != 4 || res.Route.Profit != 3100 {
		t.Fatalf("route: %+v", res.Route)
	}
}

func TestTripStockSalesAndBudgetLimits(t *testing.T) {
	day := int64(30000)
	prices := map[string][]CityPrice{
		"T4_FIBER": {
			{City: "Lymhurst", Offer: 100, OfferN: 1, OfferDepth: depth(100, 40)},
			{City: "Martlock", Offer: 140, OfferN: 3},
		},
		"T5_FIBER": {
			{City: "Lymhurst", Offer: 300, OfferN: 3},
			{City: "Martlock", Offer: 360, OfferN: 3},
		},
	}
	days := func(id string) map[string][]DayPoint {
		if id == "T5_FIBER" {
			return map[string][]DayPoint{"Martlock": {{Day: day - 1, Volume: 10}}}
		}
		return nil
	}
	set := rawSet()
	in := TripInput{CapacityKg: 1000, MinTier: 4, MaxTier: 5, From: "Lymhurst", To: "Martlock"}
	res, err := Trip(set, in, tripPrices(prices), days, day*86400)
	if err != nil {
		t.Fatal(err)
	}
	var l4, l5 *TripLine
	for i := range res.Rank {
		switch res.Rank[i].Tier {
		case 4:
			l4 = &res.Rank[i]
		case 5:
			l5 = &res.Rank[i]
		}
	}
	if l4 == nil || l4.Units != 40 || l4.Limit != LimitStock {
		t.Fatalf("T4 should be limited by the 40 units for sale: %+v", l4)
	}
	if l5 == nil || l5.Units != 10 || l5.Limit != LimitSales {
		t.Fatalf("T5 should be limited by 10 sold per day: %+v", l5)
	}
	in.Budget = 1000
	res, _ = Trip(set, in, tripPrices(prices), days, day*86400)
	for _, l := range res.Rank {
		if l.Cost > 1000 || l.Limit != LimitBudget {
			t.Fatalf("budget not respected: %+v", l)
		}
	}
}

func TestTripRefineUsesInputWeightAndReturnRate(t *testing.T) {
	prices := map[string][]CityPrice{
		"T3_FIBER": {{City: "Lymhurst", Offer: 10, OfferN: 5}},
		"T2_CLOTH": {{City: "Lymhurst", Offer: 40, OfferN: 5}},
		"T3_CLOTH": {{City: "Martlock", Offer: 200, OfferN: 5}},
	}
	set := rawSet()
	set.BonusCity, set.Focus, set.StationRate = false, false, 0 // RRR = 18/118
	in := TripInput{CapacityKg: 100, MinTier: 3, MaxTier: 3, From: "Lymhurst", To: "Martlock"}
	res, err := Trip(set, in, tripPrices(prices), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var rl *TripLine
	for i := range res.Rank {
		if res.Rank[i].Kind == TripRefine {
			rl = &res.Rank[i]
		}
	}
	if rl == nil {
		t.Fatalf("no refine line: %+v", res.Rank)
	}
	// per craft: 2 raw + 1 T2 cloth, each x (1 - 18/118)
	keep := 1 - 18.0/118
	wantKg := (2*0.34 + 0.23) * keep
	if d := rl.KgUnit - wantKg; d > 1e-6 || d < -1e-6 {
		t.Fatalf("kg per craft %v want %v", rl.KgUnit, wantKg)
	}
	wantCost := int64(float64(2*10)*keep + 40*keep + 0.5)
	if rl.CostUnit < wantCost-1 || rl.CostUnit > wantCost+1 {
		t.Fatalf("cost per craft %d want ~%d", rl.CostUnit, wantCost)
	}
	if rl.RawUnits < 1 || rl.PrevUnits < 1 {
		t.Fatalf("inputs to buy: %+v", rl)
	}
}

func TestTripNeedsCapacity(t *testing.T) {
	if _, err := Trip(DefaultSettings(), TripInput{}, tripPrices(nil), nil, 0); err == nil {
		t.Fatal("capacity 0 must be refused")
	}
}
