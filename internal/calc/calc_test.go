package calc

import (
	"math"
	"testing"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
)

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s = %v, want %v (±%v)", name, got, want, tol)
	}
}

// Return rates published for the game: 15.3 / 36.7 / 43.5 / 53.9 %, and 57.8 %
// for the bonus city with focus on a +20% daily-bonus day.
func TestRRRMatchesPublishedValues(t *testing.T) {
	s := Settings{}
	near(t, "other city", s.RRR(false)*100, 15.25, 0.05)
	near(t, "bonus city", s.RRR(true)*100, 36.71, 0.01)
	s.Focus = true
	near(t, "other city + focus", s.RRR(false)*100, 43.50, 0.01)
	near(t, "bonus city + focus", s.RRR(true)*100, 53.92, 0.01)
	s.DailyBonus = 20
	near(t, "bonus + focus + daily 20", s.RRR(true)*100, 57.81, 0.01)
}

func TestItemValueAndStationFee(t *testing.T) {
	for tier, want := range map[int]float64{3: 8, 4: 16, 5: 32, 6: 64, 7: 128, 8: 256} {
		if got := ItemValue(tier, 0); got != want {
			t.Fatalf("value T%d = %v, want %v", tier, got, want)
		}
	}
	if ItemValue(4, 1) != 32 || ItemValue(4, 3) != 128 {
		t.Fatal("item value must double per enchant level")
	}
	// published example: T6 plank at 300 silver / 100 nutrition = 21.6 silver
	near(t, "T6 fee", StationFee(6, 0, 300), 21.6, 1e-9)
	if StationFee(2, 0, 300) != 0 {
		t.Fatal("T2 is exempt from the usage fee")
	}
}

func TestSellCost(t *testing.T) {
	near(t, "premium + sell order", Settings{Premium: true}.SellCost(), 0.065, 1e-9)
	near(t, "no premium + sell order", Settings{}.SellCost(), 0.105, 1e-9)
	near(t, "premium + instant", Settings{Premium: true, SellInstant: true}.SellCost(), 0.04, 1e-9)
	near(t, "no premium + instant", Settings{SellInstant: true}.SellCost(), 0.08, 1e-9)
	if (Settings{}).SellNeed() != NeedOffer || (Settings{SellInstant: true}).SellNeed() != NeedRequest {
		t.Fatal("SellNeed")
	}
}

func TestIDs(t *testing.T) {
	cloth := Families[2]
	if ItemID("FIBER", 4, 0) != "T4_FIBER" || ItemID("CLOTH", 5, 1) != "T5_CLOTH_LEVEL1@1" {
		t.Fatal("ItemID format")
	}
	cases := []struct {
		tier, ench int
		want       string
	}{
		{2, 0, ""},
		{3, 0, "T2_CLOTH"},
		{5, 0, "T4_CLOTH"},
		{4, 1, "T3_CLOTH"},          // enchanted T4 takes plain T3
		{5, 1, "T4_CLOTH_LEVEL1@1"}, // from T5 the same enchantment
		{8, 4, "T7_CLOTH_LEVEL4@4"},
	}
	for _, c := range cases {
		if got := PrevRefinedID(cloth, c.tier, c.ench); got != c.want {
			t.Errorf("prev(T%d.%d) = %q, want %q", c.tier, c.ench, got, c.want)
		}
	}
}

func fixed(m map[string][]CityPrice) PriceFn {
	return func(id string) []CityPrice { return m[id] }
}

// offer / request / both build a city's book quickly (prices in silver).
func offer(city string, p int64) CityPrice {
	return CityPrice{City: city, Offer: p, OfferN: 5, OfferSeenAt: 1000}
}
func both(city string, o, r int64) CityPrice {
	return CityPrice{City: city, Offer: o, OfferN: 5, OfferSeenAt: 1000, Request: r, RequestN: 3, RequestSeenAt: 1000}
}

