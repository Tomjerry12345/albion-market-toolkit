package calc

import (
	"math"
	"sort"
)

// SalesDays is how many of the newest daily points the "sold per day" figure
// of a city is the median of.
const SalesDays = 7

// PlanSale is one city a plan's refined item could be sold in.
type PlanSale struct {
	City   string `json:"city"`
	Price  int64  `json:"price"`  // per unit, averaged over the plan's target amount
	Top    int64  `json:"top"`    // the best single order
	Short  int    `json:"short"`  // units of the target the orders do not cover
	Avg    bool   `json:"avg"`    // a history average, not a live order
	SeenAt int64  `json:"seenAt"` // when that price was captured
	Count  int    `json:"count"`  // orders behind the price

	Net          int64   `json:"net"`          // per unit after tax (and setup fee)
	RevenueTotal int64   `json:"revenueTotal"` // target x Net
	Profit       int64   `json:"profit"`       // what the plan earns if sold here (see ProfitOK)
	MarginPct    float64 `json:"marginPct"`
	ProfitOK     bool    `json:"profitOk"` // the plan is fully priced, so a profit can be stated

	// FloorPrice is the lowest price per unit (averaged over the target, like
	// Price) at which the plan still earns the target margin in this city
	// (FloorMargin, percent of the capital; 0 = just break even). Undercutting
	// below it leaves less than that. FloorRoomPct is how far Price may still
	// fall to reach it (negative: Price is already below it). Only when ProfitOK.
	// FloorRelists is how many extra times the order was assumed to be placed
	// anew (each pays the setup fee again). The fee is figured at the final,
	// lowest price for every listing, while the earlier ones were placed higher
	// and paid more: the real floor is a little above FloorPrice.
	FloorRelists int     `json:"floorRelists"`
	FloorOK      bool    `json:"floorOk"`
	FloorPrice   int64   `json:"floorPrice"`
	FloorMargin  float64 `json:"floorMargin"`
	FloorRoomPct float64 `json:"floorRoomPct"`

	PerDay     int64   `json:"perDay"`     // median items sold per day in this city
	HasVolume  bool    `json:"hasVolume"`  // history has daily points for this city
	VolDays    int     `json:"volDays"`    // how many days that median covers
	VolAgeDays int     `json:"volAgeDays"` // days since the newest of them
	SellDays   float64 `json:"sellDays"`   // target / PerDay: days the city's market needs to take it all

	Chosen bool `json:"chosen"` // the city the plan itself sells in
}

// PlanSales lists every city that prices the plan's refined item, the highest
// price first, with how much sells there per day and what the plan would earn
// by selling there. Prices follow the plan's own selling method (instant sale
// to buy orders, or a sell order); profit uses the plan's costs, so it equals
// the plan's profit for the chosen city. days is the refined item's daily
// series per city (it may be nil), now is the current unix time, relists the
// number of times the sell order is expected to be cancelled and placed anew
// (0 = placed once); it only moves the lowest price, and only for sell orders.
func PlanSales(set Settings, res PlanResult, prices []CityPrice, days map[string][]DayPoint, now int64, relists int) []PlanSale {
	if res.Target < 1 {
		return nil
	}
	var out []PlanSale
	seen := map[string]bool{}
	for _, p := range prices {
		if seen[p.City] || (set.AvoidRisky && p.City == RiskyCity) {
			continue
		}
		seen[p.City] = true
		q := sellQuote(onlyCity(prices, p.City), set.SellInstant, res.Target)
		if q == nil {
			continue
		}
		s := PlanSale{City: q.City, Price: q.Price, Top: q.Top, Short: q.Short, Avg: q.Avg,
			SeenAt: q.SeenAt, Count: q.Count}
		s.Net = round(float64(q.Price) * (1 - set.SellCost()))
		s.RevenueTotal = round(float64(s.Net) * float64(res.Target))
		if res.Verdict != PlanNone && len(res.Missing) == 0 {
			s.ProfitOK = true
			s.Profit = s.RevenueTotal - res.FeeTotal - res.Capital
			if res.Capital > 0 {
				s.MarginPct = math.Round(float64(s.Profit)/float64(res.Capital)*1000) / 10
			}
		}
		if s.ProfitOK {
			// target margin m (a share of the capital), the way the plan's verdict
			// reads it: Profit >= m x Capital, i.e.
			// Target x floor x (1 - sell cost - setup fee x relists) = fee + capital x (1 + m)
			m := math.Max(set.TargetMargin, 0) / 100
			cost := set.SellCost()
			if !set.SellInstant && relists > 0 {
				s.FloorRelists = relists
				cost += SetupFeeRate * float64(relists) // one more setup fee per new order
			}
			if denom := float64(res.Target) * (1 - cost); denom > 0 {
				s.FloorOK, s.FloorMargin = true, m*100
				s.FloorPrice = int64(math.Ceil((float64(res.FeeTotal)+float64(res.Capital)*(1+m))/denom - 1e-9))
				if s.Price > 0 {
					s.FloorRoomPct = math.Round(float64(s.Price-s.FloorPrice)/float64(s.Price)*1000) / 10
				}
			}
		}
		s.PerDay, s.VolDays, s.VolAgeDays, s.HasVolume = medianPerDay(days[q.City], now)
		if s.HasVolume && s.PerDay > 0 {
			s.SellDays = math.Round(float64(res.Target)/float64(s.PerDay)*10) / 10
		}
		s.Chosen = res.RefSell != nil && res.RefSell.City == q.City
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Price != out[j].Price {
			return out[i].Price > out[j].Price
		}
		return out[i].City < out[j].City
	})
	return out
}

// medianPerDay is the median items sold per day over the newest SalesDays
// points, how many points that was and how many days old the newest is.
func medianPerDay(pts []DayPoint, now int64) (perDay int64, n, age int, ok bool) {
	if len(pts) == 0 {
		return 0, 0, 0, false
	}
	sorted := append([]DayPoint(nil), pts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Day < sorted[j].Day })
	if len(sorted) > SalesDays {
		sorted = sorted[len(sorted)-SalesDays:]
	}
	vols := make([]float64, len(sorted))
	for i, p := range sorted {
		vols[i] = float64(p.Volume)
	}
	sort.Float64s(vols)
	age = int(now/86400 - sorted[len(sorted)-1].Day)
	if age < 0 {
		age = 0
	}
	return int64(math.Round(percentile(vols, 0.5))), len(sorted), age, true
}
