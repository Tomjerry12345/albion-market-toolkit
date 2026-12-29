package calc

import "testing"

func TestHistoryPricesDropsOutlier(t *testing.T) {
	var pts []HistPoint
	for i, price := range []int64{1000, 98, 99, 100, 101, 102, 98, 99, 100, 101, 102} {
		pts = append(pts, HistPoint{City: "Martlock", Quality: 1, Ts: 1797073200 - int64(i)*3600,
			Silver: price * 10 * 10000, Amount: 10})
	}
	got := HistoryPrices(pts)
	if len(got) != 1 || got[0].Offer > 102 || got[0].Hi24 > 102 {
		t.Fatalf("outlier not dropped: %+v", got)
	}
}
