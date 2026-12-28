package calc

import (
	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
	"math"
	"sort"
)

// CityPrice is what the book looks like for one item in one city right now.
type CityPrice struct {
	City          string `json:"city"`
	Offer         int64  `json:"offer"` // lowest sell order, silver (0 = none)
	OfferN        int    `json:"offerN"`
	OfferSeenAt   int64  `json:"offerSeenAt"`
	Request       int64  `json:"request"` // highest buy order, silver (0 = none)
	RequestN      int    `json:"requestN"`
	RequestSeenAt int64  `json:"requestSeenAt"`
	// Avg marks a price that is a recent AVERAGE from price history (not a live
	// order). Offer and Request then hold the same average, N the items sold.
	Avg bool `json:"avg"`
	// Order-book depth behind Offer / Request (every live order, best first); empty
	// for history averages. Lets a quantity be priced by walking the book.
	// History only (Avg): Latest = price of the newest point(s), Mean24 = average
	// over the last 24 h, Lo24/Hi24 = cheapest/dearest hourly point in that window.
	// Offer (what you PAY) = the higher of Latest and Mean24, Request (what you
	// GET) = the lower, so estimates never look better than they are.
	Latest, Mean24, Lo24, Hi24 int64
	OfferDepth                 []book.Entry `json:"-"`
	RequestDepth               []book.Entry `json:"-"`

	// The game only lets the client read YOUR OWN orders; other players' orders
	// arrive encrypted. So a live book is often just 1-2 orders of yours and says
	// nothing about the rest. When history exists for the same city it is kept
	// here (what you PAY / what you GET, conservative) and used to price the units
	// the visible orders cannot cover, instead of pretending they do not exist.
	HistOffer, HistRequest int64 `json:"-"`
	// Vol24 (history entries) = items sold in the last 24 h; HistVol is the same
	// figure carried onto the live-order entry of the city. It is how many units
	// history can vouch for: the units a partly readable book cannot cover are
	// only priced from history up to that many (see fillHist). 0 = unknown.
	Vol24, HistVol int64 `json:"-"`
	// OfferHist / RequestHist: this side has NO readable order at all, so
	// Offer / Request (and N, SeenAt) were taken from history.
	OfferHist, RequestHist bool `json:"-"`
	// H is the full history entry of this city (set only on live-order entries),
	// so the screen can show orders and history side by side.
	H *CityPrice `json:"-"`
}

// HistView is the history estimate shown next to a live-order price.
type HistView struct {
	Price  int64 `json:"price"` // what you pay (buying) / get (selling), conservative
	Latest int64 `json:"latest"`
	Mean   int64 `json:"mean"`
	Lo     int64 `json:"lo"`
	Hi     int64 `json:"hi"`
	Count  int   `json:"count"` // items sold behind it
	SeenAt int64 `json:"seenAt"`
}

func histView(h *CityPrice, buying bool) *HistView {
	if h == nil {
		return nil
	}
	v := &HistView{Price: h.Request, Latest: h.Latest, Mean: h.Mean24, Lo: h.Lo24, Hi: h.Hi24, Count: h.RequestN, SeenAt: h.RequestSeenAt}
	if buying {
		v.Price, v.Count, v.SeenAt = h.Offer, h.OfferN, h.OfferSeenAt
	}
	return v
}

// PriceFn returns the current book of an item in every city that has data.
type PriceFn func(itemID string) []CityPrice

// Quote is the price picked for one role, with the city it comes from.
type Quote struct {
	City   string `json:"city"`
	Price  int64  `json:"price"`
	SeenAt int64  `json:"seenAt"`
	Count  int    `json:"count"` // orders behind this price (or items sold, if Avg)
	Avg    bool   `json:"avg"`   // price is a history average, not a live order
	// Price is the AVERAGE per unit for Units units, walking the order book (a
	// big quantity eats through the cheapest orders). Top is the best single
	// order; Short = units the book does not have (they are priced at the worst
	// listed order, so the real cost is higher still).
	Top   int64 `json:"top"`
	Units int   `json:"units"`
	Short int   `json:"short"`
	// Est = units priced from the history estimate because the readable orders
	// (only yours) do not cover them. Not a warning of missing supply.
	Est int `json:"est"`
	// Hist = the city's history estimate, shown beside live-order prices.
	Hist *HistView `json:"hist,omitempty"`
	// History estimates only: newest price, 24 h average and 24 h price range.
	Latest int64 `json:"latest"`
	Mean   int64 `json:"mean"`
	Lo     int64 `json:"lo"`
	Hi     int64 `json:"hi"`
	// Alt is the runner-up (second best city) for the same role. It is only set
	// when the best city is RiskyCity, so the screen can show a safer alternative
	// next to the risky first choice. Never set on the alternative itself.
	Alt *Quote `json:"alt,omitempty"`
}

