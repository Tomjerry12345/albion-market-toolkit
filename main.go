// Albion Market Toolkit: captures Albion Online market data from your own game
// traffic (read-only, via Npcap), stores it in a local SQLite file and shows it
// on a page served from this computer only. It makes no network connections.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/app"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/capture"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/i18n"
)

func defaultDataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	return filepath.Join(base, "AlbionMarketDataClient", "data")
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func main() {
	i18n.Set(i18n.FromArgs(os.Args[1:]))
	addr := flag.String("addr", "127.0.0.1:8800", i18n.T("alamat web lokal (hanya loopback yang diizinkan)", "local web address (loopback only)"))
	dataDir := flag.String("data", defaultDataDir(), i18n.T("folder data (client.db dan items.txt)", "data folder (client.db and items.txt)"))
	device := flag.String("device", "", i18n.T("batasi capture ke adapter yang namanya mengandung teks ini (kosong = semua)", "limit capture to adapters whose name contains this text (empty = all)"))
	noBrowser := flag.Bool("no-browser", false, i18n.T("jangan buka browser otomatis", "do not open the browser automatically"))
	debug := flag.Bool("debug", false, i18n.T("catat setiap opcode respons game yang terlihat (untuk diagnosa)", "log every game response opcode seen (for diagnostics)"))
	listDev := flag.Bool("list-devices", false, i18n.T("tampilkan daftar adapter jaringan lalu keluar", "list network adapters and exit"))
	flag.String("lang", "auto", i18n.T("bahasa konsol: auto, en, atau id", "console language: auto, en or id"))
	flag.Parse()

	if *listDev {
		devs, err := capture.Devices()
		if err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("gagal membaca adapter (Npcap terpasang?):", "failed to read adapters (is Npcap installed?):"), err)
			os.Exit(1)
		}
		for _, d := range devs {
			fmt.Println(d)
		}
		return
	}
	if !isLoopbackAddr(*addr) {
		fmt.Fprintln(os.Stderr, i18n.T("alamat harus loopback (mis. 127.0.0.1:8800) - program ini hanya untuk pemakaian lokal.", "address must be loopback (e.g. 127.0.0.1:8800) - this program is for local use only."))
		os.Exit(2)
	}

	cfg := config.Default()
	cfg.CaptureDevice = *device

	a, err := app.New(app.Options{
		DataDir: *dataDir,
		Config:  cfg,
		Debug:   *debug,
		Logf:    func(s string) { fmt.Println(s) },
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("gagal memulai:", "failed to start:"), err)
		os.Exit(1)
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		a.Stop()
		fmt.Fprintln(os.Stderr, i18n.T("port tidak bisa dipakai (sudah ada program lain?):", "port unavailable (is another program using it?):"), err)
		fmt.Fprintln(os.Stderr, i18n.T("coba:", "try:")+" albion-market-toolkit.exe -addr 127.0.0.1:8801")
		os.Exit(1)
	}
	srv := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, i18n.T("web server berhenti:", "web server stopped:"), err)
		}
	}()

	url := "http://" + *addr
	fmt.Println("==========================================================")
	fmt.Println(i18n.T(" Albion Market Toolkit - semua data hanya di komputer ini", " Albion Market Toolkit - all data stays on this computer"))
	fmt.Println(i18n.T(" Halaman  :", " Page     :"), url)
	fmt.Println(" Database :", app.DBPath(*dataDir))
	fmt.Println(" items.txt:", filepath.Join(*dataDir, "items.txt"), i18n.T("(opsional, dibaca otomatis)", "(optional, read automatically)"))
	fmt.Println(i18n.T(" Tutup jendela ini / Ctrl+C untuk berhenti.", " Close this window / Ctrl+C to stop."))
	fmt.Println("==========================================================")

	a.Start()
	if !*noBrowser {
		openBrowser(url)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	fmt.Println(i18n.T("menutup…", "shutting down…"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	a.Stop()
}
