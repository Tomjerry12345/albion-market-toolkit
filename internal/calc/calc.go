// Package calc computes gathering/refining profit from the CURRENT market orders
// captured in the local database. It is pure logic: no I/O, no network.
//
// Rules implemented (verified against the game's published mechanics):
//   - Recipe: T2 = 1 raw; T3..T8 = 2/2/3/4/5/5 raw + 1 refined of the tier below.
//   - Enchanted raw refines into the same enchantment; the refined input is the
//     tier below at the same enchantment, except T4 which takes plain T3.
//     Stone blocks cannot be enchanted (stone is T2-T8, .0 only here).
//   - Resource return rate RRR = PB / (100 + PB), PB = 18 (any city station)
//   - 40 (the resource's bonus city) + 59 (focus) + daily bonus (0/10/20).
//     Inputs actually consumed per craft = (1 - RRR) x recipe.
//   - Station fee = itemValue x 0.1125 x rate / 100 per refined item, with item
//     values T3=8, T4=16 ... T8=256, doubled per enchant level; T2 is exempt.
//   - Selling costs: sales tax 4% (premium) / 8%; a sale through a sell order
//     adds a 2.5% setup fee, an instant sale to a buy order does not.
//
// Prices: you SELL either through a sell order priced at the lowest current offer
// in the best city, or instantly to the highest current buy order; you BUY at the
// lowest current offer (instant buy).
//
// Third option ("upgrade"): instead of selling the refined T(n) you can feed it
// into the craft of refined T(n+1) (which needs T(n+1) raw + 1 refined T(n)).
// All inputs are valued at their opportunity cost (a raw you gathered = what it
// would sell for, net of tax), so the three plans are directly comparable:
// sell raw / refine and sell / refine and upgrade to the next tier.
//
// Not modelled: the "heart" alternative recipes, specialization/focus-point
// budget, journals, transport cost and risk.
package calc

// Sides of the order book.
const (
	NeedOffer   = "offer"   // a sell order must exist
	NeedRequest = "request" // a buy order must exist
)

// Verdicts.
const (
	VerdictRefine  = "refine" // refining beats the baseline
	VerdictRaw     = "raw"    // (gather mode) selling the raw directly is better
	VerdictUpgrade = "up"     // refining T(n) and using it to craft T(n+1) beats selling it
	VerdictLoss    = "loss"   // (buy mode) refining loses money
	VerdictNoPrice = "none"   // not enough orders captured yet
)

// Compute evaluates every selected family and tier T2-T8.
func Compute(set Settings, price PriceFn) []FamilyResult {
	if set.Qty < 1 {
		set.Qty = 1
	}
	if set.AvoidRisky {
		inner := price
		price = func(itemID string) []CityPrice {
			all := inner(itemID)
			kept := make([]CityPrice, 0, len(all))
			for _, p := range all {
				if p.City != RiskyCity {
					kept = append(kept, p)
				}
			}
			return kept
		}
	}
	want := map[string]bool{}
	for _, id := range set.Families {
		want[id] = true
	}
	var out []FamilyResult
	for _, f := range Families {
		if len(want) > 0 && !want[f.ID] {
			continue
		}
		fr := FamilyResult{Family: f, RRR: set.RRR(set.BonusCity), Rows: []Row{}}
		switch {
		case set.Enchant > 0 && !f.Enchantable:
			fr.Note = "Balok batu tidak punya versi enchant."
		default:
			first := 2
			if set.Enchant > 0 {
				first = 4 // enchanted resources start at T4
			}
			for tier := first; tier <= 8; tier++ {
				fr.Rows = append(fr.Rows, computeRow(f, tier, set, price))
			}
		}
		out = append(out, fr)
	}
	return out
}

// Best finds the row whose chosen plan (refine, or refine + upgrade) has the
// biggest gain over selling the raw.
func Best(res []FamilyResult) (FamilyResult, Row, bool) {
	var bf FamilyResult
	var br Row
	found := false
	for _, fr := range res {
		for _, r := range fr.Rows {
			if r.Verdict != VerdictRefine && r.Verdict != VerdictUpgrade {
				continue
			}
			if !found || r.BestGain > br.BestGain {
				bf, br, found = fr, r, true
			}
		}
	}
	return bf, br, found
}

// History averaging: start from a city's NEWEST point and add older ones
// (newest first) only until at least HistoryMinVolume items are covered, never
// more than HistoryPoints points. A busy market therefore uses a single, very
// recent point; a quiet one gets a few points so one odd trade cannot decide.
const (
	HistoryPoints    = 3
	HistoryMinVolume = 20
)
