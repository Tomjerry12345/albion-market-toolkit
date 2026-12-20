// Package handlers turns captured game messages into market orders and stores them.
package handlers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/dispatch"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/i18n"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/photon"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
)

// Sink persists captured orders (implemented by the local database).
type Sink interface {
	SaveOrders(serverID int, orders []market.Order) error
}

// Stats counts what was captured since start (for the status line).
type Stats struct {
	Orders   int64
	LastKind string
	LastAt   time.Time
}

// Orders captures the market order lists the game sends when you search or open
// an item in the Market: sell orders (offers) and buy orders (requests).
type Orders struct {
	st   *state.State
	sink Sink
	logf func(string)

	// Debug logs every distinct response opcode seen (with its param shapes) so
	// a game update that moved the Market opcode can be diagnosed.
	Debug bool

	seenMu    sync.Mutex
	seenCount map[int]int
	seenMsgs  map[string]bool

	orders   atomic.Int64
	lastMu   sync.Mutex
	lastKind string
	lastAt   time.Time
}

// NewOrders builds the handler.
func NewOrders(st *state.State, sink Sink, logf func(string)) *Orders {
	if logf == nil {
		logf = func(string) {}
	}
	return &Orders{st: st, sink: sink, logf: logf}
}

// Stats returns capture counters.
func (o *Orders) Stats() Stats {
	o.lastMu.Lock()
	defer o.lastMu.Unlock()
	return Stats{Orders: o.orders.Load(), LastKind: o.lastKind, LastAt: o.lastAt}
}

func (o *Orders) note(kind string) {
	o.lastMu.Lock()
	o.lastKind, o.lastAt = kind, time.Now()
	o.lastMu.Unlock()
}

func (o *Orders) serverID() int {
	if s := o.st.Server(); s != nil {
		return s.ID
	}
	return 0
}

// logOnce logs msg the first time only (guards against log spam; capped).
func (o *Orders) logOnce(msg string) {
	o.seenMu.Lock()
	if o.seenMsgs == nil {
		o.seenMsgs = map[string]bool{}
	}
	if o.seenMsgs[msg] || len(o.seenMsgs) >= 40 {
		o.seenMu.Unlock()
		return
	}
	o.seenMsgs[msg] = true
	o.seenMu.Unlock()
	o.logf(msg)
}

// Inspect is installed as the parser's inspector (photon.Parser.SetInspector).
// It sees EVERY response the game sends - including ones whose operation code
// the compiled tables do not know or have moved after a game update - and picks
// out market orders by their content (JSON strings carrying ItemTypeId) instead
// of trusting the operation code or the param position. This is what keeps
// capture working when the game shifts opcodes.
func (o *Orders) Inspect(typ string, leadingCode byte, _ int16, params map[byte]any) {
	if typ != "response" {
		return
	}
	code := int(leadingCode)
	if c, ok := dispatch.Int(params[opCodeParam]); ok {
		code = c
	}
	if o.Debug {
		o.debugOp(code, params)
	}
	var strs []string
	for k, v := range params {
		if k == opCodeParam {
			continue
		}
		if s, ok := v.(string); ok {
			strs = append(strs, s)
			continue
		}
		// flat []string first, then jagged [][]string (loadout offers)
		if flat := dispatch.Strings(v); len(flat) > 0 {
			strs = append(strs, flat...)
		} else {
			strs = append(strs, dispatch.StringMatrix(v)...)
		}
	}
	var cand []string
	for _, s := range strs {
		if t := strings.TrimSpace(s); strings.HasPrefix(t, "{") && strings.Contains(t, "ItemTypeId") {
			cand = append(cand, t)
		}
	}
	if len(cand) == 0 {
		return
	}
	at := market.AuctionOffer
	if code == int(photon.OpAuctionGetRequests) {
		at = market.AuctionRequest
	}
	if code != int(photon.OpAuctionGetOffers) && code != int(photon.OpAuctionGetRequests) && code != int(photon.OpAuctionGetLoadoutOffers) {
		o.logOnce("order ditemukan di respons opcode " + strconv.Itoa(code) +
			" (bawaan: offers=" + strconv.Itoa(int(photon.OpAuctionGetOffers)) +
			", requests=" + strconv.Itoa(int(photon.OpAuctionGetRequests)) +
			") - kode game bergeser, tetap disimpan")
	}
	o.handle(cand, at, true)
}

// opCodeParam is the Photon param that carries the operation code.
const opCodeParam byte = 253

func (o *Orders) debugOp(code int, params map[byte]any) {
	o.seenMu.Lock()
	if o.seenCount == nil {
		o.seenCount = map[int]int{}
	}
	o.seenCount[code]++
	n := o.seenCount[code]
	o.seenMu.Unlock()
	// Join (2) is huge; the rest: log the first few occurrences of each opcode.
	limit := 6
	if code == 2 {
		limit = 1
	}
	if n > limit {
		return
	}
	var b strings.Builder
	for k, v := range params {
		if k == opCodeParam || code == 2 {
			continue
		}
		b.WriteString(" " + strconv.Itoa(int(k)) + "=")
		switch x := v.(type) {
		case string:
			b.WriteString("string(" + strconv.Itoa(len(x)) + ")")
			if len(x) > 0 {
				c := x
				if len(c) > 120 {
					c = c[:120]
				}
				b.WriteString(strconv.Quote(c))
			}
		case []any:
			b.WriteString("array(" + strconv.Itoa(len(x)) + ")")
			if len(x) > 0 {
				b.WriteString(fmt.Sprintf("<%T>", x[0]))
				if str, ok := x[0].(string); ok {
					c := str
					if len(c) > 120 {
						c = c[:120]
					}
					b.WriteString(strconv.Quote(c))
				}
			}
		default:
			b.WriteString(fmt.Sprintf("%T=%v", v, v))
		}
	}
	o.logf("[debug] respons opcode " + strconv.Itoa(code) + " #" + strconv.Itoa(n) + b.String())
}

func (o *Orders) handle(raw any, at market.AuctionType, flat bool) {
	var strs []string
	if flat {
		strs = dispatch.Strings(raw)
		if strs == nil {
			strs = dispatch.StringMatrix(raw)
		}
	} else {
		strs = dispatch.StringMatrix(raw)
	}
	loc := o.st.Location()
	var orders []market.Order
	for _, s := range strs {
		var ord market.Order
		if err := json.Unmarshal([]byte(s), &ord); err != nil || ord.ItemTypeID == "" {
			if err != nil && strings.Contains(s, "ItemTypeId") {
				o.logOnce(i18n.T("order gagal di-parse (format game berubah?): ", "failed to parse order (game format changed?): ") + err.Error())
			}
			continue
		}
		if ord.LocationID == "" {
			ord.LocationID = loc.ID // the orders normally carry their own market; fall back to where you stand
		}
		if ord.AuctionType == "" {
			ord.AuctionType = at
		}
		orders = append(orders, ord)
	}
	if len(orders) == 0 {
		return
	}
	o.st.SetEncrypted(false)
	if err := o.sink.SaveOrders(o.serverID(), orders); err != nil {
		o.logf(i18n.T("simpan order gagal: ", "failed to save orders: ") + err.Error())
		return
	}
	o.orders.Add(int64(len(orders)))
	o.note("orders")
}
