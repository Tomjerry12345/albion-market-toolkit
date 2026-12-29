package calc

import "testing"

const day0 = 20000 // some unix day

func flat(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

// daily builds a series with one point per day starting at day0.
func daily(vol int64, prices []float64) []DayPoint {
	out := make([]DayPoint, len(prices))
	for i, p := range prices {
		out[i] = DayPoint{Day: day0 + int64(i), Price: p, Volume: vol}
	}
	return out
}

func daysOf(m map[string]map[string][]DayPoint) DaysFn {
	return func(id string) map[string][]DayPoint { return m[id] }
}

// T5 cloth: raw 700, T4 cloth 1500, refined `ref`, bonus city, station 300, sell order:
// cost = 0.6329 x (3 x 700 + 1500) + 10.8 = 2289.28, revenue = ref x 0.935.
func t5(raw, prev, ref []float64) DaysFn {
	return daysOf(map[string]map[string][]DayPoint{
		"T5_FIBER": {"Lymhurst": daily(500, raw)},
		"T4_CLOTH": {"Thetford": daily(300, prev)},
		"T5_CLOTH": {"Bridgewatch": daily(80, ref)},
	})
}

func stabSettings() Settings {
	s := planSettings()
	s.Families = []string{"fiber"}
	return s
}

func rowT5(t *testing.T, set Settings, o StabilityOpts, d DaysFn) StabilityRow {
	t.Helper()
	for _, f := range StabilityAll(set, o, d) {
		for _, r := range f.Rows {
			if r.Tier == 5 {
				return r
			}
		}
	}
	t.Fatal("no T5 row")
	return StabilityRow{}
}

func TestStabilitySteadyMarket(t *testing.T) {
	d := t5(flat(14, 700), flat(14, 1500), flat(14, 4000))
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 3}, d)
	if r.Rating != StabStable || r.Days != 14 {
		t.Fatalf("rating %s days %d", r.Rating, r.Days)
	}
	want := (4000*0.935 - 2289.28) / 2289.28 * 100 // 63.4%
	near(t, "median", r.Median, want, 0.1)
	near(t, "min", r.Min, want, 0.1)
	near(t, "max", r.Max, want, 0.1)
	near(t, "weak", r.Weak, want, 0.1)
	if r.ProfPct != 100 || r.TargPct != 100 || r.NextPct != 100 || r.NextN != 13 {
		t.Fatalf("prof %v targ %v next %v/%d", r.ProfPct, r.TargPct, r.NextPct, r.NextN)
	}
	// 14 days, windows of 3 days + the selling day: 11 starts
	if r.HoldN != 11 || r.HoldPct != 100 {
		t.Fatalf("hold %d windows %v%%", r.HoldN, r.HoldPct)
	}
	near(t, "hold median", r.HoldMedian, want, 0.1)
	near(t, "last vs median", r.LastDiff, 0, 0.1)
	if r.RawCity != "Lymhurst" || r.PrevCity != "Thetford" || r.SellCity != "Bridgewatch" {
		t.Fatalf("route %s / %s / %s", r.RawCity, r.PrevCity, r.SellCity)
	}
	if r.Volume != 80 || r.LowVolume || len(r.Series) != 14 {
		t.Fatalf("volume %d low %v series %d", r.Volume, r.LowVolume, len(r.Series))
	}
}

// Every other day the refined collapses: half the days lose money, and a good day is
// never followed by another good day.
func TestStabilityFlipFlop(t *testing.T) {
	ref := make([]float64, 14)
	for i := range ref {
		ref[i] = 4000
		if i%2 == 1 {
			ref[i] = 2000
		}
	}
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 3}, t5(flat(14, 700), flat(14, 1500), ref))
	if r.Rating != StabRisky || r.ProfPct != 50 {
		t.Fatalf("rating %s prof %v", r.Rating, r.ProfPct)
	}
	if r.NextPct != 0 || r.NextN != 7 {
		t.Fatalf("next %v/%d: a profitable day is never followed by another", r.NextPct, r.NextN)
	}
	if r.Min >= 0 || r.Max <= 50 || r.Weak >= 0 {
		t.Fatalf("min %v max %v weak %v", r.Min, r.Max, r.Weak)
	}
	// buying over 3 days and selling on the 4th lands on a good day or a bad one
	// depending on the start: neither always wins nor always loses
	if r.HoldPct <= 0 || r.HoldPct >= 100 || r.HoldWorst >= 0 {
		t.Fatalf("hold %v%% worst %v", r.HoldPct, r.HoldWorst)
	}
}

func TestStabilityNeverProfitable(t *testing.T) {
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 3}, t5(flat(14, 700), flat(14, 1500), flat(14, 2000)))
	if r.Rating != StabLoss || r.ProfPct != 0 || r.Median >= 0 || r.NextN != 0 || r.NextPct != 0 {
		t.Fatalf("%+v", r)
	}
}

