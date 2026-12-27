package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

type tripResponse struct {
	Now         int64             `json:"now"`
	NamesLoaded bool              `json:"namesLoaded"`
	Source      string            `json:"source"`
	Names       map[string]string `json:"names"`
	Trip        *calc.TripResult  `json:"trip,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// tripHandler serves GET /api/trip: which cargo earns the most silver on ONE trip
// with a limited carrying capacity, as a ranking (each cargo on its own best
// route) and as a mixed load for one route. Query: mountKg / baseKg / gearKg
// (capacity, like the plan), budget (silver, 0 = no limit), sellDays (days of
// sales a sell city may absorb), sellAvg (0 = sell at the live price, N = at the
// history average of the newest N days), volShare (% of the safe daily volume a
// sell city may take, default 25, 0 = old limit), minTier, maxTier, from, to (fix the cities),
// top, src, plus the calculator's settings (enchant, station rate, bonus, focus,
// premium, instant, avoid, fam).
func (s *Server) tripHandler(w http.ResponseWriter, r *http.Request) {
	src := planSource(r)
	set := parseCalcSettings(r)
	in := calc.TripInput{
		CapacityKg:  tripCapacity(r),
		Budget:      int64(qfloat(r, "budget", 0, 0, 1e13)),
		SellDays:    qfloat(r, "sellDays", 1, 0.1, 30),
		SellAvgDays: qint(r, "sellAvg", 0, 0, 30),
		VolShare:    qfloat(r, "volShare", 25, 0, 100),
		MinTier:     qint(r, "minTier", 2, 2, 8),
		MaxTier:     qint(r, "maxTier", 8, 2, 8),
		From:        strings.TrimSpace(r.URL.Query().Get("from")),
		To:          strings.TrimSpace(r.URL.Query().Get("to")),
		Top:         qint(r, "top", 25, 1, 100),
	}
	resp := tripResponse{Now: time.Now().Unix(), Source: src, Names: map[string]string{}}
	resp.NamesLoaded = s.d.Names != nil && s.d.Names.Loaded()

	have, histIDs := s.priceSources(src)
	price, _ := s.priceFn(src, have, histIDs)
	days := func(id string) map[string][]calc.DayPoint {
		return calc.DailyPrices(s.histPoints(id, histIDs))
	}
	res, err := calc.Trip(set, in, price, days, resp.Now)
	if err != nil {
		resp.Error = err.Error()
		writeJSON(w, resp)
		return
	}
	name := func(id string) {
		if id != "" {
			resp.Names[id] = s.itemName(id)
		}
	}
	lines := append([]calc.TripLine(nil), res.Rank...)
	if res.Route != nil {
		lines = append(lines, res.Route.Lines...)
	}
	for _, l := range lines {
		name(l.ItemID)
		name(l.RawID)
		name(l.PrevID)
	}
	resp.Trip = &res
	writeJSON(w, resp)
}
