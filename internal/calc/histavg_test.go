package calc

import (
	"math"
	"testing"
)

func TestHistAvgPrice(t *testing.T) {
	pts := []DayPoint{
		{Day: 10, Price: 100, Volume: 10},
		{Day: 11, Price: 200, Volume: 30},
		{Day: 12, Price: 300, Volume: 10},
	}
	// all 3 days: (1000+6000+3000)/50 = 200
	if got, ok := histAvgPrice(pts, 7); !ok || math.Abs(got-200) > 1e-9 {
		t.Fatalf("7 days: got %v %v, want 200 true", got, ok)
	}
	// newest 2 days: (6000+3000)/40 = 225
	if got, ok := histAvgPrice(pts, 2); !ok || math.Abs(got-225) > 1e-9 {
		t.Fatalf("2 days: got %v %v, want 225 true", got, ok)
	}
	if _, ok := histAvgPrice(nil, 3); ok {
		t.Fatal("no points must give ok=false")
	}
	if _, ok := histAvgPrice(pts, 0); ok {
		t.Fatal("0 days must give ok=false")
	}
}
