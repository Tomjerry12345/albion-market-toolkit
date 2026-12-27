package calc

import (
	"errors"
	"math"
)

// Shopping plan: you decided to make Target refined items and you collect the
// inputs over several days. Plan says, for the prices of RIGHT NOW, what is still
// missing, the highest price worth paying for it, and whether finishing the plan
// still beats giving up and selling what you already hold.
//
// The inputs you hold are valued at what they would fetch if sold now (net of
// tax) - the money you paid for them is sunk and must not decide whether the next
// purchase is worth it. If you tell Plan what they cost you, it also reports the
// profit measured against that cost, so both views are visible.

// PlanInput describes the plan and the stock already collected.
type PlanInput struct {
	Family     string  // family id: wood, ore, fiber, hide, rock
	Tier       int     // 2..8
	Target     int     // refined items you want to make
	RawOwned   int     // raw items in stock
	PrevOwned  int     // refined items of the tier below in stock
	RawCost    float64 // average silver paid per owned raw (0 = unknown)
	PrevCost   float64 // average silver paid per owned lower refined (0 = unknown)
	Bought     int     // refined items of the target already bought ready made
	BoughtCost float64 // average silver paid per bought item (0 = use the current price)
	MountKg    float64 // carrying capacity of the mount for one trip (0 = do not work out trips)
	Trips      int     // trips you are willing to make to fetch what is missing (default 1)
}

// Plan verdicts.
const (
	PlanGo   = "go"   // finishing beats selling the stock by at least the target margin
	PlanThin = "thin" // finishing still wins, but by less than the target margin
	PlanStop = "stop" // selling the stock now is at least as good as finishing
	PlanNone = "none" // a price needed for the decision is missing
)

// Per-item buy status.
const (
	ItemDone    = "done"    // nothing left to buy
	ItemSafe    = "safe"    // cheapest price is at or below the target price
	ItemThin    = "thin"    // above the target price, still below break-even
	ItemOver    = "over"    // above break-even: buying it makes the plan lose
	ItemShort   = "short"   // the market cannot supply the whole amount (price itself is fine)
	ItemNoLimit = "nolimit" // no positive price works for this item
	ItemNoPrice = "noprice" // no sell offer known yet
)

// PlanItem is one input (the raw, or the refined of the tier below).
type PlanItem struct {
	ID        string   `json:"id"`
	Need      int      `json:"need"`      // consumed in total, after the return rate (rounded up)
	Gross     int      `json:"gross"`     // needed on hand to craft every item with no returns reused
	Owned     int      `json:"owned"`     // in stock
	Used      int      `json:"used"`      // the part of the stock the plan uses
	Surplus   int      `json:"surplus"`   // stock beyond the need
	Remaining int      `json:"remaining"` // still to buy
	Buy       *Quote   `json:"buy"`       // cheapest city for the Remaining units (average price)
	Short     int      `json:"short"`     // Remaining units that not even the best city's orders cover (priced at its last order)
	BuyList   []Quote  `json:"buyList"`   // every city, cheapest first
	NoData    []string `json:"noData"`    // cities with no offer captured yet
	Cost      int64    `json:"cost"`      // Remaining x Buy.Price
	Exit      int64    `json:"exit"`      // what the Used stock fetches if sold now, net of tax
	ExitEst   bool     `json:"exitEst"`   // no sale price known: the price to buy it again was used
	Basis     int64    `json:"basis"`     // what the Used stock cost you (0 = unknown)
	Max       int64    `json:"max"`       // highest price per unit that still breaks even (<= 0: none)
	Target    int64    `json:"target"`    // highest price per unit that still meets the target margin
	Status    string   `json:"status"`
}

// PlanResult is the whole picture of one plan.
type PlanResult struct {
	Family     string    `json:"family"`
	FamilyName string    `json:"familyName"`
	Tier       int       `json:"tier"`
	Enchant    int       `json:"enchant"`
	Target     int       `json:"target"`
	RawID      string    `json:"rawId"`
	RefID      string    `json:"refId"`
	PrevID     string    `json:"prevId"`
	Recipe     Recipe    `json:"recipe"`
	RRR        float64   `json:"rrr"`
	Fee        int64     `json:"fee"`     // station fee per craft
	Revenue    int64     `json:"revenue"` // net silver per refined item sold
	RefSell    *Quote    `json:"refSell"` // where the refined sells
	Raw        PlanItem  `json:"raw"`
	Prev       PlanItem  `json:"prev"` // ID == "" at T2 (no lower refined)
	Missing    []Missing `json:"missing"`
	Estimated  bool      `json:"estimated"`

	Bought       int     `json:"bought"`       // part of the target bought ready made
	BoughtTotal  int64   `json:"boughtTotal"`  // silver paid for it
	RevenueTotal int64   `json:"revenueTotal"` // Target x Revenue
	FeeTotal     int64   `json:"feeTotal"`
	BuyTotal     int64   `json:"buyTotal"`  // what is left to buy
	StockExit    int64   `json:"stockExit"` // the used stock, valued if sold now
	Capital      int64   `json:"capital"`   // BuyTotal + StockExit
	Profit       int64   `json:"profit"`    // RevenueTotal - FeeTotal - Capital: gain from finishing instead of selling the stock
	MarginPct    float64 `json:"marginPct"` // Profit / Capital
	TargetMargin float64 `json:"targetMargin"`
	Complete     bool    `json:"complete"` // nothing left to buy

	// Against what the stock actually cost (only when every used item has a cost).
	BasisKnown  bool  `json:"basisKnown"`
	BasisTotal  int64 `json:"basisTotal"`
	ProfitBasis int64 `json:"profitBasis"` // RevenueTotal - FeeTotal - BuyTotal - BasisTotal

	// Room for prices to move before Profit turns to zero, in percent.
	SafetyRef float64 `json:"safetyRef"` // the refined may fall by this much
	SafetyBuy float64 `json:"safetyBuy"` // what is left to buy may cost this much more (0 when nothing to buy)

	Verdict string `json:"verdict"`

	Haul *Haul `json:"haul,omitempty"` // trips with the mount; only when a capacity was given
}

