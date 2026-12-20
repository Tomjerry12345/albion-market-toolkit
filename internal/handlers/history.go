package handlers

import (
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/dispatch"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/i18n"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/photon"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
)

// HistorySink persists captured price history (implemented by the database).
type HistorySink interface {
	SaveHistory(serverID, albionID int, loc string, quality int, ts market.Timescale, pts []market.History) error
}

type histReq struct {
	albionID int
	quality  int
	ts       market.Timescale
	loc      string
}

// History captures the price-history chart data the game sends when you open
// an item's price chart. The request carries which item/quality/timescale and a
// message id; the response carries the data points under the same message id.
type History struct {
	st   *state.State
	sink HistorySink
	logf func(string)

	mu   sync.Mutex
	ring [8192]*histReq

	points atomic.Int64
}

// NewHistory builds the handler.
func NewHistory(st *state.State, sink HistorySink, logf func(string)) *History {
	if logf == nil {
		logf = func(string) {}
	}
	return &History{st: st, sink: sink, logf: logf}
}

// Points is how many history points were captured since start.
func (h *History) Points() int64 { return h.points.Load() }

// Register attaches the history handlers to the dispatcher.
func (h *History) Register(d *dispatch.Dispatcher) {
	d.OnRequest(photon.OpAuctionGetItemAverageStats, h.onRequest)
	d.OnResponse(photon.OpAuctionGetItemAverageStats, h.onResponse)
}

func (h *History) onRequest(p map[byte]any) {
	id, ok := dispatch.Int(p[1])
	if !ok {
		return
	}
	quality, _ := dispatch.Int(p[2])
	ts, _ := dispatch.Int(p[3])
	msgID, ok := dispatch.Uint64(p[255])
	if !ok {
		return
	}
	h.mu.Lock()
	h.ring[msgID%8192] = &histReq{albionID: id, quality: quality, ts: market.Timescale(ts), loc: h.st.Location().ID}
	h.mu.Unlock()
}

func (h *History) onResponse(_ int16, _ string, p map[byte]any) {
	msgID, ok := dispatch.Uint64(p[255])
	if !ok {
		return
	}
	h.mu.Lock()
	req := h.ring[msgID%8192]
	h.ring[msgID%8192] = nil
	h.mu.Unlock()
	if req == nil {
		return
	}
	amounts := dispatch.Int64Slice(p[0])
	silver := dispatch.Uint64Slice(p[1])
	stamps := dispatch.Uint64Slice(p[2])
	n := len(amounts)
	if len(silver) < n {
		n = len(silver)
	}
	if len(stamps) < n {
		n = len(stamps)
	}
	pts := make([]market.History, 0, n)
	for i := 0; i < n; i++ {
		amt := amounts[i]
		if amt < 0 { // byte wraparound
			amt += 256
		}
		pts = append(pts, market.History{ItemAmount: uint64(amt), SilverAmount: silver[i], Timestamp: stamps[i]})
	}
	// Even an empty chart is saved: the store notes that this item was checked here.
	sid := 0
	if s := h.st.Server(); s != nil {
		sid = s.ID
	}
	if err := h.sink.SaveHistory(sid, req.albionID, req.loc, req.quality, req.ts, pts); err != nil {
		h.logf(i18n.T("simpan history gagal: ", "failed to save history: ") + err.Error())
		return
	}
	h.points.Add(int64(len(pts)))
	h.logf("history disimpan: item#" + strconv.Itoa(req.albionID) + " lokasi " + req.loc + " " + strconv.Itoa(len(pts)) + " titik")
}
