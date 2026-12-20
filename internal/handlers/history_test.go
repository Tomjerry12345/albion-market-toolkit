package handlers

import (
	"testing"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
)

type histCall struct {
	server, id, quality int
	loc                 string
	ts                  market.Timescale
	pts                 []market.History
}
type fakeHist struct{ calls []histCall }

func (f *fakeHist) SaveHistory(server, id int, loc string, q int, ts market.Timescale, pts []market.History) error {
	f.calls = append(f.calls, histCall{server, id, q, loc, ts, pts})
	return nil
}

func TestHistoryRequestResponsePairing(t *testing.T) {
	st := state.New()
	st.SetServer(&config.Server{ID: 2, Name: "Asia"})
	st.SetLocation(state.Location{ID: "0007", Name: "Thetford Market"})
	sink := &fakeHist{}
	h := NewHistory(st, sink, nil)

	// response without a matching request is ignored
	h.onResponse(0, "", map[byte]any{255: int64(9), 0: []any{int64(1)}, 1: []any{int64(10)}, 2: []any{int64(20)}})
	h.onRequest(map[byte]any{1: int32(1234), 2: byte(1), 3: byte(0), 255: int64(9)})
	st.SetLocation(state.Location{ID: "1002", Name: "elsewhere"}) // location is taken at request time
	h.onResponse(0, "", map[byte]any{255: int64(9),
		0: []any{int64(5), int64(-6)}, 1: []any{int64(1070000), int64(1100000)}, 2: []any{int64(638000000000000000), int64(638000000000000001)}})
	if len(sink.calls) != 1 {
		t.Fatalf("calls=%d", len(sink.calls))
	}
	c := sink.calls[0]
	if c.server != 2 || c.id != 1234 || c.quality != 1 || c.loc != "0007" || c.ts != 0 || len(c.pts) != 2 {
		t.Fatalf("call=%+v", c)
	}
	if c.pts[1].ItemAmount != 250 { // byte wraparound fix: -6 -> 250
		t.Fatalf("amount=%d", c.pts[1].ItemAmount)
	}
	if h.Points() != 2 {
		t.Fatalf("points=%d", h.Points())
	}
	// the request is consumed: a repeat response is ignored
	h.onResponse(0, "", map[byte]any{255: int64(9), 0: []any{int64(1)}, 1: []any{int64(10)}, 2: []any{int64(20)}})
	if len(sink.calls) != 1 {
		t.Fatalf("repeat accepted")
	}
}

// An empty chart is still passed on, so the item counts as checked.
func TestHistoryEmptyResponseStillSaved(t *testing.T) {
	st := state.New()
	st.SetLocation(state.Location{ID: "1002"})
	sink := &fakeHist{}
	h := NewHistory(st, sink, nil)
	h.onRequest(map[byte]any{1: int32(77), 2: byte(1), 3: byte(0), 255: int64(5)})
	h.onResponse(0, "", map[byte]any{255: int64(5)})
	if len(sink.calls) != 1 || sink.calls[0].id != 77 || len(sink.calls[0].pts) != 0 {
		t.Fatalf("calls=%+v", sink.calls)
	}
}
