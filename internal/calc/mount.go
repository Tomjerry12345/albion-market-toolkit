package calc

import (
	"fmt"
	"math"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
)

// Mount decision: after a delivery your Transport Ox stands in city At and you
// need an ox again in city Next (often the city you started from). Three ways:
//
//  1. Sell it where you are, buy a replacement in Next. The sale pays the usual
//     tax (+ setup fee for a sell order); the replacement is bought at the
//     cheapest sell orders of Next. Cost = replacement - what the sale nets.
//  2. Carry the ox with the Travel Planner. The planner charges
//     ceil(weight x amount x travel cost factor x 150 x server multiplier) x route
//     distance (1 between neighbouring royal cities, 2 for other royal pairs and
//     for every route that involves Brecilien). The planner does not serve
//     Caerleon. The game shows the real quote before you pay; TPCost lets you
//     type that quote and overrides the estimate.
//  3. Ride it back. No silver, but time (RideMinutes x SilverPerMin) and, on the
//     road, risk that is not priced here.
//
// The cheapest option wins. Only the ox is compared: whatever else the trip
// costs (your gear in the planner, for example) is the same in every option.

// TravelPlannerBase is the silver per kg per route distance the Travel Planner
// starts from, before the item's cost factor and the server multiplier.
const TravelPlannerBase = 150.0

// MountDefaultKg is the item weight of a Journeyman's (T3) Transport Ox as the
// game lists it. Other tiers weigh differently: read the weight on the item and
// pass it in.
const MountDefaultKg = 15.8

// Mount decision outcomes.
const (
	MountSell    = "sell"    // sell here, buy a replacement
	MountPlanner = "planner" // carry the ox with the Travel Planner
	MountRide    = "ride"    // ride it
	MountKeep    = "keep"    // the ox is already where it is needed
)

// MountInput describes one decision.
type MountInput struct {
	Tier         int     // 3..8
	At           string  // city where the ox is after the delivery
	Next         string  // city where an ox is needed next
	Qty          int     // number of oxen (default 1)
	OxKg         float64 // item weight of one ox, kg (default MountDefaultKg)
	Factor       float64 // Travel Planner cost factor of the item (default 1)
	ServerMult   float64 // Travel Planner server multiplier (default 1)
	Distance     int     // route distance: 1 or 2 (anything else = 2)
	TPCost       int64   // quote shown by the game for all Qty oxen; 0 = estimate
	RideMinutes  float64 // minutes to ride At -> Next; 0 = ignore this option
	SilverPerMin float64 // what a minute of your time is worth
}

// MountResult is everything the screen shows.
type MountResult struct {
	ItemID string `json:"itemId"`
	Tier   int    `json:"tier"`
	At     string `json:"at"`
	Next   string `json:"next"`
	Qty    int    `json:"qty"`

	// Sell here / buy there.
	Sell         *Quote `json:"sell,omitempty"`      // the sale in At
	Rebuy        *Quote `json:"rebuy,omitempty"`     // the replacement in Next
	RebuyBest    *Quote `json:"rebuyBest,omitempty"` // cheapest replacement in any city
	SellNetTotal int64  `json:"sellNetTotal"`        // what the sale pays after tax and fee, all oxen
	RebuyTotal   int64  `json:"rebuyTotal"`
	SellCost     int64  `json:"sellCost"` // RebuyTotal - SellNetTotal; the net price of swapping the ox
	SellOK       bool   `json:"sellOk"`   // both prices exist

	// Travel Planner.
	PlannerOK        bool  `json:"plannerOk"`        // the planner serves both cities
	PlannerCost      int64 `json:"plannerCost"`      // all oxen
	PlannerEstimated bool  `json:"plannerEstimated"` // false: the quote typed by the user
	Distance         int   `json:"distance"`

	// Riding.
	RideOn   bool  `json:"rideOn"`
	RideCost int64 `json:"rideCost"`

	// Verdict.
	Choice   string `json:"choice"`   // MountSell | MountPlanner | MountRide | MountKeep | ""
	Saving   int64  `json:"saving"`   // cheaper than the runner-up by this much
	Complete bool   `json:"complete"` // every option that could win was priced

	// Break-even, per ox: the sale beats the planner when it lists at
	// SellMinPrice or more (replacement held fixed), or when the replacement
	// costs at most RebuyMaxPrice (sale held fixed). 0 = not computable.
	SellMinPrice   int64 `json:"sellMinPrice"`
	RebuyMaxPrice  int64 `json:"rebuyMaxPrice"`
	SellAlwaysWins bool  `json:"sellAlwaysWins"`

	Missing []Missing `json:"missing,omitempty"`
	Notes   []string  `json:"notes,omitempty"`
}

