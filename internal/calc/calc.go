// Package calc computes gathering/refining profit from the CURRENT market orders
// captured in the local database. It is pure logic: no I/O, no network.
//
// Rules implemented (verified against the game's published mechanics):
//   - Recipe: T2 = 1 raw; T3..T8 = 2/2/3/4/5/5 raw + 1 refined of the tier below.
//   - Enchanted raw refines into the same enchantment; the refined input is the
//     tier below at the same enchantment, except T4 which takes plain T3.
//     Stone blocks cannot be enchanted (stone is T2-T8, .0 only here).
//   - Resource return rate RRR = PB / (100 + PB), PB = 18 (any city station)
//   - 40 (the resource's bonus city) + 59 (focus) + daily bonus (0/10/20).
//     Inputs actually consumed per craft = (1 - RRR) x recipe.
//   - Station fee = itemValue x 0.1125 x rate / 100 per refined item, with item
//     values T3=8, T4=16 ... T8=256, doubled per enchant level; T2 is exempt.
//   - Selling costs: sales tax 4% (premium) / 8%; a sale through a sell order
//     adds a 2.5% setup fee, an instant sale to a buy order does not.
//
// Prices: you SELL either through a sell order priced at the lowest current offer
// in the best city, or instantly to the highest current buy order; you BUY at the
// lowest current offer (instant buy).
//
// Third option ("upgrade"): instead of selling the refined T(n) you can feed it
// into the craft of refined T(n+1) (which needs T(n+1) raw + 1 refined T(n)).
// All inputs are valued at their opportunity cost (a raw you gathered = what it
// would sell for, net of tax), so the three plans are directly comparable:
// sell raw / refine and sell / refine and upgrade to the next tier.
//
// Not modelled: the "heart" alternative recipes, specialization/focus-point
// budget, journals, transport cost and risk.
package calc

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
)

// Family is one raw -> refined resource line.
type Family struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Raw         string `json:"raw"`     // item id stem of the raw resource, e.g. FIBER
	Refined     string `json:"refined"` // item id stem of the refined resource, e.g. CLOTH
	BonusCity   string `json:"bonusCity"`
	Enchantable bool   `json:"enchantable"`
}

// Families are the five refining lines.
var Families = []Family{
	{ID: "wood", Name: "Kayu → Papan", Raw: "WOOD", Refined: "PLANKS", BonusCity: "Fort Sterling", Enchantable: true},
	{ID: "ore", Name: "Bijih → Batang logam", Raw: "ORE", Refined: "METALBAR", BonusCity: "Thetford", Enchantable: true},
	{ID: "fiber", Name: "Serat → Kain", Raw: "FIBER", Refined: "CLOTH", BonusCity: "Lymhurst", Enchantable: true},
	{ID: "hide", Name: "Kulit mentah → Kulit", Raw: "HIDE", Refined: "LEATHER", BonusCity: "Martlock", Enchantable: true},
	{ID: "rock", Name: "Batu → Balok batu", Raw: "ROCK", Refined: "STONEBLOCK", BonusCity: "Bridgewatch", Enchantable: false},
}

// Recipe is the input of one refine craft (output is always 1 refined item).
type Recipe struct {
	Raw  int `json:"raw"`
	Prev int `json:"prev"` // refined items of the tier below
}

var recipes = map[int]Recipe{
	2: {1, 0}, 3: {2, 1}, 4: {2, 1}, 5: {3, 1}, 6: {4, 1}, 7: {5, 1}, 8: {5, 1},
}

// RecipeFor returns the recipe of a tier (2..8).
func RecipeFor(tier int) (Recipe, bool) {
	r, ok := recipes[tier]
	return r, ok
}

// ItemID builds the game item id, e.g. T4_FIBER or T5_CLOTH_LEVEL1@1.
func ItemID(stem string, tier, ench int) string {
	if ench <= 0 {
		return fmt.Sprintf("T%d_%s", tier, stem)
	}
	return fmt.Sprintf("T%d_%s_LEVEL%d@%d", tier, stem, ench, ench)
}

// PrevRefinedID is the refined input of the tier below ("" for T2).
func PrevRefinedID(f Family, tier, ench int) string {
	if tier <= 2 {
		return ""
	}
	if ench > 0 && tier == 4 { // T4 enchanted takes plain T3
		return ItemID(f.Refined, 3, 0)
	}
	return ItemID(f.Refined, tier-1, ench)
}

