package calc

import (
	"math"
)

// Missing says which item still needs which kind of order.
type Missing struct {
	ID   string `json:"id"`
	Need string `json:"need"` // NeedOffer or NeedRequest
}

// Limits are the highest prices you can pay for an input you BUY (everything
// else held fixed) and still come out ahead. Max = break-even (gain 0); Target =
// gain of at least Settings.TargetMargin percent of the baseline. A value <= 0
// means no positive price works.
type Limits struct {
	PrevMax    int64 `json:"prevMax"`
	PrevTarget int64 `json:"prevTarget"`
	RawMax     int64 `json:"rawMax"` // buy mode only
	RawTarget  int64 `json:"rawTarget"`
	// NextRawMax / NextRawTarget (upgrade plan only, when the next-tier raw is
	// bought): the highest price per unit of that raw at which the upgrade still
	// beats selling the raw AND selling the refined (Target also keeps the margin
	// over selling the raw). <= 0 means no positive price works.
	NextRawMax    int64 `json:"nextRawMax"`
	NextRawTarget int64 `json:"nextRawTarget"`
}

// Row is the result for one tier of one family.
type Row struct {
	Tier    int    `json:"tier"`
	Enchant int    `json:"enchant"`
	RawID   string `json:"rawId"`
	RefID   string `json:"refId"`
	PrevID  string `json:"prevId"`
	Recipe  Recipe `json:"recipe"`

	Missing []Missing `json:"missing"`

	RawSell  *Quote  `json:"rawSell"`  // where/at what the raw sells best (gather mode)
	RawBuy   *Quote  `json:"rawBuy"`   // cheapest place to buy the raw (buy mode)
	RefSell  *Quote  `json:"refSell"`  // where/at what the refined sells best
	PrevBuy  *Quote  `json:"prevBuy"`  // cheapest place to buy the previous refined
	RRR      float64 `json:"rrr"`      // return rate used
	Fee      int64   `json:"fee"`      // station fee per craft
	Revenue  int64   `json:"revenue"`  // net silver per refined item sold
	Cost     int64   `json:"cost"`     // expected input cost per craft incl. fee
	PerCraft int64   `json:"perCraft"` // profit per craft (refine vs. raw baseline)

	Qty          int     `json:"qty"`
	Crafts       float64 `json:"crafts"`       // crafts possible with qty raw (returns reused)
	SellRawTotal int64   `json:"sellRawTotal"` // gather mode: value of selling qty raw
	RefineTotal  int64   `json:"refineTotal"`  // value of refining qty raw and selling
	Baseline     int64   `json:"baseline"`     // raw value (gather) or raw purchase cost (buy)
	Gain         int64   `json:"gain"`         // refineTotal - baseline
	GainPerRaw   int64   `json:"gainPerRaw"`
	MarginPct    float64 `json:"marginPct"` // gain / baseline
	Verdict      string  `json:"verdict"`
	// Every city's cheapest offer (cheapest first) for the items you BUY, and the
	// cities with no usable offer yet - so a cheaper place is never overlooked.
	RawBuyList  []Quote  `json:"rawBuyList"` // buy mode only
	RawNoData   []string `json:"rawNoData"`
	PrevBuyList []Quote  `json:"prevBuyList"`
	PrevNoData  []string `json:"prevNoData"`

	// Estimated: some price behind this row is (partly) a history estimate, so the
	// profit numbers are approximate. UpEstimated: same for the upgrade plan.
	Estimated   bool `json:"estimated"`
	UpEstimated bool `json:"upEstimated"`

	BestGain int64 `json:"bestGain"` // gain of the plan the verdict picked (0 for raw / loss)

	Limits   Limits  `json:"limits"`   // buy-price limits for "refine and sell"
	UpLimits Limits  `json:"upLimits"` // buy-price limits for "refine and upgrade"
	Margin   float64 `json:"margin"`   // target margin (percent) the Target limits use

	// Option 3: refine T(n), then use it as the "previous refined" of T(n+1).
	UpAvail      bool      `json:"upAvail"` // a next tier exists for this row
	UpTier       int       `json:"upTier"`
	UpRawID      string    `json:"upRawId"`
	UpRefID      string    `json:"upRefId"`
	UpRecipe     Recipe    `json:"upRecipe"`
	UpMissing    []Missing `json:"upMissing"`
	UpOK         bool      `json:"upOk"`         // prices for the upgrade are complete
	UpRawQuote   *Quote    `json:"upRawQuote"`   // next-tier raw: sells best (gather) / cheapest buy (buy)
	UpRefSell    *Quote    `json:"upRefSell"`    // where/at what the next-tier refined sells best
	UpFee        int64     `json:"upFee"`        // station fee per T(n+1) craft
	UpRevenue    int64     `json:"upRevenue"`    // net silver per T(n+1) refined sold
	UpCrafts     float64   `json:"upCrafts"`     // T(n+1) crafts made from the T(n) refined
	UpRawNeed    float64   `json:"upRawNeed"`    // T(n+1) raw consumed by those crafts
	UpPerRefined int64     `json:"upPerRefined"` // worth of ONE refined T(n) used as ingredient (compare with Revenue)
	UpTotal      int64     `json:"upTotal"`      // net value of the whole chain for qty raw (all inputs but the T(n) raw)
	UpGain       int64     `json:"upGain"`       // UpTotal - Baseline
	UpVsRefine   int64     `json:"upVsRefine"`   // UpTotal - RefineTotal: extra over selling the refined
	UpMarginPct  float64   `json:"upMarginPct"`  // UpGain / Baseline
}

// FamilyResult holds the rows of one family.
type FamilyResult struct {
	Family
	RRR  float64 `json:"rrr"`
	Rows []Row   `json:"rows"`
	Note string  `json:"note,omitempty"`
}

