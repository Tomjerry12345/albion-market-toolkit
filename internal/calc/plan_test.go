package calc

import (
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
)

// A T5 cloth plan: 3 fiber + 1 T4 cloth per craft, bonus city (RRR 36.71%, so
// 63.29% of the recipe is consumed), station 300 -> fee 10.8, sell order tax 6.5%.
func planSettings() Settings {
	return Settings{Premium: true, BonusCity: true, StationRate: 300, TargetMargin: 10}
}

func planPrices() PriceFn {
	return fixed(map[string][]CityPrice{
		"T5_FIBER": {offer("Lymhurst", 700), offer("Martlock", 900)},
		"T4_CLOTH": {offer("Thetford", 1500), offer("Caerleon", 1400)},
		"T5_CLOTH": {offer("Bridgewatch", 4000)},
	})
}

func TestPlanNoStock(t *testing.T) {
	r, err := Plan(planSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100}, planPrices())
	if err != nil {
		t.Fatal(err)
	}
	if r.Raw.Need != 190 || r.Prev.Need != 64 || r.Raw.Gross != 300 || r.Prev.Gross != 100 {
		t.Fatalf("needs: raw %d/%d prev %d/%d", r.Raw.Need, r.Raw.Gross, r.Prev.Need, r.Prev.Gross)
	}
	if r.Raw.Remaining != 190 || r.Prev.Remaining != 64 || r.Complete {
		t.Fatalf("remaining: %+v %+v", r.Raw, r.Prev)
	}
	// cheapest city for each (Caerleon's 1400 is the cheapest T4 cloth)
	if r.Raw.Buy.City != "Lymhurst" || r.Prev.Buy.City != "Caerleon" || r.Prev.Buy.Alt == nil || r.Prev.Buy.Alt.City != "Thetford" {
		t.Fatalf("cities: %+v / %+v", r.Raw.Buy, r.Prev.Buy)
	}
	// 190 x 700 + 64 x 1400
	if r.Raw.Cost != 133000 || r.Prev.Cost != 89600 || r.BuyTotal != 222600 {
		t.Fatalf("cost: %d %d %d", r.Raw.Cost, r.Prev.Cost, r.BuyTotal)
	}
	if r.Revenue != 3740 || r.RevenueTotal != 374000 || r.FeeTotal != 1080 {
		t.Fatalf("revenue %d total %d fee %d", r.Revenue, r.RevenueTotal, r.FeeTotal)
	}
	if r.Profit != 374000-1080-222600 || r.Verdict != PlanGo {
		t.Fatalf("profit %d verdict %s", r.Profit, r.Verdict)
	}
	near(t, "margin", r.MarginPct, 67.5, 0.05)
	if r.BasisKnown {
		t.Fatal("no stock, no basis")
	}
}

func TestPlanWithStockAndLimits(t *testing.T) {
	in := PlanInput{Family: "fiber", Tier: 5, Target: 100, RawOwned: 100}
	r, err := Plan(planSettings(), in, planPrices())
	if err != nil {
		t.Fatal(err)
	}
	if r.Raw.Used != 100 || r.Raw.Remaining != 90 || r.Raw.Surplus != 0 {
		t.Fatalf("raw: %+v", r.Raw)
	}
	// the 100 fiber in stock sell best in Martlock (sell order at its lowest offer,
	// 900): 900 x 0.935 each, even though the rest is bought cheaper in Lymhurst
	if r.Raw.Exit != 84150 || r.StockExit != 84150 {
		t.Fatalf("exit = %d", r.Raw.Exit)
	}
	if r.Raw.Cost != 63000 || r.BuyTotal != 63000+89600 {
		t.Fatalf("buy: %d %d", r.Raw.Cost, r.BuyTotal)
	}
	net := int64(374000 - 1080)
	if r.Capital != 63000+89600+84150 || r.Profit != net-r.Capital {
		t.Fatalf("capital %d profit %d", r.Capital, r.Profit)
	}
	// highest raw price: net - (other buy + stock exit) spread over 90 units
	wantMax := (net - 89600 - 84150) / 90
	if r.Raw.Max != wantMax {
		t.Fatalf("raw max = %d, want %d", r.Raw.Max, wantMax)
	}
	// at exactly Max the profit is (almost) zero; at Target it is 10% of the capital
	profitAt := func(p int64) float64 { return float64(net - (90*p + 89600 + 84150)) }
	if profitAt(r.Raw.Max) < 0 || profitAt(r.Raw.Max+1) > 90 {
		t.Fatalf("Max is not the break-even price: %v / %v", profitAt(r.Raw.Max), profitAt(r.Raw.Max+1))
	}
	capAt := func(p int64) float64 { return float64(90*p + 89600 + 84150) }
	if profitAt(r.Raw.Target) < 0.1*capAt(r.Raw.Target)-1 || profitAt(r.Raw.Target+1) >= 0.1*capAt(r.Raw.Target+1)+90 {
		t.Fatalf("Target is not the 10%% price: %d", r.Raw.Target)
	}
	if r.Raw.Status != ItemSafe || r.Prev.Status != ItemSafe {
		t.Fatalf("status %s %s", r.Raw.Status, r.Prev.Status)
	}
	if r.SafetyRef <= 0 || r.SafetyBuy <= 0 {
		t.Fatalf("safety %v %v", r.SafetyRef, r.SafetyBuy)
	}
}

