package web

import (
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
	"net/http"
	"sort"
	"strings"
)

// cityParam reads the optional ?city= filter. A city outside the known list is
// treated as "no filter" so a stale value never hides everything.
func cityParam(r *http.Request) string {
	c := strings.TrimSpace(r.URL.Query().Get("city"))
	for _, k := range locations.Cities {
		if strings.EqualFold(c, k) {
			return k
		}
	}
	return ""
}

// inCity reports whether a location id belongs to the city ("" = any location).
func inCity(locationID, city string) bool {
	if city == "" {
		return true
	}
	c, ok := locations.City(locationID)
	return ok && c == city
}

type searchHit struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	LastSeen int64  `json:"lastSeen"`
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	city := cityParam(r)
	hits := map[string]*searchHit{}
	if rows, err := s.d.Store.OrderItemLocations(0); err == nil {
		for _, it := range rows {
			if !inCity(it.LocationID, city) {
				continue
			}
			h := hits[it.Key]
			if h == nil {
				h = &searchHit{ID: it.Key, Name: s.itemName(it.Key)}
				hits[it.Key] = h
			}
			if it.LastSeen > h.LastSeen {
				h.LastSeen = it.LastSeen
			}
		}
	}
	out := []*searchHit{}
	for _, h := range hits {
		if q == "" || strings.Contains(strings.ToLower(h.ID), q) || strings.Contains(strings.ToLower(h.Name), q) {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen != out[j].LastSeen {
			return out[i].LastSeen > out[j].LastSeen
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > 25 {
		out = out[:25]
	}
	writeJSON(w, out)
}

type cityView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Items    int    `json:"items"`
	LastSeen int64  `json:"lastSeen"`
}

// cities lists every known city with how many items have orders there, so the
// page can offer a city filter (cities without data are listed with 0 items).
func (s *Server) cities(w http.ResponseWriter, _ *http.Request) {
	items := map[string]map[string]bool{}
	seen := map[string]int64{}
	if rows, err := s.d.Store.OrderItemLocations(0); err == nil {
		for _, it := range rows {
			c, ok := locations.City(it.LocationID)
			if !ok {
				continue
			}
			if items[c] == nil {
				items[c] = map[string]bool{}
			}
			items[c][it.Key] = true
			if it.LastSeen > seen[c] {
				seen[c] = it.LastSeen
			}
		}
	}
	out := make([]cityView, 0, len(locations.Cities))
	for _, c := range locations.Cities {
		out = append(out, cityView{ID: c, Name: c, Items: len(items[c]), LastSeen: seen[c]})
	}
	writeJSON(w, out)
}

// ---- orders ----------------------------------------------------------------