// ItemValue is the item value of a refined resource (used for the station fee).
func ItemValue(tier, ench int) float64 {
	v := 4.0 // T2
	for t := 2; t < tier; t++ {
		v *= 2
	}
	for e := 0; e < ench; e++ {
		v *= 2
	}
	return v
}

// StationFee is the usage fee for one craft at a station charging ratePer100
// silver per 100 nutrition. Tier 1-2 items are exempt.
func StationFee(tier, ench int, ratePer100 float64) float64 {
	if tier <= 2 {
		return 0
	}
	return ItemValue(tier, ench) * 0.1125 * ratePer100 / 100
}

// Settings are the user's assumptions.
type Settings struct {
	Focus       bool    // refine with focus
	Premium     bool    // 4% sales tax instead of 8%
	SellInstant bool    // sell instantly to the highest buy order (no setup fee); false = sell order at the lowest offer (+2.5% setup fee)
	BonusCity   bool    // refine in the resource's bonus city
	DailyBonus  int     // daily production bonus points: 0, 10 or 20
	StationRate float64 // station fee, silver per 100 nutrition
	Gather      bool    // true: raw is your own gathering (valued at its best sell price); false: raw is bought
	Enchant     int     // 0..4
	Qty         int     // raw items you have / plan to buy
	// TargetMargin is the minimum gain (percent of the baseline) the buy-price
	// limits aim for; 0 = break-even only.
	TargetMargin float64
	// AvoidRisky drops RiskyCity (Caerleon) from every price list, so raw, refined,
	// lower-tier and upgrade prices are all taken from the other cities only and
	// the whole table is recomputed as if that market did not exist.
	AvoidRisky bool
	// BuyUpRaw (gather mode only): the raw of the NEXT tier, needed by the upgrade
	// plan, is bought at the cheapest sell orders (the book is walked for the exact
	// quantity, no sales tax) instead of being valued at what it would sell for.
	// Buy mode always buys it, so this changes nothing there.
	BuyUpRaw bool
	Families []string
}

// upRawBought reports whether the next-tier raw of the upgrade plan is bought.
func (s Settings) upRawBought() bool { return !s.Gather || s.BuyUpRaw }

// DefaultSettings are used when the request gives no value.
func DefaultSettings() Settings {
	return Settings{Premium: true, StationRate: 300, Gather: true, BonusCity: true, Qty: 100, TargetMargin: 10}
}

// ProductionBonus is the production bonus in points for refining.
func (s Settings) ProductionBonus(bonusCity bool) float64 {
	pb := 18.0
	if bonusCity {
		pb += 40
	}
	if s.Focus {
		pb += 59
	}
	return pb + float64(s.DailyBonus)
}

// RRR is the resource return rate (0..1) when refining in a bonus city or not.
func (s Settings) RRR(bonusCity bool) float64 {
	pb := s.ProductionBonus(bonusCity)
	return pb / (100 + pb)
}

// SetupFeeRate is the fee a sell order costs to place, as a fraction of its
// value. It is paid again every time the order is cancelled and placed anew.
const SetupFeeRate = 0.025

// SellCost is the fraction of a sale lost to tax (+ setup fee for sell orders).
func (s Settings) SellCost() float64 {
	c := 0.08
	if s.Premium {
		c = 0.04
	}
	if !s.SellInstant {
		c += SetupFeeRate
	}
	return c
}

// SellNeed is which side of the book the selling price comes from.
func (s Settings) SellNeed() string {
	if s.SellInstant {
		return NeedRequest
	}
	return NeedOffer
}

