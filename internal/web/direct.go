package web

import (
	"net/http"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

// directHandler serves GET /api/direct?id=&qty=: the cheapest place to buy an
// item ready made, for the "buy it or refine it" card of the shopping plan.
func (s *Server) directHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	src := planSource(r)
	have, histIDs := s.priceSources(src)
	price, _ := s.priceFn(src, have, histIDs)
	var list []calc.CityPrice
	top := map[string]int64{} // highest buy order per city
	low := map[string]int64{} // lowest sell order per city
	for _, p := range price(q.Get("id")) {
		if !(q.Get("safe") == "1" && p.City == "Caerleon") {
			list = append(list, p)
			if p.Request > 0 {
				top[p.City] = p.Request
			}
			if p.Offer > 0 {
				low[p.City] = p.Offer
			}
		}
	}
	writeJSON(w, map[string]any{"buy": calc.CraftBuy(list, qint(r, "qty", 1, 1, 10_000_000)), "top": top, "low": low})
}
