package calc

import (
	"math"
)

// stepOne carries the numbers of the first step (refine T(n)) into the upgrade.
type stepOne struct {
	keep, prevCost, fee, crafts, baseline, refineTotal float64
	qty, margin                                        float64
}

// computeUpgrade fills the "refine T(n), then craft T(n+1) with it" option.
//
// Per craft of T(n+1) the expected consumption is keep x (recipe raw of T(n+1)
// + 1 refined T(n)). The refined T(n) comes from step one, so it is not bought;
// the T(n+1) raw is valued at its opportunity cost (gather: net sell price,
// buy: purchase price). Hence, with crafts1 = refined T(n) produced:
//
//	crafts2   = crafts1 / keep
//	perCraft2 = revenue2 - keep x raw2 x cRaw2 - fee2
//	UpTotal   = crafts2 x perCraft2 - crafts1 x (keep x prevCost + fee1)
//
// and UpTotal - RefineTotal = crafts1 x (perCraft2/keep - revenue1): exactly
// "one refined T(n) as ingredient" minus "one refined T(n) sold".
func computeUpgrade(row *Row, f Family, set Settings, price PriceFn, s stepOne) {
	tier, ench := row.Tier, row.Enchant
	row.UpMissing = []Missing{}
	if tier >= 8 || PrevRefinedID(f, tier+1, ench) != row.RefID {
		return
	}
	row.UpAvail = true
	row.UpTier = tier + 1
	row.UpRawID = ItemID(f.Raw, tier+1, ench)
	row.UpRefID = ItemID(f.Refined, tier+1, ench)
	row.UpRecipe = recipes[tier+1]
	rec2 := recipes[tier+1]
	crafts2 := s.crafts / s.keep
	rawPrices := price(row.UpRawID)
	rawUnits2 := units(s.crafts * float64(rec2.Raw))
	if !set.upRawBought() {
		row.UpRawQuote = sellQuote(rawPrices, set.SellInstant, rawUnits2)
		if row.UpRawQuote == nil {
			row.UpMissing = append(row.UpMissing, Missing{row.UpRawID, set.SellNeed()})
		}
	} else {
		row.UpRawQuote = buyQuote(rawPrices, rawUnits2)
		if row.UpRawQuote == nil {
			row.UpMissing = append(row.UpMissing, Missing{row.UpRawID, NeedOffer})
		}
	}
	row.UpRefSell = sellQuote(price(row.UpRefID), set.SellInstant, units(crafts2))
	if row.UpRefSell == nil {
		row.UpMissing = append(row.UpMissing, Missing{row.UpRefID, set.SellNeed()})
	}
	if len(row.UpMissing) > 0 || s.keep <= 0 {
		return
	}

	sellCost := set.SellCost()
	cRaw2 := float64(row.UpRawQuote.Price)
	if !set.upRawBought() {
		cRaw2 *= 1 - sellCost // opportunity cost: what it would sell for, after tax
	}
	fee2 := StationFee(tier+1, ench, set.StationRate)
	revenue2 := float64(row.UpRefSell.Price) * (1 - sellCost)
	perCraft2 := revenue2 - s.keep*float64(rec2.Raw)*cRaw2 - fee2
	total := crafts2*perCraft2 - s.crafts*(s.keep*s.prevCost+s.fee)

	row.UpOK = true
	row.UpEstimated = row.Estimated || estimated(row.UpRawQuote, row.UpRefSell)
	row.UpFee = round(fee2)
	row.UpRevenue = round(revenue2)
	row.UpCrafts = math.Round(crafts2*10) / 10
	row.UpRawNeed = math.Round(s.crafts*float64(rec2.Raw)*10) / 10
	row.UpPerRefined = round(perCraft2 / s.keep)
	// buy-price limits of the upgrade plan: total - (1+m) x baseline >= 0, solved
	// for the previous refined (cost crafts x keep x P) and for the raw (baseline).
	chain := crafts2 * perCraft2
	for i, m := range []float64{0, s.margin} {
		prevLim := round((chain - s.crafts*s.fee - (1+m)*s.baseline) / (s.crafts * s.keep))
		rawLim := round((chain - s.crafts*(s.keep*s.prevCost+s.fee)) / ((1 + m) * s.qty))
		if i == 0 {
			row.UpLimits.PrevMax, row.UpLimits.RawMax = prevLim, rawLim
		} else {
			row.UpLimits.PrevTarget, row.UpLimits.RawTarget = prevLim, rawLim
		}
	}
	if row.PrevID == "" {
		row.UpLimits.PrevMax, row.UpLimits.PrevTarget = 0, 0
	}
	if set.Gather {
		row.UpLimits.RawMax, row.UpLimits.RawTarget = 0, 0
	}
	if set.upRawBought() {
		// Price P of the next-tier raw so that the upgrade just reaches a bar:
		// total(P) = crafts2 x (revenue2 - fee2 - keep x raw2 x P) - cost of step one.
		need := s.crafts * float64(rec2.Raw) // = crafts2 x keep x raw2: units of next-tier raw
		atP := func(bar float64) float64 {
			return (crafts2*(revenue2-fee2) - s.crafts*(s.keep*s.prevCost+s.fee) - bar) / need
		}
		row.UpLimits.NextRawMax = round(math.Min(atP(s.baseline), atP(s.refineTotal)))
		row.UpLimits.NextRawTarget = round(math.Min(atP((1+s.margin)*s.baseline), atP(s.refineTotal)))
	}
	row.UpTotal = round(total)
	row.UpGain = round(total - s.baseline)
	row.UpVsRefine = round(total - s.refineTotal)
	if s.baseline > 0 {
		row.UpMarginPct = math.Round((total-s.baseline)/s.baseline*1000) / 10
	}
	// the upgrade wins when it beats both selling raw and selling the refined
	if total-s.baseline > 0 && total > s.refineTotal {
		row.Verdict = VerdictUpgrade
	}
}
