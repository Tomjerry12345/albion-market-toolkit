package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

type planResponse struct {
	Now         int64             `json:"now"`
	NamesLoaded bool              `json:"namesLoaded"`
	Source      string            `json:"source"`
	Names       map[string]string `json:"names"`
	Plan        *calc.PlanResult  `json:"plan,omitempty"`
	// Sales: every city that prices the refined item, the highest price
	// first, with items sold per day (from history) and the plan's profit
	// if sold there.
	Sales []calc.PlanSale `json:"sales,omitempty"`
	// Stock: for every held input of a plan that is not finished, each city
	// that buys it (highest price first) with items sold per day and what
	// selling the whole stock there would bring.
	Stock []calc.PlanStock `json:"stock,omitempty"`
	Error string           `json:"error,omitempty"`
}

// planHandler serves GET /api/plan: what is still missing for a refining plan,
// the highest price worth paying for it and whether finishing still pays, from
// the prices stored locally. Query: fam, tier, target (refined items wanted),
// rawOwned, prevOwned, rawCost, prevCost (average silver paid per owned unit,
// optional), mountKg (Max Load of the mount as the game shows it, optional:
// leave it out to skip the hauling part), baseKg (the character's own
// capacity, default 50), gearKg (weight of the equipment worn, default 0),
// trips (trips you will make, default 1), src = auto | orders | history, and
// the calculator's settings (ench, rate, daily, bonus, focus, premium,
// instant, avoid, margin). The answer also lists, per city, the refined
// item's price, the items sold there per day, the profit if sold there and
// the lowest price that still earns the target margin (relists = how many
// times the sell order is expected to be placed anew, default 0).
func (s *Server) planHandler(w http.ResponseWriter, r *http.Request) {
	src := planSource(r)
	have, histIDs := s.priceSources(src)
	price, _ := s.priceFn(src, have, histIDs)
	resp := s.buildPlan(r, price)
	if resp.Plan != nil {
		days := calc.DailyPrices(s.histPoints(resp.Plan.RefID, histIDs))
		resp.Sales = calc.PlanSales(parseCalcSettings(r), *resp.Plan, price(resp.Plan.RefID), days, time.Now().Unix(), qint(r, "relists", 0, 0, 50))
		resp.Stock = calc.PlanStockSales(parseCalcSettings(r), *resp.Plan,
			qfloat(r, "rawCost", 0, 0, 1e9), qfloat(r, "prevCost", 0, 0, 1e9), price,
			func(id string) map[string][]calc.DayPoint {
				return calc.DailyPrices(s.histPoints(id, histIDs))
			}, time.Now().Unix())
	}
	writeJSON(w, resp)
}

func planSource(r *http.Request) string {
	src := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("src")))
	if src != "orders" && src != "history" {
		return "auto"
	}
	return src
}

// tripCapacity is what one trip can carry: the mount's Max Load plus the
// character's own capacity, minus the weight of the equipment worn. It is 0
// (no hauling picture) when mountKg is not in the query at all; mountKg=0 is a
// mount without capacity, so only the character carries.
func tripCapacity(r *http.Request) float64 {
	if strings.TrimSpace(r.URL.Query().Get("mountKg")) == "" {
		return 0
	}
	mount := qfloat(r, "mountKg", 0, 0, 100_000)
	base := qfloat(r, "baseKg", 50, 0, 100_000)
	gear := qfloat(r, "gearKg", 0, 0, 100_000)
	if c := mount + base - gear; c > 0 {
		return c
	}
	return 0
}

// buildPlan reads the plan from the query and evaluates it with the given prices.
func (s *Server) buildPlan(r *http.Request, price calc.PriceFn) planResponse {
	set := parseCalcSettings(r)
	in := calc.PlanInput{
		Family:     strings.TrimSpace(r.URL.Query().Get("fam")),
		Tier:       qint(r, "tier", 5, 2, 8),
		Target:     qint(r, "target", 100, 1, 10_000_000),
		RawOwned:   qint(r, "rawOwned", 0, 0, 100_000_000),
		PrevOwned:  qint(r, "prevOwned", 0, 0, 100_000_000),
		RawCost:    qfloat(r, "rawCost", 0, 0, 1e9),
		PrevCost:   qfloat(r, "prevCost", 0, 0, 1e9),
		Bought:     qint(r, "bought", 0, 0, 10_000_000),
		BoughtCost: qfloat(r, "boughtCost", 0, 0, 1e9),
		MountKg:    tripCapacity(r),
		Trips:      qint(r, "trips", 1, 1, 50),
	}
	resp := planResponse{Now: time.Now().Unix(), Source: planSource(r), Names: map[string]string{}}
	resp.NamesLoaded = s.d.Names != nil && s.d.Names.Loaded()
	res, err := calc.Plan(set, in, price)
	if err != nil {
		resp.Error = err.Error()
		return resp
	}
	for _, id := range []string{res.RawID, res.RefID, res.PrevID} {
		if id != "" {
			resp.Names[id] = s.itemName(id)
		}
	}
	resp.Plan = &res
	return resp
}
