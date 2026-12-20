package calc

import (
	"math"
	"sort"
)

// Margin stability: how steady is "refine and sell" from day to day?
//
// The stored price history gives, per item and city, what was traded each day.
// From it Stability rebuilds the margin of every past day (the calculator's
// "buy the inputs, refine, sell" in buy mode) and answers the question that
// matters when you collect materials over several days: if it pays today, how
// often does it still pay tomorrow - and after the days you need to gather?
//
// History has no order sides, so prices are what changed hands, not what was
// asked. One city is fixed per role (the cheapest buy city for each input, the
// dearest selling city for the refined) for the whole period, so a margin that
// moves is the market moving, not the route changing.

// Tuning of the verdict.
const (
	StabMinDays   = 5  // fewer complete days than this: too little to judge
	StabLowVolume = 10 // median items sold per day in the selling city below this: a thin market

	stabStablePct = 90 // "stable": at least this share of days profitable ...
	stabOKPct     = 75 // "ok"
	stabRiskyPct  = 40 // "risky"; below it "loss"
)

// Stability ratings.
const (
	StabStable = "stable" // >= 90% of days profitable and even the weak days reach the target margin
	StabOK     = "ok"     // >= 75% of days profitable
	StabRisky  = "risky"  // >= 40% of days profitable
	StabLoss   = "loss"   // rarely profitable
	StabData   = "data"   // not enough history yet
)

// DayPoint is what one item traded for in one city on one UTC day.
type DayPoint struct {
	Day    int64   `json:"day"`    // unix time / 86400
	Price  float64 `json:"price"`  // silver per item: total silver / items sold
	Volume int64   `json:"volume"` // items sold that day
}

// DaysFn returns the daily series of an item per city.
type DaysFn func(itemID string) map[string][]DayPoint

// DailyPrices turns the stored history points of ONE item into a daily series per
// city. Per city it uses quality 1 when present, and of the timescales the game
// sent (hourly points, daily points ...) the one that covers the most days -
// the longest chart - so the same trades are never counted twice.
func DailyPrices(pts []HistPoint) map[string][]DayPoint {
	byCity := map[string][]HistPoint{}
	for _, p := range pts {
		if p.City != "" && p.Silver > 0 && p.Amount > 0 {
			byCity[p.City] = append(byCity[p.City], p)
		}
	}
	out := map[string][]DayPoint{}
	for city, ps := range byCity {
		q, hasQ1 := ps[0].Quality, false
		for _, p := range ps {
			if p.Quality == 1 {
				hasQ1 = true
			}
			if p.Quality < q {
				q = p.Quality
			}
		}
		if hasQ1 {
			q = 1
		}
		seen := map[int]map[int64]bool{}
		for _, p := range ps {
			if p.Quality != q {
				continue
			}
			if seen[p.Timescale] == nil {
				seen[p.Timescale] = map[int64]bool{}
			}
			seen[p.Timescale][p.Ts/86400] = true
		}
		best, bestN := -1, -1
		for ts, days := range seen {
			if n := len(days); n > bestN || (n == bestN && ts > best) {
				best, bestN = ts, n
			}
		}
		type acc struct{ silver, amount int64 }
		perDay := map[int64]*acc{}
		for _, p := range ps {
			if p.Quality != q || p.Timescale != best {
				continue
			}
			a := perDay[p.Ts/86400]
			if a == nil {
				a = &acc{}
				perDay[p.Ts/86400] = a
			}
			a.silver += p.Silver
			a.amount += p.Amount
		}
		series := make([]DayPoint, 0, len(perDay))
		for day, a := range perDay {
			series = append(series, DayPoint{Day: day, Price: float64(a.silver) / float64(a.amount) / 10000, Volume: a.amount})
		}
		sort.Slice(series, func(i, j int) bool { return series[i].Day < series[j].Day })
		if len(series) > 0 {
			out[city] = series
		}
	}
	return out
}

// StabilityOpts chooses the period and the gathering time.
type StabilityOpts struct {
	Days int // look at this many of the most recent days (default 14)
	Hold int // days it takes to gather everything; 0 = no waiting test
}