// estimated reports whether any of the quotes is (partly) a history estimate.
func estimated(qs ...*Quote) bool {
	for _, q := range qs {
		if q != nil && (q.Est > 0 || q.Avg) {
			return true
		}
	}
	return false
}

func round(x float64) int64 { return int64(math.Round(x)) }

func computeRow(f Family, tier int, set Settings, price PriceFn) Row {
	rec := recipes[tier]
	ench := set.Enchant
	row := Row{
		Tier: tier, Enchant: ench, Recipe: rec, Qty: set.Qty, Missing: []Missing{}, UpMissing: []Missing{},
		RawBuyList: []Quote{}, PrevBuyList: []Quote{}, RawNoData: []string{}, PrevNoData: []string{},
		RawID:   ItemID(f.Raw, tier, ench),
		RefID:   ItemID(f.Refined, tier, ench),
		PrevID:  PrevRefinedID(f, tier, ench),
		RRR:     set.RRR(set.BonusCity),
		Verdict: VerdictNoPrice,
	}
	rawPrices := price(row.RawID)
	refPrices := price(row.RefID)
	var prevPrices []CityPrice
	if row.PrevID != "" {
		prevPrices = price(row.PrevID)
	}
	// How many units of each item the plan moves; the book is walked for exactly that.
	keep := 1 - row.RRR
	qty := float64(set.Qty)
	crafts := qty / (float64(rec.Raw) * keep)
	rawUnits := units(qty)
	prevUnits := units(qty / float64(rec.Raw)) // crafts x keep: previous refined consumed
	refUnits := units(crafts)
	row.RawSell = sellQuote(rawPrices, set.SellInstant, rawUnits)
	row.RawBuy = buyQuote(rawPrices, rawUnits)
	row.RefSell = sellQuote(refPrices, set.SellInstant, refUnits)
	row.PrevBuy = buyQuote(prevPrices, prevUnits)
	row.PrevBuyList, row.PrevNoData = buyList(prevPrices, prevUnits), citiesWithoutOffer(prevPrices, set.AvoidRisky)
	if !set.Gather {
		row.RawBuyList, row.RawNoData = buyList(rawPrices, rawUnits), citiesWithoutOffer(rawPrices, set.AvoidRisky)
	}

	sellNeed := set.SellNeed()
	if set.Gather {
		if row.RawSell == nil {
			row.Missing = append(row.Missing, Missing{row.RawID, sellNeed})
		}
	} else if row.RawBuy == nil {
		row.Missing = append(row.Missing, Missing{row.RawID, NeedOffer})
	}
	if row.RefSell == nil {
		row.Missing = append(row.Missing, Missing{row.RefID, sellNeed})
	}
	if row.PrevID != "" && row.PrevBuy == nil {
		row.Missing = append(row.Missing, Missing{row.PrevID, NeedOffer})
	}
	if len(row.Missing) > 0 {
		return row
	}

	sellCost := set.SellCost()
	var cRaw float64 // value (gather) or cost (buy) of one raw item
	if set.Gather {
		cRaw = float64(row.RawSell.Price) * (1 - sellCost)
	} else {
		cRaw = float64(row.RawBuy.Price)
	}
	prevCost := 0.0
	if row.PrevBuy != nil {
		prevCost = float64(row.PrevBuy.Price)
	}
	fee := StationFee(tier, ench, set.StationRate)
	revenue := float64(row.RefSell.Price) * (1 - sellCost)
	cost := keep*(float64(rec.Raw)*cRaw+prevCost) + fee

	refineTotal := crafts * (revenue - keep*prevCost - fee)
	baseline := qty * cRaw

	row.Fee = round(fee)
	row.Revenue = round(revenue)
	row.Cost = round(cost)
	row.PerCraft = round(revenue - cost)
	row.Crafts = math.Round(crafts*10) / 10
	if set.Gather {
		row.SellRawTotal = round(baseline)
	}
	row.RefineTotal = round(refineTotal)
	row.Baseline = round(baseline)
	gain := refineTotal - baseline
	row.Gain = round(gain)
	if set.Qty > 0 {
		row.GainPerRaw = round(gain / qty)
	}
	if baseline > 0 {
		row.MarginPct = math.Round(gain/baseline*1000) / 10
	}
	switch {
	case gain > 0:
		row.Verdict = VerdictRefine
	case set.Gather:
		row.Verdict = VerdictRaw
	default:
		row.Verdict = VerdictLoss
	}
	m := set.TargetMargin / 100
	rawN := float64(rec.Raw)
	row.Margin = set.TargetMargin
	if row.PrevID != "" {
		row.Limits.PrevMax = round((revenue-fee)/keep - rawN*cRaw)
		row.Limits.PrevTarget = round((revenue-fee)/keep - (1+m)*rawN*cRaw)
	}
	if !set.Gather {
		row.Limits.RawMax = round((revenue - fee - keep*prevCost) / (rawN * keep))
		row.Limits.RawTarget = round((revenue - fee - keep*prevCost) / ((1 + m) * rawN * keep))
	}
	main := row.RawBuy
	if set.Gather {
		main = row.RawSell
	}
	row.Estimated = estimated(main, row.RefSell, row.PrevBuy)
	computeUpgrade(&row, f, set, price, stepOne{
		keep: keep, prevCost: prevCost, fee: fee, crafts: crafts, baseline: baseline, refineTotal: refineTotal,
		qty: qty, margin: m,
	})
	switch row.Verdict {
	case VerdictRefine:
		row.BestGain = row.Gain
	case VerdictUpgrade:
		row.BestGain = row.UpGain
	}
	return row
}
