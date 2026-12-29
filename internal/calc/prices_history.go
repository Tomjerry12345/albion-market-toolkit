package calc

import (
	"sort"
)

// HistPoint is one stored history point of ONE item, with its city resolved.
// Silver is the TOTAL silver traded in the bucket, x 10000 (not a per-item price:
// the unit price is Silver / Amount / 10000). Amount is the items sold in it.
type HistPoint struct {
	City      string
	Quality   int
	Timescale int
	Ts        int64
	Silver    int64
	Amount    int64
	SeenAt    int64
}

// HistoryPrices turns the stored history of ONE item into a price estimate per
// city: quality 1 when present, the finest timescale available. Latest is the
// newest point(s) (rule above), total silver / total items sold; Mean24 averages
// the last 24 h. History has no order sides and trades happen at either end of
// the spread, so the estimate is made conservative: Offer (what you pay) is the
// higher of the two, Request (what you get) the lower. SeenAt is the time of the
// newest point (its bucket start), i.e. the real age of the price.
func HistoryPrices(pts []HistPoint) []CityPrice {
	byCity := map[string][]HistPoint{}
	for _, p := range pts {
		if p.City != "" && p.Silver > 0 && p.Amount > 0 {
			byCity[p.City] = append(byCity[p.City], p)
		}
	}
	var out []CityPrice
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
		ts := -1
		for _, p := range ps {
			if p.Quality == q && (ts < 0 || p.Timescale < ts) {
				ts = p.Timescale
			}
		}
		var use []HistPoint
		for _, p := range ps {
			if p.Quality == q && p.Timescale == ts {
				use = append(use, p)
			}
		}
		sort.Slice(use, func(i, j int) bool { return use[i].Ts > use[j].Ts })
		use = dropOutliers(use)
		var sum, vol, n, seen int64
		for _, p := range use { // newest first
			if n >= HistoryPoints || vol >= HistoryMinVolume {
				break
			}
			sum += p.Silver
			vol += p.Amount
			n++
			if p.Ts > seen {
				seen = p.Ts
			}
		}
		// volume-weighted average price = total silver / total items sold
		var avg int64
		if vol > 0 {
			avg = round(float64(sum) / float64(vol) / 10000)
		}
		if avg <= 0 {
			continue
		}
		// the last 24 h (from the newest point): average and hourly price range
		var s24, v24 int64
		var lo, hi float64
		for _, p := range use {
			if p.Ts <= use[0].Ts-86400 {
				break
			}
			s24 += p.Silver
			v24 += p.Amount
			u := float64(p.Silver) / float64(p.Amount) / 10000
			if lo == 0 || u < lo {
				lo = u
			}
			if u > hi {
				hi = u
			}
		}
		mean := avg
		if v24 > 0 {
			mean = round(float64(s24) / float64(v24) / 10000)
		}
		pay, get := avg, avg // never better than the worse of the two readings
		if mean > pay {
			pay = mean
		}
		if mean < get {
			get = mean
		}
		vol24 := v24
		if vol24 <= 0 {
			vol24 = vol
		}
		out = append(out, CityPrice{City: city, Offer: pay, OfferN: int(vol), OfferSeenAt: seen,
			Request: get, RequestN: int(vol), RequestSeenAt: seen, Avg: true,
			Latest: avg, Mean24: mean, Lo24: round(lo), Hi24: round(hi), Vol24: vol24})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}

// MergePrices adds history averages to the live orders. A city with no live
// order simply takes the history price. A city that has live orders keeps them
// (they are the real prices) but also remembers its history estimate: the game
// only reveals your own orders, so the live book is usually incomplete and the
// estimate prices what it cannot cover (and a side with no readable order at all).
func MergePrices(orders, hist []CityPrice) []CityPrice {
	histBy := map[string]CityPrice{}
	for _, h := range hist {
		histBy[h.City] = h
	}
	have := map[string]bool{}
	out := make([]CityPrice, 0, len(orders)+len(hist))
	for _, o := range orders {
		have[o.City] = true
		if h, ok := histBy[o.City]; ok && !o.Avg {
			hc := h
			o.H = &hc
			o.HistOffer, o.HistRequest, o.HistVol = h.Offer, h.Request, h.Vol24
			if o.Offer <= 0 {
				o.Offer, o.OfferN, o.OfferSeenAt, o.OfferHist = h.Offer, h.OfferN, h.OfferSeenAt, true
			}
			if o.Request <= 0 {
				o.Request, o.RequestN, o.RequestSeenAt, o.RequestHist = h.Request, h.RequestN, h.RequestSeenAt, true
			}
		}
		out = append(out, o)
	}
	for _, h := range hist {
		if !have[h.City] {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}

// dropOutliers removes points whose unit price is outside 1.5×IQR.
// Input order is kept. Too few points or zero IQR: nothing is removed.
func dropOutliers(pts []HistPoint) []HistPoint {
	if len(pts) < 8 {
		return pts
	}
	unit := func(p HistPoint) float64 { return float64(p.Silver) / float64(p.Amount) / 10000 }
	prices := make([]float64, len(pts))
	for i, p := range pts {
		prices[i] = unit(p)
	}
	sort.Float64s(prices)
	q1, q3 := percentile(prices, 0.25), percentile(prices, 0.75)
	iqr := q3 - q1
	if iqr <= 0 {
		return pts
	}
	var out []HistPoint
	for _, p := range pts {
		if u := unit(p); u >= q1-1.5*iqr && u <= q3+1.5*iqr {
			out = append(out, p)
		}
	}
	return out
}
