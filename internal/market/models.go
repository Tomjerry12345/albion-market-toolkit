// Package market defines the market-order model as the game serializes it.
package market

// AuctionType is the order side as the game serializes it.
type AuctionType string

const (
	// AuctionOffer is a sell order (someone offers an item for sale).
	AuctionOffer AuctionType = "offer"
	// AuctionRequest is a buy order (someone asks to buy an item).
	AuctionRequest AuctionType = "request"
	AuctionUnknown AuctionType = "unknown"
)

// Order is a single market order. JSON keys are PascalCase to match the
// in-game serialization (orders arrive as JSON strings in auction responses).
// UnitPriceSilver is in "silver x 10000" units.
type Order struct {
	ID               uint64      `json:"Id"`
	ItemTypeID       string      `json:"ItemTypeId"`
	ItemGroupTypeID  string      `json:"ItemGroupTypeId"`
	LocationID       string      `json:"LocationId"`
	QualityLevel     uint8       `json:"QualityLevel"`
	EnchantmentLevel uint8       `json:"EnchantmentLevel"`
	UnitPriceSilver  uint64      `json:"UnitPriceSilver"`
	Amount           uint32      `json:"Amount"`
	AuctionType      AuctionType `json:"AuctionType"`
	Expires          string      `json:"Expires"`
}

// Timescale is the in-game history timescale enum (which chart range the
// client asked for).
type Timescale int

// History is one market-history data point as the game sends it.
// SilverAmount is the TOTAL silver traded in the bucket, x 10000 (unit price =
// SilverAmount / ItemAmount / 10000); Timestamp is .NET ticks.
type History struct {
	ItemAmount   uint64
	SilverAmount uint64
	Timestamp    uint64
}
