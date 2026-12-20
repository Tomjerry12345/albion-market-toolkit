package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
)

type checkItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Tier  int    `json:"tier"`
	Kind  string `json:"kind"`  // raw | refined
	Known bool   `json:"known"` // id exists in items.txt (history is stored by number)
	// Checked: city -> unix time the item's price chart was last opened there.
	// A city that is missing was never checked.
	Checked map[string]int64 `json:"checked"`
}

type checkFamily struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Note  string      `json:"note,omitempty"`
	Items []checkItem `json:"items"`
}

type checkResponse struct {
	Now         int64         `json:"now"`
	NamesLoaded bool          `json:"namesLoaded"`
	CurrentCity string        `json:"currentCity"` // city the game says you are in ("" = not in a city)
	Cities      []string      `json:"cities"`
	Ench        int           `json:"ench"`
	Families    []checkFamily `json:"families"`
}

// checklistHandler serves GET /api/checklist: for every resource of the refining
// lines (raw + refined, T2-T8) and every city, when you last opened that item's
// price chart. Query: fam (comma list, empty = all) and ench (0..4). Whether a
// check is "fresh" or "stale" is decided by the page, so the answer does not
// depend on any threshold.
func (s *Server) checklistHandler(w http.ResponseWriter, r *http.Request) {
	ench := qint(r, "ench", 0, 0, 4)
	want := map[string]bool{}
	for _, id := range strings.Split(r.URL.Query().Get("fam"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			want[id] = true
		}
	}
	snap := s.d.Snapshot()
	resp := checkResponse{
		Now:         time.Now().Unix(),
		NamesLoaded: s.d.Names != nil && s.d.Names.Loaded(),
		Cities:      locations.Cities,
		Ench:        ench,
		Families:    []checkFamily{},
	}
	if c, ok := locations.City(snap.LocationID); ok {
		resp.CurrentCity = c
	}

	// albion id -> city -> newest check
	checks := map[int]map[string]int64{}
	if resp.NamesLoaded {
		if rows, err := s.d.Store.HistoryChecks(snap.ServerID); err == nil {
			for _, c := range rows {
				city, ok := locations.City(c.LocationID)
				if !ok {
					continue
				}
				m := checks[c.AlbionID]
				if m == nil {
					m = map[string]int64{}
					checks[c.AlbionID] = m
				}
				if c.SeenAt > m[city] {
					m[city] = c.SeenAt
				}
			}
		}
	}

	for _, f := range calc.Families {
		if len(want) > 0 && !want[f.ID] {
			continue
		}
		cf := checkFamily{ID: f.ID, Name: f.Name, Items: []checkItem{}}
		if ench > 0 && !f.Enchantable {
			cf.Note = "Balok batu tidak punya versi enchant."
			resp.Families = append(resp.Families, cf)
			continue
		}
		first := 2
		if ench > 0 {
			first = 4 // enchanted resources start at T4
		}
		for tier := first; tier <= 8; tier++ {
			for _, k := range []struct{ kind, stem string }{{"raw", f.Raw}, {"refined", f.Refined}} {
				id := calc.ItemID(k.stem, tier, ench)
				it := checkItem{ID: id, Name: s.itemName(id), Tier: tier, Kind: k.kind, Checked: map[string]int64{}}
				if s.d.Names != nil {
					if aid, ok := s.d.Names.Index(id); ok {
						it.Known = true
						for city, at := range checks[aid] {
							it.Checked[city] = at
						}
					}
				}
				cf.Items = append(cf.Items, it)
			}
		}
		resp.Families = append(resp.Families, cf)
	}
	writeJSON(w, resp)
}