// The published example: Bloodoak Planks (T6) in Fort Sterling, no focus: raw
// 1,179, previous plank 901 -> materials (4x1179 + 901) x (1 - 0.3671) = 3,555,
// plus a 21.6 station fee at 300 per 100 nutrition.
func TestPublishedPlankExample(t *testing.T) {
	set := Settings{Premium: true, BonusCity: true, StationRate: 300, Gather: false, Qty: 100, Families: []string{"wood"}}
	res := Compute(set, fixed(map[string][]CityPrice{
		"T6_WOOD":   {offer("Fort Sterling", 1179)},
		"T5_PLANKS": {offer("Fort Sterling", 901)},
		"T6_PLANKS": {offer("Bridgewatch", 5000)},
	}))
	var row Row
	for _, r := range res[0].Rows {
		if r.Tier == 6 {
			row = r
		}
	}
	if row.Verdict != VerdictRefine || len(row.Missing) != 0 {
		t.Fatalf("row = %+v", row)
	}
	near(t, "cost per craft", float64(row.Cost), 3577, 1) // 3555.06 + 21.6
	near(t, "fee", float64(row.Fee), 22, 0.5)
	near(t, "revenue after 6.5% selling cost", float64(row.Revenue), 4675, 0.5)
	near(t, "profit per craft", float64(row.PerCraft), 1098, 1)
	near(t, "crafts from 100 raw", row.Crafts, 39.5, 0.05)
	near(t, "total gain for 100 raw", float64(row.Gain), 43384, 2)
	near(t, "baseline = 100 raw bought", float64(row.Baseline), 117900, 0.5)
	if row.RefSell.City != "Bridgewatch" {
		t.Fatalf("should sell in the best city, got %v", row.RefSell)
	}
}

// gain == crafts x profit per craft, in both modes (internal consistency).
func TestGainEqualsCraftsTimesPerCraft(t *testing.T) {
	prices := map[string][]CityPrice{
		"T5_FIBER": {offer("Lymhurst", 700), offer("Martlock", 900)},
		"T4_CLOTH": {offer("Thetford", 1500), offer("Caerleon", 1700)},
		"T5_CLOTH": {offer("Bridgewatch", 4000), offer("Caerleon", 4400)},
	}
	for _, gather := range []bool{true, false} {
		set := Settings{Focus: true, Premium: true, BonusCity: true, StationRate: 500, Gather: gather, Qty: 300, Families: []string{"fiber"}}
		res := Compute(set, fixed(prices))
		var row Row
		for _, r := range res[0].Rows {
			if r.Tier == 5 {
				row = r
			}
		}
		if row.Verdict == VerdictNoPrice {
			t.Fatalf("gather=%v: %+v", gather, row)
		}
		// crafts is rounded to 0.1 and perCraft to 1 silver, so allow that much slack
		slack := 0.5*row.Crafts + 0.05*math.Abs(float64(row.PerCraft)) + 1
		near(t, "gain vs crafts*perCraft", float64(row.Gain), row.Crafts*float64(row.PerCraft), slack)
		if gather {
			near(t, "baseline = best raw price net of tax", float64(row.Baseline), 300*900*(1-0.065), 0.5)
			if row.RawSell.City != "Martlock" {
				t.Fatalf("raw should be valued at the best city: %+v", row.RawSell)
			}
		} else if row.RawBuy.City != "Lymhurst" {
			t.Fatalf("raw should be bought at the cheapest city: %+v", row.RawBuy)
		}
		if row.PrevBuy.City != "Thetford" {
			t.Fatalf("previous refined should be bought cheapest: %+v", row.PrevBuy)
		}
	}
}

