package web

import (
	"net/http"
	"time"
)

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	snap := s.d.Snapshot()
	st := s.d.Stats()
	n, _ := s.d.Store.OrderCount()
	hn, _ := s.d.Store.HistoryCount()
	var last, lastCap int64
	if !snap.LastPacket.IsZero() {
		last = snap.LastPacket.Unix()
	}
	if !st.LastAt.IsZero() {
		lastCap = st.LastAt.Unix()
	}
	out := map[string]any{
		"now":          time.Now().Unix(),
		"listening":    snap.Listening,
		"serverName":   snap.ServerName,
		"locationId":   snap.LocationID,
		"locationName": snap.LocationName,
		"lastPacket":   last,
		"lastCapture":  lastCap,
		"lastKind":     st.LastKind,
		"session":      map[string]int64{"orders": st.Orders},
		"database":     map[string]int64{"orders": n, "history": hn},
		"namesLoaded":  s.d.Names != nil && s.d.Names.Loaded(),
		"namesCount":   0,
		"namesPath":    "",
		"dataDir":      s.d.DataDir,
		"error":        s.d.Err(),
		"logs":         s.d.Logs(),
	}
	if s.d.Names != nil {
		out["namesCount"] = s.d.Names.Count()
		out["namesPath"] = s.d.Names.Path()
	}
	writeJSON(w, out)
}

// ---- search & cities -------------------------------------------------------
