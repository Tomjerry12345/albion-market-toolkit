package calc

import (
	"math"
	"sort"
)

// PlanStockSale is one city a held input (raw or refined of the tier below)
// could be sold in, instead of refining it.
type PlanStockSale struct {
	City   string `json:"city"`
	Price  int64  `json:"price"`  // per unit, averaged over the units held
	Top    int64  `json:"top"`    // the best single order
	Short  int    `json:"short"`  // units the orders do not cover
	Avg    bool   `json:"avg"`    // a history average, not a live order
	SeenAt int64  `json:"seenAt"` // when that price was captured
	Count  int    `json:"count"`

	Net   int64 `json:"net"`   // per unit after tax (and setup fee)
	Total int64 `json:"total"` // Owned x Net

	BasisKnown bool    `json:"basisKnown"` // the cost of the stock was given
	Profit     int64   `json:"profit"`     // Total - what the stock cost
	ProfitPct  float64 `json:"profitPct"`

	PerDay     int64   `json:"perDay"`
	HasVolume  bool    `json:"hasVolume"`
	VolDays    int     `json:"volDays"`
	VolAgeDays int     `json:"volAgeDays"`
	SellDays   float64 `json:"sellDays"` // Owned / PerDay

	BestPrice bool `json:"bestPrice"` // highest price per unit
	MostSold  bool `json:"mostSold"`  // most items sold per day
}

// PlanStock is one held input and every city it could be sold in.
type PlanStock struct {
	ID    string          `json:"id"`
	Label string          `json:"label"` // "raw" or "prev"
	Owned int             `json:"owned"`
	Cost  float64         `json:"cost"` // average silver paid per unit (0 = unknown)
	Rows  []PlanStockSale `json:"rows"`
}

// PlanStockSales lists, for each held input of a plan that is not finished (or
// that is not worth finishing), every city that buys it, highest price first,
// with items sold per day and the proceeds of selling the whole stock there.
// Prices follow the plan's selling method (instant: buy orders; else sell order).
func PlanStockSales(set Settings, res PlanResult, rawCost, prevCost float64, price PriceFn, dayFn func(id string) map[string][]DayPoint, now int64) []PlanStock {
	if res.Complete && res.Verdict != PlanStop {
		return nil
	}
	var out []PlanStock
	for _, x := range []struct {
		it    PlanItem
		cost  float64
		label string
	}{{res.Raw, rawCost, "raw"}, {res.Prev, prevCost, "prev"}} {
		it := x.it
		if it.ID == "" || it.Owned <= 0 {
			continue
		}
		ps := price(it.ID)
		days := dayFn(it.ID)
		tbl := PlanStock{ID: it.ID, Label: x.label, Owned: it.Owned, Cost: x.cost, Rows: []PlanStockSale{}}
		seen := map[string]bool{}
		for _, p := range ps {
			if seen[p.City] || (set.AvoidRisky && p.City == RiskyCity) {
				continue
			}
			seen[p.City] = true
			q := sellQuote(onlyCity(ps, p.City), set.SellInstant, it.Owned)
			if q == nil {
				continue
			}
			r := PlanStockSale{City: q.City, Price: q.Price, Top: q.Top, Short: q.Short, Avg: q.Avg, SeenAt: q.SeenAt, Count: q.Count}
			r.Net = round(float64(q.Price) * (1 - set.SellCost()))
			r.Total = r.Net * int64(it.Owned)
			if x.cost > 0 {
				basis := round(x.cost * float64(it.Owned))
				r.BasisKnown = true
				r.Profit = r.Total - basis
				if basis > 0 {
					r.ProfitPct = math.Round(float64(r.Profit)/float64(basis)*1000) / 10
				}
			}
			r.PerDay, r.VolDays, r.VolAgeDays, r.HasVolume = medianPerDay(days[q.City], now)
			if r.HasVolume && r.PerDay > 0 {
				r.SellDays = math.Round(float64(it.Owned)/float64(r.PerDay)*10) / 10
			}
			tbl.Rows = append(tbl.Rows, r)
		}
		sort.SliceStable(tbl.Rows, func(i, j int) bool {
			if tbl.Rows[i].Price != tbl.Rows[j].Price {
				return tbl.Rows[i].Price > tbl.Rows[j].Price
			}
			return tbl.Rows[i].City < tbl.Rows[j].City
		})
		if len(tbl.Rows) == 0 {
			continue
		}
		tbl.Rows[0].BestPrice = true
		bi := -1
		for i, r := range tbl.Rows {
			if r.HasVolume && r.PerDay > 0 && (bi < 0 || r.PerDay > tbl.Rows[bi].PerDay) {
				bi = i
			}
		}
		if bi >= 0 {
			tbl.Rows[bi].MostSold = true
		}
		out = append(out, tbl)
	}
	return out
}
