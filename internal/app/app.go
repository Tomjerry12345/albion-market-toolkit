// Package app wires capture -> parser -> handlers -> local database -> web UI
// (market orders and the gathering/refining calculator).
package app

import (
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/capture"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/dispatch"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/handlers"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/i18n"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/items"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/photon"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/state"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/store"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/web"
)

// Options configure the app.
type Options struct {
	DataDir string
	Config  config.Config
	Logf    func(string) // optional extra log sink (e.g. stdout)
	Debug   bool         // log every distinct response opcode seen
}

// App is the running market client.
type App struct {
	opt      Options
	State    *state.State
	Store    *store.Store
	Names    *items.Names
	disp     *dispatch.Dispatcher
	parser   *photon.Parser
	listener *capture.Listener
	orders   *handlers.Orders
	history  *handlers.History

	mu     sync.Mutex
	logs   []string
	capErr string
	stop   chan struct{}
	once   sync.Once
}

// DBPath is the database file inside the data dir.
func DBPath(dataDir string) string { return filepath.Join(dataDir, "client.db") }

// New opens the database and builds the pipeline (it does not start capture).
func New(opt Options) (*App, error) {
	if err := os.MkdirAll(opt.DataDir, 0o755); err != nil {
		return nil, err
	}
	db, err := store.Open(DBPath(opt.DataDir))
	if err != nil {
		return nil, err
	}
	a := &App{opt: opt, Store: db, stop: make(chan struct{})}
	// orders that were last captured over a week ago are long gone from the market
	if n, err := db.PurgeOrders(time.Now().Add(-7 * 24 * time.Hour).Unix()); err == nil && n > 0 {
		a.logf(i18n.T("order lama dihapus: ", "old orders deleted: ") + itoa(n))
	}
	a.Names = items.NewNames(filepath.Join(opt.DataDir, "items.txt"))
	if a.Names.Load() {
		a.logf(i18n.T("items.txt dimuat: ", "items.txt loaded: ") + itoa(int64(a.Names.Count())) + i18n.T(" item", " items"))
	}
	a.State = state.New()
	a.disp = dispatch.New()
	a.parser = photon.NewParser(a.disp)
	handlers.NewSession(a.State).Register(a.disp)
	a.orders = handlers.NewOrders(a.State, db, a.logf)
	a.orders.Debug = opt.Debug
	a.history = handlers.NewHistory(a.State, db, a.logf)
	a.history.Register(a.disp)
	// Orders are recognised by content on every response, not by opcode, so a
	// game update that shifts opcodes cannot silently stop capture.
	a.parser.SetInspector(a.orders.Inspect)
	if opt.Debug {
		a.parser.SetDebug(a.logf)
	}
	a.listener = capture.New(opt.Config, a.State, a.parser, a.logf)
	return a, nil
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func (a *App) logf(s string) {
	line := time.Now().Format("15:04:05") + " " + s
	a.mu.Lock()
	a.logs = append(a.logs, line)
	if len(a.logs) > 60 {
		a.logs = a.logs[len(a.logs)-60:]
	}
	a.mu.Unlock()
	if a.opt.Logf != nil {
		a.opt.Logf(line)
	}
}

// Logs returns the recent log lines.
func (a *App) Logs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.logs...)
}

// CaptureError is the error from starting capture ("" if none).
func (a *App) CaptureError() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.capErr
}

// Handler is the web UI + JSON API.
func (a *App) Handler() http.Handler {
	return web.New(web.Deps{
		Store:    a.Store,
		Names:    a.Names,
		Snapshot: a.State.Snapshot,
		Stats:    a.orders.Stats,
		Err:      a.CaptureError,
		Logs:     a.Logs,
		DataDir:  a.opt.DataDir,
	})
}

// Start begins packet capture and background tasks.
func (a *App) Start() {
	go func() { // pick up items.txt as soon as the user drops it in the data dir
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-a.stop:
				return
			case <-t.C:
				if !a.Names.Loaded() && a.Names.Load() {
					a.logf(i18n.T("items.txt dimuat: ", "items.txt loaded: ") + itoa(int64(a.Names.Count())) + i18n.T(" item", " items"))
				}
			}
		}
	}()
	go func() {
		if err := a.listener.Start(); err != nil {
			a.mu.Lock()
			a.capErr = err.Error()
			a.mu.Unlock()
			a.logf(i18n.T("capture gagal dimulai: ", "capture failed to start: ") + err.Error())
		}
	}()
}

// Stop halts capture and closes the database.
func (a *App) Stop() {
	a.once.Do(func() {
		close(a.stop)
		a.listener.Stop()
		a.Store.Close()
	})
}

// Inject feeds a raw UDP payload into the parser (tests / replay).
func (a *App) Inject(payload []byte) photon.PacketStatus {
	a.State.MarkPacket()
	return a.parser.ReceivePacket(payload)
}