// RiskyCity is the city whose best price is shown together with the second-best
// city: Caerleon is the free-for-all PvP city, so a trip there can cost you the
// goods. The numbers still use the best price; Alt is information only.
const RiskyCity = "Caerleon"

// units rounds a quantity up to whole items (at least 1).
func units(x float64) int {
	n := int(math.Ceil(x - 1e-9))
	if n < 1 {
		return 1
	}
	return n
}

// fill is the average price per unit of n units taken from an order book,
// best order first. No depth (a history average, or no order list) = the top
// price for every unit. Units beyond the listed orders are priced at the worst
// listed order and reported as short.
func fill(depth []book.Entry, top int64, n int) (avg float64, short int) {
	if n < 1 {
		n = 1
	}
	if len(depth) == 0 {
		return float64(top), 0
	}
	rem := n
	var sum float64
	var last int64
	for _, e := range depth {
		if rem <= 0 {
			break
		}
		take := e.Amount
		if take < 1 {
			take = 1
		}
		if take > rem {
			take = rem
		}
		sum += float64(take) * float64(e.Price)
		rem -= take
		last = e.Price
	}
	if rem > 0 {
		sum += float64(rem) * float64(last)
		short = rem
	}
	return sum / float64(n), short
}

// bookAmount is the number of items on offer across a list of orders.
func bookAmount(depth []book.Entry) int {
	n := 0
	for _, e := range depth {
		if e.Amount < 1 {
			n++
		} else {
			n += e.Amount
		}
	}
	return n
}

// FullBookOrders is how many readable orders on one side make a book the WHOLE
// market of that city, not just your own orders. The game only opens your own
// orders to the client, so a book of 1-2 orders is partial; a book with this
// many is the real list. Units a whole book cannot cover are simply not on the
// market: they are reported as short, never made up from history (which is
// usually cheaper than the asks and would make the missing supply look cheap).
const FullBookOrders = 10

// histVolume is how many units history can vouch for in this city (0 = unknown):
// the items sold there in the last 24 h.
func (p CityPrice) histVolume() int64 {
	if p.Avg {
		return p.Vol24
	}
	return p.HistVol
}

// fillHist is fill for a book that may be only partly readable. The readable
// orders are walked first; the units they cannot cover are priced at the history
// estimate (est = how many) instead of being counted as missing supply, but only
// as many as history vouches for (vol = items sold in the last 24 h; 0 = unknown,
// no limit): beyond that nothing shows the units exist at all, so they are
// reported as short and priced no better than the last readable order (buying:
// at least it; selling: at most it). topIsHist = the side has no readable order
// at all (top itself is the history value). orders = how many live orders the
// side has: from FullBookOrders on the book is complete, so it behaves like fill
// (short units, priced at the last order). Without a history estimate it also
// behaves exactly like fill.
func fillHist(depth []book.Entry, top int64, n int, hist int64, topIsHist bool, orders int, vol int64, buying bool) (avg float64, short, est int) {
	if n < 1 {
		n = 1
	}
	// vouch splits w units into those history stands for and those it does not
	vouch := func(w int) (e, sh int) {
		if vol <= 0 || int64(w) <= vol {
			return w, 0
		}
		return int(vol), w - int(vol)
	}
	if topIsHist && top > 0 {
		e, sh := vouch(n)
		return float64(top), sh, e
	}
	if orders >= FullBookOrders {
		avg, short = fill(depth, top, n)
		return avg, short, 0
	}
	if len(depth) == 0 && vol > 0 { // a city known only from history
		e, sh := vouch(n)
		return float64(top), sh, e
	}
	if hist <= 0 || len(depth) == 0 {
		avg, short = fill(depth, top, n)
		return avg, short, 0
	}
	rem := n
	var sum float64
	for _, e := range depth {
		if rem <= 0 {
			break
		}
		take := e.Amount
		if take < 1 {
			take = 1
		}
		if take > rem {
			take = rem
		}
		sum += float64(take) * float64(e.Price)
		rem -= take
	}
	if rem > 0 {
		e, sh := vouch(rem)
		unproven := hist
		if last := depth[len(depth)-1].Price; (buying && last > unproven) || (!buying && last < unproven) {
			unproven = last
		}
		sum += float64(e)*float64(hist) + float64(sh)*float64(unproven)
		est, short = e, sh
	}
	return sum / float64(n), short, est
}

