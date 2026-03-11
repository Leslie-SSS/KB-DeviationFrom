package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/keepbuild/kbdeviation/internal/binance"
	"github.com/keepbuild/kbdeviation/internal/db"
	"github.com/keepbuild/kbdeviation/internal/models"
	"go.uber.org/zap"
)

// DataFetcher handles fetching and processing market data
type DataFetcher struct {
	binance   *binance.RestClient
	analyzer  *AnalyzerService
	klineDB   *db.KlineQueries
	quadrantDB *db.QuadrantQueries
	log       *zap.Logger

	symbols   []string
	intervals []string

	mu     sync.RWMutex
	running bool
	stopCh chan struct{}
}

// DefaultSymbols will be populated dynamically from Binance API
var DefaultSymbols = []string{}

// Default intervals
var DefaultIntervals = []string{"1d"}

// NewDataFetcher creates a new DataFetcher
func NewDataFetcher(
	binanceClient *binance.RestClient,
	analyzer *AnalyzerService,
	database *db.Database,
	log *zap.Logger,
) *DataFetcher {
	// Fetch all USDT trading pairs from Binance
	symbols := fetchAllUSDTSymbols(binanceClient, log)
	if len(symbols) == 0 {
		log.Warn("Failed to fetch symbols from Binance, using fallback list")
		symbols = []string{"BTCUSDT", "ETHUSDT", "BNBUSDT", "SOLUSDT", "XRPUSDT"}
	}

	return &DataFetcher{
		binance:    binanceClient,
		analyzer:   analyzer,
		klineDB:    db.NewKlineQueries(database),
		quadrantDB: db.NewQuadrantQueries(database),
		log:        log,
		symbols:    symbols,
		intervals:  DefaultIntervals,
		stopCh:     make(chan struct{}),
	}
}

// fetchAllUSDTSymbols fetches all USDT trading pairs from Binance
func fetchAllUSDTSymbols(client *binance.RestClient, log *zap.Logger) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	info, err := client.GetExchangeInfo(ctx)
	if err != nil {
		log.Error("Failed to fetch exchange info", zap.Error(err))
		return nil
	}

	symbols := []string{}
	if symbolsArr, ok := info["symbols"].([]interface{}); ok {
		for _, s := range symbolsArr {
			if sym, ok := s.(map[string]interface{}); ok {
				symbol, _ := sym["symbol"].(string)
				status, _ := sym["status"].(string)
				quoteAsset, _ := sym["quoteAsset"].(string)

				// Only include USDT pairs with TRADING status
				if status == "TRADING" && quoteAsset == "USDT" && symbol != "" {
					symbols = append(symbols, symbol)
				}
			}
		}
	}

	log.Info("Fetched USDT trading pairs from Binance", zap.Int("count", len(symbols)))
	return symbols
}

// SetSymbols sets the symbols to monitor
func (f *DataFetcher) SetSymbols(symbols []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.symbols = symbols
}

// SetIntervals sets the intervals to analyze
func (f *DataFetcher) SetIntervals(intervals []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.intervals = intervals
}

// Start starts the data fetching loop
func (f *DataFetcher) Start(interval time.Duration) {
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		return
	}
	f.running = true
	f.mu.Unlock()

	go f.runLoop(interval)
}

// Stop stops the data fetching loop
func (f *DataFetcher) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.running {
		return
	}

	close(f.stopCh)
	f.running = false
}

// runLoop runs the periodic data fetch
func (f *DataFetcher) runLoop(interval time.Duration) {
	// Initial fetch
	f.FetchAll(context.Background())

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-f.stopCh:
			f.log.Info("Data fetcher stopped")
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			f.FetchAll(ctx)
			cancel()
		}
	}
}

// FetchAll fetches data for all configured symbols and intervals
func (f *DataFetcher) FetchAll(ctx context.Context) {
	f.mu.RLock()
	symbols := make([]string, len(f.symbols))
	copy(symbols, f.symbols)
	intervals := make([]string, len(f.intervals))
	copy(intervals, f.intervals)
	f.mu.RUnlock()

	f.log.Info("Starting data fetch",
		zap.Int("symbolCount", len(symbols)),
		zap.Int("intervalCount", len(intervals)))

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5) // Limit concurrent requests

	for _, symbol := range symbols {
		for _, interval := range intervals {
			wg.Add(1)
			go func(s, i string) {
				defer wg.Done()
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				if err := f.FetchAndAnalyze(ctx, s, i); err != nil {
					f.log.Warn("Failed to fetch/analyze",
						zap.String("symbol", s),
						zap.String("interval", i),
						zap.Error(err))
				}
			}(symbol, interval)
		}
	}

	wg.Wait()
	f.log.Info("Data fetch completed")
}

// FetchAndAnalyze fetches klines for a symbol/interval and analyzes them
func (f *DataFetcher) FetchAndAnalyze(ctx context.Context, symbol, interval string) error {
	// Fetch klines from Binance
	klines, err := f.binance.GetKlines(ctx, symbol, interval, 200)
	if err != nil {
		return fmt.Errorf("failed to fetch klines: %w", err)
	}

	if len(klines) == 0 {
		return fmt.Errorf("no klines returned")
	}

	// Store klines in database
	if err := f.klineDB.InsertBatch(klines); err != nil {
		return fmt.Errorf("failed to store klines: %w", err)
	}

	// Get 24h ticker for additional data
	ticker, err := f.binance.Get24hTicker(ctx, symbol)
	if err != nil {
		f.log.Debug("Failed to get 24h ticker", zap.String("symbol", symbol), zap.Error(err))
	}

	// Analyze klines and create quadrant point
	if f.analyzer != nil {
		point, err := f.analyzer.AnalyzeKlines(ctx, symbol, interval, klines)
		if err != nil {
			return fmt.Errorf("failed to analyze klines: %w", err)
		}

		// Update with 24h data
		if ticker != nil && point != nil {
			point.Change24h = parsePercent(ticker.PriceChangePercent)
			point.Volume24h = parseFloat(ticker.QuoteVolume)
			if err := f.quadrantDB.Upsert(point); err != nil {
				f.log.Warn("Failed to update quadrant point with 24h data", zap.Error(err))
			}
		}

		f.log.Debug("Analyzed symbol",
			zap.String("symbol", symbol),
			zap.String("interval", interval),
			zap.Float64("rsi", point.RSI),
			zap.Int("score", point.Score),
			zap.String("zone", string(point.Zone)))
	}

	return nil
}

// FetchOnce performs a single fetch for a specific symbol/interval
func (f *DataFetcher) FetchOnce(ctx context.Context, symbol, interval string, limit int) ([]models.KlineCandle, error) {
	klines, err := f.binance.GetKlines(ctx, symbol, interval, limit)
	if err != nil {
		return nil, err
	}

	if len(klines) > 0 {
		if err := f.klineDB.InsertBatch(klines); err != nil {
			f.log.Warn("Failed to store klines", zap.Error(err))
		}
	}

	return klines, nil
}

// Helper functions
func parsePercent(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