// Plan evaluates one plan against the current prices. Only the settings that
// describe the refining (return rate, station fee, tax, sell mode, enchant,
// Caerleon, target margin) are used; Gather and Qty do not apply.
func Plan(set Settings, in PlanInput, price PriceFn) (PlanResult, error) {
	var f Family
	found := false
	for _, x := range Families {
		if x.ID == in.Family {
			f, found = x, true
		}
	}
	if !found {
		return PlanResult{}, errors.New("unknown family")
	}
	rec, ok := RecipeFor(in.Tier)
	if !ok {
		return PlanResult{}, errors.New("tier must be 2..8")
	}
	ench := set.Enchant
	if ench > 0 && (!f.Enchantable || in.Tier < 4) {
		return PlanResult{}, errors.New("this tier has no enchanted version")
	}
	if in.Target < 1 {
		return PlanResult{}, errors.New("target must be at least 1")
	}
	if set.AvoidRisky {
		inner := price
		price = func(id string) []CityPrice {
			all := inner(id)
			kept := make([]CityPrice, 0, len(all))
			for _, p := range all {
				if p.City != RiskyCity {
					kept = append(kept, p)
				}
			}
			return kept
		}
	}

	res := PlanResult{
		Family: f.ID, FamilyName: f.Name, Tier: in.Tier, Enchant: ench, Target: in.Target,
		RawID: ItemID(f.Raw, in.Tier, ench), RefID: ItemID(f.Refined, in.Tier, ench),
		PrevID: PrevRefinedID(f, in.Tier, ench), Recipe: rec, RRR: set.RRR(set.BonusCity),
		Missing: []Missing{}, TargetMargin: set.TargetMargin,
	}
	keep := 1 - res.RRR
	target := float64(in.Target)
	bought := min(max(in.Bought, 0), in.Target)
	res.Bought = bought
	craft := in.Target - bought // what is still to be refined
	toMake := float64(craft)

	rawPrices, refPrices := price(res.RawID), price(res.RefID)
	var prevPrices []CityPrice
	if res.PrevID != "" {
		prevPrices = price(res.PrevID)
	}

	res.Raw = planItem(res.RawID, units(toMake*keep*float64(rec.Raw)), craft*rec.Raw, in.RawOwned, in.RawCost, rawPrices, set)
	if res.PrevID != "" {
		res.Prev = planItem(res.PrevID, units(toMake*keep*float64(rec.Prev)), craft*rec.Prev, in.PrevOwned, in.PrevCost, prevPrices, set)
	} else {
		res.Prev = PlanItem{BuyList: []Quote{}, NoData: []string{}}
	}

	res.Haul = planHaul(in, rec, keep, res)

	// What the refined sells for.
	res.RefSell = sellQuote(refPrices, set.SellInstant, in.Target)
	fee := StationFee(in.Tier, ench, set.StationRate)
	res.Fee = round(fee)
	if res.RefSell == nil {
		res.Missing = append(res.Missing, Missing{res.RefID, set.SellNeed()})
	} else {
		res.Revenue = round(float64(res.RefSell.Price) * (1 - set.SellCost()))
	}
	for _, it := range []PlanItem{res.Raw, res.Prev} {
		if it.ID == "" {
			continue
		}
		if it.Remaining > 0 && it.Buy == nil {
			res.Missing = append(res.Missing, Missing{it.ID, NeedOffer})
		}
		if it.Used > 0 && it.Exit == 0 {
			// stock that can be priced neither as a sale nor as a purchase
			res.Missing = append(res.Missing, Missing{it.ID, set.SellNeed()})
		}
	}
	res.Estimated = estimated(res.RefSell, res.Raw.Buy, res.Prev.Buy)
	res.Complete = res.Raw.Remaining == 0 && res.Prev.Remaining == 0
	res.BuyTotal = res.Raw.Cost + res.Prev.Cost
	res.StockExit = res.Raw.Exit + res.Prev.Exit
	if bought > 0 {
		if in.BoughtCost > 0 {
			res.BoughtTotal = round(in.BoughtCost * float64(bought))
		} else if q := buyQuote(refPrices, bought); q != nil {
			res.BoughtTotal = q.Price * int64(bought)
			res.Estimated = true
		} else {
			res.Missing = append(res.Missing, Missing{res.RefID, NeedOffer})
		}
	}
	res.Capital = res.BuyTotal + res.StockExit + res.BoughtTotal

	if len(res.Missing) > 0 {
		res.Verdict = PlanNone
		res.Raw.Status, res.Prev.Status = itemStatus(res.Raw, false), itemStatus(res.Prev, false)
		return res, nil
	}

	res.RevenueTotal = round(float64(res.Revenue) * target)
	res.FeeTotal = round(fee * toMake)
	net := res.RevenueTotal - res.FeeTotal
	res.Profit = net - res.Capital
	if res.Capital > 0 {
		res.MarginPct = math.Round(float64(res.Profit)/float64(res.Capital)*1000) / 10
	}
	if res.RevenueTotal > 0 && res.Profit > 0 {
		res.SafetyRef = math.Round(float64(res.Profit)/float64(res.RevenueTotal)*1000) / 10
	}
	if res.BuyTotal > 0 && res.Profit > 0 {
		res.SafetyBuy = math.Round(float64(res.Profit)/float64(res.BuyTotal)*1000) / 10
	}

	// Profit against what the used stock cost.
	usedStock := res.Raw.Used + res.Prev.Used
	if (res.Raw.Used == 0 || res.Raw.Basis > 0) && (res.Prev.Used == 0 || res.Prev.Basis > 0) && usedStock > 0 {
		res.BasisKnown = true
		res.BasisTotal = res.Raw.Basis + res.Prev.Basis
		res.ProfitBasis = net - res.BuyTotal - res.BasisTotal - res.BoughtTotal
	}

	m := set.TargetMargin / 100
	switch {
	case res.Profit <= 0:
		res.Verdict = PlanStop
	case res.Capital > 0 && float64(res.Profit) >= m*float64(res.Capital):
		res.Verdict = PlanGo
	default:
		res.Verdict = PlanThin
	}

	// Highest price per unit for each item still to buy, the other held fixed:
	// Profit(p) = net - (rem x p + other buy cost + stock exit).
	limit := func(it *PlanItem, otherBuy int64) {
		if it.Remaining == 0 {
			return
		}
		rem := float64(it.Remaining)
		rest := float64(otherBuy + res.StockExit + res.BoughtTotal)
		it.Max = int64(math.Floor((float64(net) - rest) / rem))
		it.Target = int64(math.Floor((float64(net)/(1+m) - rest) / rem))
	}
	limit(&res.Raw, res.Prev.Cost)
	if res.Prev.ID != "" {
		limit(&res.Prev, res.Raw.Cost)
	}
	res.Raw.Status, res.Prev.Status = itemStatus(res.Raw, true), itemStatus(res.Prev, true)
	return res, nil
}

