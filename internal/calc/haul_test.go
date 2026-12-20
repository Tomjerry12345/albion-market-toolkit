package calc

import "testing"

func haulPrices(id string) []CityPrice {
	one := func(city string, p int64) []CityPrice {
		return []CityPrice{{City: city, Offer: p, OfferN: 500, OfferSeenAt: 1000}}
	}
	switch id {
	case "T5_FIBER":
		return one("Lymhurst", 700)
	case "T4_CLOTH":
		return one("Thetford", 1500)
	case "T5_CLOTH":
		return one("Bridgewatch", 4000)
	}
	return nil
}

func haulSettings() Settings {
	s := DefaultSettings()
	return s
}

func TestHaulNilWithoutMount(t *testing.T) {
	res, err := Plan(haulSettings(), PlanInput{Family: "fiber", Tier: 5, Target: 100}, haulPrices)
	if err != nil || res.Haul != nil {
		t.Fatalf("no capacity given, want no haul: %v %+v", err, res.Haul)
	}
}

func TestHaulTripsAndMaxTarget(t *testing.T) {
	set := haulSettings()
	in := PlanInput{Family: "fiber", Tier: 5, Target: 100, MountKg: 200, Trips: 1}
	res, err := Plan(set, in, haulPrices)
	if err != nil || res.Haul == nil {
		t.Fatalf("err %v haul %+v", err, res.Haul)
	}
	h := res.Haul
	want := float64(res.Raw.Remaining)*0.76 + float64(res.Prev.Remaining)*0.51
	if h.RawKg != 0.76 || h.PrevKg != 0.51 || h.RefKg != 0.76 {
		t.Fatalf("weights %+v", h)
	}
	if d := h.BuyKg - want; d > 1e-6 || d < -1e-6 {
		t.Fatalf("BuyKg %v want %v", h.BuyKg, want)
	}
	if h.BuyTrips != tripsFor(want, 200) || h.Fits != (h.BuyTrips <= 1) {
		t.Fatalf("trips %+v", h)
	}
	// MaxTarget is the exact boundary: it fits, one more does not.
	fit := in
	fit.Target = h.MaxTarget
	r1, _ := Plan(set, fit, haulPrices)
	if r1.Haul.BuyTrips > 1 {
		t.Fatalf("max target %d needs %d trips", h.MaxTarget, r1.Haul.BuyTrips)
	}
	over := in
	over.Target = h.MaxTarget + 1
	r2, _ := Plan(set, over, haulPrices)
	if r2.Haul.BuyTrips <= 1 {
		t.Fatalf("target %d should not fit in one trip", over.Target)
	}
	// more trips -> bigger target; refined product trips use the product weight
	in.Trips = 3
	r3, _ := Plan(set, in, haulPrices)
	if r3.Haul.MaxTarget <= h.MaxTarget {
		t.Fatalf("3 trips %d not above 1 trip %d", r3.Haul.MaxTarget, h.MaxTarget)
	}
	if h.ProductTrp != tripsFor(100*0.76, 200) {
		t.Fatalf("product trips %d", h.ProductTrp)
	}
}

func TestHaulStockCountsAsAlreadyCarried(t *testing.T) {
	set := haulSettings()
	in := PlanInput{Family: "fiber", Tier: 5, Target: 100, MountKg: 200, Trips: 1}
	base, _ := Plan(set, in, haulPrices)
	in.RawOwned, in.PrevOwned = 100000, 100000
	full, _ := Plan(set, in, haulPrices)
	if full.Haul.BuyKg != 0 || full.Haul.BuyTrips != 0 || !full.Haul.Fits {
		t.Fatalf("everything in stock: %+v", full.Haul)
	}
	if full.Haul.MaxTarget <= base.Haul.MaxTarget {
		t.Fatalf("stock must lift the ceiling: %+v", full.Haul)
	}
	in.RawOwned, in.PrevOwned = 100_000_000, 100_000_000
	huge, _ := Plan(set, in, haulPrices)
	if !huge.Haul.MaxCapped || huge.Haul.MaxTarget != maxPlanTarget {
		t.Fatalf("stock for everything: %+v", huge.Haul)
	}
}

func TestHaulT2HasNoLowerRefined(t *testing.T) {
	res, err := Plan(haulSettings(), PlanInput{Family: "fiber", Tier: 2, Target: 50, MountKg: 100}, func(string) []CityPrice { return nil })
	if err != nil || res.Haul == nil || res.Haul.PrevKg != 0 || res.Haul.Trips != 1 {
		t.Fatalf("%v %+v", err, res.Haul)
	}
}

func TestHaulTooHeavyForAnyTrip(t *testing.T) {
	in := PlanInput{Family: "fiber", Tier: 8, Target: 10, MountKg: 1, Trips: 1}
	res, _ := Plan(haulSettings(), in, func(string) []CityPrice { return nil })
	if res.Haul.MaxTarget != 0 || res.Haul.Fits {
		t.Fatalf("1 kg cannot carry T8 plan: %+v", res.Haul)
	}
}
