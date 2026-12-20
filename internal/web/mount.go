package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
)

type mountResponse struct {
	Now         int64             `json:"now"`
	NamesLoaded bool              `json:"namesLoaded"`
	Source      string            `json:"source"`
	Names       map[string]string `json:"names"`
	Mount       *calc.MountResult `json:"mount,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// mountHandler serves GET /api/mount: after a delivery, is it cheaper to sell
// the Transport Ox where you stand (and buy another in the next city), to carry
// it with the Travel Planner, or to ride it? Prices come from the orders and
// history stored locally. Query: at (city the ox is in), next (city an ox is
// needed next), tier (3-8), oxqty (number of oxen, default 1), oxKg (item
// weight of one ox, default 15.8 = T3), factor (Travel Planner cost factor,
// default 1), mult (server multiplier, default 1), dist (route distance 1 or
// 2, default 2), tp (the quote the game shows for all oxen, silver; overrides
// the estimate), rideMin and silverMin (minutes to ride, and what a minute is
// worth), src = auto | orders | history, and the calculator's premium, instant
// and avoid settings.
func (s *Server) mountHandler(w http.ResponseWriter, r *http.Request) {
	src := planSource(r)
	set := parseCalcSettings(r)
	in := calc.MountInput{
		Tier:         qint(r, "tier", 4, 3, 8),
		At:           strings.TrimSpace(r.URL.Query().Get("at")),
		Next:         strings.TrimSpace(r.URL.Query().Get("next")),
		Qty:          qint(r, "oxqty", 1, 1, 100),
		OxKg:         qfloat(r, "oxKg", calc.MountDefaultKg, 0, 10_000),
		Factor:       qfloat(r, "factor", 1, 0, 1000),
		ServerMult:   qfloat(r, "mult", 1, 0, 1000),
		Distance:     qint(r, "dist", 2, 1, 2),
		TPCost:       int64(qfloat(r, "tp", 0, 0, 1e12)),
		RideMinutes:  qfloat(r, "rideMin", 0, 0, 10_000),
		SilverPerMin: qfloat(r, "silverMin", 0, 0, 1e9),
	}
	resp := mountResponse{Now: time.Now().Unix(), Source: src, Names: map[string]string{}}
	resp.NamesLoaded = s.d.Names != nil && s.d.Names.Loaded()

	have, histIDs := s.priceSources(src)
	price, _ := s.priceFn(src, have, histIDs)
	res, err := calc.Mount(set, in, price)
	if err != nil {
		resp.Error = err.Error()
		writeJSON(w, resp)
		return
	}
	resp.Names[res.ItemID] = s.itemName(res.ItemID)
	resp.Mount = &res
	writeJSON(w, resp)
}