// The refined keeps sliding: profitable every day, but waiting costs margin.
func TestStabilityWaitingCostsMargin(t *testing.T) {
	ref := make([]float64, 14)
	for i := range ref {
		ref[i] = 4000 - 100*float64(i)
	}
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 3}, t5(flat(14, 700), flat(14, 1500), ref))
	if r.ProfPct != 100 {
		t.Fatalf("prof %v", r.ProfPct)
	}
	if !(r.HoldMedian < r.Median-5) {
		t.Fatalf("holding 3 days should cost margin: hold median %v vs median %v", r.HoldMedian, r.Median)
	}
	// today is the weakest day of the slide
	if r.LastDiff >= 0 || r.Last != r.Min {
		t.Fatalf("last %v diff %v min %v", r.Last, r.LastDiff, r.Min)
	}
	// without a waiting test there is nothing to report
	r = rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 0}, t5(flat(14, 700), flat(14, 1500), ref))
	if r.HoldN != 0 {
		t.Fatalf("hold windows without a hold: %d", r.HoldN)
	}
}

func TestStabilityTodayStandsOut(t *testing.T) {
	ref := flat(14, 4000)
	ref[13] = 6000
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 0}, t5(flat(14, 700), flat(14, 1500), ref))
	if r.LastDiff < 30 || r.LastDay != day0+13 {
		t.Fatalf("a spike today must show: diff %v day %d", r.LastDiff, r.LastDay)
	}
}

func TestStabilityNotEnoughHistory(t *testing.T) {
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14, Hold: 3}, t5(flat(3, 700), flat(14, 1500), flat(14, 4000)))
	if r.Rating != StabData || len(r.NeedItems) != 1 || r.NeedItems[0] != "T5_FIBER" {
		t.Fatalf("rating %s need %v", r.Rating, r.NeedItems)
	}
	r = rowT5(t, stabSettings(), StabilityOpts{Days: 14}, daysOf(nil))
	if r.Rating != StabData || len(r.NeedItems) != 3 {
		t.Fatalf("no data at all: %s %v", r.Rating, r.NeedItems)
	}
}

// Each input has enough days, but not on the same days: nothing to compare.
func TestStabilityDaysDoNotOverlap(t *testing.T) {
	raw := daily(500, flat(7, 700)) // days 0..6
	ref := daily(80, flat(7, 4000))
	for i := range ref {
		ref[i].Day += 7 // days 7..13
	}
	d := daysOf(map[string]map[string][]DayPoint{
		"T5_FIBER": {"Lymhurst": raw},
		"T4_CLOTH": {"Thetford": daily(300, flat(14, 1500))},
		"T5_CLOTH": {"Bridgewatch": ref},
	})
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 14}, d)
	if r.Rating != StabData || r.Days != 0 || len(r.NeedItems) != 0 {
		t.Fatalf("rating %s days %d need %v", r.Rating, r.Days, r.NeedItems)
	}
}

func TestStabilityRouteChoice(t *testing.T) {
	d := daysOf(map[string]map[string][]DayPoint{
		"T5_FIBER": {
			"Lymhurst":    daily(500, flat(14, 700)),
			"Martlock":    daily(500, flat(14, 900)),
			"Caerleon":    daily(500, flat(14, 500)), // cheapest, but avoided below
			"Bridgewatch": daily(5, flat(3, 100)),    // very cheap, 3 days only: too thin to count
		},
		"T4_CLOTH": {"Thetford": daily(300, flat(14, 1500))},
		"T5_CLOTH": {
			"Bridgewatch":   daily(80, flat(14, 4000)),
			"Martlock":      daily(80, flat(14, 4200)),
			"Fort Sterling": daily(2, flat(2, 9000)), // dearest but 2 days
		},
	})
	set := stabSettings()
	r := rowT5(t, set, StabilityOpts{Days: 14}, d)
	if r.RawCity != "Caerleon" || r.SellCity != "Martlock" {
		t.Fatalf("route %s -> %s", r.RawCity, r.SellCity)
	}
	set.AvoidRisky = true
	r = rowT5(t, set, StabilityOpts{Days: 14}, d)
	if r.RawCity != "Lymhurst" || r.SellCity != "Martlock" {
		t.Fatalf("with Caerleon avoided: %s -> %s", r.RawCity, r.SellCity)
	}
}

