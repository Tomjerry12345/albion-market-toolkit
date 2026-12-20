package web

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/calc"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
)

func qbool(r *http.Request, key string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key))) {
	case "1", "true", "on", "yes":
		return true
	case "0", "false", "off", "no":
		return false
	}
	return def
}

func qfloat(r *http.Request, key string, def, min, max float64) float64 {
	v, err := strconv.ParseFloat(r.URL.Query().Get(key), 64)
	if err != nil {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

type calcParams struct {
	Focus       bool     `json:"focus"`
	Premium     bool     `json:"premium"`
	SellInstant bool     `json:"instant"`
	BonusCity   bool     `json:"bonus"`
	DailyBonus  int      `json:"daily"`
	StationRate float64  `json:"rate"`
	Gather      bool     `json:"gather"`
	Enchant     int      `json:"ench"`
	Qty         int      `json:"qty"`
	Families    []string `json:"families"`
	AvoidRisky  bool     `json:"avoid"` // Caerleon is left out of every price
	BuyUpRaw    bool     `json:"buyup"` // next-tier raw of the upgrade plan is bought
	Source      string   `json:"src"`   // auto | orders | history
	Margin      float64  `json:"margin"`
}

type calcBest struct {
	Family  string `json:"family"`
	Name    string `json:"name"`
	Tier    int    `json:"tier"`
	Enchant int    `json:"enchant"`
	Gain    int64  `json:"gain"`
	RefCity string `json:"refCity"`
	// RefAltCity / RefAltPrice: second-best selling city, set only when RefCity is
	// the risky one (Caerleon), so the summary can offer a safer alternative.
	RefAltCity  string `json:"refAltCity,omitempty"`
	RefAltPrice int64  `json:"refAltPrice,omitempty"`
	Plan        string `json:"plan"`   // refine | up
	UpTier      int    `json:"upTier"` // next tier, when Plan = up
}

type calcResponse struct {
	Now         int64               `json:"now"`
	NamesLoaded bool                `json:"namesLoaded"`
	Params      calcParams          `json:"params"`
	Families    []calc.FamilyResult `json:"families"`
	// HistFamilies: the same table priced ONLY from market history, shown as a
	// second line under each order line (src = both). Nil in the other modes.
	HistFamilies []calc.FamilyResult `json:"histFamilies,omitempty"`
	HistBest     *calcBest           `json:"histBest,omitempty"`
	Names        map[string]string   `json:"names"`
	Priced       int                 `json:"priced"` // distinct resource items that have a price
	Best         *calcBest           `json:"best"`
}

func parseCalcSettings(r *http.Request) calc.Settings {
	def := calc.DefaultSettings()
	set := calc.Settings{
		Focus:       qbool(r, "focus", false),
		Premium:     qbool(r, "premium", def.Premium),
		SellInstant: qbool(r, "instant", def.SellInstant),
		BonusCity:   qbool(r, "bonus", def.BonusCity),
		StationRate: qfloat(r, "rate", def.StationRate, 0, 100000),
		Gather:      qbool(r, "gather", def.Gather),
		Enchant:     qint(r, "ench", 0, 0, 4),
		Qty:         qint(r, "qty", def.Qty, 1, 10_000_000),
		AvoidRisky:  qbool(r, "avoid", false),
		BuyUpRaw:    qbool(r, "buyup", false),

		TargetMargin: qfloat(r, "margin", def.TargetMargin, 0, 1000),
	}
	switch d := qint(r, "daily", 0, 0, 20); {
	case d >= 20:
		set.DailyBonus = 20
	case d >= 10:
		set.DailyBonus = 10
	}
	if f := strings.TrimSpace(r.URL.Query().Get("fam")); f != "" {
		for _, id := range strings.Split(f, ",") {
			if id = strings.TrimSpace(id); id != "" {
				set.Families = append(set.Families, id)
			}
		}
	}
	return set
}

// calcHandler serves GET /api/calc: gathering/refining profit per tier, from the
// current market orders stored locally.
func (s *Server) calcHandler(w http.ResponseWriter, r *http.Request) {
	set := parseCalcSettings(r)
	src := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("src")))
	if src != "orders" && src != "history" && src != "auto" {
		src = "both" // default: one line from live orders, one line from history
	}
	resp := calcResponse{
		Now: time.Now().Unix(), Families: []calc.FamilyResult{}, Names: map[string]string{},
		Params: calcParams{
			Focus: set.Focus, Premium: set.Premium, SellInstant: set.SellInstant, BonusCity: set.BonusCity,
			DailyBonus: set.DailyBonus, StationRate: set.StationRate, Gather: set.Gather,
			Enchant: set.Enchant, Qty: set.Qty, Families: set.Families, Source: src, Margin: set.TargetMargin, AvoidRisky: set.AvoidRisky, BuyUpRaw: set.BuyUpRaw,
		},
	}
	resp.NamesLoaded = s.d.Names != nil && s.d.Names.Loaded()

	have, histIDs := s.priceSources(src)
	priced := map[string]bool{}
	run := func(mode string) ([]calc.FamilyResult, *calcBest) {
		fams, memo := s.calcPass(set, mode, have, histIDs)
		for _, fr := range fams {
			for _, row := range fr.Rows {
				for _, id := range []string{row.RawID, row.RefID, row.PrevID, row.UpRawID, row.UpRefID} {
					if id == "" {
						continue
					}
					if _, ok := resp.Names[id]; !ok {
						resp.Names[id] = s.itemName(id)
					}
					if len(memo[id]) > 0 {
						priced[id] = true
					}
				}
			}
		}
		return fams, bestOf(fams)
	}
	if src == "both" {
		resp.Families, resp.Best = run("orders")
		resp.HistFamilies, resp.HistBest = run("history")
	} else {
		resp.Families, resp.Best = run(src)
	}
	resp.Priced = len(priced)
	writeJSON(w, resp)
}