// MountItemID is the item id of the Transport Ox of a tier (T3..T8).
func MountItemID(tier int) string { return fmt.Sprintf("T%d_MOUNT_OX", tier) }

// plannerDistance is the route distance: 1 only when told so, otherwise 2.
func plannerDistance(d int) int {
	if d == 1 {
		return 1
	}
	return 2
}

// PlannerEstimate is the Travel Planner price of carrying qty items of kg each,
// following the game's rounding: the stack is rounded up to whole silver, then
// multiplied by the route distance.
func PlannerEstimate(kg float64, qty int, factor, serverMult float64, distance int) int64 {
	if qty < 1 {
		qty = 1
	}
	stack := math.Ceil(kg*float64(qty)*factor*TravelPlannerBase*serverMult - 1e-9)
	if stack < 0 {
		stack = 0
	}
	return int64(stack) * int64(plannerDistance(distance))
}

func validCity(c string) bool {
	for _, k := range locations.Cities {
		if k == c {
			return true
		}
	}
	return false
}

func onlyCity(ps []CityPrice, city string) []CityPrice {
	var out []CityPrice
	for _, p := range ps {
		if p.City == city {
			out = append(out, p)
		}
	}
	return out
}

// plannerServes: the Travel Planner moves things between the royal cities and
// Brecilien, not to or from Caerleon.
func plannerServes(city string) bool { return city != RiskyCity }