func TestStabilityWindowAndTiers(t *testing.T) {
	// 30 days of data, the last 10 are looked at
	d := t5(flat(30, 700), flat(30, 1500), flat(30, 4000))
	r := rowT5(t, stabSettings(), StabilityOpts{Days: 10}, d)
	if r.Days != 10 || len(r.Series) != 10 {
		t.Fatalf("days %d series %d", r.Days, len(r.Series))
	}
	// T2..T8 plain, T4..T8 enchanted, and no enchant for stone
	set := stabSettings()
	if rows := StabilityAll(set, StabilityOpts{Days: 10}, d)[0].Rows; len(rows) != 7 || rows[0].PrevID != "" {
		t.Fatalf("plain rows %d", len(rows))
	}
	set.Enchant = 1
	if rows := StabilityAll(set, StabilityOpts{Days: 10}, d)[0].Rows; len(rows) != 5 || rows[0].Tier != 4 || rows[0].PrevID != "T3_CLOTH" {
		t.Fatalf("enchanted rows %d first %+v", len(rows), rows[0].PrevID)
	}
	set.Families = []string{"rock"}
	if f := StabilityAll(set, StabilityOpts{Days: 10}, d)[0]; len(f.Rows) != 0 || f.Note == "" {
		t.Fatalf("stone has no enchanted version: %+v", f)
	}
}

func TestBestStable(t *testing.T) {
	steady := rowT5(t, stabSettings(), StabilityOpts{Days: 14}, t5(flat(14, 700), flat(14, 1500), flat(14, 4000)))
	flip := steady
	flip.Tier, flip.Rating, flip.Median = 6, StabRisky, 200
	more := steady
	more.Tier, more.Median = 7, steady.Median+10
	res := []StabilityFamily{{Family: Families[2], Rows: []StabilityRow{steady, flip, more}}}
	_, best, ok := BestStable(res)
	if !ok || best.Tier != 7 {
		t.Fatalf("best = %+v ok=%v (risky rows are never recommended, whatever their median)", best.Tier, ok)
	}
	flip.Rating = StabData
	if _, _, ok := BestStable([]StabilityFamily{{Rows: []StabilityRow{flip}}}); ok {
		t.Fatal("nothing stable: nothing to recommend")
	}
}

func hp(city string, q, ts int, t int64, silver, amount int64) HistPoint {
	return HistPoint{City: city, Quality: q, Timescale: ts, Ts: t, Silver: silver, Amount: amount}
}

func TestDailyPrices(t *testing.T) {
	base := int64(day0) * 86400
	pts := []HistPoint{
		// hourly chart (timescale 0): two days, several points per day
		hp("Lymhurst", 1, 0, base+3600, 100*10*10000, 10),
		hp("Lymhurst", 1, 0, base+7200, 200*30*10000, 30),
		hp("Lymhurst", 1, 0, base+86400+3600, 300*5*10000, 5),
		// daily chart (timescale 1): five days - the longer chart wins
		hp("Lymhurst", 1, 1, base, 150*40*10000, 40),
		hp("Lymhurst", 1, 1, base+1*86400, 150*40*10000, 40),
		hp("Lymhurst", 1, 1, base+2*86400, 160*40*10000, 40),
		hp("Lymhurst", 1, 1, base+3*86400, 170*40*10000, 40),
		hp("Lymhurst", 1, 1, base+4*86400, 180*40*10000, 40),
		// another quality is ignored when quality 1 exists
		hp("Lymhurst", 3, 1, base, 999*40*10000, 40),
		// a city with only an hourly chart: points of one day are volume-weighted
		hp("Martlock", 1, 0, base+3600, 100*10*10000, 10),
		hp("Martlock", 1, 0, base+7200, 200*30*10000, 30),
		// noise that must be dropped
		hp("Martlock", 1, 0, base+9000, 0, 5),
		hp("", 1, 0, base, 100, 5),
	}
	got := DailyPrices(pts)
	ly := got["Lymhurst"]
	if len(ly) != 5 || ly[0].Price != 150 || ly[4].Price != 180 || ly[0].Volume != 40 || ly[2].Day != day0+2 {
		t.Fatalf("Lymhurst should use the daily chart: %+v", ly)
	}
	ml := got["Martlock"]
	if len(ml) != 1 || ml[0].Price != 175 || ml[0].Volume != 40 { // (1000 + 6000) / 40
		t.Fatalf("Martlock %+v", ml)
	}
	if len(got) != 2 {
		t.Fatalf("cities %v", got)
	}
}

func TestDailyPricesDropsOutliers(t *testing.T) {
	var pts []HistPoint
	for i := int64(0); i < 10; i++ {
		price := 98 + i%5
		if i == 9 {
			price = 10000
		}
		pts = append(pts, HistPoint{City: "Martlock", Quality: 1, Timescale: 1,
			Ts: (100 + i) * 86400, Amount: 10, Silver: price * 10 * 10000})
	}
	got := DailyPrices(pts)["Martlock"]
	if len(got) != 9 {
		t.Fatalf("len = %d, mau 9 (hari outlier dibuang): %+v", len(got), got)
	}
}
