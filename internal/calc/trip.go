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

// TripInput is the request.
type TripInput struct {
	CapacityKg float64 // what one trip can carry
	Budget     int64   // silver you bring; 0 = no limit
	SellDays   float64 // days of sales a sell city may absorb (default 1)
	MinTier    int     // default 2
	MaxTier    int     // default 8
	From, To   string  // fix the buy / sell city ("" = any)
	Top        int     // rows in Rank (default 25)
}

// TripLine is one cargo on one route.
type TripLine struct {
	Kind   string `json:"kind"`
	Family string `json:"family"`
	Tier   int    `json:"tier"`
	Ench   int    `json:"ench"`
	ItemID string `json:"itemId"` // the item that is sold
	RawID  string `json:"rawId,omitempty"`
	PrevID string `json:"prevId,omitempty"`
	Buy    string `json:"buy"`
	Sell   string `json:"sell"`

	Units      int     `json:"units"`               // items (raw/refined) or crafts (refine)
	RawUnits   int     `json:"rawUnits,omitempty"`  // refine: raw to buy
	PrevUnits  int     `json:"prevUnits,omitempty"` // refine: lower refined to buy
	KgUnit     float64 `json:"kgUnit"`              // kg carried per unit
	Kg         float64 `json:"kg"`                  // kg used
	CostUnit   int64   `json:"costUnit"`            // silver paid per unit (inputs + station fee)
	NetUnit    int64   `json:"netUnit"`             // silver received per unit, after tax
	ProfitUnit int64   `json:"profitUnit"`
	Cost       int64   `json:"cost"`
	Revenue    int64   `json:"revenue"`
	Profit     int64   `json:"profit"`
	ProfitKg   float64 `json:"profitKg"`
	MarginPct  float64 `json:"marginPct"`

	Limit     string `json:"limit"`
	Est       bool   `json:"est"`   // a price is a history estimate
	Short     bool   `json:"short"` // a book could not cover every unit
	PerDay    int64  `json:"perDay"`
	HasVolume bool   `json:"hasVolume"`
}

// TripRoute is a full load for one route.
type TripRoute struct {
	Buy      string     `json:"buy"`
	Sell     string     `json:"sell"`
	Lines    []TripLine `json:"lines"`
	Kg       float64    `json:"kg"`
	CapKg    float64    `json:"capKg"`
	Cost     int64      `json:"cost"`
	Revenue  int64      `json:"revenue"`
	Profit   int64      `json:"profit"`
	ProfitKg float64    `json:"profitKg"`
}

// TripBrief is a route in the comparison list.
type TripBrief struct {
	Buy    string  `json:"buy"`
	Sell   string  `json:"sell"`
	Profit int64   `json:"profit"`
	Cost   int64   `json:"cost"`
	Kg     float64 `json:"kg"`
	Lines  int     `json:"lines"`
}

// TripResult is the whole analysis.
type TripResult struct {
	CapacityKg float64     `json:"capacityKg"`
	Budget     int64       `json:"budget"`
	SellDays   float64     `json:"sellDays"`
	Candidates int         `json:"candidates"` // cargos that have any price at all
	Cities     []string    `json:"cities"`
	Rank       []TripLine  `json:"rank"`
	Route      *TripRoute  `json:"route,omitempty"`
	Routes     []TripBrief `json:"routes"`
}

type tripIn struct {
	id  string
	per float64 // units of this input per unit of cargo
	kg  float64
}

type tripCand struct {
	kind   string
	fam    string
	tier   int
	ench   int
	sellID string
	rawID  string
	prevID string
	ins    []tripIn
	fee    float64
	kg     float64 // kg per unit on the buy leg
	maxU   int     // units that fit
}

type tripEval struct {
	ok        bool
	cost, net float64 // per unit, quoted at maxU units
	buyAvail  int     // units the buy city can supply
	sellBook  int     // units the sell city's book covers (-1 = no limit)
	dayCap    int     // units allowed by the sales per day (-1 = unknown)
	est       bool
	short     bool
	perDay    int64
	hasVol    bool
}

type tripEnv struct {
	set     Settings
	in      TripInput
	price   PriceFn
	days    func(id string) map[string][]DayPoint
	now     int64
	memo    map[string][]CityPrice
	dayMemo map[string]map[string][]DayPoint
}

func (e *tripEnv) ps(id string) []CityPrice {
	if v, ok := e.memo[id]; ok {
		return v
	}
	v := e.price(id)
	e.memo[id] = v
	return v
}

func (e *tripEnv) dayPts(id, city string) []DayPoint {
	m, ok := e.dayMemo[id]
	if !ok {
		if e.days != nil {
			m = e.days(id)
		}
		e.dayMemo[id] = m
	}
	return m[city]
}

func (e *tripEnv) skipCity(c string) bool { return e.set.AvoidRisky && c == RiskyCity }

