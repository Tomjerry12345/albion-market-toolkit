package calc

import "testing"

// oxPrices: T4 ox. In Bridgewatch it sells for 20000 (lowest sell order) and
// buyers pay 18000; in Lymhurst a replacement costs 21000.
func oxPrices(id string) []CityPrice {
	if id != "T4_MOUNT_OX" {
		return nil
	}
	return []CityPrice{
		{City: "Bridgewatch", Offer: 20000, OfferN: 3, OfferSeenAt: 1000, Request: 18000, RequestN: 2, RequestSeenAt: 1000},
		{City: "Lymhurst", Offer: 21000, OfferN: 4, OfferSeenAt: 1000},
	}
}

func mountSet(instant bool) Settings {
	s := DefaultSettings() // premium: 4% tax
	s.SellInstant = instant
	return s
}

func TestPlannerEstimate(t *testing.T) {
	// 15.8 kg x 150 = 2370 per route distance.
	if got := PlannerEstimate(15.8, 1, 1, 1, 1); got != 2370 {
		t.Fatalf("distance 1: %d", got)
	}
	if got := PlannerEstimate(15.8, 1, 1, 1, 2); got != 4740 {
		t.Fatalf("distance 2: %d", got)
	}
	// the stack is rounded up to whole silver BEFORE the distance multiplies it
	if got := PlannerEstimate(15.85, 1, 1, 1, 2); got != 2378*2 { // 2377.5 -> 2378
		t.Fatalf("rounding: %d", got)
	}
	// anything other than 1 is distance 2; the server multiplier scales the stack
	if got := PlannerEstimate(10, 2, 1, 0.5, 7); got != 3000 { // stack 10*2*150*0.5 = 1500, distance 2
		t.Fatalf("multiplier: %d", got)
	}
}

func TestMountPlannerWinsWhenCheaper(t *testing.T) {
	// Sell order (+2.5% setup, +4% tax = 6.5%): 20000 -> 18700 net. Replacement 21000.
	// Swapping costs 2300; a planner quote of 1000 clearly wins.
	in := MountInput{Tier: 4, At: "Bridgewatch", Next: "Lymhurst", TPCost: 1000}
	r, err := Mount(mountSet(false), in, oxPrices)
	if err != nil {
		t.Fatal(err)
	}
	if !r.SellOK || r.SellNetTotal != 18700 || r.RebuyTotal != 21000 || r.SellCost != 2300 {
		t.Fatalf("sell side: %+v", r)
	}
	if r.Choice != MountPlanner || r.PlannerCost != 1000 || r.PlannerEstimated || r.Saving != 1300 {
		t.Fatalf("verdict: choice %q planner %d saving %d", r.Choice, r.PlannerCost, r.Saving)
	}
	// break-even: the sale needs a list price of (21000-1000)/0.935 to win; the
	// replacement may cost at most 18700+1000.
	if r.SellMinPrice != 21391 || r.RebuyMaxPrice != 19700 {
		t.Fatalf("break-even sell %d rebuy %d", r.SellMinPrice, r.RebuyMaxPrice)
	}
}

func TestMountSellWinsWhenPlannerDear(t *testing.T) {
	// Instant sale: 18000 x 0.96 = 17280; replacement 21000 -> swap costs 3720.
	// Estimated planner at distance 2 = 4740 -> selling is cheaper.
	in := MountInput{Tier: 4, At: "Bridgewatch", Next: "Lymhurst", Distance: 2}
	r, _ := Mount(mountSet(true), in, oxPrices)
	if r.SellCost != 3720 || r.PlannerCost != 4740 || !r.PlannerEstimated {
		t.Fatalf("costs %+v", r)
	}
	if r.Choice != MountSell || r.Saving != 1020 {
		t.Fatalf("choice %q saving %d", r.Choice, r.Saving)
	}
}

func TestMountQuantityScales(t *testing.T) {
	in := MountInput{Tier: 4, At: "Bridgewatch", Next: "Lymhurst", Qty: 2, TPCost: 2000}
	r, _ := Mount(mountSet(false), in, oxPrices)
	if r.SellNetTotal != 37400 || r.RebuyTotal != 42000 || r.SellCost != 4600 {
		t.Fatalf("2 oxen: %+v", r)
	}
	if r.Choice != MountPlanner {
		t.Fatalf("choice %q", r.Choice)
	}
}

func TestMountKeepWhenAlreadyThere(t *testing.T) {
	in := MountInput{Tier: 4, At: "Lymhurst", Next: "Lymhurst"}
	r, _ := Mount(mountSet(false), in, oxPrices)
	if r.Choice != MountKeep || !r.Complete {
		t.Fatalf("%+v", r)
	}
}

func TestMountCaerleonHasNoPlanner(t *testing.T) {
	prices := func(id string) []CityPrice {
		return append(oxPrices(id), CityPrice{City: "Caerleon", Offer: 19000, OfferN: 2, Request: 17000, RequestN: 2})
	}
	in := MountInput{Tier: 4, At: "Caerleon", Next: "Lymhurst"}
	r, _ := Mount(mountSet(false), in, prices)
	if r.PlannerOK || r.Choice != MountSell {
		t.Fatalf("caerleon: planner %v choice %q", r.PlannerOK, r.Choice)
	}
	// riding back with a price on time can win, and is only offered when time is priced
	in.RideMinutes, in.SilverPerMin = 5, 100
	r, _ = Mount(mountSet(false), in, prices)
	if !r.RideOn || r.RideCost != 500 || r.Choice != MountRide {
		t.Fatalf("ride: %+v", r)
	}
}

func TestMountMissingPrices(t *testing.T) {
	none := func(string) []CityPrice { return nil }
	in := MountInput{Tier: 5, At: "Martlock", Next: "Thetford"}
	r, _ := Mount(mountSet(false), in, none)
	if r.SellOK || r.Complete || len(r.Missing) != 2 {
		t.Fatalf("missing: %+v", r)
	}
	// the planner is still priced and is the only option that can be named
	if r.Choice != MountPlanner || r.PlannerCost == 0 {
		t.Fatalf("choice %q cost %d", r.Choice, r.PlannerCost)
	}
	if r.Missing[0].Need != NeedOffer || r.Missing[1].Need != NeedOffer {
		t.Fatalf("needs %+v", r.Missing)
	}
	// instant sale needs a buy order in the city the ox is sold in
	r, _ = Mount(mountSet(true), in, none)
	if r.Missing[0].Need != NeedRequest {
		t.Fatalf("instant need %+v", r.Missing)
	}
}

func TestMountSellAlwaysWins(t *testing.T) {
	// replacement (21000) cheaper than the planner quote: selling cannot lose
	in := MountInput{Tier: 4, At: "Bridgewatch", Next: "Lymhurst", TPCost: 30000}
	r, _ := Mount(mountSet(false), in, oxPrices)
	if r.Choice != MountSell {
		t.Fatalf("choice %q", r.Choice)
	}
	if !r.SellAlwaysWins || r.SellMinPrice != 0 {
		t.Fatalf("replacement 21000 < planner 30000: always wins, got %+v", r)
	}
}

func TestMountValidation(t *testing.T) {
	if _, err := Mount(mountSet(false), MountInput{Tier: 2, At: "Lymhurst", Next: "Thetford"}, oxPrices); err == nil {
		t.Fatal("tier 2 must be rejected")
	}
	if _, err := Mount(mountSet(false), MountInput{Tier: 4, At: "Nowhere", Next: "Thetford"}, oxPrices); err == nil {
		t.Fatal("unknown city must be rejected")
	}
}
