package web

import (
	"github.com/Tomjerry12345/albion-market-toolkit/internal/book"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/store"
	"net/http"
	"sort"
	"time"
)

type groupView struct {
	book.Group
	ServerName  string `json:"serverName"`
	QualityName string `json:"qualityName"`
	IsCity      bool   `json:"isCity"` // Place is one of the known cities
}

type orderItemView struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	LastSeen int64       `json:"lastSeen"`
	Groups   []groupView `json:"groups"`
}

// bookOrders converts stored rows to book rows, keeping only the given city.
func bookOrders(rows []store.OrderRow, city string) []book.Order {
	out := make([]book.Order, 0, len(rows))
	for _, r := range rows {
		if !inCity(r.LocationID, city) {
			continue
		}
		out = append(out, book.Order{
			Server: r.ServerID, Place: placeOf(r.LocationID), Quality: r.Quality, Side: r.AuctionType,
			Price: r.PriceRaw, Amount: r.Amount, Expires: r.Expires, SeenAt: r.SeenAt,
		})
	}
	return out
}

func (s *Server) orderView(id string, n int, city string) (orderItemView, error) {
	rows, err := s.d.Store.OrdersForItem(id, 8000)
	if err != nil {
		return orderItemView{}, err
	}
	v := orderItemView{ID: id, Name: s.itemName(id), Groups: []groupView{}}
	for _, g := range book.Summarize(bookOrders(rows, city), n, time.Now()) {
		if g.SeenAt > v.LastSeen {
			v.LastSeen = g.SeenAt
		}
		isCity := false
		for _, c := range locations.Cities {
			if c == g.Place {
				isCity = true
			}
		}
		v.Groups = append(v.Groups, groupView{Group: g, ServerName: serverName(g.Server), QualityName: qualityName(g.Quality), IsCity: isCity})
	}
	return v, nil
}

func (s *Server) ordersRecent(w http.ResponseWriter, r *http.Request) {
	n := qint(r, "n", 5, 1, 50)
	limit := qint(r, "limit", 6, 1, 30)
	minutes := qint(r, "minutes", 30, 1, 24*60)
	city := cityParam(r)
	locs, err := s.d.Store.OrderItemLocations(time.Now().Add(-time.Duration(minutes) * time.Minute).Unix())
	if err != nil {
		fail(w, err)
		return
	}
	last := map[string]int64{}
	for _, it := range locs {
		if inCity(it.LocationID, city) && it.LastSeen > last[it.Key] {
			last[it.Key] = it.LastSeen
		}
	}
	keys := make([]string, 0, len(last))
	for k := range last {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if last[keys[i]] != last[keys[j]] {
			return last[keys[i]] > last[keys[j]]
		}
		return keys[i] < keys[j]
	})
	out := []orderItemView{}
	for _, k := range keys {
		if len(out) >= limit {
			break
		}
		v, err := s.orderView(k, n, city)
		if err != nil {
			fail(w, err)
			return
		}
		if len(v.Groups) > 0 {
			out = append(out, v)
		}
	}
	writeJSON(w, out)
}

func (s *Server) ordersItem(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id wajib", http.StatusBadRequest)
		return
	}
	v, err := s.orderView(id, qint(r, "n", 5, 1, 50), cityParam(r))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, v)
}