// Yesterday's plan is no longer worth finishing: the refined price collapsed.
func TestPlanStopsWhenRefinedFalls(t *testing.T) {
	prices := fixed(map[string][]CityPrice{
		"T5_FIBER": {offer("Lymhurst", 700)},
		"T4_CLOTH": {offer("Thetford", 1500)},
		"T5_CLOTH": {offer("Bridgewatch", 1500)},
	})
	r, err := Plan(planSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100, RawOwned: 190, PrevOwned: 20}, prices)
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != PlanStop || r.Profit >= 0 {
		t.Fatalf("verdict %s profit %d", r.Verdict, r.Profit)
	}
	if r.Raw.Remaining != 0 || r.Prev.Remaining != 44 || r.Raw.Status != ItemDone {
		t.Fatalf("remaining raw %d prev %d", r.Raw.Remaining, r.Prev.Remaining)
	}
	if r.Prev.Status != ItemNoLimit && r.Prev.Status != ItemOver {
		t.Fatalf("prev status %s", r.Prev.Status)
	}
	if r.SafetyRef != 0 {
		t.Fatal("a losing plan has no room left")
	}
}

func TestPlanThinBetweenTargetAndBreakEven(t *testing.T) {
	// refined at 2400 -> thin: profit positive but under 10% of the capital
	prices := fixed(map[string][]CityPrice{
		"T5_FIBER": {offer("Lymhurst", 700)},
		"T4_CLOTH": {offer("Thetford", 1500)},
		"T5_CLOTH": {offer("Bridgewatch", 2400)},
	})
	r, _ := Plan(planSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100}, prices)
	// net = 2400 x 0.935 x 100 - 1080 = 223320 ; capital = 133000 + 96000 = 229000 -> loss
	if r.Verdict != PlanStop {
		t.Fatalf("verdict %s profit %d", r.Verdict, r.Profit)
	}
	prices = fixed(map[string][]CityPrice{
		"T5_FIBER": {offer("Lymhurst", 700)},
		"T4_CLOTH": {offer("Thetford", 1500)},
		"T5_CLOTH": {offer("Bridgewatch", 2500)},
	})
	r, _ = Plan(planSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100}, prices)
	// revenue 2500 x 0.935 = 2337.5 -> 2338 each: net = 233800 - 1080 = 232720 ; capital 229000 -> +1.6%
	if r.Verdict != PlanThin || r.Profit != 3720 {
		t.Fatalf("verdict %s profit %d", r.Verdict, r.Profit)
	}
	if r.Raw.Status != ItemThin {
		t.Fatalf("raw status %s: price %d max %d target %d", r.Raw.Status, r.Raw.Buy.Price, r.Raw.Max, r.Raw.Target)
	}
}

func TestPlanCostBasis(t *testing.T) {
	// the 100 fiber in stock cost 800 each: dearer than today's price
	in := PlanInput{Family: "fiber", Tier: 5, Target: 100, RawOwned: 100, RawCost: 800}
	r, _ := Plan(planSettings(), in, planPrices())
	if !r.BasisKnown || r.BasisTotal != 80000 {
		t.Fatalf("basis %v %d", r.BasisKnown, r.BasisTotal)
	}
	if r.ProfitBasis != 374000-1080-(63000+89600)-80000 {
		t.Fatalf("profit vs cost = %d", r.ProfitBasis)
	}
	// stock without a cost: no basis view
	in.RawCost = 0
	r, _ = Plan(planSettings(), in, planPrices())
	if r.BasisKnown {
		t.Fatal("unknown cost must not produce a basis profit")
	}
}

