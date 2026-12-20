package web

import (
	"net/http/httptest"
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

func planPrices(id string) []calc.CityPrice {
	one := func(city string, p int64) []calc.CityPrice {
		return []calc.CityPrice{{City: city, Offer: p, OfferN: 5, OfferSeenAt: 1000}}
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

func TestBuildPlanReadsQuery(t *testing.T) {
	s := &Server{}
	q := "/api/plan?fam=fiber&tier=5&target=100&rawOwned=100&rawCost=800&rate=300&bonus=1&premium=1&instant=0&margin=10"
	got := s.buildPlan(httptest.NewRequest("GET", q, nil), planPrices)
	if got.Error != "" || got.Plan == nil {
		t.Fatalf("error %q", got.Error)
	}
	pl := got.Plan
	if pl.Target != 100 || pl.Raw.Owned != 100 || pl.Raw.Remaining != 90 || !pl.BasisKnown || pl.BasisTotal != 80000 {
		t.Fatalf("plan not read from the query: %+v", pl.Raw)
	}
	if pl.Verdict != calc.PlanGo {
		t.Fatalf("verdict %s", pl.Verdict)
	}
	if _, ok := got.Names["T4_CLOTH"]; !ok || got.Source != "auto" {
		t.Fatalf("names %v source %s", got.Names, got.Source)
	}
}

func TestBuildPlanReportsInvalidPlan(t *testing.T) {
	s := &Server{}
	// enchanted T3 does not exist
	got := s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=fiber&tier=3&target=10&ench=1", nil), planPrices)
	if got.Error == "" || got.Plan != nil {
		t.Fatalf("expected an error, got %+v", got)
	}
	got = s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=bogus&tier=5&target=10", nil), planPrices)
	if got.Error == "" {
		t.Fatal("unknown family must be reported")
	}
}

func TestBuildPlanClampsAbsurdInput(t *testing.T) {
	s := &Server{}
	got := s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=fiber&tier=99&target=-5&rawOwned=-1", nil), planPrices)
	if got.Error != "" || got.Plan.Tier != 8 || got.Plan.Target != 1 || got.Plan.Raw.Owned != 0 {
		t.Fatalf("clamping failed: %+v err=%q", got.Plan, got.Error)
	}
}

func TestBuildStabilityReadsQuery(t *testing.T) {
	s := &Server{}
	mk := func(price float64) []calc.DayPoint {
		out := make([]calc.DayPoint, 14)
		for i := range out {
			out[i] = calc.DayPoint{Day: 20000 + int64(i), Price: price, Volume: 100}
		}
		return out
	}
	days := func(id string) map[string][]calc.DayPoint {
		switch id {
		case "T5_FIBER":
			return map[string][]calc.DayPoint{"Lymhurst": mk(700)}
		case "T4_CLOTH":
			return map[string][]calc.DayPoint{"Thetford": mk(1500)}
		case "T5_CLOTH":
			return map[string][]calc.DayPoint{"Bridgewatch": mk(4000)}
		}
		return nil
	}
	q := "/api/stability?fam=fiber&days=10&hold=2&rate=300&bonus=1&premium=1&instant=0&margin=10"
	got := s.buildStability(httptest.NewRequest("GET", q, nil), days)
	if got.Days != 10 || got.Hold != 2 || len(got.Families) != 1 || got.Families[0].ID != "fiber" || len(got.Families[0].Rows) != 7 {
		t.Fatalf("query not read: days %d hold %d families %d", got.Days, got.Hold, len(got.Families))
	}
	if got.Best == nil || got.Best.Tier != 5 || got.BestFamily != "fiber" || got.Best.Rating != calc.StabStable {
		t.Fatalf("best %+v in %q", got.Best, got.BestFamily)
	}
	if _, ok := got.Names["T5_CLOTH"]; !ok {
		t.Fatalf("names %v", got.Names)
	}
	// period and hold are clamped
	got = s.buildStability(httptest.NewRequest("GET", "/api/stability?days=1000&hold=99", nil), days)
	if got.Days != 60 || got.Hold != 14 || len(got.Families) != 5 {
		t.Fatalf("clamp: days %d hold %d families %d", got.Days, got.Hold, len(got.Families))
	}
}

func TestBuildPlanReadsMountCapacity(t *testing.T) {
	s := &Server{}
	got := s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=fiber&tier=5&target=100&mountKg=200&baseKg=0&trips=2", nil), planPrices)
	if got.Error != "" || got.Plan == nil || got.Plan.Haul == nil {
		t.Fatalf("no haul in %+v", got)
	}
	if h := got.Plan.Haul; h.MountKg != 200 || h.Trips != 2 || h.MaxTarget < 1 {
		t.Fatalf("haul not read from the query: %+v", h)
	}
	none := s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=fiber&tier=5&target=100", nil), planPrices)
	if none.Plan == nil || none.Plan.Haul != nil {
		t.Fatal("without a capacity there must be no haul")
	}
}

func TestBuildPlanTripCapacity(t *testing.T) {
	s := &Server{}
	capOf := func(q string) float64 {
		got := s.buildPlan(httptest.NewRequest("GET", "/api/plan?fam=fiber&tier=5&target=100"+q, nil), planPrices)
		if got.Plan == nil || got.Plan.Haul == nil {
			return 0
		}
		return got.Plan.Haul.MountKg
	}
	if c := capOf("&mountKg=1503"); c != 1553 {
		t.Fatalf("mount + default 50 kg character: got %v want 1553", c)
	}
	if c := capOf("&mountKg=1503&gearKg=30"); c != 1523 {
		t.Fatalf("equipment weight must be subtracted: got %v want 1523", c)
	}
	if c := capOf("&mountKg=0"); c != 50 {
		t.Fatalf("a mount without capacity leaves the character's 50 kg: got %v", c)
	}
	if c := capOf(""); c != 0 {
		t.Fatalf("no mountKg means no haul: got %v", c)
	}
}
