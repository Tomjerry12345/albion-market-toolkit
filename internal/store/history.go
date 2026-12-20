package store

import (
	"time"

	"github.com/Tomjerry12345/albion-market-toolkit/internal/market"
)

// market_history keeps the price-history points the game sends when you open an
// item's price chart. AvgPrice (a legacy column name) is the TOTAL silver traded in
// that bucket, x 10000 - unit price = AvgPrice / Amount / 10000 - and Amount is items sold in that
// bucket, Ts is unix seconds of the bucket. Rows upsert by
// (ServerId, AlbionId, LocationId, Quality, Timescale, Ts).
const historySchema = `
CREATE TABLE IF NOT EXISTS market_price_history (
  ServerId INTEGER NOT NULL,
  AlbionId INTEGER NOT NULL,
  LocationId TEXT NOT NULL,
  Quality INTEGER NOT NULL,
  Timescale INTEGER NOT NULL,
  Ts INTEGER NOT NULL,
  AvgPrice INTEGER,
  Amount INTEGER,
  SeenAt INTEGER,
  PRIMARY KEY (ServerId, AlbionId, LocationId, Quality, Timescale, Ts)
);
CREATE INDEX IF NOT EXISTS idx_phist_item ON market_price_history(AlbionId);

-- history_checks: kapan grafik harga sebuah item terakhir dibuka di sebuah kota.
-- Dicatat pada SETIAP respons grafik, juga yang tanpa titik data (item sepi tanpa
-- transaksi), jadi item itu tetap terhitung "sudah dicek".
CREATE TABLE IF NOT EXISTS history_checks (
  ServerId INTEGER NOT NULL,
  AlbionId INTEGER NOT NULL,
  LocationId TEXT NOT NULL,
  SeenAt INTEGER NOT NULL,
  PRIMARY KEY (ServerId, AlbionId, LocationId)
);
`

const dotNetUnixTicks = 621355968000000000

// ticksToUnix converts .NET ticks (100ns since 0001-01-01) to unix seconds. A
// value that already looks like unix seconds/millis is passed through sanely.
func ticksToUnix(ts uint64) int64 {
	switch {
	case ts > 1e17:
		return (int64(ts) - dotNetUnixTicks) / 10_000_000
	case ts > 1e12:
		return int64(ts / 1000)
	}
	return int64(ts)
}

// SaveHistory upserts history points of one item/location/quality/timescale and
// notes that the item's chart was checked in that location just now (even when the
// chart came back empty).
func (s *Store) SaveHistory(serverID, albionID int, loc string, quality int, ts market.Timescale, pts []market.History) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT OR REPLACE INTO history_checks (ServerId, AlbionId, LocationId, SeenAt) VALUES (?,?,?,?)`,
		serverID, albionID, loc, time.Now().Unix()); err != nil {
		return err
	}
	if len(pts) == 0 {
		return tx.Commit()
	}
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO market_price_history
(ServerId, AlbionId, LocationId, Quality, Timescale, Ts, AvgPrice, Amount, SeenAt) VALUES (?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().Unix()
	for _, p := range pts {
		if _, err := stmt.Exec(serverID, albionID, loc, quality, int(ts), ticksToUnix(p.Timestamp),
			int64(p.SilverAmount), int64(p.ItemAmount), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// HistoryRow is one stored history point. AvgPrice is the total silver of the bucket x 10000.
type HistoryRow struct {
	ServerID   int
	LocationID string
	Quality    int
	Timescale  int
	Ts         int64
	AvgPrice   int64
	Amount     int64
	SeenAt     int64
}

// HistoryForItem returns every stored history point of an item.
func (s *Store) HistoryForItem(albionID int) ([]HistoryRow, error) {
	rows, err := s.db.Query(`SELECT ServerId, LocationId, Quality, Timescale, Ts, COALESCE(AvgPrice,0), COALESCE(Amount,0), COALESCE(SeenAt,0)
FROM market_price_history WHERE AlbionId = ?`, albionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var r HistoryRow
		if err := rows.Scan(&r.ServerID, &r.LocationID, &r.Quality, &r.Timescale, &r.Ts, &r.AvgPrice, &r.Amount, &r.SeenAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// HistoryItemIDs lists the albion ids that have any stored history.
func (s *Store) HistoryItemIDs() (map[int]bool, error) {
	rows, err := s.db.Query(`SELECT DISTINCT AlbionId FROM market_price_history`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// HistoryCount is the number of stored history points.
func (s *Store) HistoryCount() (n int64, err error) {
	err = s.db.QueryRow(`SELECT COUNT(*) FROM market_price_history`).Scan(&n)
	return
}

// HistoryCheck says the price chart of an item was last opened in a location at SeenAt.
type HistoryCheck struct {
	AlbionID   int
	LocationID string
	SeenAt     int64
}

// HistoryChecks lists, per (item, location), when its price chart was last opened.
// It merges the explicit check log with the capture time of stored points, so a
// database from before the log existed still shows its old checks. serverID > 0
// keeps that server (and rows saved while the server was unknown); 0 keeps all.
func (s *Store) HistoryChecks(serverID int) ([]HistoryCheck, error) {
	rows, err := s.db.Query(`SELECT AlbionId, LocationId, MAX(SeenAt) FROM (
  SELECT AlbionId, LocationId, COALESCE(SeenAt,0) AS SeenAt, ServerId FROM market_price_history
  UNION ALL
  SELECT AlbionId, LocationId, SeenAt, ServerId FROM history_checks
) WHERE (? = 0 OR ServerId IN (?, 0)) GROUP BY AlbionId, LocationId`, serverID, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryCheck
	for rows.Next() {
		var c HistoryCheck
		if err := rows.Scan(&c.AlbionID, &c.LocationID, &c.SeenAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