// MarginDay is the margin of one day, in percent of the craft cost.
type MarginDay struct {
	Day    int64   `json:"day"`
	Margin float64 `json:"margin"`
}

// StabilityRow is the verdict for one tier of one family.
type StabilityRow struct {
	Tier    int    `json:"tier"`
	Enchant int    `json:"enchant"`
	RawID   string `json:"rawId"`
	RefID   string `json:"refId"`
	PrevID  string `json:"prevId"`

	// The fixed route behind the numbers.
	RawCity  string `json:"rawCity"`
	PrevCity string `json:"prevCity"`
	SellCity string `json:"sellCity"`

	Days     int     `json:"days"`     // days with a price for every input and the refined
	Median   float64 `json:"median"`   // percent
	Min      float64 `json:"min"`      // percent
	Max      float64 `json:"max"`      // percent
	Weak     float64 `json:"weak"`     // percent: 1 day in 5 was worse than this
	ProfPct  float64 `json:"profPct"`  // share of days with a margin > 0
	TargPct  float64 `json:"targPct"`  // share of days with a margin >= the target margin
	NextPct  float64 `json:"nextPct"`  // of the profitable days, the share followed by another profitable day
	NextN    int     `json:"nextN"`    // consecutive-day pairs behind NextPct
	Last     float64 `json:"last"`     // margin of the newest day
	LastDay  int64   `json:"lastDay"`  // unix day of the newest day
	LastDiff float64 `json:"lastDiff"` // Last - Median, percentage points

	// Gathering test: buy evenly over Hold days, sell the refined on the last one.
	Hold       int     `json:"hold"`
	HoldN      int     `json:"holdN"` // windows tested
	HoldPct    float64 `json:"holdPct"`
	HoldMedian float64 `json:"holdMedian"`
	HoldWorst  float64 `json:"holdWorst"`

	Volume    int64 `json:"volume"` // median items sold per day of the refined in its selling city
	LowVolume bool  `json:"lowVolume"`

	Rating    string      `json:"rating"`
	NeedItems []string    `json:"needItems"` // items whose history is too short
	Series    []MarginDay `json:"series"`
}

// StabilityFamily holds the rows of one family.
type StabilityFamily struct {
	Family
	Rows []StabilityRow `json:"rows"`
	Note string         `json:"note,omitempty"`
}

type route struct {
	city string
	pts  []DayPoint // inside the window, oldest first
	best int        // days of the best-covered city (how much history the item has)
}

// pickRoute fixes the city for one role among the cities with a comparable amount
// of history (at least half of the best one's): the cheapest by median price when
// buying, the dearest when selling.
func pickRoute(byCity map[string][]DayPoint, from, to int64, avoidRisky, buying bool) (route, bool) {
	type cand struct {
		city string
		pts  []DayPoint
		med  float64
	}
	var cands []cand
	best := 0
	for city, series := range byCity {
		if avoidRisky && city == RiskyCity {
			continue
		}
		var in []DayPoint
		for _, p := range series {
			if p.Day >= from && p.Day <= to {
				in = append(in, p)
			}
		}
		if len(in) == 0 {
			continue
		}
		prices := make([]float64, len(in))
		for i, p := range in {
			prices[i] = p.Price
		}
		sort.Float64s(prices)
		cands = append(cands, cand{city, in, percentile(prices, 0.5)})
		if len(in) > best {
			best = len(in)
		}
	}
	var pick *cand
	for i := range cands {
		c := &cands[i]
		if len(c.pts)*2 < best {
			continue
		}
		switch {
		case pick == nil:
			pick = c
		case buying && c.med < pick.med, !buying && c.med > pick.med:
			pick = c
		case c.med == pick.med && (len(c.pts) > len(pick.pts) || (len(c.pts) == len(pick.pts) && c.city < pick.city)):
			pick = c
		}
	}
	if pick == nil {
		return route{}, false
	}
	return route{city: pick.city, pts: pick.pts, best: best}, true
}

// percentile is the linear-interpolated p-quantile (0..1) of an ascending slice.
func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	pos := p * float64(n-1)
	lo, hi := int(math.Floor(pos)), int(math.Ceil(pos))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

type dayPx struct{ raw, prev, ref float64 }

