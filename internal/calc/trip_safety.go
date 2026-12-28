package calc

import (
	"math"
	"sort"
)

// histAvgPrice is the volume-weighted average price (total silver / items sold)
// over the newest `days` daily points. ok is false without any usable point.
func histAvgPrice(pts []DayPoint, days int) (float64, bool) {
	if len(pts) == 0 || days < 1 {
		return 0, false
	}
	sorted := append([]DayPoint(nil), pts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Day > sorted[j].Day }) // newest first
	if len(sorted) > days {
		sorted = sorted[:days]
	}
	var silver float64
	var vol int64
	for _, p := range sorted {
		if p.Price <= 0 || p.Volume <= 0 {
			continue
		}
		silver += p.Price * float64(p.Volume)
		vol += p.Volume
	}
	if vol <= 0 {
		return 0, false
	}
	return silver / float64(vol), true
}

// safePerDay is the cautious daily volume of a sell city: the 25th percentile of
// the items sold per day over the SalesDays days that end at the newest point.
// A day without sales counts as 0, so a market that trades only now and then
// gets a low figure. active = how many of those days had any sale.
func safePerDay(pts []DayPoint) (safe int64, active int) {
	if len(pts) == 0 {
		return 0, 0
	}
	newest := pts[0].Day
	for _, p := range pts {
		if p.Day > newest {
			newest = p.Day
		}
	}
	vols := make([]float64, SalesDays)
	for _, p := range pts {
		off := newest - p.Day
		if off < 0 || off >= SalesDays || p.Volume <= 0 {
			continue
		}
		if vols[off] == 0 {
			active++
		}
		vols[off] += float64(p.Volume)
	}
	sort.Float64s(vols)
	return int64(math.Round(percentile(vols, 0.25))), active
}

// spread24 is the price swing of the last 24 h in the city: (high - low) / mean,
// in percent. -1 when the history has no usable range (a single point has none).
func spread24(ps []CityPrice) float64 {
	for _, p := range ps {
		h := p
		if p.H != nil {
			h = *p.H
		}
		if h.Mean24 > 0 && h.Hi24 > h.Lo24 && h.Lo24 > 0 {
			return round1(float64(h.Hi24-h.Lo24) / float64(h.Mean24) * 100)
		}
	}
	return -1
}

// rateSafety says how sure it is that `units` sell in the sell city within the
// day. The worst of the checks decides; why lists every check that was not OK.
func rateSafety(ev tripEval, units int, now int64) (level string, why []string, sharePct float64) {
	worst := 0
	why = []string{}
	bump := func(code string, lv int) {
		if lv > 0 {
			why = append(why, code)
		}
		if lv > worst {
			worst = lv
		}
	}
	if !ev.hasVol || ev.safeDay <= 0 {
		bump("volume", 2) // no history of sales: nothing says it sells
	} else {
		sharePct = round1(float64(units) / float64(ev.safeDay) * 100)
		switch {
		case sharePct > SafeShareWarnPct:
			bump("share", 2)
		case sharePct > SafeShareOKPct:
			bump("share", 1)
		}
	}
	if ev.hasVol {
		switch {
		case ev.active < SafeDaysWarn:
			bump("days", 2)
		case ev.active < SafeDaysOK:
			bump("days", 1)
		}
	}
	if ev.spread >= 0 {
		switch {
		case ev.spread > SafeSpreadWarn:
			bump("spread", 2)
		case ev.spread > SafeSpreadOKPct:
			bump("spread", 1)
		}
	}
	if ev.sellSeen > 0 {
		switch age := now - ev.sellSeen; {
		case age > SafeAgeWarnSec:
			bump("age", 2)
		case age > SafeAgeOKSec:
			bump("age", 1)
		}
	}
	switch worst {
	case 0:
		return TripSafeOK, why, sharePct
	case 1:
		return TripSafeWarn, why, sharePct
	}
	return TripSafeRisky, why, sharePct
}
