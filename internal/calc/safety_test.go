package calc

import (
	"math"
	"slices"
	"testing"
)

func TestSafePerDayCountsMissingDaysAsZero(t *testing.T) {
	// 5 of the 7 days traded: the sorted window is [0 0 1000 x5], p25 = 500
	var pts []DayPoint
	for d := int64(96); d <= 100; d++ {
		pts = append(pts, DayPoint{Day: d, Price: 10, Volume: 1000})
	}
	if safe, active := safePerDay(pts); safe != 500 || active != 5 {
		t.Fatalf("5 of 7 days: safe %d active %d, want 500 / 5", safe, active)
	}
	// every day traded
	pts = pts[:0]
	for d := int64(94); d <= 100; d++ {
		pts = append(pts, DayPoint{Day: d, Price: 10, Volume: 1000})
	}
	if safe, active := safePerDay(pts); safe != 1000 || active != 7 {
		t.Fatalf("7 of 7 days: safe %d active %d, want 1000 / 7", safe, active)
	}
	// a point older than the window is ignored
	pts = []DayPoint{{Day: 100, Price: 10, Volume: 100}, {Day: 90, Price: 10, Volume: 5000}}
	if safe, active := safePerDay(pts); safe != 0 || active != 1 {
		t.Fatalf("old point: safe %d active %d, want 0 / 1", safe, active)
	}
	if safe, active := safePerDay(nil); safe != 0 || active != 0 {
		t.Fatalf("empty: %d %d", safe, active)
	}
}

func TestSpread24(t *testing.T) {
	live := CityPrice{City: "A", Offer: 150, H: &CityPrice{Mean24: 200, Hi24: 230, Lo24: 200}}
	if got := spread24([]CityPrice{live}); math.Abs(got-15) > 1e-9 {
		t.Fatalf("live entry with history: %v, want 15", got)
	}
	histOnly := CityPrice{City: "B", Avg: true, Mean24: 100, Hi24: 130, Lo24: 90}
	if got := spread24([]CityPrice{histOnly}); math.Abs(got-40) > 1e-9 {
		t.Fatalf("history entry: %v, want 40", got)
	}
	flat := CityPrice{City: "C", Avg: true, Mean24: 100, Hi24: 100, Lo24: 100}
	if got := spread24([]CityPrice{flat}); got != -1 {
		t.Fatalf("a single point has no range: %v, want -1", got)
	}
	if got := spread24(nil); got != -1 {
		t.Fatalf("no data: %v, want -1", got)
	}
}

func TestRateSafety(t *testing.T) {
	now := int64(1_000_000)
	base := tripEval{hasVol: true, safeDay: 1000, active: 6, spread: 10, sellSeen: now - 3600}
	cases := []struct {
		name  string
		mod   func(*tripEval)
		units int
		want  string
		why   string // a code that must be listed ("" = none)
	}{
		{"all good", func(*tripEval) {}, 200, TripSafeOK, ""},
		{"share 40%", func(*tripEval) {}, 400, TripSafeWarn, "share"},
		{"share 70%", func(*tripEval) {}, 700, TripSafeRisky, "share"},
		{"4 days", func(e *tripEval) { e.active = 4 }, 200, TripSafeWarn, "days"},
		{"2 days", func(e *tripEval) { e.active = 2 }, 200, TripSafeRisky, "days"},
		{"spread 20%", func(e *tripEval) { e.spread = 20 }, 200, TripSafeWarn, "spread"},
		{"spread 40%", func(e *tripEval) { e.spread = 40 }, 200, TripSafeRisky, "spread"},
		{"spread unknown", func(e *tripEval) { e.spread = -1 }, 200, TripSafeOK, ""},
		{"data 7 h old", func(e *tripEval) { e.sellSeen = now - 7*3600 }, 200, TripSafeWarn, "age"},
		{"data 25 h old", func(e *tripEval) { e.sellSeen = now - 25*3600 }, 200, TripSafeRisky, "age"},
		{"no history", func(e *tripEval) { e.hasVol, e.safeDay, e.active = false, 0, 0 }, 200, TripSafeRisky, "volume"},
	}
	for _, c := range cases {
		ev := base
		c.mod(&ev)
		got, why, share := rateSafety(ev, c.units, now)
		if got != c.want {
			t.Errorf("%s: level %q, want %q (why %v, share %v)", c.name, got, c.want, why, share)
		}
		if c.why != "" && !slices.Contains(why, c.why) {
			t.Errorf("%s: why %v lacks %q", c.name, why, c.why)
		}
		if c.why == "" && len(why) != 0 {
			t.Errorf("%s: why %v, want none", c.name, why)
		}
	}
	if _, _, share := rateSafety(base, 250, now); share != 25 {
		t.Errorf("share %v, want 25", share)
	}
}

// VolShare caps what a sell city may take at VolShare % of its safe daily
// volume, and the line says how sure the sale is.
func TestTripVolShareLimitsUnitsAndRatesSafety(t *testing.T) {
	day := int64(30000)
	prices := map[string][]CityPrice{
		"T4_FIBER": {
			{City: "Lymhurst", Offer: 100, OfferN: 3},
			{City: "Martlock", Offer: 140, OfferN: 3},
		},
	}
	days := func(id string) map[string][]DayPoint {
		var pts []DayPoint
		for k := int64(1); k <= 7; k++ {
			pts = append(pts, DayPoint{Day: day - k, Price: 140, Volume: 1000})
		}
		return map[string][]DayPoint{"Martlock": pts}
	}
	run := func(share float64) TripLine {
		in := TripInput{CapacityKg: 1000, MinTier: 4, MaxTier: 4, From: "Lymhurst", To: "Martlock", VolShare: share}
		res, err := Trip(rawSet(), in, tripPrices(prices), days, day*86400)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range res.Rank {
			if l.Kind == TripRaw {
				return l
			}
		}
		t.Fatalf("no raw line: %+v", res.Rank)
		return TripLine{}
	}
	old := run(0) // old limit: the whole median daily volume
	if old.Units != 1000 || old.Limit != LimitSales {
		t.Fatalf("share 0: %+v", old)
	}
	if old.Safe != TripSafeRisky || !slices.Contains(old.SafeWhy, "share") || old.SharePct != 100 {
		t.Fatalf("share 0 should be risky by share: %+v", old)
	}
	safe := run(25)
	if safe.Units != 250 || safe.Limit != LimitSales || safe.SafeDay != 1000 || safe.ActiveDays != 7 {
		t.Fatalf("share 25: %+v", safe)
	}
	if safe.Safe != TripSafeOK || safe.SharePct != 25 || len(safe.SafeWhy) != 0 {
		t.Fatalf("share 25 should be safe: %+v", safe)
	}
}