// Instant selling uses the highest BUY order (no setup fee); selling through a
// sell order uses the lowest OFFER (+2.5% setup fee).
func TestSellModes(t *testing.T) {
	prices := map[string][]CityPrice{
		"T2_FIBER": {both("Lymhurst", 100, 90)},
		"T2_CLOTH": {both("Caerleon", 400, 350), both("Martlock", 380, 370)},
	}
	set := Settings{Premium: true, BonusCity: true, Gather: true, Qty: 100, Families: []string{"fiber"}}
	row := Compute(set, fixed(prices))[0].Rows[0]
	if row.RefSell.City != "Caerleon" || row.RefSell.Price != 400 {
		t.Fatalf("sell order mode should use the highest lowest-offer: %+v", row.RefSell)
	}
	near(t, "revenue (400 x 0.935)", float64(row.Revenue), 374, 0.5)

	set.SellInstant = true
	row = Compute(set, fixed(prices))[0].Rows[0]
	if row.RefSell.City != "Martlock" || row.RefSell.Price != 370 {
		t.Fatalf("instant mode should use the highest buy order: %+v", row.RefSell)
	}
	near(t, "revenue (370 x 0.96)", float64(row.Revenue), 355, 0.5)
	if row.RawSell.Price != 90 {
		t.Fatalf("raw is valued at its buy order when selling instantly: %+v", row.RawSell)
	}
	// only offers captured: instant selling is "missing buy orders"
	only := map[string][]CityPrice{"T2_FIBER": {offer("Lymhurst", 100)}, "T2_CLOTH": {offer("Caerleon", 400)}}
	row = Compute(set, fixed(only))[0].Rows[0]
	if row.Verdict != VerdictNoPrice || len(row.Missing) != 2 || row.Missing[0].Need != NeedRequest || row.Missing[1].Need != NeedRequest {
		t.Fatalf("missing = %+v", row.Missing)
	}
}

func TestVerdicts(t *testing.T) {
	// With a 36.7% return rate 1 raw yields ~1.58 bars, so a bar must be worth
	// clearly less than the raw for selling the raw to win. Here 60 < 100.
	prices := map[string][]CityPrice{
		"T2_ORE":      {offer("Thetford", 100)},
		"T2_METALBAR": {offer("Thetford", 60)},
	}
	set := Settings{Premium: true, BonusCity: true, StationRate: 300, Gather: true, Qty: 100, Families: []string{"ore"}}
	row := Compute(set, fixed(prices))[0].Rows[0]
	if row.Tier != 2 || row.Verdict != VerdictRaw {
		t.Fatalf("gather: %+v", row)
	}
	set.Gather = false
	if row = Compute(set, fixed(prices))[0].Rows[0]; row.Verdict != VerdictLoss || row.Gain >= 0 {
		t.Fatalf("buy: %+v", row)
	}
	// ...and a bar at 105 (> raw 100) already pays thanks to the returned materials
	prices["T2_METALBAR"] = []CityPrice{offer("Thetford", 105)}
	set.Gather = true
	if row = Compute(set, fixed(prices))[0].Rows[0]; row.Verdict != VerdictRefine {
		t.Fatalf("returns make 105 worth it: %+v", row)
	}
}

func TestMissingPricesAreListed(t *testing.T) {
	set := Settings{Premium: true, BonusCity: true, StationRate: 300, Gather: true, Qty: 50, Families: []string{"hide"}}
	res := Compute(set, fixed(map[string][]CityPrice{"T4_HIDE": {offer("Martlock", 300)}}))
	for _, r := range res[0].Rows {
		if r.Tier != 4 {
			continue
		}
		if r.Verdict != VerdictNoPrice || len(r.Missing) != 2 {
			t.Fatalf("T4 row = %+v", r)
		}
		want := map[string]bool{"T4_LEATHER": true, "T3_LEATHER": true}
		for _, m := range r.Missing {
			if !want[m.ID] || m.Need != NeedOffer {
				t.Fatalf("unexpected missing %+v", m)
			}
		}
	}
}

func TestEnchantRules(t *testing.T) {
	set := Settings{Enchant: 1, Qty: 10, Families: []string{"rock", "wood"}}
	res := Compute(set, fixed(nil))
	for _, fr := range res {
		if fr.ID == "rock" && (fr.Note == "" || len(fr.Rows) != 0) {
			t.Fatalf("stone has no enchant: %+v", fr)
		}
		if fr.ID == "wood" {
			if len(fr.Rows) != 5 || fr.Rows[0].Tier != 4 || fr.Rows[0].RawID != "T4_WOOD_LEVEL1@1" || fr.Rows[0].PrevID != "T3_PLANKS" {
				t.Fatalf("wood .1 rows = %+v", fr.Rows)
			}
		}
	}
}

