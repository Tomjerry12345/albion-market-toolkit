package calc

import (
	"math"
)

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
	sellPrice := float64(sq.Price)
	if e.in.SellAvgDays > 0 {
		if avg, ok := histAvgPrice(e.dayPts(c.sellID, b), e.in.SellAvgDays); ok {
			sellPrice, ev.sellAvg = avg, true
		}
	}
	ev.net = sellPrice * (1 - e.set.SellCost())
	ev.cost = cost
	ev.sellSeen = sq.SeenAt
	ev.sellBook = n - sq.Short
	if sq.Short > 0 {
		ev.short = true
	}
	if sq.Est > 0 || sq.Avg {
		ev.est = true
	}
	pts := e.dayPts(c.sellID, b)
	pd, _, _, hv := medianPerDay(pts, e.now)
	ev.perDay, ev.hasVol = pd, hv
	ev.spread = spread24(onlyCity(e.ps(c.sellID), b))
	ev.dayCap = -1
	if hv {
		ev.safeDay, ev.active = safePerDay(pts)
		base := float64(pd)
		if e.in.VolShare > 0 {
			base = float64(ev.safeDay) * e.in.VolShare / 100
		}
		ev.dayCap = int(math.Floor(base * e.in.SellDays))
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
		SellAvg: ev.sellAvg,
	}
	l.Profit = l.Revenue - l.Cost
	l.Safe, l.SafeWhy, l.SharePct = rateSafety(ev, u, e.now)
	l.SafeDay, l.ActiveDays, l.Spread24 = ev.safeDay, ev.active, ev.spread
	l.AgeH = -1
	if ev.sellSeen > 0 {
		age := e.now - ev.sellSeen
		if age < 0 {
			age = 0
		}
		l.AgeH = math.Round(float64(age)/360) / 10
	}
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