func TestPlanSurplusAndComplete(t *testing.T) {
	in := PlanInput{Family: "fiber", Tier: 5, Target: 100, RawOwned: 250, PrevOwned: 64}
	r, _ := Plan(planSettings(), in, planPrices())
	if !r.Complete || r.Raw.Surplus != 60 || r.Raw.Used != 190 || r.Prev.Surplus != 0 {
		t.Fatalf("complete=%v raw %+v", r.Complete, r.Raw)
	}
	if r.BuyTotal != 0 || r.Verdict == PlanNone {
		t.Fatalf("buy %d verdict %s", r.BuyTotal, r.Verdict)
	}
}

func TestPlanTierTwoHasNoLowerRefined(t *testing.T) {
	prices := fixed(map[string][]CityPrice{
		"T2_FIBER": {offer("Lymhurst", 10)},
		"T2_CLOTH": {offer("Bridgewatch", 60)},
	})
	r, err := Plan(planSettings(), PlanInput{Family: "fiber", Tier: 2, Target: 50}, prices)
	if err != nil {
		t.Fatal(err)
	}
	if r.Prev.ID != "" || r.Prev.Status != ItemDone || r.Fee != 0 {
		t.Fatalf("prev %+v fee %d", r.Prev, r.Fee)
	}
	if r.Raw.Need != 32 || r.Verdict != PlanGo { // ceil(50 x 0.6329)
		t.Fatalf("need %d verdict %s", r.Raw.Need, r.Verdict)
	}
}

func TestPlanMissingPrices(t *testing.T) {
	prices := fixed(map[string][]CityPrice{"T5_FIBER": {offer("Lymhurst", 700)}})
	r, err := Plan(planSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100}, prices)
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != PlanNone || len(r.Missing) != 2 {
		t.Fatalf("verdict %s missing %v", r.Verdict, r.Missing)
	}
	if r.Prev.Status != ItemNoPrice {
		t.Fatalf("prev status %s", r.Prev.Status)
	}
}

func TestPlanAvoidCaerleon(t *testing.T) {
	set := planSettings()
	set.AvoidRisky = true
	r, _ := Plan(set, PlanInput{Family: "fiber", Tier: 5, Target: 100}, planPrices())
	if r.Prev.Buy.City != "Thetford" || r.Prev.Cost != 64*1500 {
		t.Fatalf("prev %+v", r.Prev.Buy)
	}
}

func TestPlanValidation(t *testing.T) {
	set := planSettings()
	bad := []PlanInput{
		{Family: "nope", Tier: 5, Target: 10},
		{Family: "fiber", Tier: 9, Target: 10},
		{Family: "fiber", Tier: 5, Target: 0},
	}
	for _, in := range bad {
		if _, err := Plan(set, in, planPrices()); err == nil {
			t.Errorf("%+v should be rejected", in)
		}
	}
	set.Enchant = 1
	if _, err := Plan(set, PlanInput{Family: "rock", Tier: 5, Target: 10}, planPrices()); err == nil {
		t.Error("stone blocks have no enchant")
	}
	if _, err := Plan(set, PlanInput{Family: "fiber", Tier: 3, Target: 10}, planPrices()); err == nil {
		t.Error("enchanted resources start at T4")
	}
}

func TestItemStatusShort(t *testing.T) {
	it := PlanItem{ID: "x", Remaining: 100, Max: 200, Target: 150, Buy: &Quote{Price: 100, Short: 40}}
	if got := itemStatus(it, true); got != ItemShort {
		t.Fatalf("short: %q", got)
	}
	// a price above break-even is the worse news and keeps its status
	it.Buy.Price = 250
	if got := itemStatus(it, true); got != ItemOver {
		t.Fatalf("over: %q", got)
	}
	it.Buy.Price, it.Buy.Short = 100, 0
	if got := itemStatus(it, true); got != ItemSafe {
		t.Fatalf("safe: %q", got)
	}
	it.Buy.Price = 180
	if got := itemStatus(it, true); got != ItemThin {
		t.Fatalf("thin: %q", got)
	}
}

// A whole (51-order) book that cannot cover the amount: the item reports the units missing.
func TestPlanItemReportsShortage(t *testing.T) {
	depth := []book.Entry{{Price: 96, Amount: 60}, {Price: 100, Amount: 40}}
	ps := []CityPrice{{City: "Fort Sterling", Offer: 96, OfferN: 51, OfferDepth: depth}}
	it := planItem("T2_ROCK", 300, 300, 0, 0, ps, DefaultSettings())
	if it.Short != 200 || it.Buy == nil || it.Buy.Short != 200 {
		t.Fatalf("%+v", it)
	}
}
