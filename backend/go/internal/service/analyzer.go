package service

import (
	"context"
	"fmt"
	"time"

	"github.com/keepbuild/kbdeviation/internal/db"
	"github.com/keepbuild/kbdeviation/internal/models"
	"github.com/keepbuild/kbdeviation/internal/python"
	"go.uber.org/zap"
)

// AnalyzerService handles analysis operations
type AnalyzerService struct {
	queries *db.QuadrantQueries
	bridge  *python.Bridge
	log     *zap.Logger
}

// NewAnalyzerService creates a new AnalyzerService
func NewAnalyzerService(database *db.Database, bridge *python.Bridge, log *zap.Logger) *AnalyzerService {
	return &AnalyzerService{
		queries: db.NewQuadrantQueries(database),
		bridge:  bridge,
		log:     log,
	}
}

// AnalyzeKlines analyzes kline data and generates signals
func (s *AnalyzerService) AnalyzeKlines(ctx context.Context, symbol, interval string, klines []models.KlineCandle) (*models.QuadrantPoint, error) {
	if len(klines) == 0 {
		return nil, fmt.Errorf("no kline data provided for analysis")
	}

	// Convert klines to map format for Python
	klineData := make([]map[string]interface{}, len(klines))
	for i, k := range klines {
		klineData[i] = map[string]interface{}{
			"time":   k.Time,
			"open":   k.Open,
			"high":   k.High,
			"low":    k.Low,
			"close":  k.Close,
			"volume": k.Volume,
		}
	}

	// Call Python for analysis
	result, err := s.bridge.Analyze(ctx, klineData)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze klines: %w", err)
	}

	// Extract values from quadrantPoint in result
	qp, ok := result["quadrantPoint"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response format: missing quadrantPoint")
	}

	rsi, _ := qp["rsi"].(float64)

	// score may be int or float64 from JSON
	var score int
	switch v := qp["score"].(type) {
	case int:
		score = v
	case float64:
		score = int(v)
	}

	zoneStr, _ := qp["zone"].(string)

	// divergenceStrength may be int or float64
	var divergenceStrength int
	switch v := qp["divergenceStrength"].(type) {
	case int:
		divergenceStrength = v
	case float64:
		divergenceStrength = int(v)
	}

	// Create quadrant point
	point := &models.QuadrantPoint{
		ID:                 fmt.Sprintf("%s_%s", symbol, interval),
		Symbol:             symbol,
		Interval:           interval,
		RSI:                rsi,
		Score:              score,
		Zone:               models.FromZone(zoneStr),
		Price:              klines[len(klines)-1].Close,
		DivergenceStrength: divergenceStrength,
	}

	// Get latest candle for price info
	if len(klines) > 0 {
		point.Price = klines[len(klines)-1].Close
	}

	// Save to database
	if err := s.queries.Upsert(point); err != nil {
		s.log.Error("Failed to save quadrant point",
			zap.Error(err),
			zap.String("symbol", symbol),
			zap.String("interval", interval),
		)
		return nil, err
	}

	return point, nil
}

// GetQuadrantPoints retrieves all quadrant points
func (s *AnalyzerService) GetQuadrantPoints() ([]models.QuadrantPoint, error) {
	return s.queries.GetAll()
}

// GetQuadrantPointsByZone retrieves quadrant points by zone
func (s *AnalyzerService) GetQuadrantPointsByZone(zones []models.SignalZone) ([]models.QuadrantPoint, error) {
	return s.queries.GetByZone(zones)
}

// AnalyzeKlinesFull analyzes kline data and returns full result including indicators
func (s *AnalyzerService) AnalyzeKlinesFull(ctx context.Context, symbol, interval string, klines []models.KlineCandle) (*models.KlineDataResponse, error) {
	start := time.Now()
	if len(klines) == 0 {
		return nil, fmt.Errorf("no kline data provided for analysis")
	}

	// Convert klines to map format for Python
	klineData := make([]map[string]interface{}, len(klines))
	for i, k := range klines {
		klineData[i] = map[string]interface{}{
			"time":   k.Time,
			"open":   k.Open,
			"high":   k.High,
			"low":    k.Low,
			"close":  k.Close,
			"volume": k.Volume,
		}
	}

	// Call Python for analysis
	result, err := s.bridge.Analyze(ctx, klineData)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze klines: %w", err)
	}

	// Parse indicators from result
	indicators := make([]models.IndicatorData, 0)
	if indicatorsRaw, ok := result["indicators"].([]interface{}); ok {
		for _, ind := range indicatorsRaw {
			if indMap, ok := ind.(map[string]interface{}); ok {
				// Safely extract time field
				timeVal, ok := indMap["time"].(float64)
				if !ok {
					s.log.Warn("Invalid time field in indicator, skipping",
						zap.Any("time", indMap["time"]),
					)
					continue
				}
				indicator := models.IndicatorData{
					Time: int64(timeVal),
				}
				if rsi, ok := indMap["rsi"].(float64); ok {
					indicator.RSI = rsi
				}
				if macd, ok := indMap["macd"].(float64); ok {
					indicator.MACD = macd
				}
				if macdSignal, ok := indMap["macdSignal"].(float64); ok {
					indicator.MACDSignal = macdSignal
				}
				if macdHistogram, ok := indMap["macdHistogram"].(float64); ok {
					indicator.MACDHistogram = macdHistogram
				}
				indicators = append(indicators, indicator)
			}
		}
	}

	// Parse divergences from result
	divergences := make([]models.DivergencePoint, 0)
	if divergencesRaw, ok := result["divergences"].([]interface{}); ok {
		for _, div := range divergencesRaw {
			if divMap, ok := div.(map[string]interface{}); ok {
				// Safely extract time field
				timeVal, ok := divMap["time"].(float64)
				if !ok {
					s.log.Warn("Invalid time field in divergence, skipping",
						zap.Any("time", divMap["time"]),
					)
					continue
				}
				divergence := models.DivergencePoint{
					Time: int64(timeVal),
				}
				if divType, ok := divMap["type"].(string); ok {
					divergence.Type = models.DivergenceType(divType)
				}
				if wave, ok := divMap["wave"].(float64); ok {
					divergence.Wave = int(wave)
				}
				if priceLevel, ok := divMap["priceLevel"].(float64); ok {
					divergence.PriceLevel = priceLevel
				}
				if rsiLevel, ok := divMap["rsiLevel"].(float64); ok {
					divergence.RSILevel = rsiLevel
				}
				if strength, ok := divMap["strength"].(float64); ok {
					divergence.Strength = strength
				}
				divergences = append(divergences, divergence)
			}
		}
	}

	s.log.Info("AnalyzeKlinesFull completed",
		zap.String("symbol", symbol),
		zap.String("interval", interval),
		zap.Int("klineCount", len(klines)),
		zap.Int("indicatorCount", len(indicators)),
		zap.Int("divergenceCount", len(divergences)),
		zap.Duration("duration", time.Since(start)),
	)

	return &models.KlineDataResponse{
		Symbol:      symbol,
		Interval:    interval,
		Candles:     klines,
		Indicators:  indicators,
		Divergences: divergences,
	}, nil
}