// planItem works out one input: how much is needed, what is left to buy and at
// what price, and what the part of the stock the plan uses is worth.
func planItem(id string, need, gross, owned int, basis float64, ps []CityPrice, set Settings) PlanItem {
	it := PlanItem{ID: id, Need: need, Gross: gross, Owned: owned, BuyList: []Quote{}, NoData: []string{}}
	it.Used = owned
	if it.Used > need {
		it.Used = need
		it.Surplus = owned - need
	}
	it.Remaining = need - it.Used
	if it.Remaining > 0 {
		it.BuyList = buyList(ps, it.Remaining)
		it.Buy = buyQuote(ps, it.Remaining)
		it.NoData = citiesWithoutOffer(ps, set.AvoidRisky)
		if it.Buy != nil {
			it.Cost = it.Buy.Price * int64(it.Remaining)
			it.Short = it.Buy.Short
		}
	}
	if it.Used > 0 {
		if q := sellQuote(ps, set.SellInstant, it.Used); q != nil {
			it.Exit = round(float64(q.Price) * (1 - set.SellCost()) * float64(it.Used))
		} else if q := buyQuote(ps, it.Used); q != nil {
			// nobody has captured a sale price: what it would cost to buy again
			it.Exit, it.ExitEst = q.Price*int64(it.Used), true
		}
		if basis > 0 {
			it.Basis = round(basis * float64(it.Used))
		}
	}
	return it
}

// itemStatus classifies the cheapest price against the item's limits.
func itemStatus(it PlanItem, limits bool) string {
	switch {
	case it.ID == "" || it.Remaining == 0:
		return ItemDone
	case it.Buy == nil:
		return ItemNoPrice
	case !limits:
		return ""
	case it.Max <= 0:
		return ItemNoLimit
	case it.Buy.Price > it.Max:
		return ItemOver
	case it.Buy.Short > 0:
		// the price is fine, but there is not enough on the market to buy at it
		return ItemShort
	case it.Buy.Price <= it.Target:
		return ItemSafe
	}
	return ItemThin
}
