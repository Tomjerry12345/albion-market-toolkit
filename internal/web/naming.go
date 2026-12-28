package web

import (
	"github.com/Tomjerry12345/albion-market-toolkit/internal/config"
	"github.com/Tomjerry12345/albion-market-toolkit/internal/locations"
	"strconv"
)

func serverName(id int) string {
	for _, sv := range config.DefaultServers() {
		if sv.ID == id {
			return sv.Name
		}
	}
	return "?"
}

func locationName(id string) string {
	if id == "" {
		return "Lokasi tidak diketahui"
	}
	if n, ok := locations.Resolve(id); ok && n != "" {
		return n
	}
	return id
}

// placeOf is the label an order is grouped under: its city, or the location name
// when the location is outside the cities.
func placeOf(locationID string) string {
	if c, ok := locations.City(locationID); ok {
		return c
	}
	return locationName(locationID)
}

var qualityNames = map[int]string{1: "Normal", 2: "Good", 3: "Outstanding", 4: "Excellent", 5: "Masterpiece"}

func qualityName(q int) string {
	if n, ok := qualityNames[q]; ok {
		return n
	}
	return "Q" + strconv.Itoa(q)
}

// itemName is the display name of an item id ("" when items.txt is absent/unknown).
func (s *Server) itemName(id string) string {
	if s.d.Names == nil {
		return ""
	}
	return s.d.Names.Display(id)
}

// ---- status ----------------------------------------------------------------
