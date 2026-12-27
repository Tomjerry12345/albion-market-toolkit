package web

import (
	_ "embed"
	"encoding/json"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// recipes.json: food and potion recipes generated from ao-data/ao-bin-dumps (items.json).
//
//go:embed recipes.json
var craftRecipesJSON []byte

type craftRecipe struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Tier   int     `json:"tier"`
	Ench   int     `json:"ench"`
	Out    int     `json:"out"`
	Silver int     `json:"silver"`
	Kg     float64 `json:"kg"`
	Mats   []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		N    int    `json:"n"`
		Ret  bool   `json:"ret"`
	} `json:"mats"`
}

type craftPrice struct {
	City    string `json:"city"`
	Offer   int64  `json:"offer"`
	Request int64  `json:"request"`
	Avg     bool   `json:"avg"`
	Vol24   int64  `json:"vol24"`
}

// craftHandler serves GET /api/craft. Without id it lists the recipes; with id
// it also returns the local prices of the product and its ingredients.
func (s *Server) craftHandler(w http.ResponseWriter, r *http.Request) {
	var all []craftRecipe
	if err := json.Unmarshal(craftRecipesJSON, &all); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		for i := range all {
			all[i].Name = s.itemName(all[i].ID)
		}
		writeJSON(w, map[string]any{"recipes": all})
		return
	}
	if id == "all" {
		src := planSource(r)
		have, histIDs := s.priceSources(src)
		price, _ := s.priceFn(src, have, histIDs)
		kind := r.URL.Query().Get("kind")
		list := []craftRecipe{}
		prices := map[string][]craftPrice{}
		// daily[item][day][city] = average price of that day, last 7 days
		daily := map[string]map[int64]map[string]int64{}
		nDays := qint(r, "days", 0, 0, 30)
		withDays := nDays > 0
		since := time.Now().Unix()/86400 - int64(nDays)
		addDaily := func(it string) {
			daily[it] = map[int64]map[string]int64{}
			for city, pts := range calc.DailyPrices(s.histPoints(it, histIDs)) {
				for _, p := range pts {
					if p.Day < since || p.Price <= 0 {
						continue
					}
					if daily[it][p.Day] == nil {
						daily[it][p.Day] = map[string]int64{}
					}
					daily[it][p.Day][city] = int64(math.Round(p.Price))
				}
			}
		}
		add := func(it string) {
			if _, ok := prices[it]; ok {
				return
			}
			prices[it] = []craftPrice{}
			if withDays {
				addDaily(it)
			}
			for _, p := range price(it) {
				prices[it] = append(prices[it], craftPrice{p.City, p.Offer, p.Request, p.Avg, max(p.Vol24, p.HistVol)})
			}
		}
		for _, rec := range all {
			if rec.Kind != kind {
				continue
			}
			rec.Name = s.itemName(rec.ID)
			add(rec.ID)
			for i := range rec.Mats {
				rec.Mats[i].Name = s.itemName(rec.Mats[i].ID)
				add(rec.Mats[i].ID)
			}
			list = append(list, rec)
		}
		quotes := map[string]craftQuote{}
		for _, rec := range list {
			quotes[rec.ID] = quoteRecipe(r, rec, price)
		}
		trip := map[string][]craftCargo{}
		if r.URL.Query().Get("cap") != "" {
			days := func(id string) map[string][]calc.DayPoint { return calc.DailyPrices(s.histPoints(id, histIDs)) }
			for _, rec := range list {
				trip[rec.ID] = cargoOptions(r, rec, price, days)
			}
		}
		writeJSON(w, map[string]any{"recipes": list, "prices": prices, "daily": daily, "quotes": quotes, "trip": trip})
		return
	}
	for _, rec := range all {
		if rec.ID != id {
			continue
		}
		src := planSource(r)
		have, histIDs := s.priceSources(src)
		price, _ := s.priceFn(src, have, histIDs)
		ids := []string{rec.ID}
		rec.Name = s.itemName(rec.ID)
		for i := range rec.Mats {
			rec.Mats[i].Name = s.itemName(rec.Mats[i].ID)
			ids = append(ids, rec.Mats[i].ID)
		}
		prices := map[string][]craftPrice{}
		for _, it := range ids {
			list := []craftPrice{}
			for _, p := range price(it) {
				vol := p.Vol24
				if p.HistVol > vol {
					vol = p.HistVol
				}
				list = append(list, craftPrice{p.City, p.Offer, p.Request, p.Avg, vol})
			}
			prices[it] = list
		}
		writeJSON(w, map[string]any{"recipe": rec, "prices": prices, "quote": quoteRecipe(r, rec, price)})
		return
	}
	http.NotFound(w, r)
}

type craftQuote struct {
	Buy  map[string]*calc.Quote `json:"buy"`
	Sell []*calc.Quote          `json:"sell"`
	Mats map[string]*calc.Quote `json:"mats"` // best sale of each ingredient (gather mode)
}