// Mount compares selling the ox here against carrying it with the Travel
// Planner (and riding it). Prices come from price; the sale and tax settings
// from set.
func Mount(set Settings, in MountInput, price PriceFn) (MountResult, error) {
	if in.Tier < 3 || in.Tier > 8 {
		return MountResult{}, fmt.Errorf("tier ox harus T3-T8")
	}
	if !validCity(in.At) || !validCity(in.Next) {
		return MountResult{}, fmt.Errorf("kota tidak dikenal")
	}
	if in.Qty < 1 {
		in.Qty = 1
	}
	if in.OxKg <= 0 {
		in.OxKg = MountDefaultKg
	}
	if in.Factor <= 0 {
		in.Factor = 1
	}
	if in.ServerMult <= 0 {
		in.ServerMult = 1
	}
	id := MountItemID(in.Tier)
	res := MountResult{ItemID: id, Tier: in.Tier, At: in.At, Next: in.Next, Qty: in.Qty,
		Distance: plannerDistance(in.Distance)}
	stay := in.At == in.Next

	ps := price(id)
	if set.AvoidRisky {
		var kept []CityPrice
		for _, p := range ps {
			if p.City != RiskyCity {
				kept = append(kept, p)
			}
		}
		ps = kept
	}

	// 1. Sell here, buy there.
	if !stay {
		res.Sell = sellQuote(onlyCity(ps, in.At), set.SellInstant, in.Qty)
		if q := buyList(onlyCity(ps, in.Next), in.Qty); len(q) > 0 {
			c := q[0]
			res.Rebuy = &c
		}
		res.RebuyBest = buyQuote(ps, in.Qty)
		if res.Sell == nil {
			res.Missing = append(res.Missing, Missing{ID: id, Need: set.SellNeed()})
		}
		if res.Rebuy == nil {
			res.Missing = append(res.Missing, Missing{ID: id, Need: NeedOffer})
		}
	}
	if res.Sell != nil && res.Rebuy != nil {
		res.SellOK = true
		keep := 1 - set.SellCost()
		res.SellNetTotal = round(float64(res.Sell.Price) * float64(in.Qty) * keep)
		res.RebuyTotal = round(float64(res.Rebuy.Price) * float64(in.Qty))
		res.SellCost = res.RebuyTotal - res.SellNetTotal
	}

	// 2. Travel Planner.
	res.PlannerOK = !stay && plannerServes(in.At) && plannerServes(in.Next)
	if res.PlannerOK {
		if in.TPCost > 0 {
			res.PlannerCost = in.TPCost
		} else {
			res.PlannerCost = PlannerEstimate(in.OxKg, in.Qty, in.Factor, in.ServerMult, in.Distance)
			res.PlannerEstimated = true
		}
	} else if !stay {
		res.Notes = append(res.Notes, "Travel Planner tidak melayani Caerleon: hanya antar kota kerajaan dan Brecilien.")
	}

	// 3. Ride.
	if !stay && in.RideMinutes > 0 {
		res.RideOn = true
		res.RideCost = round(in.RideMinutes * in.SilverPerMin * float64(in.Qty))
	}

	// Verdict.
	if stay {
		res.Choice, res.Complete = MountKeep, true
		res.Notes = append(res.Notes, "Ox sudah ada di kota yang Anda butuhkan: simpan saja. Menjualnya lalu membeli lagi di kota yang sama hanya membuang selisih harga dan pajak.")
		return res, nil
	}
	type opt struct {
		name string
		cost int64
	}
	var opts []opt
	if res.SellOK {
		opts = append(opts, opt{MountSell, res.SellCost})
	}
	if res.PlannerOK {
		opts = append(opts, opt{MountPlanner, res.PlannerCost})
	}
	if res.RideOn {
		opts = append(opts, opt{MountRide, res.RideCost})
	}
	for i, o := range opts {
		if i == 0 || o.cost < opts[0].cost {
			opts[0], opts[i] = o, opts[0]
		}
	}
	if len(opts) > 0 {
		res.Choice = opts[0].name
		best := opts[0].cost
		runner := int64(math.MaxInt64)
		for _, o := range opts[1:] {
			if o.cost < runner {
				runner = o.cost
			}
		}
		if runner != math.MaxInt64 {
			res.Saving = runner - best
		}
	}
	// A verdict is only complete when the sale could be priced: a missing order
	// may still flip it.
	res.Complete = res.SellOK
	if !res.SellOK {
		res.Notes = append(res.Notes, "Harga jual/beli ulang ox belum lengkap, jadi opsi jual belum bisa dibandingkan. Cari ox itu di Market (lihat \"Butuh order\").")
	}

	// Break-even against the planner, per ox.
	if res.PlannerOK && res.Rebuy != nil && res.Sell != nil {
		keep := 1 - set.SellCost()
		tpUnit := float64(res.PlannerCost) / float64(in.Qty)
		if d := float64(res.Rebuy.Price) - tpUnit; d <= 0 {
			res.SellAlwaysWins = true
		} else if keep > 0 {
			res.SellMinPrice = int64(math.Ceil(d/keep - 1e-9))
		}
		res.RebuyMaxPrice = int64(math.Floor(float64(res.Sell.Price)*keep + tpUnit + 1e-9))
	}
	if res.Rebuy != nil && res.Rebuy.Short > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("Order jual ox di %s yang terbaca hanya cukup untuk sebagian (%d unit kurang): biaya beli ulang bisa lebih tinggi.", in.Next, res.Rebuy.Short))
	}
	return res, nil
}
