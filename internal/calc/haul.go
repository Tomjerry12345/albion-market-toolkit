package calc

import (
	"math"
	"sort"
)

// Hauling: how many trips with your mount it takes to carry what the plan still
// has to buy (and the refined items it produces), and the largest target that
// fits in a number of trips.
//
// Raw resources and the refined resource of the same tier weigh the same, and
// enchantment does not change the weight. T3-T8 are the in-game values; T2 is
// extrapolated from the same ~1.5x step per tier. Change the table here if the
// game changes them.
var unitKg = map[int]float64{2: 0.23, 3: 0.34, 4: 0.51, 5: 0.76, 6: 1.14, 7: 1.71, 8: 2.56}

// UnitKg is the weight of one raw or refined resource of the tier (0 if unknown).
func UnitKg(tier int) float64 { return unitKg[tier] }

// Haul is the carrying picture of a plan. It only exists when a mount capacity
// was given. Stock you already hold is assumed to be with you already, so only
// what is still to be bought counts toward the trips to fetch it.
type Haul struct {
	MountKg    float64 `json:"mountKg"`    // capacity of one trip
	Trips      int     `json:"trips"`      // trips you plan to make
	RawKg      float64 `json:"rawKg"`      // weight of one raw
	PrevKg     float64 `json:"prevKg"`     // weight of one lower refined (0 at T2)
	RefKg      float64 `json:"refKg"`      // weight of one refined product
	BuyKg      float64 `json:"buyKg"`      // weight of everything still to buy
	BuyTrips   int     `json:"buyTrips"`   // trips needed to carry it
	Fits       bool    `json:"fits"`       // BuyTrips <= Trips
	MaxTarget  int     `json:"maxTarget"`  // largest target whose purchases fit in Trips trips (0: not even 1)
	MaxCapped  bool    `json:"maxCapped"`  // MaxTarget hit the upper limit of the search
	MaxRawBuy  int     `json:"maxRawBuy"`  // raw units to buy for a full load (target = MaxTarget)
	MaxPrevBuy int     `json:"maxPrevBuy"` // lower-refined units to buy for a full load
	// Suggest is a target worth offering (0: none). It ignores stock while the
	// plan fits, so filling in stock never brings up a new suggestion.
	Suggest    int     `json:"suggest"`
	SugRaw     int     `json:"sugRaw"`       // raw units to buy at Suggest
	SugPrev    int     `json:"sugPrev"`      // lower-refined units to buy at Suggest
	ProductKg  float64 `json:"productKg"`    // weight of the whole target once refined
	ProductTrp int     `json:"productTrips"` // trips to carry the refined items to market
}

const maxPlanTarget = 10_000_000

func tripsFor(kg, cap float64) int {
	if kg <= 0 || cap <= 0 {
		return 0
	}
	return int(math.Ceil(kg/cap - 1e-9))
}

// planHaul works out the hauling picture. need* are the net units the plan
// consumes for a given target, so the maximum target can be searched for.
func planHaul(in PlanInput, rec Recipe, keep float64, res PlanResult) *Haul {
	if in.MountKg <= 0 {
		return nil
	}
	trips := in.Trips
	if trips < 1 {
		trips = 1
	}
	h := &Haul{MountKg: in.MountKg, Trips: trips,
		RawKg: UnitKg(in.Tier), RefKg: UnitKg(in.Tier)}
	if res.PrevID != "" {
		h.PrevKg = UnitKg(in.Tier - 1)
	}
	h.BuyKg = float64(res.Raw.Remaining)*h.RawKg + float64(res.Prev.Remaining)*h.PrevKg
	h.BuyTrips = tripsFor(h.BuyKg, in.MountKg)
	h.Fits = h.BuyTrips <= trips
	h.ProductKg = float64(in.Target) * h.RefKg
	h.ProductTrp = tripsFor(h.ProductKg, in.MountKg)

	// Units still to buy for a target of t refined items.
	need := func(t int) (raw, prev int) {
		t = max(t-in.Bought, 0) // bought items need no materials
		raw = units(float64(t)*keep*float64(rec.Raw)) - in.RawOwned
		if raw < 0 {
			raw = 0
		}
		if rec.Prev > 0 {
			prev = units(float64(t)*keep*float64(rec.Prev)) - in.PrevOwned
			if prev < 0 {
				prev = 0
			}
		}
		return raw, prev
	}
	buyKg := func(t int) float64 {
		raw, prev := need(t)
		return float64(raw)*h.RawKg + float64(prev)*h.PrevKg
	}
	limit := in.MountKg*float64(trips) + 1e-9
	// largest target that would fit if there were no stock at all
	base := sort.Search(maxPlanTarget, func(i int) bool {
		t := float64(max(i+1-in.Bought, 0)) * keep
		kg := float64(units(t*float64(rec.Raw))) * h.RawKg
		if rec.Prev > 0 {
			kg += float64(units(t*float64(rec.Prev))) * h.PrevKg
		}
		return kg > limit
	})
	suggest := func() {
		switch {
		case h.Fits && in.Target < base:
			h.Suggest = base
		case !h.Fits && h.MaxTarget >= 1:
			h.Suggest = h.MaxTarget
		}
		if h.Suggest > 0 {
			h.SugRaw, h.SugPrev = need(h.Suggest)
		}
	}
	lo, hi := 0, maxPlanTarget // largest t in [lo,hi] with buyKg(t) <= limit; buyKg never falls as t grows
	if buyKg(hi) <= limit {
		h.MaxTarget, h.MaxCapped = hi, true
		suggest()
		return h
	}
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if buyKg(mid) <= limit {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	h.MaxTarget = lo
	h.MaxRawBuy, h.MaxPrevBuy = need(lo)
	suggest()
	return h
}
