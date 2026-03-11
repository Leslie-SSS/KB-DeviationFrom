package models

import (
	"testing"
)

func TestSignalZoneIsSignal(t *testing.T) {
	tests := []struct {
		zone    SignalZone
		isSignal bool
	}{
		{ZoneGoldenLong, true},
		{ZoneGoldenShort, true},
		{ZoneWatchLong, true},
		{ZoneWatchShort, true},
		{ZoneNeutral, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.zone), func(t *testing.T) {
			if tt.zone.IsSignal() != tt.isSignal {
				t.Errorf("IsSignal() = %v, want %v", tt.zone.IsSignal(), tt.isSignal)
			}
		})
	}
}

func TestSignalZoneIsGolden(t *testing.T) {
	tests := []struct {
		zone     SignalZone
		isGolden bool
	}{
		{ZoneGoldenLong, true},
		{ZoneGoldenShort, true},
		{ZoneWatchLong, false},
		{ZoneWatchShort, false},
		{ZoneNeutral, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.zone), func(t *testing.T) {
			if tt.zone.IsGolden() != tt.isGolden {
				t.Errorf("IsGolden() = %v, want %v", tt.zone.IsGolden(), tt.isGolden)
			}
		})
	}
}

func TestSignalZoneIsBullish(t *testing.T) {
	tests := []struct {
		zone      SignalZone
		isBullish bool
	}{
		{ZoneGoldenLong, true},
		{ZoneWatchLong, true},
		{ZoneGoldenShort, false},
		{ZoneWatchShort, false},
		{ZoneNeutral, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.zone), func(t *testing.T) {
			if tt.zone.IsBullish() != tt.isBullish {
				t.Errorf("IsBullish() = %v, want %v", tt.zone.IsBullish(), tt.isBullish)
			}
		})
	}
}

func TestFromZone(t *testing.T) {
	tests := []struct {
		input string
		want  SignalZone
	}{
		{"GOLDEN_LONG", ZoneGoldenLong},
		{"GOLDEN_SHORT", ZoneGoldenShort},
		{"WATCH_LONG", ZoneWatchLong},
		{"WATCH_SHORT", ZoneWatchShort},
		{"NEUTRAL", ZoneNeutral},
		{"unknown", ZoneNeutral},
		{"", ZoneNeutral},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := FromZone(tt.input)
			if got != tt.want {
				t.Errorf("FromZone(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestQuadrantPointTableName(t *testing.T) {
	p := QuadrantPoint{}
	if p.TableName() != "quadrant_points" {
		t.Errorf("TableName() = %q, want %q", p.TableName(), "quadrant_points")
	}
}

func TestKlineCandleTableName(t *testing.T) {
	k := KlineCandle{}
	if k.TableName() != "klines" {
		t.Errorf("TableName() = %q, want %q", k.TableName(), "klines")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Port != 8080 {
		t.Errorf("default Port = %d, want 8080", cfg.Port)
	}
	if cfg.Env != "development" {
		t.Errorf("default Env = %q, want development", cfg.Env)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("default LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.CacheTTL != 300 {
		t.Errorf("default CacheTTL = %d, want 300", cfg.CacheTTL)
	}
	if cfg.RateLimitQPS != 60 {
		t.Errorf("default RateLimitQPS = %d, want 60", cfg.RateLimitQPS)
	}
}