// quoteRecipe prices `crafts` crafts of rec with the refining price rules.
func quoteRecipe(r *http.Request, rec craftRecipe, price func(string) []calc.CityPrice) craftQuote {
	q := r.URL.Query()
	crafts := qint(r, "crafts", 1, 1, 100000)
	rrr, _ := strconv.ParseFloat(q.Get("rrr"), 64)
	if rrr < 0 || rrr >= 1 {
		rrr = 0
	}
	list := func(id string) []calc.CityPrice {
		var out []calc.CityPrice
		for _, p := range price(id) {
			if q.Get("safe") != "1" || p.City != "Caerleon" {
				out = append(out, p)
			}
		}
		return out
	}
	res := craftQuote{Buy: map[string]*calc.Quote{}, Sell: []*calc.Quote{}, Mats: map[string]*calc.Quote{}}
	for _, m := range rec.Mats {
		keep := 1.0
		if m.Ret {
			keep = 1 - rrr
		}
		need := int(math.Ceil(float64(crafts*m.N) * keep))
		for _, p := range list(m.ID) {
			if sq := calc.CraftSell(p, q.Get("instant") == "1", need); sq != nil {
				if best := res.Mats[m.ID]; best == nil || sq.Price > best.Price {
					res.Mats[m.ID] = sq
				}
			}
		}
		// "own" = stock already held, as ID:qty,ID:qty; only the rest is bought
		rest := need
		for _, kv := range strings.Split(q.Get("own"), ",") {
			if id, v, ok := strings.Cut(kv, ":"); ok && id == m.ID {
				if have, _ := strconv.Atoi(v); have > 0 {
					rest = max(need-have, 0)
				}
			}
		}
		if b := calc.CraftBuy(list(m.ID), rest); b != nil {
			res.Buy[m.ID] = b
		}
	}
	for _, p := range list(rec.ID) {
		if s := calc.CraftSell(p, q.Get("instant") == "1", crafts*rec.Out); s != nil {
			res.Sell = append(res.Sell, s)
		}
	}
	return res
}

// craftCargo is one product carried to one sell city.
type craftCargo struct {
	City  string            `json:"city"`
	Max   int               `json:"max"`   // units the safe volume and the capacity allow
	Sell  float64           `json:"sell"`  // silver per unit, before tax
	Buy   float64           `json:"buy"`   // ingredients per unit, after return
	Short bool              `json:"short"` // Max was lowered to what the order book holds
	From  map[string]string `json:"from"`  // ingredient id -> buy city
}

func cargoOptions(r *http.Request, rec craftRecipe, price func(string) []calc.CityPrice, days calc.DaysFn) []craftCargo {
	q := r.URL.Query()
	num := func(k string) float64 { v, _ := strconv.ParseFloat(q.Get(k), 64); return v }
	from, to, safe := q.Get("from"), q.Get("to"), q.Get("safe") == "1"
	rrr, avg := num("rrr"), int(num("avg"))
	tripDays, share := num("tdays"), num("share")
	if tripDays <= 0 {
		tripDays = 1
	}
	if share <= 0 {
		share = 100
	}
	out := []craftCargo{}
	if rec.Kg <= 0 || rec.Out <= 0 {
		return out
	}
	series := days(rec.ID)
	for _, p := range price(rec.ID) {
		if p.City == from || (to != "" && p.City != to) || (safe && p.City == "Caerleon") {
			continue
		}
		units := int(math.Min(float64(calc.CraftSafeDay(series[p.City]))*tripDays*share/100, num("cap")/rec.Kg))
		if units < 1 {
			continue
		}
		// Lower the load until the order books can fill it: the buy orders of
		// the product and the sell orders of every ingredient.
		short := false
		for units >= 1 {
			c := craftCargo{City: p.City, Max: units, Short: short, From: map[string]string{}}
			fit := units // largest load the books hold, as far as seen so far
			if avg > 0 {
				v, ok := calc.CraftHistAvg(series[p.City], avg)
				if !ok {
					break
				}
				c.Sell = v
			} else {
				sq := calc.CraftSell(p, q.Get("instant") == "1", units)
				if sq == nil {
					break
				}
				c.Sell = float64(sq.Price)
				if sq.Short > 0 {
					fit = min(fit, units-sq.Short)
				}
			}
			crafts := int(math.Ceil(float64(units) / float64(rec.Out)))
			total, full := float64(crafts*rec.Silver)+float64(crafts)*num("fee"), true
			for _, m := range rec.Mats {
				keep := 1.0
				if m.Ret {
					keep = 1 - rrr
				}
				need := int(math.Ceil(float64(crafts*m.N) * keep))
				var list []calc.CityPrice
				for _, mp := range price(m.ID) {
					if (from == "" || mp.City == from) && !(safe && mp.City == "Caerleon") {
						list = append(list, mp)
					}
				}
				b := calc.CraftBuy(list, need)
				if b == nil {
					full = false
					break
				}
				if b.Short > 0 {
					can := int(float64(need-b.Short) / (float64(m.N) * keep))
					fit = min(fit, can*rec.Out)
				}
				c.From[m.ID] = b.City
				total += float64(need) * float64(b.Price)
			}
			if !full {
				break
			}
			if fit < units {
				units, short = fit, true
				continue
			}
			// divide by the units carried, so a partly used craft is paid in full
			c.Buy = total / float64(units)
			out = append(out, c)
			break
		}
	}
	return out
}