// Sides of the order book.
const (
	NeedOffer   = "offer"   // a sell order must exist
	NeedRequest = "request" // a buy order must exist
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

// Verdicts.
const (
	VerdictRefine  = "refine" // refining beats the baseline
	VerdictRaw     = "raw"    // (gather mode) selling the raw directly is better
	VerdictUpgrade = "up"     // refining T(n) and using it to craft T(n+1) beats selling it
	VerdictLoss    = "loss"   // (buy mode) refining loses money
	VerdictNoPrice = "none"   // not enough orders captured yet
)

// Missing says which item still needs which kind of order.
type Missing struct {
	ID   string `json:"id"`
	Need string `json:"need"` // NeedOffer or NeedRequest
}

// Limits are the highest prices you can pay for an input you BUY (everything
// else held fixed) and still come out ahead. Max = break-even (gain 0); Target =
// gain of at least Settings.TargetMargin percent of the baseline. A value <= 0
// means no positive price works.
type Limits struct {
	PrevMax    int64 `json:"prevMax"`
	PrevTarget int64 `json:"prevTarget"`
	RawMax     int64 `json:"rawMax"` // buy mode only
	RawTarget  int64 `json:"rawTarget"`
	// NextRawMax / NextRawTarget (upgrade plan only, when the next-tier raw is
	// bought): the highest price per unit of that raw at which the upgrade still
	// beats selling the raw AND selling the refined (Target also keeps the margin
	// over selling the raw). <= 0 means no positive price works.
	NextRawMax    int64 `json:"nextRawMax"`
	NextRawTarget int64 `json:"nextRawTarget"`
}

// Row is the result for one tier of one family.
type Row struct {
	Tier    int    `json:"tier"`
	Enchant int    `json:"enchant"`
	RawID   string `json:"rawId"`
	RefID   string `json:"refId"`
	PrevID  string `json:"prevId"`
	Recipe  Recipe `json:"recipe"`

	Missing []Missing `json:"missing"`

	RawSell  *Quote  `json:"rawSell"`  // where/at what the raw sells best (gather mode)
	RawBuy   *Quote  `json:"rawBuy"`   // cheapest place to buy the raw (buy mode)
	RefSell  *Quote  `json:"refSell"`  // where/at what the refined sells best
	PrevBuy  *Quote  `json:"prevBuy"`  // cheapest place to buy the previous refined
	RRR      float64 `json:"rrr"`      // return rate used
	Fee      int64   `json:"fee"`      // station fee per craft
	Revenue  int64   `json:"revenue"`  // net silver per refined item sold
	Cost     int64   `json:"cost"`     // expected input cost per craft incl. fee
	PerCraft int64   `json:"perCraft"` // profit per craft (refine vs. raw baseline)

	Qty          int     `json:"qty"`
	Crafts       float64 `json:"crafts"`       // crafts possible with qty raw (returns reused)
	SellRawTotal int64   `json:"sellRawTotal"` // gather mode: value of selling qty raw
	RefineTotal  int64   `json:"refineTotal"`  // value of refining qty raw and selling
	Baseline     int64   `json:"baseline"`     // raw value (gather) or raw purchase cost (buy)
	Gain         int64   `json:"gain"`         // refineTotal - baseline
	GainPerRaw   int64   `json:"gainPerRaw"`
	MarginPct    float64 `json:"marginPct"` // gain / baseline
	Verdict      string  `json:"verdict"`
	// Every city's cheapest offer (cheapest first) for the items you BUY, and the
	// cities with no usable offer yet - so a cheaper place is never overlooked.
	RawBuyList  []Quote  `json:"rawBuyList"` // buy mode only
	RawNoData   []string `json:"rawNoData"`
	PrevBuyList []Quote  `json:"prevBuyList"`
	PrevNoData  []string `json:"prevNoData"`

	// Estimated: some price behind this row is (partly) a history estimate, so the
	// profit numbers are approximate. UpEstimated: same for the upgrade plan.
	Estimated   bool `json:"estimated"`
	UpEstimated bool `json:"upEstimated"`

	BestGain int64 `json:"bestGain"` // gain of the plan the verdict picked (0 for raw / loss)

	Limits   Limits  `json:"limits"`   // buy-price limits for "refine and sell"
	UpLimits Limits  `json:"upLimits"` // buy-price limits for "refine and upgrade"
	Margin   float64 `json:"margin"`   // target margin (percent) the Target limits use

	// Option 3: refine T(n), then use it as the "previous refined" of T(n+1).
	UpAvail      bool      `json:"upAvail"` // a next tier exists for this row
	UpTier       int       `json:"upTier"`
	UpRawID      string    `json:"upRawId"`
	UpRefID      string    `json:"upRefId"`
	UpRecipe     Recipe    `json:"upRecipe"`
	UpMissing    []Missing `json:"upMissing"`
	UpOK         bool      `json:"upOk"`         // prices for the upgrade are complete
	UpRawQuote   *Quote    `json:"upRawQuote"`   // next-tier raw: sells best (gather) / cheapest buy (buy)
	UpRefSell    *Quote    `json:"upRefSell"`    // where/at what the next-tier refined sells best
	UpFee        int64     `json:"upFee"`        // station fee per T(n+1) craft
	UpRevenue    int64     `json:"upRevenue"`    // net silver per T(n+1) refined sold
	UpCrafts     float64   `json:"upCrafts"`     // T(n+1) crafts made from the T(n) refined
	UpRawNeed    float64   `json:"upRawNeed"`    // T(n+1) raw consumed by those crafts
	UpPerRefined int64     `json:"upPerRefined"` // worth of ONE refined T(n) used as ingredient (compare with Revenue)
	UpTotal      int64     `json:"upTotal"`      // net value of the whole chain for qty raw (all inputs but the T(n) raw)
	UpGain       int64     `json:"upGain"`       // UpTotal - Baseline
	UpVsRefine   int64     `json:"upVsRefine"`   // UpTotal - RefineTotal: extra over selling the refined
	UpMarginPct  float64   `json:"upMarginPct"`  // UpGain / Baseline
}

// FamilyResult holds the rows of one family.
type FamilyResult struct {
	Family
	RRR  float64 `json:"rrr"`
	Rows []Row   `json:"rows"`
	Note string  `json:"note,omitempty"`
}

// estimated reports whether any of the quotes is (partly) a history estimate.
func estimated(qs ...*Quote) bool {
	for _, q := range qs {
		if q != nil && (q.Est > 0 || q.Avg) {
			return true
		}
	}
	return false
}

func round(x float64) int64 { return int64(math.Round(x)) }

func computeRow(f Family, tier int, set Settings, price PriceFn) Row {
	rec := recipes[tier]
	ench := set.Enchant
	row := Row{
		Tier: tier, Enchant: ench, Recipe: rec, Qty: set.Qty, Missing: []Missing{}, UpMissing: []Missing{},
		RawBuyList: []Quote{}, PrevBuyList: []Quote{}, RawNoData: []string{}, PrevNoData: []string{},
		RawID:   ItemID(f.Raw, tier, ench),
		RefID:   ItemID(f.Refined, tier, ench),
		PrevID:  PrevRefinedID(f, tier, ench),
		RRR:     set.RRR(set.BonusCity),
		Verdict: VerdictNoPrice,
	}
	rawPrices := price(row.RawID)
	refPrices := price(row.RefID)
	var prevPrices []CityPrice
	if row.PrevID != "" {
		prevPrices = price(row.PrevID)
	}
	// How many units of each item the plan moves; the book is walked for exactly that.
	keep := 1 - row.RRR
	qty := float64(set.Qty)
	crafts := qty / (float64(rec.Raw) * keep)
	rawUnits := units(qty)
	prevUnits := units(qty / float64(rec.Raw)) // crafts x keep: previous refined consumed
	refUnits := units(crafts)
	row.RawSell = sellQuote(rawPrices, set.SellInstant, rawUnits)
	row.RawBuy = buyQuote(rawPrices, rawUnits)
	row.RefSell = sellQuote(refPrices, set.SellInstant, refUnits)
	row.PrevBuy = buyQuote(prevPrices, prevUnits)
	row.PrevBuyList, row.PrevNoData = buyList(prevPrices, prevUnits), citiesWithoutOffer(prevPrices, set.AvoidRisky)
	if !set.Gather {
		row.RawBuyList, row.RawNoData = buyList(rawPrices, rawUnits), citiesWithoutOffer(rawPrices, set.AvoidRisky)
	}

	sellNeed := set.SellNeed()
	if set.Gather {
		if row.RawSell == nil {
			row.Missing = append(row.Missing, Missing{row.RawID, sellNeed})
		}
	} else if row.RawBuy == nil {
		row.Missing = append(row.Missing, Missing{row.RawID, NeedOffer})
	}
	if row.RefSell == nil {
		row.Missing = append(row.Missing, Missing{row.RefID, sellNeed})
	}
	if row.PrevID != "" && row.PrevBuy == nil {
		row.Missing = append(row.Missing, Missing{row.PrevID, NeedOffer})
	}
	if len(row.Missing) > 0 {
		return row
	}

	sellCost := set.SellCost()
	var cRaw float64 // value (gather) or cost (buy) of one raw item
	if set.Gather {
		cRaw = float64(row.RawSell.Price) * (1 - sellCost)
	} else {
		cRaw = float64(row.RawBuy.Price)
	}
	prevCost := 0.0
	if row.PrevBuy != nil {
		prevCost = float64(row.PrevBuy.Price)
	}
	fee := StationFee(tier, ench, set.StationRate)
	revenue := float64(row.RefSell.Price) * (1 - sellCost)
	cost := keep*(float64(rec.Raw)*cRaw+prevCost) + fee

	refineTotal := crafts * (revenue - keep*prevCost - fee)
	baseline := qty * cRaw

	row.Fee = round(fee)
	row.Revenue = round(revenue)
	row.Cost = round(cost)
	row.PerCraft = round(revenue - cost)
	row.Crafts = math.Round(crafts*10) / 10
	if set.Gather {
		row.SellRawTotal = round(baseline)
	}
	row.RefineTotal = round(refineTotal)
	row.Baseline = round(baseline)
	gain := refineTotal - baseline
	row.Gain = round(gain)
	if set.Qty > 0 {
		row.GainPerRaw = round(gain / qty)
	}
	if baseline > 0 {
		row.MarginPct = math.Round(gain/baseline*1000) / 10
	}
	switch {
	case gain > 0:
		row.Verdict = VerdictRefine
	case set.Gather:
		row.Verdict = VerdictRaw
	default:
		row.Verdict = VerdictLoss
	}
	m := set.TargetMargin / 100
	rawN := float64(rec.Raw)
	row.Margin = set.TargetMargin
	if row.PrevID != "" {
		row.Limits.PrevMax = round((revenue-fee)/keep - rawN*cRaw)
		row.Limits.PrevTarget = round((revenue-fee)/keep - (1+m)*rawN*cRaw)
	}
	if !set.Gather {
		row.Limits.RawMax = round((revenue - fee - keep*prevCost) / (rawN * keep))
		row.Limits.RawTarget = round((revenue - fee - keep*prevCost) / ((1 + m) * rawN * keep))
	}
	main := row.RawBuy
	if set.Gather {
		main = row.RawSell
	}
	row.Estimated = estimated(main, row.RefSell, row.PrevBuy)
	computeUpgrade(&row, f, set, price, stepOne{
		keep: keep, prevCost: prevCost, fee: fee, crafts: crafts, baseline: baseline, refineTotal: refineTotal,
		qty: qty, margin: m,
	})
	switch row.Verdict {
	case VerdictRefine:
		row.BestGain = row.Gain
	case VerdictUpgrade:
		row.BestGain = row.UpGain
	}
	return row
}

// stepOne carries the numbers of the first step (refine T(n)) into the upgrade.
type stepOne struct {
	keep, prevCost, fee, crafts, baseline, refineTotal float64
	qty, margin                                        float64
}

// computeUpgrade fills the "refine T(n), then craft T(n+1) with it" option.
//
// Per craft of T(n+1) the expected consumption is keep x (recipe raw of T(n+1)
// + 1 refined T(n)). The refined T(n) comes from step one, so it is not bought;
// the T(n+1) raw is valued at its opportunity cost (gather: net sell price,
// buy: purchase price). Hence, with crafts1 = refined T(n) produced:
//
//	crafts2   = crafts1 / keep
//	perCraft2 = revenue2 - keep x raw2 x cRaw2 - fee2
//	UpTotal   = crafts2 x perCraft2 - crafts1 x (keep x prevCost + fee1)
//
// and UpTotal - RefineTotal = crafts1 x (perCraft2/keep - revenue1): exactly
// "one refined T(n) as ingredient" minus "one refined T(n) sold".
func computeUpgrade(row *Row, f Family, set Settings, price PriceFn, s stepOne) {
	tier, ench := row.Tier, row.Enchant
	row.UpMissing = []Missing{}
	if tier >= 8 || PrevRefinedID(f, tier+1, ench) != row.RefID {
		return
	}
	row.UpAvail = true
	row.UpTier = tier + 1
	row.UpRawID = ItemID(f.Raw, tier+1, ench)
	row.UpRefID = ItemID(f.Refined, tier+1, ench)
	row.UpRecipe = recipes[tier+1]
	rec2 := recipes[tier+1]
	crafts2 := s.crafts / s.keep
	rawPrices := price(row.UpRawID)
	rawUnits2 := units(s.crafts * float64(rec2.Raw))
	if !set.upRawBought() {
		row.UpRawQuote = sellQuote(rawPrices, set.SellInstant, rawUnits2)
		if row.UpRawQuote == nil {
			row.UpMissing = append(row.UpMissing, Missing{row.UpRawID, set.SellNeed()})
		}
	} else {
		row.UpRawQuote = buyQuote(rawPrices, rawUnits2)
		if row.UpRawQuote == nil {
			row.UpMissing = append(row.UpMissing, Missing{row.UpRawID, NeedOffer})
		}
	}
	row.UpRefSell = sellQuote(price(row.UpRefID), set.SellInstant, units(crafts2))
	if row.UpRefSell == nil {
		row.UpMissing = append(row.UpMissing, Missing{row.UpRefID, set.SellNeed()})
	}
	if len(row.UpMissing) > 0 || s.keep <= 0 {
		return
	}

	sellCost := set.SellCost()
	cRaw2 := float64(row.UpRawQuote.Price)
	if !set.upRawBought() {
		cRaw2 *= 1 - sellCost // opportunity cost: what it would sell for, after tax
	}
	fee2 := StationFee(tier+1, ench, set.StationRate)
	revenue2 := float64(row.UpRefSell.Price) * (1 - sellCost)
	perCraft2 := revenue2 - s.keep*float64(rec2.Raw)*cRaw2 - fee2
	total := crafts2*perCraft2 - s.crafts*(s.keep*s.prevCost+s.fee)

	row.UpOK = true
	row.UpEstimated = row.Estimated || estimated(row.UpRawQuote, row.UpRefSell)
	row.UpFee = round(fee2)
	row.UpRevenue = round(revenue2)
	row.UpCrafts = math.Round(crafts2*10) / 10
	row.UpRawNeed = math.Round(s.crafts*float64(rec2.Raw)*10) / 10
	row.UpPerRefined = round(perCraft2 / s.keep)
	// buy-price limits of the upgrade plan: total - (1+m) x baseline >= 0, solved
	// for the previous refined (cost crafts x keep x P) and for the raw (baseline).
	chain := crafts2 * perCraft2
	for i, m := range []float64{0, s.margin} {
		prevLim := round((chain - s.crafts*s.fee - (1+m)*s.baseline) / (s.crafts * s.keep))
		rawLim := round((chain - s.crafts*(s.keep*s.prevCost+s.fee)) / ((1 + m) * s.qty))
		if i == 0 {
			row.UpLimits.PrevMax, row.UpLimits.RawMax = prevLim, rawLim
		} else {
			row.UpLimits.PrevTarget, row.UpLimits.RawTarget = prevLim, rawLim
		}
	}
	if row.PrevID == "" {
		row.UpLimits.PrevMax, row.UpLimits.PrevTarget = 0, 0
	}
	if set.Gather {
		row.UpLimits.RawMax, row.UpLimits.RawTarget = 0, 0
	}
	if set.upRawBought() {
		// Price P of the next-tier raw so that the upgrade just reaches a bar:
		// total(P) = crafts2 x (revenue2 - fee2 - keep x raw2 x P) - cost of step one.
		need := s.crafts * float64(rec2.Raw) // = crafts2 x keep x raw2: units of next-tier raw
		atP := func(bar float64) float64 {
			return (crafts2*(revenue2-fee2) - s.crafts*(s.keep*s.prevCost+s.fee) - bar) / need
		}
		row.UpLimits.NextRawMax = round(math.Min(atP(s.baseline), atP(s.refineTotal)))
		row.UpLimits.NextRawTarget = round(math.Min(atP((1+s.margin)*s.baseline), atP(s.refineTotal)))
	}
	row.UpTotal = round(total)
	row.UpGain = round(total - s.baseline)
	row.UpVsRefine = round(total - s.refineTotal)
	if s.baseline > 0 {
		row.UpMarginPct = math.Round((total-s.baseline)/s.baseline*1000) / 10
	}
	// the upgrade wins when it beats both selling raw and selling the refined
	if total-s.baseline > 0 && total > s.refineTotal {
		row.Verdict = VerdictUpgrade
	}
}

// Compute evaluates every selected family and tier T2-T8.
func Compute(set Settings, price PriceFn) []FamilyResult {
	if set.Qty < 1 {
		set.Qty = 1
	}
	if set.AvoidRisky {
		inner := price
		price = func(itemID string) []CityPrice {
			all := inner(itemID)
			kept := make([]CityPrice, 0, len(all))
			for _, p := range all {
				if p.City != RiskyCity {
					kept = append(kept, p)
				}
			}
			return kept
		}
	}
	want := map[string]bool{}
	for _, id := range set.Families {
		want[id] = true
	}
	var out []FamilyResult
	for _, f := range Families {
		if len(want) > 0 && !want[f.ID] {
			continue
		}
		fr := FamilyResult{Family: f, RRR: set.RRR(set.BonusCity), Rows: []Row{}}
		switch {
		case set.Enchant > 0 && !f.Enchantable:
			fr.Note = "Balok batu tidak punya versi enchant."
		default:
			first := 2
			if set.Enchant > 0 {
				first = 4 // enchanted resources start at T4
			}
			for tier := first; tier <= 8; tier++ {
				fr.Rows = append(fr.Rows, computeRow(f, tier, set, price))
			}
		}
		out = append(out, fr)
	}
	return out
}

// Best finds the row whose chosen plan (refine, or refine + upgrade) has the
// biggest gain over selling the raw.
func Best(res []FamilyResult) (FamilyResult, Row, bool) {
	var bf FamilyResult
	var br Row
	found := false
	for _, fr := range res {
		for _, r := range fr.Rows {
			if r.Verdict != VerdictRefine && r.Verdict != VerdictUpgrade {
				continue
			}
			if !found || r.BestGain > br.BestGain {
				bf, br, found = fr, r, true
			}
		}
	}
	return bf, br, found
}

// OrderPrices turns the stored orders of ONE item into the current book per
// city. Per city it uses quality 1 when present (resources are always Normal),
// then the server whose book was captured most recently.
func OrderPrices(orders []book.Order, now time.Time) []CityPrice {
	groups := book.Summarize(orders, 1, now)
	byCity := map[string][]book.Group{}
	for _, g := range groups {
		byCity[g.Place] = append(byCity[g.Place], g)
	}
	var out []CityPrice
	for city, gs := range byCity {
		hasQ1 := false
		minQ := gs[0].Quality
		for _, g := range gs {
			if g.Quality == 1 {
				hasQ1 = true
			}
			if g.Quality < minQ {
				minQ = g.Quality
			}
		}
		q := minQ
		if hasQ1 {
			q = 1
		}
		var pick *book.Group
		for i := range gs {
			g := &gs[i]
			if g.Quality != q {
				continue
			}
			if pick == nil || g.SeenAt > pick.SeenAt || (g.SeenAt == pick.SeenAt && g.Server < pick.Server) {
				pick = g
			}
		}
		cp := CityPrice{City: city}
		if pick.Sell.Count > 0 {
			cp.Offer, cp.OfferN, cp.OfferSeenAt = pick.Sell.Min, pick.Sell.Count, pick.Sell.SeenAt
			cp.OfferDepth = pick.Sell.Depth
		}
		if pick.Buy.Count > 0 {
			cp.Request, cp.RequestN, cp.RequestSeenAt = pick.Buy.Max, pick.Buy.Count, pick.Buy.SeenAt
			cp.RequestDepth = pick.Buy.Depth
		}
		if cp.Offer > 0 || cp.Request > 0 {
			out = append(out, cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}

// HistPoint is one stored history point of ONE item, with its city resolved.
// Silver is the TOTAL silver traded in the bucket, x 10000 (not a per-item price:
// the unit price is Silver / Amount / 10000). Amount is the items sold in it.
type HistPoint struct {
	City      string
	Quality   int
	Timescale int
	Ts        int64
	Silver    int64
	Amount    int64
	SeenAt    int64
}

// History averaging: start from a city's NEWEST point and add older ones
// (newest first) only until at least HistoryMinVolume items are covered, never
// more than HistoryPoints points. A busy market therefore uses a single, very
// recent point; a quiet one gets a few points so one odd trade cannot decide.
const (
	HistoryPoints    = 3
	HistoryMinVolume = 20
)

// HistoryPrices turns the stored history of ONE item into a price estimate per
// city: quality 1 when present, the finest timescale available. Latest is the
// newest point(s) (rule above), total silver / total items sold; Mean24 averages
// the last 24 h. History has no order sides and trades happen at either end of
// the spread, so the estimate is made conservative: Offer (what you pay) is the
// higher of the two, Request (what you get) the lower. SeenAt is the time of the
// newest point (its bucket start), i.e. the real age of the price.
func HistoryPrices(pts []HistPoint) []CityPrice {
	byCity := map[string][]HistPoint{}
	for _, p := range pts {
		if p.City != "" && p.Silver > 0 && p.Amount > 0 {
			byCity[p.City] = append(byCity[p.City], p)
		}
	}
	var out []CityPrice
	for city, ps := range byCity {
		q, hasQ1 := ps[0].Quality, false
		for _, p := range ps {
			if p.Quality == 1 {
				hasQ1 = true
			}
			if p.Quality < q {
				q = p.Quality
			}
		}
		if hasQ1 {
			q = 1
		}
		ts := -1
		for _, p := range ps {
			if p.Quality == q && (ts < 0 || p.Timescale < ts) {
				ts = p.Timescale
			}
		}
		var use []HistPoint
		for _, p := range ps {
			if p.Quality == q && p.Timescale == ts {
				use = append(use, p)
			}
		}
		sort.Slice(use, func(i, j int) bool { return use[i].Ts > use[j].Ts })
		var sum, vol, n, seen int64
		for _, p := range use { // newest first
			if n >= HistoryPoints || vol >= HistoryMinVolume {
				break
			}
			sum += p.Silver
			vol += p.Amount
			n++
			if p.Ts > seen {
				seen = p.Ts
			}
		}
		// volume-weighted average price = total silver / total items sold
		var avg int64
		if vol > 0 {
			avg = round(float64(sum) / float64(vol) / 10000)
		}
		if avg <= 0 {
			continue
		}
		// the last 24 h (from the newest point): average and hourly price range
		var s24, v24 int64
		var lo, hi float64
		for _, p := range use {
			if p.Ts <= use[0].Ts-86400 {
				break
			}
			s24 += p.Silver
			v24 += p.Amount
			u := float64(p.Silver) / float64(p.Amount) / 10000
			if lo == 0 || u < lo {
				lo = u
			}
			if u > hi {
				hi = u
			}
		}
		mean := avg
		if v24 > 0 {
			mean = round(float64(s24) / float64(v24) / 10000)
		}
		pay, get := avg, avg // never better than the worse of the two readings
		if mean > pay {
			pay = mean
		}
		if mean < get {
			get = mean
		}
		vol24 := v24
		if vol24 <= 0 {
			vol24 = vol
		}
		out = append(out, CityPrice{City: city, Offer: pay, OfferN: int(vol), OfferSeenAt: seen,
			Request: get, RequestN: int(vol), RequestSeenAt: seen, Avg: true,
			Latest: avg, Mean24: mean, Lo24: round(lo), Hi24: round(hi), Vol24: vol24})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}

// MergePrices adds history averages to the live orders. A city with no live
// order simply takes the history price. A city that has live orders keeps them
// (they are the real prices) but also remembers its history estimate: the game
// only reveals your own orders, so the live book is usually incomplete and the
// estimate prices what it cannot cover (and a side with no readable order at all).
func MergePrices(orders, hist []CityPrice) []CityPrice {
	histBy := map[string]CityPrice{}
	for _, h := range hist {
		histBy[h.City] = h
	}
	have := map[string]bool{}
	out := make([]CityPrice, 0, len(orders)+len(hist))
	for _, o := range orders {
		have[o.City] = true
		if h, ok := histBy[o.City]; ok && !o.Avg {
			hc := h
			o.H = &hc
			o.HistOffer, o.HistRequest, o.HistVol = h.Offer, h.Request, h.Vol24
			if o.Offer <= 0 {
				o.Offer, o.OfferN, o.OfferSeenAt, o.OfferHist = h.Offer, h.OfferN, h.OfferSeenAt, true
			}
			if o.Request <= 0 {
				o.Request, o.RequestN, o.RequestSeenAt, o.RequestHist = h.Request, h.RequestN, h.RequestSeenAt, true
			}
		}
		out = append(out, o)
	}
	for _, h := range hist {
		if !have[h.City] {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].City < out[j].City })
	return out
}
