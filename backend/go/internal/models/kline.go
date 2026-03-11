package models

// KlineCandle represents a single candlestick/OHLCV data point
type KlineCandle struct {
	Symbol    string    `json:"symbol"`
	Interval  string    `json:"interval"`
	Time      int64     `json:"time"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    float64   `json:"volume"`
	CloseTime int64     `json:"closeTime,omitempty"`
}

// TableName returns the database table name
func (KlineCandle) TableName() string {
	return "klines"
}

// IndicatorData represents technical indicator values at a point in time
type IndicatorData struct {
	Time          int64   `json:"time"`
	RSI           float64 `json:"rsi"`
	MACD          float64 `json:"macd"`
	MACDSignal    float64 `json:"macdSignal"`
	MACDHistogram float64 `json:"macdHistogram"`
}

// KlineDataResponse represents the full kline data response
type KlineDataResponse struct {
	Symbol      string            `json:"symbol"`
	Interval    string            `json:"interval"`
	Candles     []KlineCandle     `json:"candles"`
	Indicators  []IndicatorData   `json:"indicators"`
	Divergences []DivergencePoint `json:"divergences"`
}

// DivergenceType represents the type of divergence detected
type DivergenceType string

const (
	DivergenceBullish DivergenceType = "BULLISH"
	DivergenceBearish DivergenceType = "BEARISH"
)

// DivergencePoint represents a detected divergence point
type DivergencePoint struct {
	Time       int64          `json:"time"`
	Type       DivergenceType `json:"type"`
	Wave       int            `json:"wave"`
	PriceLevel float64        `json:"priceLevel"`
	RSILevel   float64        `json:"rsiLevel"`
	Strength   float64        `json:"strength"`
}
