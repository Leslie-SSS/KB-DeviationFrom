package models

import "time"

// SignalZone represents the signal zone classification
type SignalZone string

const (
	ZoneGoldenLong  SignalZone = "GOLDEN_LONG"
	ZoneGoldenShort SignalZone = "GOLDEN_SHORT"
	ZoneWatchLong   SignalZone = "WATCH_LONG"
	ZoneWatchShort  SignalZone = "WATCH_SHORT"
	ZoneNeutral     SignalZone = "NEUTRAL"
)

// QuadrantPoint represents a point on the quadrant chart
type QuadrantPoint struct {
	ID                 string     `json:"id"`
	Symbol             string     `json:"symbol"`
	Interval           string     `json:"interval"`
	RSI                float64    `json:"rsi"`
	Score              int        `json:"score"`
	Zone               SignalZone `json:"zone"`
	Price              float64    `json:"price"`
	Change24h          float64    `json:"change24h"`
	Volume24h          float64    `json:"volume24h"`
	DivergenceStrength int        `json:"divergenceStrength"`
	DetectedAt         time.Time  `json:"detectedAt"`
	LastUpdate         time.Time  `json:"lastUpdate"`
}

// TableName returns the database table name
func (QuadrantPoint) TableName() string {
	return "quadrant_points"
}

// FromZone converts string to SignalZone
func FromZone(s string) SignalZone {
	switch s {
	case "GOLDEN_LONG":
		return ZoneGoldenLong
	case "GOLDEN_SHORT":
		return ZoneGoldenShort
	case "WATCH_LONG":
		return ZoneWatchLong
	case "WATCH_SHORT":
		return ZoneWatchShort
	default:
		return ZoneNeutral
	}
}

// IsSignal returns true if the zone is a signal zone (not neutral)
func (z SignalZone) IsSignal() bool {
	return z != ZoneNeutral
}

// IsGolden returns true if the zone is a golden zone
func (z SignalZone) IsGolden() bool {
	return z == ZoneGoldenLong || z == ZoneGoldenShort
}

// IsBullish returns true if the zone is bullish
func (z SignalZone) IsBullish() bool {
	return z == ZoneGoldenLong || z == ZoneWatchLong
}
