package store

// OrderRow is one stored market order. PriceRaw is silver x 10000.
type OrderRow struct {
	ServerID    int
	LocationID  string
	ItemTypeID  string
	Quality     int
	Enchant     int
	PriceRaw    int64
	Amount      int
	AuctionType string
	Expires     string
	SeenAt      int64
}

// ItemLocation says an item has orders in a location, last captured at LastSeen.
type ItemLocation struct {
	Key        string // ItemTypeId
	LocationID string
	LastSeen   int64
}

// OrdersForItem returns the newest stored orders of an item (all locations).
func (s *Store) OrdersForItem(itemTypeID string, limit int) ([]OrderRow, error) {
	rows, err := s.db.Query(`SELECT ServerId, COALESCE(LocationId,''), ItemTypeId, COALESCE(QualityLevel,0), COALESCE(EnchantmentLevel,0),
COALESCE(UnitPriceSilver,0), COALESCE(Amount,0), COALESCE(AuctionType,''), COALESCE(Expires,''), COALESCE(SeenAt,0)
FROM market_orders WHERE ItemTypeId = ? ORDER BY SeenAt DESC LIMIT ?`, itemTypeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrderRow
	for rows.Next() {
		var r OrderRow
		if err := rows.Scan(&r.ServerID, &r.LocationID, &r.ItemTypeID, &r.Quality, &r.Enchant,
			&r.PriceRaw, &r.Amount, &r.AuctionType, &r.Expires, &r.SeenAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// OrderItemLocations lists every (item, location) that has orders captured since
// the given unix time, with the newest capture time. since=0 lists everything.
func (s *Store) OrderItemLocations(since int64) ([]ItemLocation, error) {
	rows, err := s.db.Query(`SELECT ItemTypeId, COALESCE(LocationId,''), MAX(SeenAt) FROM market_orders
WHERE SeenAt >= ? AND ItemTypeId <> '' GROUP BY ItemTypeId, LocationId`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ItemLocation
	for rows.Next() {
		var it ItemLocation
		if err := rows.Scan(&it.Key, &it.LocationID, &it.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
