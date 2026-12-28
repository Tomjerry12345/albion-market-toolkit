package calc

import (
	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
	"sort"
	"time"
)

// OrderPrices turns the stored orders of ONE item into the current book per
// city. Per city it uses quality 1 when present (resources are always Normal),
// then the server whose book was captured most recently.
func OrderPrices(orders []book.Order, now time.Time) []CityPrice {
	groups := book.Summarize(orders, 1, now)
	byCity := map[string][]book.Group{}
	for _, g := range groups {
		byCity[g.Place] = append(byCity[g.Place], g)
	}
	var out []CityPrice
	for city, gs := range byCity {
		hasQ1 := false
		minQ := gs[0].Quality
		for _, g := range gs {
			if g.Quality == 1 {
				hasQ1 = true
			}
			if g.Quality < minQ {
				minQ = g.Quality
			}
		}
		q := minQ
		if hasQ1 {
			q = 1
		}
		var pick *book.Group
		for i := range gs {
			g := &gs[i]
			if g.Quality != q {
				continue
			}
			if pick == nil || g.SeenAt > pick.SeenAt || (g.SeenAt == pick.SeenAt && g.Server < pick.Server) {
				pick = g
			}
		}
		cp := CityPrice{City: city}
		if pick.Sell.Count > 0 {
			cp.Offer, cp.OfferN, cp.OfferSeenAt = pick.Sell.Min, pick.Sell.Count, pick.Sell.SeenAt
			cp.OfferDepth = pick.Sell.Depth
		}
		if pick.Buy.Count > 0 {
			cp.Request, cp.RequestN, cp.RequestSeenAt = pick.Buy.Max, pick.Buy.Count, pick.Buy.SeenAt
			cp.RequestDepth = pick.Buy.Depth
		}
		if cp.Offer > 0 || cp.Request > 0 {
			out = append(out, cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}
