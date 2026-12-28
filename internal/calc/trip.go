package calc

import (
	"errors"
	"math"
	"sort"
)

// Trip analysis: what is worth carrying on ONE trip with a limited carrying
// capacity (kg). Items weigh differently (a T8 weighs 5x a T4), so the fair
// yardstick is silver of profit per kg, and the number of items that fit differs
// per item. Every candidate is limited by the smallest of: what fits (kg), what
// the buy city has, what the sell city can take (its book, and items sold per
// day) and the silver you bring.
//
// Three kinds of cargo (enchant = Settings.Enchant for all of them):
//   - raw:     buy the raw in one city, sell it in another
//   - refined: buy the refined in one city, sell it in another
//   - refine:  buy the inputs (net of the return rate), refine, sell the refined.
//     The weight that counts is that of the inputs, which are heavier than the
//     product.
//
// Two views: Rank gives every candidate its own best route as if the whole trip
// were spent on it; Route fills the capacity with a MIX of candidates for one
// route (buy city -> sell city), best silver per kg first.

// Kinds of cargo.
const (
	TripRaw     = "raw"
	TripRefined = "refined"
	TripRefine  = "refine"
)

// Limits that decided how many units a line carries.
const (
	LimitKg     = "kg"     // the load is full
	LimitStock  = "stock"  // the buy city does not have more
	LimitBook   = "book"   // the sell city's buy orders do not cover more
	LimitSales  = "sales"  // more than the days of sales allowed in the sell city
	LimitBudget = "budget" // out of silver
)

// Certainty that a cargo SELLS (the "Kepastian laku" badge). The worst of four
// checks decides: share of the safe daily volume, days with sales, 24 h price
// spread and age of the sell city's data.
const (
	TripSafeOK    = "ok"
	TripSafeWarn  = "warn"
	TripSafeRisky = "risky"

	SafeShareOKPct   = 30.0 // units carried as % of the safe daily volume
	SafeShareWarnPct = 60.0
	SafeDaysOK       = 5 // days with sales, of the last SalesDays (7)
	SafeDaysWarn     = 3
	SafeSpreadOKPct  = 15.0 // (24 h high - low) / 24 h mean, in %
	SafeSpreadWarn   = 35.0
	SafeAgeOKSec     = 6 * 3600 // age of the sell city's data
	SafeAgeWarnSec   = 24 * 3600
)

// Trip analyses the trip. days returns the daily series of an item per city (may be nil).
func Trip(set Settings, in TripInput, price PriceFn, days func(id string) map[string][]DayPoint, now int64) (TripResult, error) {
	if in.CapacityKg <= 0 {
		return TripResult{}, errors.New("Kapasitas trip harus lebih dari 0 (isi Max Load mount).")
	}
	if in.SellDays <= 0 {
		in.SellDays = 1
	}
	if in.MinTier < 2 {
		in.MinTier = 2
	}
	if in.MaxTier < in.MinTier || in.MaxTier > 8 {
		in.MaxTier = 8
	}
	if in.Top < 1 {
		in.Top = 25
	}
	e := &tripEnv{set: set, in: in, price: price, days: days, now: now,
		memo: map[string][]CityPrice{}, dayMemo: map[string]map[string][]DayPoint{}}
	res := TripResult{CapacityKg: in.CapacityKg, Budget: in.Budget, SellDays: in.SellDays, VolShare: in.VolShare,
		Cities: []string{}, Rank: []TripLine{}, Routes: []TripBrief{}}
	cands := e.candidates()

	citySet := map[string]bool{}
	for _, c := range cands {
		ids := []string{c.sellID}
		for _, i := range c.ins {
			ids = append(ids, i.id)
		}
		for _, id := range ids {
			for _, p := range e.ps(id) {
				if !e.skipCity(p.City) {
					citySet[p.City] = true
				}
			}
		}
	}
	for c := range citySet {
		res.Cities = append(res.Cities, c)
	}
	sort.Strings(res.Cities)

	type pair struct{ a, b string }
	var pairs []pair
	for _, a := range res.Cities {
		for _, b := range res.Cities {
			if a == b || (in.From != "" && a != in.From) || (in.To != "" && b != in.To) {
				continue
			}
			pairs = append(pairs, pair{a, b})
		}
	}

	// standalone evaluation of every candidate on every route
	evals := make([][]tripEval, len(pairs))
	for pi, p := range pairs {
		evals[pi] = make([]tripEval, len(cands))
		for ci, c := range cands {
			evals[pi][ci] = e.eval(c, p.a, p.b, c.maxU)
		}
	}
	priced := map[int]bool{}
	for pi := range pairs {
		for ci := range cands {
			if evals[pi][ci].ok {
				priced[ci] = true
			}
		}
	}
	res.Candidates = len(priced)

	// ---- ranking: each candidate on its own best route
	var rank []TripLine
	for ci, c := range cands {
		var best *TripLine
		for pi, p := range pairs {
			ev := evals[pi][ci]
			if !ev.ok || ev.net <= ev.cost {
				continue
			}
			u, why := ev.unitsFor(c.maxU, ev.cost, in.Budget)
			if u < 1 {
				continue
			}
			if l, ok := e.line(c, p.a, p.b, u, why); ok && (best == nil || l.Profit > best.Profit) {
				lc := l
				best = &lc
			}
		}
		if best != nil {
			rank = append(rank, *best)
		}
	}
	sort.SliceStable(rank, func(i, j int) bool {
		if rank[i].Profit != rank[j].Profit {
			return rank[i].Profit > rank[j].Profit
		}
		return rank[i].ProfitKg > rank[j].ProfitKg
	})
	if len(rank) > in.Top {
		rank = rank[:in.Top]
	}
	if rank != nil {
		res.Rank = rank
	}

	// ---- mixed load per route
	var best *TripRoute
	for pi, p := range pairs {
		r := e.fill(cands, evals[pi], p.a, p.b)
		if r == nil || r.Profit <= 0 {
			continue
		}
		res.Routes = append(res.Routes, TripBrief{Buy: r.Buy, Sell: r.Sell, Profit: r.Profit, Cost: r.Cost, Kg: r.Kg, Lines: len(r.Lines)})
		if best == nil || r.Profit > best.Profit {
			best = r
		}
	}
	sort.SliceStable(res.Routes, func(i, j int) bool { return res.Routes[i].Profit > res.Routes[j].Profit })
	if len(res.Routes) > 8 {
		res.Routes = res.Routes[:8]
	}
	res.Route = best
	return res, nil
}

