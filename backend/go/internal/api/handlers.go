package api

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keepbuild/kbdeviation/internal/db"
	"github.com/keepbuild/kbdeviation/internal/models"
	"github.com/keepbuild/kbdeviation/internal/service"
	"go.uber.org/zap"
)

var (
	validSymbol   = regexp.MustCompile(`^[A-Z0-9]{2,15}USDT$`)
	validInterval = map[string]bool{"1d": true, "ALL": true}
)

// Handlers contains all HTTP handlers
type Handlers struct {
	db             *db.Database
	queries        *db.QuadrantQueries
	klineQ         *db.KlineQueries
	analyzer       *service.AnalyzerService
	log            *zap.Logger
	authMiddleware *AuthMiddleware
}

// NewHandlers creates a new Handlers instance
func NewHandlers(database *db.Database, analyzer *service.AnalyzerService, log *zap.Logger) *Handlers {
	return &Handlers{
		db:       database,
		queries:  db.NewQuadrantQueries(database),
		klineQ:   db.NewKlineQueries(database),
		analyzer: analyzer,
		log:      log,
	}
}

// HealthCheck handles /health endpoint (liveness)
func (h *Handlers) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
	})
}

// ReadinessCheck handles /ready endpoint (readiness)
func (h *Handlers) ReadinessCheck(c *gin.Context) {
	checks := map[string]bool{
		"database": h.db.Ping() == nil,
	}

	allHealthy := true
	for _, v := range checks {
		if !v {
			allHealthy = false
			break
		}
	}

	status := http.StatusOK
	if !allHealthy {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status":    ternary(allHealthy, "ready", "not_ready"),
		"checks":    checks,
		"timestamp": time.Now().Unix(),
	})
}

// GetQuadrantPoints handles GET /api/v1/quadrant/points
func (h *Handlers) GetQuadrantPoints(c *gin.Context) {
	// Parse query parameters
	interval := c.DefaultQuery("interval", "1d")
	minScore := parseIntDefault(c.Query("minScore"), 0)
	showNeutral := parseBoolDefault(c.Query("showNeutral"), true)
	page := parseIntDefault(c.Query("page"), 1)
	limit := parseIntDefault(c.Query("limit"), 500) // Increased from 50 to 500 to show all pairs
	zoneFilter := c.Query("zone")

	// Validate interval
	if !validInterval[interval] {
		SendErrorWithDetails(c, ErrIntervalInvalid, map[string]interface{}{
			"field":    "interval",
			"value":    interval,
			"expected": "one of: 1d, ALL",
		})
		return
	}

	// Get all points
	points, err := h.queries.GetAll()
	if err != nil {
		h.log.Error("Failed to get quadrant points",
			zap.Error(err),
			zap.String("requestId", c.GetString("requestId")),
		)
		SendError(c, ErrInternal)
		return
	}

	// Filter points
	filtered := h.filterPoints(points, interval, minScore, showNeutral, zoneFilter)

	// Paginate
	total := int64(len(filtered))
	start := (page - 1) * limit
	end := start + limit
	if start >= len(filtered) {
		filtered = []models.QuadrantPoint{}
	} else {
		if end > len(filtered) {
			end = len(filtered)
		}
		filtered = filtered[start:end]
	}

	c.JSON(http.StatusOK, SuccessResponseWithMeta(filtered, &Meta{
		Page:      page,
		Limit:     limit,
		Total:     total,
		Timestamp: time.Now().Unix(),
	}))
}

// GetKline handles GET /api/v1/kline/:symbol
func (h *Handlers) GetKline(c *gin.Context) {
	start := time.Now()
	symbol := c.Param("symbol")
	interval := c.DefaultQuery("interval", "1d")
	limit := parseIntDefault(c.Query("limit"), 200)

	// Validate symbol
	if !validSymbol.MatchString(symbol) {
		SendErrorWithDetails(c, ErrSymbolInvalid, map[string]interface{}{
			"field":    "symbol",
			"value":    symbol,
			"expected": "format: BTCUSDT",
		})
		return
	}

	// Validate interval
	if !validInterval[interval] || interval == "ALL" {
		SendErrorWithDetails(c, ErrIntervalInvalid, map[string]interface{}{
			"field":    "interval",
			"value":    interval,
			"expected": "one of: 1d",
		})
		return
	}

	// Limit check
	if limit > 500 {
		limit = 500
	}

	// Get klines
	klines, err := h.klineQ.GetBySymbolInterval(symbol, interval, limit)
	if err != nil {
		h.log.Error("Failed to get klines",
			zap.Error(err),
			zap.String("symbol", symbol),
			zap.String("interval", interval),
		)
		SendError(c, ErrInternal)
		return
	}

	if len(klines) == 0 {
		h.log.Warn("No kline data available",
			zap.String("symbol", symbol),
			zap.String("interval", interval),
			zap.Int("limit", limit),
		)
		SendError(c, ErrNoData)
		return
	}

	// Build response with real indicators if analyzer is available
	var response *models.KlineDataResponse
	analysisSucceeded := false
	if h.analyzer != nil {
		// Get full analysis with indicators
		analysisCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		fullResponse, err := h.analyzer.AnalyzeKlinesFull(analysisCtx, symbol, interval, klines)
		cancel()
		if err != nil {
			h.log.Warn("Failed to get full analysis, returning candles only",
				zap.Error(err),
				zap.String("symbol", symbol),
				zap.String("interval", interval),
			)
			// Fallback to empty indicators
			response = &models.KlineDataResponse{
				Symbol:      symbol,
				Interval:    interval,
				Candles:     klines,
				Indicators:  []models.IndicatorData{},
				Divergences: []models.DivergencePoint{},
			}
		} else {
			analysisSucceeded = true
			response = fullResponse
		}
	} else {
		response = &models.KlineDataResponse{
			Symbol:      symbol,
			Interval:    interval,
			Candles:     klines,
			Indicators:  []models.IndicatorData{},
			Divergences: []models.DivergencePoint{},
		}
	}

	h.log.Info("Kline request completed",
		zap.String("symbol", symbol),
		zap.String("interval", interval),
		zap.Int("limit", limit),
		zap.Int("klineCount", len(klines)),
		zap.Int("indicatorCount", len(response.Indicators)),
		zap.Int("divergenceCount", len(response.Divergences)),
		zap.Bool("analysisSucceeded", analysisSucceeded),
		zap.Duration("duration", time.Since(start)),
	)

	c.JSON(http.StatusOK, SuccessResponse(response))
}

