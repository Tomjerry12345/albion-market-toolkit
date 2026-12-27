package calc

import "testing"

func TestCraftSellCappedByHistory(t *testing.T) {
	q := CraftSell(CityPrice{City: "Lymhurst", Offer: 1000, HistRequest: 800}, false, 10)
	if q == nil || q.Price != 800 {
		t.Fatalf("sell order must not be priced above history: %+v", q)
	}
}