// stabilityRow evaluates one tier from the daily series.
func stabilityRow(f Family, tier int, set Settings, o StabilityOpts, days DaysFn) StabilityRow {
	ench := set.Enchant
	rec := recipes[tier]
	row := StabilityRow{
		Tier: tier, Enchant: ench, Hold: o.Hold, NeedItems: []string{}, Series: []MarginDay{},
		RawID: ItemID(f.Raw, tier, ench), RefID: ItemID(f.Refined, tier, ench), PrevID: PrevRefinedID(f, tier, ench),
		Rating: StabData,
	}
	ids := []string{row.RawID, row.RefID}
	if row.PrevID != "" {
		ids = append(ids, row.PrevID)
	}
	series := map[string]map[string][]DayPoint{}
	var newest int64 = -1
	for _, id := range ids {
		series[id] = days(id)
		for city, s := range series[id] {
			if set.AvoidRisky && city == RiskyCity {
				continue
			}
			if n := len(s); n > 0 && s[n-1].Day > newest {
				newest = s[n-1].Day
			}
		}
	}
	if newest < 0 {
		row.NeedItems = ids
		return row
	}
	from := newest - int64(o.Days) + 1

	raw, okRaw := pickRoute(series[row.RawID], from, newest, set.AvoidRisky, true)
	ref, okRef := pickRoute(series[row.RefID], from, newest, set.AvoidRisky, false)
	var prev route
	okPrev := true
	if row.PrevID != "" {
		prev, okPrev = pickRoute(series[row.PrevID], from, newest, set.AvoidRisky, true)
	}
	for _, x := range []struct {
		id string
		ok bool
		r  route
	}{{row.RawID, okRaw, raw}, {row.PrevID, okPrev, prev}, {row.RefID, okRef, ref}} {
		if x.id != "" && (!x.ok || x.r.best < StabMinDays) {
			row.NeedItems = append(row.NeedItems, x.id)
		}
	}
	if !okRaw || !okRef || !okPrev {
		return row
	}
	row.RawCity, row.PrevCity, row.SellCity = raw.city, prev.city, ref.city

	// the day-by-day prices of the fixed route
	rawBy, prevBy := map[int64]float64{}, map[int64]float64{}
	for _, p := range raw.pts {
		rawBy[p.Day] = p.Price
	}
	for _, p := range prev.pts {
		prevBy[p.Day] = p.Price
	}
	px := map[int64]dayPx{}
	var order []int64
	var vols []float64
	for _, p := range ref.pts {
		r, ok := rawBy[p.Day]
		if !ok {
			continue
		}
		pv := 0.0
		if row.PrevID != "" {
			if pv, ok = prevBy[p.Day]; !ok {
				continue
			}
		}
		px[p.Day] = dayPx{raw: r, prev: pv, ref: p.Price}
		order = append(order, p.Day)
		vols = append(vols, float64(p.Volume))
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	row.Days = len(order)

	keep := 1 - set.RRR(set.BonusCity)
	fee := StationFee(tier, ench, set.StationRate)
	sell := 1 - set.SellCost()
	cost := func(raw, prev float64) float64 {
		return keep*(float64(rec.Raw)*raw+float64(rec.Prev)*prev) + fee
	}
	margin := map[int64]float64{}
	var ms []float64
	for _, d := range order {
		x := px[d]
		c := cost(x.raw, x.prev)
		if c <= 0 {
			continue
		}
		m := (x.ref*sell - c) / c * 100
		margin[d] = m
		ms = append(ms, m)
		row.Series = append(row.Series, MarginDay{Day: d, Margin: round1(m)})
	}
	row.Days = len(ms)
	if row.Days < StabMinDays {
		return row
	}

	sorted := append([]float64(nil), ms...)
	sort.Float64s(sorted)
	row.Median = round1(percentile(sorted, 0.5))
	row.Min, row.Max = round1(sorted[0]), round1(sorted[len(sorted)-1])
	row.Weak = round1(percentile(sorted, 0.2))
	var prof, targ int
	for _, m := range ms {
		if m > 0 {
			prof++
		}
		if m >= set.TargetMargin {
			targ++
		}
	}
	n := float64(len(ms))
	row.ProfPct, row.TargPct = round1(float64(prof)/n*100), round1(float64(targ)/n*100)

	// does a profitable day stay profitable the next day?
	var pairs, stay int
	for _, d := range order {
		m, ok := margin[d]
		if !ok || m <= 0 {
			continue
		}
		if next, ok := margin[d+1]; ok {
			pairs++
			if next > 0 {
				stay++
			}
		}
	}
	row.NextN = pairs
	if pairs > 0 {
		row.NextPct = round1(float64(stay) / float64(pairs) * 100)
	}
	last := order[len(order)-1]
	row.LastDay, row.Last = last, round1(margin[last])
	row.LastDiff = round1(margin[last] - percentile(sorted, 0.5))

	// gathering test: the inputs are bought evenly over the days before the last one,
	// the refined is sold on the last day of the window
	if o.Hold >= 1 {
		var real []float64
		for _, d := range order {
			var sr, sp float64
			ok := true
			for k := int64(0); k < int64(o.Hold); k++ {
				x, has := px[d+k]
				if !has {
					ok = false
					break
				}
				sr += x.raw
				sp += x.prev
			}
			end, has := px[d+int64(o.Hold)]
			if !ok || !has {
				continue
			}
			c := cost(sr/float64(o.Hold), sp/float64(o.Hold))
			if c <= 0 {
				continue
			}
			real = append(real, (end.ref*sell-c)/c*100)
		}
		row.HoldN = len(real)
		if len(real) > 0 {
			sort.Float64s(real)
			var ok int
			for _, m := range real {
				if m > 0 {
					ok++
				}
			}
			row.HoldPct = round1(float64(ok) / float64(len(real)) * 100)
			row.HoldMedian = round1(percentile(real, 0.5))
			row.HoldWorst = round1(real[0])
		}
	}

	sort.Float64s(vols)
	row.Volume = int64(math.Round(percentile(vols, 0.5)))
	row.LowVolume = row.Volume < StabLowVolume

	switch {
	case row.ProfPct >= stabStablePct && row.Weak >= set.TargetMargin:
		row.Rating = StabStable
	case row.ProfPct >= stabOKPct:
		row.Rating = StabOK
	case row.ProfPct >= stabRiskyPct:
		row.Rating = StabRisky
	default:
		row.Rating = StabLoss
	}
	return row
}

// StabilityAll evaluates every selected family and tier T2-T8 (T4-T8 enchanted).
func StabilityAll(set Settings, o StabilityOpts, days DaysFn) []StabilityFamily {
	if o.Days < 3 {
		o.Days = 14
	}
	if o.Hold < 0 {
		o.Hold = 0
	}
	want := map[string]bool{}
	for _, id := range set.Families {
		want[id] = true
	}
	var out []StabilityFamily
	for _, f := range Families {
		if len(want) > 0 && !want[f.ID] {
			continue
		}
		sf := StabilityFamily{Family: f, Rows: []StabilityRow{}}
		if set.Enchant > 0 && !f.Enchantable {
			sf.Note = "Balok batu tidak punya versi enchant."
		} else {
			first := 2
			if set.Enchant > 0 {
				first = 4
			}
			for tier := first; tier <= 8; tier++ {
				sf.Rows = append(sf.Rows, stabilityRow(f, tier, set, o, days))
			}
		}
		out = append(out, sf)
	}
	return out
}

// BestStable picks the row to recommend: the best rating (stable, then ok) and,
// within it, the highest median margin. Rows that are risky, losing or lack data
// are never recommended.
func BestStable(res []StabilityFamily) (StabilityFamily, StabilityRow, bool) {
	rank := map[string]int{StabStable: 2, StabOK: 1}
	var bf StabilityFamily
	var br StabilityRow
	found := false
	for _, fr := range res {
		for _, r := range fr.Rows {
			if rank[r.Rating] == 0 || r.Median <= 0 {
				continue
			}
			if !found || rank[r.Rating] > rank[br.Rating] || (rank[r.Rating] == rank[br.Rating] && r.Median > br.Median) {
				bf, br, found = fr, r, true
			}
		}
	}
	return bf, br, found
}
