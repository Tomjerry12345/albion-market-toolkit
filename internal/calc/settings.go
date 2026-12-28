package calc

import (
	"fmt"
)

// Family is one raw -> refined resource line.
type Family struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Raw         string `json:"raw"`     // item id stem of the raw resource, e.g. FIBER
	Refined     string `json:"refined"` // item id stem of the refined resource, e.g. CLOTH
	BonusCity   string `json:"bonusCity"`
	Enchantable bool   `json:"enchantable"`
}

// Families are the five refining lines.
var Families = []Family{
	{ID: "wood", Name: "Kayu → Papan", Raw: "WOOD", Refined: "PLANKS", BonusCity: "Fort Sterling", Enchantable: true},
	{ID: "ore", Name: "Bijih → Batang logam", Raw: "ORE", Refined: "METALBAR", BonusCity: "Thetford", Enchantable: true},
	{ID: "fiber", Name: "Serat → Kain", Raw: "FIBER", Refined: "CLOTH", BonusCity: "Lymhurst", Enchantable: true},
	{ID: "hide", Name: "Kulit mentah → Kulit", Raw: "HIDE", Refined: "LEATHER", BonusCity: "Martlock", Enchantable: true},
	{ID: "rock", Name: "Batu → Balok batu", Raw: "ROCK", Refined: "STONEBLOCK", BonusCity: "Bridgewatch", Enchantable: false},
}

// Recipe is the input of one refine craft (output is always 1 refined item).
type Recipe struct {
	Raw  int `json:"raw"`
	Prev int `json:"prev"` // refined items of the tier below
}

var recipes = map[int]Recipe{
	2: {1, 0}, 3: {2, 1}, 4: {2, 1}, 5: {3, 1}, 6: {4, 1}, 7: {5, 1}, 8: {5, 1},
}

// RecipeFor returns the recipe of a tier (2..8).
func RecipeFor(tier int) (Recipe, bool) {
	r, ok := recipes[tier]
	return r, ok
}

// ItemID builds the game item id, e.g. T4_FIBER or T5_CLOTH_LEVEL1@1.
func ItemID(stem string, tier, ench int) string {
	if ench <= 0 {
		return fmt.Sprintf("T%d_%s", tier, stem)
	}
	return fmt.Sprintf("T%d_%s_LEVEL%d@%d", tier, stem, ench, ench)
}

// PrevRefinedID is the refined input of the tier below ("" for T2).
func PrevRefinedID(f Family, tier, ench int) string {
	if tier <= 2 {
		return ""
	}
	if ench > 0 && tier == 4 { // T4 enchanted takes plain T3
		return ItemID(f.Refined, 3, 0)
	}
	return ItemID(f.Refined, tier-1, ench)
}

// ItemValue is the item value of a refined resource (used for the station fee).
func ItemValue(tier, ench int) float64 {
	v := 4.0 // T2
	for t := 2; t < tier; t++ {
		v *= 2
	}
	for e := 0; e < ench; e++ {
		v *= 2
	}
	return v
}

// StationFee is the usage fee for one craft at a station charging ratePer100
// silver per 100 nutrition. Tier 1-2 items are exempt.
func StationFee(tier, ench int, ratePer100 float64) float64 {
	if tier <= 2 {
		return 0
	}
	return ItemValue(tier, ench) * 0.1125 * ratePer100 / 100
}

// Settings are the user's assumptions.
type Settings struct {
	Focus       bool    // refine with focus
	Premium     bool    // 4% sales tax instead of 8%
	SellInstant bool    // sell instantly to the highest buy order (no setup fee); false = sell order at the lowest offer (+2.5% setup fee)
	BonusCity   bool    // refine in the resource's bonus city
	DailyBonus  int     // daily production bonus points: 0, 10 or 20
	StationRate float64 // station fee, silver per 100 nutrition
	Gather      bool    // true: raw is your own gathering (valued at its best sell price); false: raw is bought
	Enchant     int     // 0..4
	Qty         int     // raw items you have / plan to buy
	// TargetMargin is the minimum gain (percent of the baseline) the buy-price
	// limits aim for; 0 = break-even only.
	TargetMargin float64
	// AvoidRisky drops RiskyCity (Caerleon) from every price list, so raw, refined,
	// lower-tier and upgrade prices are all taken from the other cities only and
	// the whole table is recomputed as if that market did not exist.
	AvoidRisky bool
	// BuyUpRaw (gather mode only): the raw of the NEXT tier, needed by the upgrade
	// plan, is bought at the cheapest sell orders (the book is walked for the exact
	// quantity, no sales tax) instead of being valued at what it would sell for.
	// Buy mode always buys it, so this changes nothing there.
	BuyUpRaw bool
	Families []string
}

// upRawBought reports whether the next-tier raw of the upgrade plan is bought.
func (s Settings) upRawBought() bool { return !s.Gather || s.BuyUpRaw }

// DefaultSettings are used when the request gives no value.
func DefaultSettings() Settings {
	return Settings{Premium: true, StationRate: 300, Gather: true, BonusCity: true, Qty: 100, TargetMargin: 10}
}

// ProductionBonus is the production bonus in points for refining.
func (s Settings) ProductionBonus(bonusCity bool) float64 {
	pb := 18.0
	if bonusCity {
		pb += 40
	}
	if s.Focus {
		pb += 59
	}
	return pb + float64(s.DailyBonus)
}

// RRR is the resource return rate (0..1) when refining in a bonus city or not.
func (s Settings) RRR(bonusCity bool) float64 {
	pb := s.ProductionBonus(bonusCity)
	return pb / (100 + pb)
}

// SetupFeeRate is the fee a sell order costs to place, as a fraction of its
// value. It is paid again every time the order is cancelled and placed anew.
const SetupFeeRate = 0.025

// SellCost is the fraction of a sale lost to tax (+ setup fee for sell orders).
func (s Settings) SellCost() float64 {
	c := 0.08
	if s.Premium {
		c = 0.04
	}
	if !s.SellInstant {
		c += SetupFeeRate
	}
	return c
}

// SellNeed is which side of the book the selling price comes from.
func (s Settings) SellNeed() string {
	if s.SellInstant {
		return NeedRequest
	}
	return NeedOffer
}