func TestBest(t *testing.T) {
	prices := map[string][]CityPrice{
		"T2_FIBER": {offer("Lymhurst", 10)}, "T2_CLOTH": {offer("Lymhurst", 100)},
		"T3_FIBER": {offer("Lymhurst", 20)}, "T3_CLOTH": {offer("Lymhurst", 300)},
	}
	set := Settings{Premium: true, BonusCity: true, StationRate: 0, Gather: true, Qty: 100, Families: []string{"fiber"}}
	_, row, ok := Best(Compute(set, fixed(prices)))
	if !ok || row.Tier != 3 && row.Tier != 2 {
		t.Fatalf("best = %+v ok=%v", row, ok)
	}
}

// ---- current book per city ----------------------------------------------------

func bo(place, side string, price int64, q, server int, seen int64) book.Order {
	return book.Order{Server: server, Place: place, Quality: q, Side: side, Price: price * 10000, Amount: 1, SeenAt: seen}
}

func TestOrderPrices(t *testing.T) {
	now := time.Unix(100000, 0)
	rows := []book.Order{
		// Lymhurst: cheapest offer 100, best buy order 90
		bo("Lymhurst", "offer", 150, 1, 3, 100000), bo("Lymhurst", "offer", 100, 1, 3, 100000),
		bo("Lymhurst", "request", 80, 1, 3, 100000), bo("Lymhurst", "request", 90, 1, 3, 100000),
		bo("Lymhurst", "offer", 10, 1, 3, 90000), // from an earlier visit: not current
		// Thetford: only buy orders
		bo("Thetford", "request", 70, 1, 3, 99990),
		// Martlock: quality 1 preferred over a cheaper-looking quality 3
		bo("Martlock", "offer", 500, 1, 3, 100000), bo("Martlock", "offer", 50, 3, 3, 100000),
		// Caerleon: two servers, the freshest book wins
		bo("Caerleon", "offer", 200, 1, 1, 99000), bo("Caerleon", "offer", 300, 1, 3, 100000),
	}
	by := map[string]CityPrice{}
	for _, c := range OrderPrices(rows, now) {
		by[c.City] = c
	}
	if c := by["Lymhurst"]; c.Offer != 100 || c.OfferN != 2 || c.Request != 90 || c.RequestN != 2 || c.OfferSeenAt != 100000 {
		t.Errorf("Lymhurst = %+v", c)
	}
	if c := by["Thetford"]; c.Offer != 0 || c.Request != 70 {
		t.Errorf("Thetford = %+v", c)
	}
	if c := by["Martlock"]; c.Offer != 500 {
		t.Errorf("Martlock = %+v", c)
	}
	if c := by["Caerleon"]; c.Offer != 300 {
		t.Errorf("Caerleon = %+v", c)
	}
	if len(OrderPrices(nil, now)) != 0 {
		t.Error("no orders -> no prices")
	}
}

// ---- option 3: refine T(n) and use it to craft T(n+1) --------------------------

func rowTier(res []FamilyResult, tier int) Row {
	for _, r := range res[0].Rows {
		if r.Tier == tier {
			return r
		}
	}
	return Row{}
}