// GetSignals handles GET /api/v1/signals
func (h *Handlers) GetSignals(c *gin.Context) {
	// Parse query parameters
	symbol := c.Query("symbol")
	interval := c.Query("interval")
	signalType := c.Query("type")
	minStrength := parseIntDefault(c.Query("minStrength"), 0)
	page := parseIntDefault(c.Query("page"), 1)
	limit := parseIntDefault(c.Query("limit"), 20)

	// Validate symbol if provided
	if symbol != "" && !validSymbol.MatchString(symbol) {
		SendErrorWithDetails(c, ErrSymbolInvalid, map[string]interface{}{
			"field":    "symbol",
			"value":    symbol,
			"expected": "format: BTCUSDT",
		})
		return
	}

	// Validate interval if provided
	if interval != "" && !validInterval[interval] {
		SendErrorWithDetails(c, ErrIntervalInvalid, map[string]interface{}{
			"field":    "interval",
			"value":    interval,
			"expected": "one of: 1d",
		})
		return
	}

	// Get quadrant points as signals
	points, err := h.queries.GetAll()
	if err != nil {
		h.log.Error("Failed to get signals",
			zap.Error(err),
			zap.String("requestId", c.GetString("requestId")),
		)
		SendError(c, ErrInternal)
		return
	}

	// Filter signals
	filtered := h.filterSignals(points, symbol, interval, signalType, minStrength)

	// Paginate
	total := int64(len(filtered))
	start := (page - 1) * limit
	end := start + limit
	if start >= len(filtered) {
		filtered = []models.QuadrantPoint{}
	} else {
		if end > len(filtered) {
			end = len(filtered)
		}
		filtered = filtered[start:end]
	}

	c.JSON(http.StatusOK, SuccessResponseWithMeta(filtered, &Meta{
		Page:      page,
		Limit:     limit,
		Total:     total,
		Timestamp: time.Now().Unix(),
	}))
}

// Helper functions

func (h *Handlers) filterPoints(points []models.QuadrantPoint, interval string, minScore int, showNeutral bool, zone string) []models.QuadrantPoint {
	result := make([]models.QuadrantPoint, 0)

	for _, p := range points {
		// Filter by interval
		if interval != "ALL" && p.Interval != interval {
			continue
		}

		// Filter by min score
		if minScore > 0 && abs(p.Score) < minScore {
			continue
		}

		// Filter by zone
		if zone != "" && string(p.Zone) != zone {
			continue
		}

		// Filter neutral zone
		if !showNeutral && p.Zone == models.ZoneNeutral {
			continue
		}

		result = append(result, p)
	}

	return result
}

func (h *Handlers) filterSignals(points []models.QuadrantPoint, symbol, interval, signalType string, minStrength int) []models.QuadrantPoint {
	result := make([]models.QuadrantPoint, 0)

	for _, p := range points {
		// Only include signal zones
		if !p.Zone.IsSignal() {
			continue
		}

		// Filter by symbol
		if symbol != "" && p.Symbol != symbol {
			continue
		}

		// Filter by interval
		if interval != "" && p.Interval != interval {
			continue
		}

		// Filter by signal type
		if signalType != "" {
			if signalType == "BULLISH" && !p.Zone.IsBullish() {
				continue
			}
			if signalType == "BEARISH" && p.Zone.IsBullish() {
				continue
			}
		}

		// Filter by strength
		if minStrength > 0 && p.DivergenceStrength < minStrength {
			continue
		}

		result = append(result, p)
	}

	return result
}

func parseIntDefault(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return val
}

func parseBoolDefault(s string, defaultValue bool) bool {
	if s == "" {
		return defaultValue
	}
	return s == "true" || s == "1"
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func ternary(condition bool, trueVal, falseVal string) string {
	if condition {
		return trueVal
	}
	return falseVal
}
