// Package config holds the few settings the capture pipeline needs.
package config

// Server identifies an Albion game server (region) by its source-IP prefixes.
type Server struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	HostIPs []string `json:"hostIps"`
}

// DefaultServers are the public Albion game-server IP prefixes, used only to
// label captured data by region.
func DefaultServers() []Server {
	return []Server{
		{ID: 1, Name: "Americas", HostIPs: []string{"5.188.125", "85.234.70"}},
		{ID: 2, Name: "Asia", HostIPs: []string{"5.45.187"}},
		{ID: 3, Name: "Europe", HostIPs: []string{"193.169.238"}},
	}
}

// Config is the capture configuration.
type Config struct {
	// PacketFilter is the libpcap BPF filter for Albion's Photon UDP traffic.
	PacketFilter string
	// CaptureDevice optionally restricts capture to one adapter (substring of
	// its description or name). Empty captures on all adapters.
	CaptureDevice string
	// NetworkStartDelaySecs waits briefly before opening adapters at start.
	NetworkStartDelaySecs int
	Servers               []Server
}

// Default returns the standard configuration.
func Default() Config {
	return Config{
		PacketFilter:          "udp port 5056",
		NetworkStartDelaySecs: 1,
		Servers:               DefaultServers(),
	}
}
