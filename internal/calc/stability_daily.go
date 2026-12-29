package calc

import (
	"sort"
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
		var use []HistPoint
		for _, p := range ps {                      
			if p.Quality == q && p.Timescale == best { 
				use = append(use, p)                
			}                                       
		}                                 
		type acc struct{ silver, amount int64 }
		perDay := map[int64]*acc{}
		for _, p := range dropOutliers(use) {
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
