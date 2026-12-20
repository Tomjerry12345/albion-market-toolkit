package store

import (
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
)

// schema: captured market orders. UnitPriceSilver is silver x 10000; SeenAt is
// the unix time (seconds) this client captured the row. Rows are upserted by
// (ServerId, OrderId), so opening the same market view again refreshes price
// and amount instead of duplicating. Orders that vanish from the market are
// not deleted here; readers only count orders from the newest capture window.
// (A database from earlier versions may hold other tables; they are untouched.)
const marketSchema = `
CREATE TABLE IF NOT EXISTS market_orders (
  ServerId INTEGER NOT NULL,
  OrderId INTEGER NOT NULL,
  ItemTypeId TEXT,
  ItemGroupTypeId TEXT,
  LocationId TEXT,
  QualityLevel INTEGER,
  EnchantmentLevel INTEGER,
  UnitPriceSilver INTEGER,
  Amount INTEGER,
  AuctionType TEXT,
  Expires TEXT,
  SeenAt INTEGER,
  PRIMARY KEY (ServerId, OrderId)
);
CREATE INDEX IF NOT EXISTS idx_orders_item ON market_orders(ItemTypeId, LocationId, AuctionType, QualityLevel);
CREATE INDEX IF NOT EXISTS idx_orders_seen ON market_orders(SeenAt);
`

// SaveOrders upserts market orders captured on serverID.
func (s *Store) SaveOrders(serverID int, orders []market.Order) error {
	if len(orders) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO market_orders
(ServerId, OrderId, ItemTypeId, ItemGroupTypeId, LocationId, QualityLevel, EnchantmentLevel, UnitPriceSilver, Amount, AuctionType, Expires, SeenAt)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().Unix()
	for _, o := range orders {
		if _, err := stmt.Exec(serverID, int64(o.ID), o.ItemTypeID, o.ItemGroupTypeID, o.LocationID,
			int(o.QualityLevel), int(o.EnchantmentLevel), int64(o.UnitPriceSilver), int64(o.Amount),
			string(o.AuctionType), o.Expires, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// OrderCount returns the number of stored orders.
func (s *Store) OrderCount() (n int64, err error) {
	err = s.db.QueryRow(`SELECT COUNT(*) FROM market_orders`).Scan(&n)
	return
}

// PurgeOrders deletes orders captured before the given unix time.
func (s *Store) PurgeOrders(before int64) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM market_orders WHERE SeenAt < ?`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