// Hand-checked: T2 cloth feeds T3 cloth. Bonus city, no focus -> RRR = 58/158,
// keep = 100/158. Station fee 0 to keep the arithmetic readable.
func TestUpgradeToNextTier(t *testing.T) {
	prices := map[string][]CityPrice{
		"T2_FIBER": {offer("Lymhurst", 100)}, "T2_CLOTH": {offer("Lymhurst", 300)},
		"T3_FIBER": {offer("Lymhurst", 150)}, "T3_CLOTH": {offer("Lymhurst", 1000)},
	}
	set := Settings{Premium: true, BonusCity: true, StationRate: 0, Gather: true, Qty: 100, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 2)
	if !row.UpAvail || !row.UpOK || row.UpTier != 3 || row.UpRawID != "T3_FIBER" || row.UpRefID != "T3_CLOTH" {
		t.Fatalf("upgrade not computed: %+v", row)
	}
	keep := 100.0 / 158
	crafts1 := 100 / keep // 158 refined T2 from 100 raw (T2 needs 1 raw)
	rev1 := 300 * 0.935
	cRaw2 := 150 * 0.935
	rev2 := 1000 * 0.935
	perCraft2 := rev2 - keep*2*cRaw2 // T3 = 2 raw + 1 refined T2 (own)

	near(t, "refine & sell total", float64(row.RefineTotal), crafts1*rev1, 1)
	near(t, "upgrade total", float64(row.UpTotal), crafts1/keep*perCraft2, 1)
	near(t, "T3 crafts", row.UpCrafts, crafts1/keep, 0.1)
	near(t, "T3 raw needed", row.UpRawNeed, crafts1*2, 0.1)
	near(t, "baseline (sell raw)", float64(row.Baseline), 100*100*0.935, 0.5)
	near(t, "gain vs raw", float64(row.UpGain), float64(row.UpTotal-row.Baseline), 0.5)
	near(t, "worth of 1 refined as ingredient", float64(row.UpPerRefined), perCraft2/keep, 1)
	// the extra over selling the refined is exactly crafts x (ingredient worth - sell revenue)
	near(t, "upgrade vs sell refined", float64(row.UpVsRefine), crafts1*(perCraft2/keep-rev1), 2)
	if row.Verdict != VerdictUpgrade || row.BestGain != row.UpGain {
		t.Fatalf("verdict = %v bestGain = %v", row.Verdict, row.BestGain)
	}
	if _, best, ok := Best(Compute(set, fixed(prices))); !ok || best.Verdict != VerdictUpgrade {
		t.Fatalf("best = %+v", best)
	}
}

// If the next tier is a poor craft, selling the refined stays the best plan.
func TestUpgradeLosesToSellingRefined(t *testing.T) {
	prices := map[string][]CityPrice{
		"T2_FIBER": {offer("Lymhurst", 100)}, "T2_CLOTH": {offer("Lymhurst", 300)},
		"T3_FIBER": {offer("Lymhurst", 1000)}, "T3_CLOTH": {offer("Lymhurst", 400)}, // raw dearer than the cloth
	}
	set := Settings{Premium: true, BonusCity: true, Gather: true, Qty: 100, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 2)
	if !row.UpOK || row.UpVsRefine >= 0 || row.Verdict != VerdictRefine {
		t.Fatalf("want refine & sell to win: %+v", row)
	}
}

// Missing next-tier prices must not hide the normal verdict; they are listed.
func TestUpgradeMissingPricesAreListed(t *testing.T) {
	prices := map[string][]CityPrice{"T2_FIBER": {offer("Lymhurst", 100)}, "T2_CLOTH": {offer("Lymhurst", 300)}}
	set := Settings{Premium: true, BonusCity: true, Gather: true, Qty: 100, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 2)
	if row.Verdict != VerdictRefine || row.UpOK || !row.UpAvail || len(row.UpMissing) != 2 {
		t.Fatalf("row = %+v", row)
	}
	if t8 := rowTier(Compute(set, fixed(prices)), 8); t8.UpAvail {
		t.Fatal("T8 has no next tier")
	}
}

// Enchanted chains: T4.1 cloth is the "previous refined" of T5.1 cloth.
func TestUpgradeEnchantedChain(t *testing.T) {
	prices := map[string][]CityPrice{
		"T4_FIBER_LEVEL1@1": {offer("Lymhurst", 100)}, "T4_CLOTH_LEVEL1@1": {offer("Lymhurst", 500)},
		"T3_CLOTH":          {offer("Lymhurst", 50)},
		"T5_FIBER_LEVEL1@1": {offer("Lymhurst", 100)}, "T5_CLOTH_LEVEL1@1": {offer("Lymhurst", 5000)},
	}
	set := Settings{Premium: true, BonusCity: true, Gather: true, Qty: 100, Enchant: 1, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 4)
	if !row.UpOK || row.UpRawID != "T5_FIBER_LEVEL1@1" || row.UpRefID != "T5_CLOTH_LEVEL1@1" {
		t.Fatalf("row = %+v", row)
	}
}

