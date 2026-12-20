package web

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

type stabEntry struct {
	sig  string
	resp stabResponse
}

type stabResponse struct {
	Now           int64                  `json:"now"`
	NamesLoaded   bool                   `json:"namesLoaded"`
	HistoryPoints int64                  `json:"historyPoints"`
	Days          int                    `json:"days"`
	Hold          int                    `json:"hold"`
	Families      []calc.StabilityFamily `json:"families"`
	Names         map[string]string      `json:"names"`
	BestFamily    string                 `json:"bestFamily,omitempty"`
	Best          *calc.StabilityRow     `json:"best,omitempty"`
}

// stabilityHandler serves GET /api/stability: day-by-day margin of every tier from
// the stored price history, and how steady it is. Query: fam (comma list, empty =
// all), days (period, 3..60), hold (days needed to gather, 0..14) and the
// calculator's settings (ench, rate, daily, bonus, focus, premium, instant, avoid,
// margin). The history only changes when you open price charts in the game, so the
// answer is cached until the number of stored points changes.
func (s *Server) stabilityHandler(w http.ResponseWriter, r *http.Request) {
	count, _ := s.d.Store.HistoryCount()
	loaded := s.d.Names != nil && s.d.Names.Loaded()
	sig := fmt.Sprintf("%d/%v", count, loaded)
	key := r.URL.RawQuery

	s.stabMu.Lock()
	e, ok := s.stabCache[key]
	s.stabMu.Unlock()
	if ok && e.sig == sig {
		e.resp.Now = time.Now().Unix()
		writeJSON(w, e.resp)
		return
	}

	histIDs, err := s.d.Store.HistoryItemIDs()
	if err != nil || histIDs == nil {
		histIDs = map[int]bool{}
	}
	memo := map[string]map[string][]calc.DayPoint{}
	days := func(id string) map[string][]calc.DayPoint {
		if v, ok := memo[id]; ok {
			return v
		}
		v := calc.DailyPrices(s.histPoints(id, histIDs))
		memo[id] = v
		return v
	}
	resp := s.buildStability(r, days)
	resp.NamesLoaded, resp.HistoryPoints = loaded, count

	s.stabMu.Lock()
	if s.stabCache == nil || len(s.stabCache) >= 32 {
		s.stabCache = map[string]stabEntry{}
	}
	s.stabCache[key] = stabEntry{sig: sig, resp: resp}
	s.stabMu.Unlock()
	writeJSON(w, resp)
}

// buildStability reads the question from the query and answers it from the daily series.
func (s *Server) buildStability(r *http.Request, days calc.DaysFn) stabResponse {
	set := parseCalcSettings(r)
	o := calc.StabilityOpts{Days: qint(r, "days", 14, 3, 60), Hold: qint(r, "hold", 3, 0, 14)}
	resp := stabResponse{Now: time.Now().Unix(), Days: o.Days, Hold: o.Hold, Names: map[string]string{}}
	resp.Families = calc.StabilityAll(set, o, days)
	for _, f := range resp.Families {
		for _, row := range f.Rows {
			for _, id := range []string{row.RawID, row.RefID, row.PrevID} {
				if id != "" {
					resp.Names[id] = s.itemName(id)
				}
			}
		}
	}
	if f, row, ok := calc.BestStable(resp.Families); ok {
		resp.BestFamily, resp.Best = f.ID, &row
	}
	return resp
}
