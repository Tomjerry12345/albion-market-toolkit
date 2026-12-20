package locations

import "testing"

func TestCity(t *testing.T) {
	cases := map[string]string{
		"3005": "Caerleon", "3013": "Caerleon", "3013-Auction2": "Caerleon", "3003": "Caerleon",
		"1002": "Lymhurst", "4002": "Fort Sterling", "0007": "Thetford", "301": "Thetford",
		"5103": "Brecilien", "2004@x": "Bridgewatch",
	}
	for raw, want := range cases {
		if got, ok := City(raw); !ok || got != want {
			t.Errorf("City(%q) = %q,%v want %q", raw, got, ok, want)
		}
	}
	for _, raw := range []string{"", "9999", "ISLAND-PLAYER-CAERLEON-0001a"} {
		if got, ok := City(raw); ok {
			t.Errorf("City(%q) = %q, want not a city", raw, got)
		}
	}
}
