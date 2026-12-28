package calc

// TripInput is the request.
type TripInput struct {
	CapacityKg float64 // what one trip can carry
	Budget     int64   // silver you bring; 0 = no limit
	SellDays   float64 // days of sales a sell city may absorb (default 1)
	// SellAvgDays > 0: the SELL price is the volume-weighted average of the
	// newest SellAvgDays daily history points of the sell city, instead of the
	// live order price (a day's price jumps around). Buying still walks the live
	// orders. A city without history keeps its live price. 0 = live price.
	SellAvgDays int
	// VolShare > 0 makes the sales limit cautious: a sell city may take
	// VolShare % of its SAFE daily volume (25th percentile of the last 7 days,
	// days without sales count as 0) x SellDays. 0 = the old limit: 100 % of
	// the median daily volume x SellDays.
	VolShare float64
	MinTier  int    // default 2
	MaxTier  int    // default 8
	From, To string // fix the buy / sell city ("" = any)
	Top      int    // rows in Rank (default 25)
}

// TripLine is one cargo on one route.
type TripLine struct {
	Kind   string `json:"kind"`
	Family string `json:"family"`
	Tier   int    `json:"tier"`
	Ench   int    `json:"ench"`
	ItemID string `json:"itemId"` // the item that is sold
	RawID  string `json:"rawId,omitempty"`
	PrevID string `json:"prevId,omitempty"`
	Buy    string `json:"buy"`
	Sell   string `json:"sell"`

	Units      int     `json:"units"`               // items (raw/refined) or crafts (refine)
	RawUnits   int     `json:"rawUnits,omitempty"`  // refine: raw to buy
	PrevUnits  int     `json:"prevUnits,omitempty"` // refine: lower refined to buy
	KgUnit     float64 `json:"kgUnit"`              // kg carried per unit
	Kg         float64 `json:"kg"`                  // kg used
	CostUnit   int64   `json:"costUnit"`            // silver paid per unit (inputs + station fee)
	NetUnit    int64   `json:"netUnit"`             // silver received per unit, after tax
	ProfitUnit int64   `json:"profitUnit"`
	Cost       int64   `json:"cost"`
	Revenue    int64   `json:"revenue"`
	Profit     int64   `json:"profit"`
	ProfitKg   float64 `json:"profitKg"`
	MarginPct  float64 `json:"marginPct"`

	Limit   string `json:"limit"`
	Est     bool   `json:"est"`     // a price is a history estimate
	SellAvg bool   `json:"sellAvg"` // the sell price is the history average

	// Certainty that it sells (see TripSafeOK ...).
	Safe       string   `json:"safe"`
	SafeWhy    []string `json:"safeWhy"`    // failed checks: volume, share, days, spread, age
	SafeDay    int64    `json:"safeDay"`    // safe units sold per day in the sell city
	SharePct   float64  `json:"sharePct"`   // units carried as % of SafeDay
	ActiveDays int      `json:"activeDays"` // days with sales in the last SalesDays
	Spread24   float64  `json:"spread24"`   // 24 h price spread in %, -1 = unknown
	AgeH       float64  `json:"ageH"`       // age of the sell city's data in hours, -1 = unknown
	Short      bool     `json:"short"`      // a book could not cover every unit
	PerDay     int64    `json:"perDay"`
	HasVolume  bool     `json:"hasVolume"`
}

// TripRoute is a full load for one route.
type TripRoute struct {
	Buy      string     `json:"buy"`
	Sell     string     `json:"sell"`
	Lines    []TripLine `json:"lines"`
	Kg       float64    `json:"kg"`
	CapKg    float64    `json:"capKg"`
	Cost     int64      `json:"cost"`
	Revenue  int64      `json:"revenue"`
	Profit   int64      `json:"profit"`
	ProfitKg float64    `json:"profitKg"`
}

// TripBrief is a route in the comparison list.
type TripBrief struct {
	Buy    string  `json:"buy"`
	Sell   string  `json:"sell"`
	Profit int64   `json:"profit"`
	Cost   int64   `json:"cost"`
	Kg     float64 `json:"kg"`
	Lines  int     `json:"lines"`
}

// TripResult is the whole analysis.
type TripResult struct {
	CapacityKg float64     `json:"capacityKg"`
	Budget     int64       `json:"budget"`
	SellDays   float64     `json:"sellDays"`
	VolShare   float64     `json:"volShare"`
	Candidates int         `json:"candidates"` // cargos that have any price at all
	Cities     []string    `json:"cities"`
	Rank       []TripLine  `json:"rank"`
	Route      *TripRoute  `json:"route,omitempty"`
	Routes     []TripBrief `json:"routes"`
}

type tripIn struct {
	id  string
	per float64 // units of this input per unit of cargo
	kg  float64
}

type tripCand struct {
	kind   string
	fam    string
	tier   int
	ench   int
	sellID string
	rawID  string
	prevID string
	ins    []tripIn
	fee    float64
	kg     float64 // kg per unit on the buy leg
	maxU   int     // units that fit
}

type tripEval struct {
	ok        bool
	cost, net float64 // per unit, quoted at maxU units
	buyAvail  int     // units the buy city can supply
	sellBook  int     // units the sell city's book covers (-1 = no limit)
	dayCap    int     // units allowed by the sales per day (-1 = unknown)
	est       bool
	short     bool
	perDay    int64
	hasVol    bool
	sellAvg   bool // net was priced from the history average

	safeDay  int64   // 25th percentile of the daily volume (7 days)
	active   int     // days with sales in that window
	spread   float64 // 24 h price spread %, -1 = unknown
	sellSeen int64   // when the sell price was seen (unix s), 0 = unknown
}

type tripEnv struct {
	set     Settings
	in      TripInput
	price   PriceFn
	days    func(id string) map[string][]DayPoint
	now     int64
	memo    map[string][]CityPrice
	dayMemo map[string]map[string][]DayPoint
}
