// Package book summarizes the current order book of an item: for each place and
// quality the price range, median and the top few orders on each side.
package book

import (
	"sort"
	"strings"
	"time"
)

// Window is how far back from a group's newest capture an order still counts as
// "current". The pages of one market search arrive within seconds of each other,
// so older rows of the same group are orders from an earlier visit.
const Window = 120 * time.Second

// Order is the input row. Price is silver x 10000.
type Order struct {
	Server  int
	Place   string // city name, or a raw location label
	Quality int
	Side    string // "offer" (sell order) or "request" (buy order)
	Price   int64
	Amount  int
	Expires string
	SeenAt  int64
}

// Entry is one order line. Price is in silver.
type Entry struct {
	Price  int64 `json:"price"`
	Amount int   `json:"amount"`
}

// Side summarizes one side of the book. Prices are silver.
type Side struct {
	Count  int     `json:"count"`
	Min    int64   `json:"min"`
	Max    int64   `json:"max"`
	Median int64   `json:"median"`
	SeenAt int64   `json:"seenAt"` // newest capture of this side
	Top    []Entry `json:"top"`
	// Depth is EVERY current order of this side in book order (cheapest first
	// for offers, highest first for requests); used to price a whole quantity.
	Depth []Entry `json:"-"`
}

// Group is the current book for one server + place + quality.
type Group struct {
	Server  int    `json:"server"`
	Place   string `json:"place"`
	Quality int    `json:"quality"`
	SeenAt  int64  `json:"seenAt"`
	Sell    Side   `json:"sell"` // offers, cheapest first: what you pay to buy
	Buy     Side   `json:"buy"`  // requests, highest first: what you get if you sell
}

type key struct {
	server  int
	place   string
	quality int
}

// Summarize builds the current book per (server, place, quality). Expired orders
// are skipped; of the rest only those within Window of the newest capture of the
// same group and side are kept. n is the number of top orders listed per side.
func Summarize(orders []Order, n int, now time.Time) []Group {
	if n < 1 {
		n = 5
	}
	type bucket struct {
		rows []Order
		max  int64
	}
	groups := map[key]map[string]*bucket{}
	for _, o := range orders {
		if expired(o.Expires, now) || o.Price <= 0 {
			continue
		}
		k := key{o.Server, o.Place, o.Quality}
		if groups[k] == nil {
			groups[k] = map[string]*bucket{}
		}
		b := groups[k][o.Side]
		if b == nil {
			b = &bucket{}
			groups[k][o.Side] = b
		}
		b.rows = append(b.rows, o)
		if o.SeenAt > b.max {
			b.max = o.SeenAt
		}
	}

	var out []Group
	for k, sides := range groups {
		g := Group{Server: k.server, Place: k.place, Quality: k.quality}
		for typ, b := range sides {
			var cur []Order
			for _, o := range b.rows {
				if o.SeenAt >= b.max-int64(Window/time.Second) {
					cur = append(cur, o)
				}
			}
			if b.max > g.SeenAt {
				g.SeenAt = b.max
			}
			switch typ {
			case "offer":
				g.Sell = side(cur, n, true, b.max)
			case "request":
				g.Buy = side(cur, n, false, b.max)
			}
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SeenAt != out[j].SeenAt {
			return out[i].SeenAt > out[j].SeenAt
		}
		if out[i].Place != out[j].Place {
			return out[i].Place < out[j].Place
		}
		if out[i].Quality != out[j].Quality {
			return out[i].Quality < out[j].Quality
		}
		return out[i].Server < out[j].Server
	})
	return out
}

func side(rows []Order, n int, ascending bool, seen int64) Side {
	if len(rows) == 0 {
		return Side{}
	}
	sort.Slice(rows, func(i, j int) bool {
		if ascending {
			return rows[i].Price < rows[j].Price
		}
		return rows[i].Price > rows[j].Price
	})
	s := Side{Count: len(rows), SeenAt: seen}
	prices := make([]int64, len(rows))
	for i, r := range rows {
		prices[i] = r.Price / 10000
	}
	lo, hi := prices[0], prices[0]
	for _, p := range prices {
		if p < lo {
			lo = p
		}
		if p > hi {
			hi = p
		}
	}
	s.Min, s.Max = lo, hi
	sorted := append([]int64(nil), prices...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	m := len(sorted) / 2
	if len(sorted)%2 == 1 {
		s.Median = sorted[m]
	} else {
		s.Median = (sorted[m-1] + sorted[m]) / 2
	}
	for i := 0; i < len(rows); i++ {
		e := Entry{Price: prices[i], Amount: rows[i].Amount}
		s.Depth = append(s.Depth, e)
		if i < n {
			s.Top = append(s.Top, e)
		}
	}
	return s
}

// expired reports whether an order's Expires timestamp (UTC, "2006-01-02T15:04:05"
// with optional fraction / Z) is already in the past. Unparseable = not expired.
func expired(exp string, now time.Time) bool {
	if exp == "" {
		return false
	}
	if i := strings.IndexAny(exp, ".Z+"); i > 0 {
		exp = exp[:i]
	}
	t, err := time.Parse("2006-01-02T15:04:05", exp)
	if err != nil {
		return false
	}
	return t.Before(now.UTC())
}
