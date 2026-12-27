package calc

// Consumable crafting prices goods exactly as refining does (order depth and the
// history cap), through these two entry points.

// CraftBuy is the cheapest city to buy n units in.
func CraftBuy(ps []CityPrice, n int) *Quote { return buyQuote(ps, n) }

// CraftSell prices selling n units in one city.
func CraftSell(p CityPrice, instant bool, n int) *Quote { return sellQuote([]CityPrice{p}, instant, n) }

// CraftSafeDay is the cautious daily sales volume used by the trip planner.
func CraftSafeDay(pts []DayPoint) int64 {
	safe, _ := safePerDay(pts)
	return safe
}

// CraftHistAvg is the trip planner's volume-weighted average of the last days.
func CraftHistAvg(pts []DayPoint, days int) (float64, bool) { return histAvgPrice(pts, days) }