// Every city's offer is listed cheapest first, and cities without an offer are
// named, so the player never buys in one city while a cheaper one is unchecked.
func TestBuyListAndMissingCities(t *testing.T) {
	prices := map[string][]CityPrice{
		"T4_FIBER": {offer("Lymhurst", 900), offer("Martlock", 700)},
		"T4_CLOTH": {offer("Thetford", 3000)},
		"T3_CLOTH": {offer("Caerleon", 1500), offer("Thetford", 1400), {City: "Martlock", Request: 1000, RequestN: 2}},
	}
	set := Settings{Premium: true, BonusCity: true, Gather: false, Qty: 100, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 4)
	if len(row.RawBuyList) != 2 || row.RawBuyList[0].City != "Martlock" || row.RawBuyList[1].City != "Lymhurst" {
		t.Fatalf("raw list = %+v", row.RawBuyList)
	}
	if len(row.PrevBuyList) != 2 || row.PrevBuyList[0].City != "Thetford" || row.PrevBuyList[0].Price != 1400 {
		t.Fatalf("prev list = %+v", row.PrevBuyList)
	}
	// Martlock only has a buy order for T3 cloth -> no usable offer there
	want := map[string]bool{"Bridgewatch": true, "Fort Sterling": true, "Brecilien": true, "Lymhurst": true, "Martlock": true}
	if len(row.PrevNoData) != len(want) {
		t.Fatalf("prev missing = %v", row.PrevNoData)
	}
	for _, c := range row.PrevNoData {
		if !want[c] {
			t.Fatalf("unexpected missing city %q in %v", c, row.PrevNoData)
		}
	}
	// gather mode does not buy the raw: no raw list
	set.Gather = true
	if g := rowTier(Compute(set, fixed(prices)), 4); len(g.RawBuyList) != 0 {
		t.Fatalf("gather raw list = %+v", g.RawBuyList)
	}
}

// ---- buy-price limits -----------------------------------------------------------

func limitPrices(rawT3, prevT2 int64) map[string][]CityPrice {
	return map[string][]CityPrice{
		"T3_FIBER": {offer("Lymhurst", rawT3)}, "T2_CLOTH": {offer("Thetford", prevT2)}, "T3_CLOTH": {offer("Caerleon", 2000)},
		"T4_FIBER": {offer("Lymhurst", 500)}, "T4_CLOTH": {offer("Caerleon", 5000)},
	}
}