// betterQuote: fewer missing units first, then the better price (lower when
// buying, higher when selling).
func betterQuote(a, b Quote, buying bool) bool {
	if a.Short != b.Short {
		return a.Short < b.Short
	}
	if buying {
		return a.Price < b.Price
	}
	return a.Price > b.Price
}

// sellQuote picks the best city to sell n units in. Selling instantly walks the
// buy orders; a sell order is listed at the lowest offer (no depth involved).
func sellQuote(ps []CityPrice, instant bool, n int) *Quote {
	var best *Quote
	var all []Quote
	for _, p := range ps {
		q := Quote{City: p.City, Top: p.Offer, SeenAt: p.OfferSeenAt, Count: p.OfferN, Avg: p.Avg, Units: n}
		avg := float64(p.Offer)
		if instant || p.Avg { // a history estimate has no order sides: sell at its lower value
			q = Quote{City: p.City, Top: p.Request, SeenAt: p.RequestSeenAt, Count: p.RequestN, Avg: p.Avg, Units: n}
			avg, q.Short, q.Est = fillHist(p.RequestDepth, p.Request, n, p.HistRequest, p.RequestHist, p.RequestN, p.histVolume(), false)
		} else if p.HistRequest > 0 {
			// Sell order: you list at the lowest offer, but only your own offers are
			// readable, so the real lowest offer can be lower than the visible one.
			// Never price above what history says you can get.
			switch {
			case p.OfferHist:
				avg, q.Top, q.Est = float64(p.HistRequest), p.HistRequest, n
			case p.HistRequest < p.Offer && bookAmount(p.OfferDepth) < n:
				avg, q.Top, q.Est = float64(p.HistRequest), p.HistRequest, n
			}
		}
		q.Latest, q.Mean, q.Lo, q.Hi = p.Latest, p.Mean24, p.Lo24, p.Hi24
		q.Hist = histView(p.H, false)
		q.Price = round(avg)
		if q.Top > 0 {
			all = append(all, q)
			if best == nil || betterQuote(q, *best, false) {
				c := q
				best = &c
			}
		}
	}
	attachAlt(best, all, false)
	return best
}

// buyQuote picks the cheapest city to buy n units in, walking the sell orders.
// When that city is RiskyCity the next cheapest one is attached as Alt.
func buyQuote(ps []CityPrice, n int) *Quote {
	var best *Quote
	list := buyList(ps, n)
	for _, q := range list {
		if best == nil || betterQuote(q, *best, true) {
			c := q
			best = &c
		}
	}
	attachAlt(best, list, true)
	return best
}

// attachAlt sets best.Alt to the best quote of another city, but only when best
// itself is in RiskyCity. all holds every candidate quote (best included); the
// runner-up is chosen with the same ordering as the best one, so it is the true
// second best. Without any other city Alt stays nil.
func attachAlt(best *Quote, all []Quote, buying bool) {
	if best == nil || best.City != RiskyCity {
		return
	}
	var alt *Quote
	for _, q := range all {
		if q.City == RiskyCity {
			continue
		}
		if alt == nil || betterQuote(q, *alt, buying) {
			c := q
			alt = &c
		}
	}
	best.Alt = alt
}

// buyList is every city's cost of buying n units (cheapest first, cities that
// can cover all n units before those that cannot).
func buyList(ps []CityPrice, n int) []Quote {
	out := []Quote{}
	for _, p := range ps {
		if p.Offer > 0 {
			avg, short, est := fillHist(p.OfferDepth, p.Offer, n, p.HistOffer, p.OfferHist, p.OfferN, p.histVolume(), true)
			out = append(out, Quote{City: p.City, Price: round(avg), Top: p.Offer, SeenAt: p.OfferSeenAt, Count: p.OfferN, Avg: p.Avg, Units: n, Short: short, Est: est, Hist: histView(p.H, true),
				Latest: p.Latest, Mean: p.Mean24, Lo: p.Lo24, Hi: p.Hi24})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return betterQuote(out[i], out[j], true) })
	return out
}

// citiesWithoutOffer are the cities that have no usable sell offer yet: the
// cheapest place may be one of them.
func citiesWithoutOffer(ps []CityPrice, skipRisky bool) []string {
	have := map[string]bool{}
	for _, p := range ps {
		if p.Offer > 0 {
			have[p.City] = true
		}
	}
	out := []string{}
	for _, c := range locations.Cities {
		if skipRisky && c == RiskyCity {
			continue // not a place the person wants to go: no "check it first" hint
		}
		if !have[c] {
			out = append(out, c)
		}
	}
	return out
}