// fill loads one route: best silver per kg first, until the capacity, the silver
// or the market runs out. Stock in a buy city and the sales per day of a sell
// city are shared by the lines that use the same item.
func (e *tripEnv) fill(cands []*tripCand, evs []tripEval, a, b string) *TripRoute {
	type item struct {
		ci int
		pk float64
	}
	var order []item
	for ci, c := range cands {
		ev := evs[ci]
		if !ev.ok || ev.net <= ev.cost || c.kg <= 0 {
			continue
		}
		order = append(order, item{ci, (ev.net - ev.cost) / c.kg})
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].pk > order[j].pk })

	buyPool := map[string]int{}
	sellPool := map[string]int{}
	poolOf := func(m map[string]int, id string, init func() int) int {
		if v, ok := m[id]; ok {
			return v
		}
		v := init()
		m[id] = v
		return v
	}
	remKg, remBudget := e.in.CapacityKg, e.in.Budget
	route := &TripRoute{Buy: a, Sell: b, CapKg: e.in.CapacityKg, Lines: []TripLine{}}
	for _, it := range order {
		c, ev := cands[it.ci], evs[it.ci]
		u := int(math.Floor(remKg/c.kg + 1e-9))
		why := LimitKg
		if cap, w := ev.unitsFor(u, ev.cost, remBudget); cap < u {
			u, why = cap, w
		}
		for _, in := range c.ins {
			avail := poolOf(buyPool, in.id, func() int {
				n := int(math.Floor(e.in.CapacityKg / in.kg))
				if n < 1 {
					return 0
				}
				q := buyQuote(onlyCity(e.ps(in.id), a), n)
				if q == nil || q.Price <= 0 {
					return 0
				}
				return n - q.Short
			})
			if av := int(math.Floor(float64(avail)/in.per + 1e-9)); av < u {
				u, why = av, LimitStock
			}
		}
		if ev.sellBook >= 0 || ev.dayCap >= 0 {
			avail := poolOf(sellPool, c.sellID, func() int {
				v := ev.sellBook
				if ev.dayCap >= 0 && (v < 0 || ev.dayCap < v) {
					v = ev.dayCap
				}
				return v
			})
			if avail >= 0 && avail < u {
				u = avail
				why = LimitSales
				if ev.dayCap < 0 || ev.sellBook < ev.dayCap {
					why = LimitBook
				}
			}
		}
		if u < 1 {
			continue
		}
		l, ok := e.line(c, a, b, u, why)
		if !ok {
			continue
		}
		if e.in.Budget > 0 && l.Cost > remBudget && l.CostUnit > 0 { // the real price was higher than the estimate
			u = int(remBudget / l.CostUnit)
			if u < 1 {
				continue
			}
			if l, ok = e.line(c, a, b, u, LimitBudget); !ok {
				continue
			}
		}
		for _, in := range c.ins {
			buyPool[in.id] -= units(in.per * float64(l.Units))
		}
		if v, ok := sellPool[c.sellID]; ok && v >= 0 {
			sellPool[c.sellID] = v - l.Units
		}
		remKg -= l.Kg
		if e.in.Budget > 0 {
			remBudget -= l.Cost
		}
		route.Lines = append(route.Lines, l)
		route.Kg += l.Kg
		route.Cost += l.Cost
		route.Revenue += l.Revenue
		route.Profit += l.Profit
	}
	if len(route.Lines) == 0 {
		return nil
	}
	route.Kg = math.Round(route.Kg*100) / 100
	if route.Kg > 0 {
		route.ProfitKg = math.Round(float64(route.Profit)/route.Kg*10) / 10
	}
	return route
}