// Paying exactly the limit must land on gain = 0 (Max) / gain = margin x baseline
// (Target); the +-1 silver rounding of the limit is the only slack.
func TestBuyLimitsHitBreakEvenAndTarget(t *testing.T) {
	for _, gather := range []bool{true, false} {
		set := Settings{Premium: true, BonusCity: true, StationRate: 300, Gather: gather, Qty: 100, TargetMargin: 10, Families: []string{"fiber"}}
		row := rowTier(Compute(set, fixed(limitPrices(400, 300))), 3)
		if row.Margin != 10 || row.Limits.PrevMax <= row.Limits.PrevTarget || row.Limits.PrevTarget <= 0 {
			t.Fatalf("gather=%v limits = %+v", gather, row.Limits)
		}
		slack := 1.5*row.Crafts*0.64 + 2 // 1 silver on the price x crafts x keep, plus rounding

		at := func(rawP, prevP int64) Row { return rowTier(Compute(set, fixed(limitPrices(rawP, prevP))), 3) }

		// refine & sell, previous refined
		near(t, "refine: gain at PrevMax", float64(at(400, row.Limits.PrevMax).Gain), 0, slack)
		b := at(400, row.Limits.PrevTarget)
		near(t, "refine: gain at PrevTarget", float64(b.Gain), 0.10*float64(b.Baseline), slack)
		// upgrade, previous refined
		near(t, "upgrade: gain at PrevMax", float64(at(400, row.UpLimits.PrevMax).UpGain), 0, slack*2)
		u := at(400, row.UpLimits.PrevTarget)
		near(t, "upgrade: gain at PrevTarget", float64(u.UpGain), 0.10*float64(u.Baseline), slack*2)

		if gather {
			if row.Limits.RawMax != 0 || row.UpLimits.RawMax != 0 {
				t.Fatalf("gather mode buys no raw: %+v %+v", row.Limits, row.UpLimits)
			}
			continue
		}
		// buy mode: raw limits (the baseline moves with the raw price)
		rawSlack := 1.0*float64(set.Qty) + 2
		near(t, "refine: gain at RawMax", float64(at(row.Limits.RawMax, 300).Gain), 0, rawSlack)
		r := at(row.Limits.RawTarget, 300)
		near(t, "refine: gain at RawTarget", float64(r.Gain), 0.10*float64(r.Baseline), rawSlack)
		near(t, "upgrade: gain at RawMax", float64(at(row.UpLimits.RawMax, 300).UpGain), 0, rawSlack)
	}
}

// T2 has no previous refined, so it has no previous-price limit.
func TestBuyLimitsT2HasNoPrevLimit(t *testing.T) {
	prices := map[string][]CityPrice{"T2_FIBER": {offer("Lymhurst", 100)}, "T2_CLOTH": {offer("Lymhurst", 300)}}
	set := Settings{Premium: true, BonusCity: true, Gather: false, Qty: 100, TargetMargin: 10, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 2)
	if row.Limits.PrevMax != 0 || row.Limits.PrevTarget != 0 || row.Limits.RawMax <= 100 || row.Limits.RawTarget >= row.Limits.RawMax {
		t.Fatalf("limits = %+v", row.Limits)
	}
}

// ---- market depth: a quantity is priced by walking the order book ---------------

func withDepth(city string, top int64, offers, requests []book.Entry) CityPrice {
	cp := CityPrice{City: city, Offer: top, OfferN: len(offers), OfferDepth: offers}
	if len(requests) > 0 {
		cp.Request, cp.RequestN, cp.RequestDepth = requests[0].Price, len(requests), requests
	}
	return cp
}

func TestFillWalksTheBook(t *testing.T) {
	depth := []book.Entry{{Price: 100, Amount: 20}, {Price: 120, Amount: 30}, {Price: 200, Amount: 50}}
	// 10 units: all at the top price
	if avg, short := fill(depth, 100, 10); avg != 100 || short != 0 {
		t.Fatalf("10 units: %v %v", avg, short)
	}
	// 40 units: 20 x 100 + 20 x 120 = 4400 / 40
	if avg, short := fill(depth, 100, 40); avg != 110 || short != 0 {
		t.Fatalf("40 units: %v %v", avg, short)
	}
	// 120 units: the book only has 100; the missing 20 are priced at the worst (200)
	avg, short := fill(depth, 100, 120)
	near(t, "120 units avg", avg, (20*100+30*120+50*200+20*200)/120.0, 0.001)
	if short != 20 {
		t.Fatalf("short = %d", short)
	}
	// no depth (history average): top price, never short
	if avg, short := fill(nil, 77, 5000); avg != 77 || short != 0 {
		t.Fatalf("no depth: %v %v", avg, short)
	}
}