func bestOf(fams []calc.FamilyResult) *calcBest {
	f, row, ok := calc.Best(fams)
	if !ok {
		return nil
	}
	b := &calcBest{Family: f.ID, Name: f.Name, Tier: row.Tier, Enchant: row.Enchant, Gain: row.BestGain, Plan: row.Verdict}
	var sell *calc.Quote
	if row.Verdict == calc.VerdictUpgrade && row.UpRefSell != nil {
		b.UpTier = row.UpTier
		sell = row.UpRefSell
	} else if row.RefSell != nil {
		sell = row.RefSell
	}
	if sell != nil {
		b.RefCity = sell.City
		if sell.Alt != nil {
			b.RefAltCity, b.RefAltPrice = sell.Alt.City, sell.Alt.Price
		}
	}
	return b
}

// priceSources says which items have any stored order (one cheap query, so no
// query is wasted) and which have stored history, for a price source.
func (s *Server) priceSources(src string) (have map[string]bool, histIDs map[int]bool) {
	have, histIDs = map[string]bool{}, map[int]bool{}
	if rows, err := s.d.Store.OrderItemLocations(0); err == nil {
		for _, it := range rows {
			have[it.Key] = true
		}
	}
	if src != "orders" {
		if m, err := s.d.Store.HistoryItemIDs(); err == nil {
			histIDs = m
		}
	}
	return have, histIDs
}

// histPoints reads the stored history of one item (every city) as calculator
// points; histIDs says which items have any, so no query is wasted.
func (s *Server) histPoints(itemID string, histIDs map[int]bool) []calc.HistPoint {
	if s.d.Names == nil {
		return nil
	}
	aid, ok := s.d.Names.Index(itemID)
	if !ok || !histIDs[aid] {
		return nil
	}
	rows, err := s.d.Store.HistoryForItem(aid)
	if err != nil {
		return nil
	}
	var pts []calc.HistPoint
	for _, h := range rows {
		city, ok := locations.City(h.LocationID)
		if !ok {
			continue
		}
		pts = append(pts, calc.HistPoint{City: city, Quality: h.Quality, Timescale: h.Timescale,
			Ts: h.Ts, Silver: h.AvgPrice, Amount: h.Amount, SeenAt: h.SeenAt})
	}
	return pts
}

// priceFn prices items from one source: "orders" (live orders only), "history"
// (history averages only) or "auto" (orders, history fills the gaps). memo holds
// every item already priced.
func (s *Server) priceFn(src string, have map[string]bool, histIDs map[int]bool) (calc.PriceFn, map[string][]calc.CityPrice) {
	now := time.Now()
	memo := map[string][]calc.CityPrice{}
	price := func(itemID string) []calc.CityPrice {
		if p, ok := memo[itemID]; ok {
			return p
		}
		var out []calc.CityPrice
		if have[itemID] && src != "history" {
			// only real cities count: the calculator compares markets between cities
			if rows, err := s.d.Store.OrdersForItem(itemID, 8000); err == nil {
				orders := bookOrders(rows, "")
				kept := orders[:0]
				for _, o := range orders {
					if isCityName(o.Place) {
						kept = append(kept, o)
					}
				}
				out = calc.OrderPrices(kept, now)
			}
		}
		if src != "orders" {
			out = calc.MergePrices(out, calc.HistoryPrices(s.histPoints(itemID, histIDs)))
		}
		memo[itemID] = out
		return out
	}
	return price, memo
}

// calcPass prices the whole table from one source (see priceFn).
func (s *Server) calcPass(set calc.Settings, src string, have map[string]bool, histIDs map[int]bool) ([]calc.FamilyResult, map[string][]calc.CityPrice) {
	price, memo := s.priceFn(src, have, histIDs)
	return calc.Compute(set, price), memo
}

func isCityName(place string) bool {
	for _, c := range locations.Cities {
		if c == place {
			return true
		}
	}
	return false
}