// quote one eval of candidate c on route a -> b at n cargo units.
func (e *tripEnv) eval(c *tripCand, a, b string, n int) tripEval {
	var ev tripEval
	if n < 1 {
		return ev
	}
	cost := c.fee
	ev.buyAvail = n
	for _, in := range c.ins {
		need := units(in.per * float64(n))
		q := buyQuote(onlyCity(e.ps(in.id), a), need)
		if q == nil || q.Price <= 0 {
			return tripEval{}
		}
		cost += in.per * float64(q.Price)
		if av := int(math.Floor(float64(need-q.Short)/in.per + 1e-9)); av < ev.buyAvail {
			ev.buyAvail = av
		}
		if q.Short > 0 {
			ev.short = true
		}
		if q.Est > 0 || q.Avg {
			ev.est = true
		}
	}
	sq := sellQuote(onlyCity(e.ps(c.sellID), b), e.set.SellInstant, n)
	if sq == nil || sq.Price <= 0 {
		return tripEval{}
	}
	ev.net = float64(sq.Price) * (1 - e.set.SellCost())
	ev.cost = cost
	ev.sellBook = n - sq.Short
	if sq.Short > 0 {
		ev.short = true
	}
	if sq.Est > 0 || sq.Avg {
		ev.est = true
	}
	pd, _, _, hv := medianPerDay(e.dayPts(c.sellID, b), e.now)
	ev.perDay, ev.hasVol = pd, hv
	ev.dayCap = -1
	if hv {
		ev.dayCap = int(math.Floor(float64(pd) * e.in.SellDays))
	}
	ev.ok = true
	return ev
}

// unitsFor is how many units may be carried, and what stopped it.
func (ev tripEval) unitsFor(maxU int, cost float64, budget int64) (int, string) {
	u, why := maxU, LimitKg
	if ev.buyAvail < u {
		u, why = ev.buyAvail, LimitStock
	}
	if ev.sellBook >= 0 && ev.sellBook < u {
		u, why = ev.sellBook, LimitBook
	}
	if ev.dayCap >= 0 && ev.dayCap < u {
		u, why = ev.dayCap, LimitSales
	}
	if budget > 0 && cost > 0 {
		if b := int(math.Floor(float64(budget) / cost)); b < u {
			u, why = b, LimitBudget
		}
	}
	if u < 0 {
		u = 0
	}
	return u, why
}

// line re-quotes the chosen number of units and builds the result line.
func (e *tripEnv) line(c *tripCand, a, b string, u int, why string) (TripLine, bool) {
	ev := e.eval(c, a, b, u)
	if !ev.ok {
		return TripLine{}, false
	}
	costU, netU := int64(math.Round(ev.cost)), int64(math.Round(ev.net))
	if netU <= costU {
		return TripLine{}, false
	}
	l := TripLine{
		Kind: c.kind, Family: c.fam, Tier: c.tier, Ench: c.ench, ItemID: c.sellID,
		RawID: c.rawID, PrevID: c.prevID, Buy: a, Sell: b,
		Units: u, KgUnit: c.kg, Kg: math.Round(c.kg*float64(u)*100) / 100,
		CostUnit: costU, NetUnit: netU, ProfitUnit: netU - costU,
		Cost: costU * int64(u), Revenue: netU * int64(u),
		Limit: why, Est: ev.est, Short: ev.short, PerDay: ev.perDay, HasVolume: ev.hasVol,
	}
	l.Profit = l.Revenue - l.Cost
	if c.kg > 0 {
		l.ProfitKg = math.Round(float64(l.ProfitUnit)/c.kg*10) / 10
	}
	if l.Cost > 0 {
		l.MarginPct = math.Round(float64(l.Profit)/float64(l.Cost)*1000) / 10
	}
	if c.kind == TripRefine {
		for _, in := range c.ins {
			n := units(in.per * float64(u))
			if in.id == c.rawID {
				l.RawUnits = n
			} else {
				l.PrevUnits = n
			}
		}
	}
	return l, true
}

func (e *tripEnv) candidates() []*tripCand {
	var out []*tripCand
	fams := Families
	if len(e.set.Families) > 0 {
		keep := map[string]bool{}
		for _, id := range e.set.Families {
			keep[id] = true
		}
		fams = nil
		for _, f := range Families {
			if keep[f.ID] {
				fams = append(fams, f)
			}
		}
	}
	rrr := e.set.RRR(e.set.BonusCity)
	for _, f := range fams {
		ench := e.set.Enchant
		if !f.Enchantable {
			ench = 0
		}
		for t := e.in.MinTier; t <= e.in.MaxTier; t++ {
			rec, ok := RecipeFor(t)
			if !ok {
				continue
			}
			kg := UnitKg(t)
			if kg <= 0 {
				continue
			}
			rawID, refID := ItemID(f.Raw, t, ench), ItemID(f.Refined, t, ench)
			add := func(c *tripCand) {
				c.fam, c.tier, c.ench = f.ID, t, ench
				for _, in := range c.ins {
					c.kg += in.per * in.kg
				}
				if c.kg > 0 {
					c.maxU = int(math.Floor(e.in.CapacityKg/c.kg + 1e-9))
				}
				if c.maxU >= 1 {
					out = append(out, c)
				}
			}
			add(&tripCand{kind: TripRaw, sellID: rawID, rawID: rawID, ins: []tripIn{{rawID, 1, kg}}})
			add(&tripCand{kind: TripRefined, sellID: refID, ins: []tripIn{{refID, 1, kg}}})
			ins := []tripIn{{rawID, float64(rec.Raw) * (1 - rrr), kg}}
			prevID := PrevRefinedID(f, t, ench)
			if rec.Prev > 0 && prevID != "" {
				ins = append(ins, tripIn{prevID, float64(rec.Prev) * (1 - rrr), UnitKg(t - 1)})
			}
			add(&tripCand{kind: TripRefine, sellID: refID, rawID: rawID, prevID: prevID, ins: ins,
				fee: StationFee(t, ench, e.set.StationRate)})
		}
	}
	return out
}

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
	res := TripResult{CapacityKg: in.CapacityKg, Budget: in.Budget, SellDays: in.SellDays,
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