// A city whose cheapest order is tiny must not win when it cannot cover the
// quantity; the average price of what is really available is what counts.
func TestBuyQuotePrefersCityThatCoversTheQuantity(t *testing.T) {
	ps := []CityPrice{
		withDepth("Martlock", 50, []book.Entry{{Price: 50, Amount: 3}, {Price: 400, Amount: 5}}, nil), // 8 units only
		withDepth("Lymhurst", 100, []book.Entry{{Price: 100, Amount: 60}, {Price: 130, Amount: 100}}, nil),
	}
	q := buyQuote(ps, 100) // Lymhurst: 60 x 100 + 40 x 130 = 11200 / 100
	if q.City != "Lymhurst" || q.Price != 112 || q.Top != 100 || q.Short != 0 || q.Units != 100 {
		t.Fatalf("quote = %+v", q)
	}
	// 5 units: Martlock's cheap order is enough: (3 x 50 + 2 x 400) / 5 = 190 vs Lymhurst 100
	if q := buyQuote(ps, 5); q.City != "Lymhurst" || q.Price != 100 {
		t.Fatalf("5 units: %+v", q)
	}
	if q := buyQuote(ps, 3); q.City != "Martlock" || q.Price != 50 {
		t.Fatalf("3 units: %+v", q)
	}
}

func TestSellInstantWalksBuyOrders(t *testing.T) {
	ps := []CityPrice{withDepth("Lymhurst", 900, nil, []book.Entry{{Price: 500, Amount: 10}, {Price: 400, Amount: 10}, {Price: 100, Amount: 100}})}
	q := sellQuote(ps, true, 30) // 10 x 500 + 10 x 400 + 10 x 100 = 10000 / 30
	if q.Price != 333 || q.Top != 500 || q.Short != 0 {
		t.Fatalf("instant: %+v", q)
	}
	// a sell order is listed at the lowest offer, depth plays no role
	if q := sellQuote(ps, false, 30); q.Price != 900 || q.Top != 900 {
		t.Fatalf("sell order: %+v", q)
	}
}

// End to end: the buy price in a row is the average for the units the plan needs.
func TestRowUsesDepthAveragePrice(t *testing.T) {
	prices := map[string][]CityPrice{
		"T3_FIBER": {withDepth("Lymhurst", 100, []book.Entry{{Price: 100, Amount: 50}, {Price: 160, Amount: 500}}, nil)},
		"T2_CLOTH": {offer("Thetford", 300)},
		"T3_CLOTH": {offer("Caerleon", 2000)},
	}
	set := Settings{Premium: true, BonusCity: true, StationRate: 0, Gather: false, Qty: 100, Families: []string{"fiber"}}
	row := rowTier(Compute(set, fixed(prices)), 3)
	// 100 raw: 50 x 100 + 50 x 160 = 13000 / 100 = 130 per raw, not the top price 100
	if row.RawBuy == nil || row.RawBuy.Price != 130 || row.RawBuy.Top != 100 || row.RawBuy.Units != 100 {
		t.Fatalf("raw buy = %+v", row.RawBuy)
	}
	near(t, "baseline uses the average", float64(row.Baseline), 100*130, 0.5)
}

// OrderPrices keeps every live order of a city as depth (amounts included).
func TestOrderPricesKeepsDepth(t *testing.T) {
	now := time.Unix(100000, 0)
	mk := func(side string, silver int64, amount int) book.Order {
		return book.Order{Server: 3, Place: "Lymhurst", Quality: 1, Side: side, Price: silver * 10000, Amount: amount, SeenAt: 100000}
	}
	rows := []book.Order{
		mk("offer", 130, 40), mk("offer", 100, 20), mk("offer", 200, 5),
		mk("request", 90, 7), mk("request", 95, 3),
	}
	got := OrderPrices(rows, now)
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	c := got[0]
	if len(c.OfferDepth) != 3 || c.OfferDepth[0].Price != 100 || c.OfferDepth[0].Amount != 20 || c.OfferDepth[2].Price != 200 {
		t.Fatalf("offer depth = %+v", c.OfferDepth)
	}
	if len(c.RequestDepth) != 2 || c.RequestDepth[0].Price != 95 || c.RequestDepth[1].Amount != 7 {
		t.Fatalf("request depth = %+v", c.RequestDepth)
	}
	// 30 units: 20 x 100 + 10 x 130 = 3300 / 30 = 110
	if q := buyQuote(got, 30); q.Price != 110 || q.Top != 100 {
		t.Fatalf("quote = %+v", q)
	}
}
