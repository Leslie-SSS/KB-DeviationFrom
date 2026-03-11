package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/keepbuild/kbdeviation/internal/models"
)

// setupTestDB creates a temporary database for testing
func setupTestDB(t *testing.T) *Database {
	t.Helper()

	// Create temp directory
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	database, err := New(Config{
		Path:         dbPath,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}

	// Run migrations
	if err := database.RunMigrations(); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return database
}

func TestNewDatabase(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	if database == nil {
		t.Fatal("expected database to be created")
	}
}

func TestDatabasePing(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	if err := database.Ping(); err != nil {
		t.Errorf("expected ping to succeed: %v", err)
	}
}

func TestDatabaseClose(t *testing.T) {
	database := setupTestDB(t)

	if err := database.Close(); err != nil {
		t.Errorf("expected close to succeed: %v", err)
	}
}

func TestTransaction(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	err := database.Transaction(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO klines (symbol, interval, open_time, open, high, low, close, volume) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			"BTCUSDT", "1h", time.Now().Unix(), 50000.0, 51000.0, 49000.0, 50500.0, 1000.0)
		return err
	})

	if err != nil {
		t.Errorf("expected transaction to succeed: %v", err)
	}
}

func TestTransactionRollback(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	// Transaction that should rollback
	err := database.Transaction(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO klines (symbol, interval, open_time, open, high, low, close, volume) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			"BTCUSDT", "1h", time.Now().Unix(), 50000.0, 51000.0, 49000.0, 50500.0, 1000.0)
		if err != nil {
			return err
		}
		// Force rollback
		return os.ErrClosed
	})

	if err == nil {
		t.Error("expected transaction to fail")
	}

	// Verify data was rolled back
	var count int
	database.QueryRow("SELECT COUNT(*) FROM klines").Scan(&count)
	if count != 0 {
		t.Errorf("expected 0 rows after rollback, got %d", count)
	}
}

func TestGetSchemaVersion(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	version, err := database.GetSchemaVersion()
	if err != nil {
		t.Errorf("expected to get schema version: %v", err)
	}
	if version < 1 {
		t.Errorf("expected schema version >= 1, got %d", version)
	}
}

// KlineQueries Tests

func TestKlineQueriesInsertBatch(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewKlineQueries(database)

	klines := []models.KlineCandle{
		{Symbol: "BTCUSDT", Interval: "1h", Time: 1000, Open: 50000, High: 51000, Low: 49000, Close: 50500, Volume: 1000},
		{Symbol: "BTCUSDT", Interval: "1h", Time: 2000, Open: 50500, High: 51500, Low: 49500, Close: 51000, Volume: 1100},
	}

	err := queries.InsertBatch(klines)
	if err != nil {
		t.Errorf("expected insert to succeed: %v", err)
	}
}

func TestKlineQueriesGetBySymbolInterval(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewKlineQueries(database)

	// Insert test data
	klines := []models.KlineCandle{
		{Symbol: "BTCUSDT", Interval: "1h", Time: 1000, Open: 50000, High: 51000, Low: 49000, Close: 50500, Volume: 1000},
		{Symbol: "BTCUSDT", Interval: "1h", Time: 2000, Open: 50500, High: 51500, Low: 49500, Close: 51000, Volume: 1100},
	}
	queries.InsertBatch(klines)

	// Retrieve
	result, err := queries.GetBySymbolInterval("BTCUSDT", "1h", 10)
	if err != nil {
		t.Errorf("expected query to succeed: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 klines, got %d", len(result))
	}
}

func TestKlineQueriesGetBySymbolIntervalEmpty(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewKlineQueries(database)

	result, err := queries.GetBySymbolInterval("NONEXISTENT", "1h", 10)
	if err != nil {
		t.Errorf("expected query to succeed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 klines, got %d", len(result))
	}
}

func TestKlineQueriesDeleteOlderThan(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewKlineQueries(database)

	// Insert test data
	klines := []models.KlineCandle{
		{Symbol: "BTCUSDT", Interval: "1h", Time: 1000, Open: 50000, High: 51000, Low: 49000, Close: 50500, Volume: 1000},
		{Symbol: "BTCUSDT", Interval: "1h", Time: 2000, Open: 50500, High: 51500, Low: 49500, Close: 51000, Volume: 1100},
	}
	queries.InsertBatch(klines)

	// Delete old data
	err := queries.DeleteOlderThan("BTCUSDT", "1h", 1500)
	if err != nil {
		t.Errorf("expected delete to succeed: %v", err)
	}

	// Verify
	result, _ := queries.GetBySymbolInterval("BTCUSDT", "1h", 10)
	if len(result) != 1 {
		t.Errorf("expected 1 kline after delete, got %d", len(result))
	}
}

// QuadrantQueries Tests

func TestQuadrantQueriesUpsert(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewQuadrantQueries(database)

	point := &models.QuadrantPoint{
		ID:                 "BTCUSDT_1h",
		Symbol:             "BTCUSDT",
		Interval:           "1h",
		RSI:                25.5,
		Score:              85,
		Zone:               models.ZoneGoldenLong,
		Price:              50000.0,
		Change24h:          -3.2,
		Volume24h:          1000000,
		DivergenceStrength: 88,
		DetectedAt:         time.Now(),
	}

	err := queries.Upsert(point)
	if err != nil {
		t.Errorf("expected upsert to succeed: %v", err)
	}
}

func TestQuadrantQueriesGetAll(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewQuadrantQueries(database)

	// Insert test data
	point1 := &models.QuadrantPoint{
		ID:                 "BTCUSDT_1h",
		Symbol:             "BTCUSDT",
		Interval:           "1h",
		RSI:                25.5,
		Score:              85,
		Zone:               models.ZoneGoldenLong,
		Price:              50000.0,
		DivergenceStrength: 88,
		DetectedAt:         time.Now(),
	}
	point2 := &models.QuadrantPoint{
		ID:                 "ETHUSDT_1h",
		Symbol:             "ETHUSDT",
		Interval:           "1h",
		RSI:                75.5,
		Score:              -85,
		Zone:               models.ZoneGoldenShort,
		Price:              3000.0,
		DivergenceStrength: 90,
		DetectedAt:         time.Now(),
	}
	queries.Upsert(point1)
	queries.Upsert(point2)

	// Get all
	result, err := queries.GetAll()
	if err != nil {
		t.Errorf("expected query to succeed: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 points, got %d", len(result))
	}
}

func TestQuadrantQueriesGetByZone(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewQuadrantQueries(database)

	// Insert test data
	point1 := &models.QuadrantPoint{
		ID:                 "BTCUSDT_1h",
		Symbol:             "BTCUSDT",
		Interval:           "1h",
		RSI:                25.5,
		Score:              85,
		Zone:               models.ZoneGoldenLong,
		Price:              50000.0,
		DivergenceStrength: 88,
		DetectedAt:         time.Now(),
	}
	point2 := &models.QuadrantPoint{
		ID:                 "ETHUSDT_1h",
		Symbol:             "ETHUSDT",
		Interval:           "1h",
		RSI:                75.5,
		Score:              -85,
		Zone:               models.ZoneGoldenShort,
		Price:              3000.0,
		DivergenceStrength: 90,
		DetectedAt:         time.Now(),
	}
	queries.Upsert(point1)
	queries.Upsert(point2)

	// Query by zone
	result, err := queries.GetByZone([]models.SignalZone{models.ZoneGoldenLong})
	if err != nil {
		t.Fatalf("expected query to succeed: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 point, got %d", len(result))
	}
	if result[0].Zone != models.ZoneGoldenLong {
		t.Errorf("expected GOLDEN_LONG zone, got %s", result[0].Zone)
	}
}

func TestQuadrantQueriesDelete(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewQuadrantQueries(database)

	// Insert test data
	point := &models.QuadrantPoint{
		ID:                 "BTCUSDT_1h",
		Symbol:             "BTCUSDT",
		Interval:           "1h",
		RSI:                25.5,
		Score:              85,
		Zone:               models.ZoneGoldenLong,
		Price:              50000.0,
		DivergenceStrength: 88,
		DetectedAt:         time.Now(),
	}
	queries.Upsert(point)

	// Delete
	err := queries.Delete("BTCUSDT_1h")
	if err != nil {
		t.Errorf("expected delete to succeed: %v", err)
	}

	// Verify
	result, _ := queries.GetAll()
	if len(result) != 0 {
		t.Errorf("expected 0 points after delete, got %d", len(result))
	}
}

// SignalQueries Tests

func TestSignalQueriesInsert(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewSignalQueries(database)

	signal := &models.DivergencePoint{
		Type:       models.DivergenceBullish,
		Wave:       1,
		PriceLevel: 50000.0,
		RSILevel:   25.5,
		Strength:   88.5,
		Time:       time.Now().Unix(),
	}

	err := queries.Insert(signal, "BTCUSDT", "1h", 85)
	if err != nil {
		t.Errorf("expected insert to succeed: %v", err)
	}
}

func TestSignalQueriesGetRecent(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewSignalQueries(database)

	// Insert test data
	signal := &models.DivergencePoint{
		Type:       models.DivergenceBullish,
		Wave:       1,
		PriceLevel: 50000.0,
		RSILevel:   25.5,
		Strength:   88.5,
		Time:       time.Now().Unix(),
	}
	queries.Insert(signal, "BTCUSDT", "1h", 85)

	// Get recent
	result, err := queries.GetRecent(10)
	if err != nil {
		t.Errorf("expected query to succeed: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 signal, got %d", len(result))
	}
}

func TestSignalQueriesGetRecentEmpty(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	queries := NewSignalQueries(database)

	result, err := queries.GetRecent(10)
	if err != nil {
		t.Errorf("expected query to succeed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 signals, got %d", len(result))
	}
}

// Benchmark tests

func BenchmarkKlineInsertBatch(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	database, _ := New(Config{Path: dbPath})
	defer database.Close()
	database.RunMigrations()

	queries := NewKlineQueries(database)

	// Create test data
	klines := make([]models.KlineCandle, 200)
	for i := 0; i < 200; i++ {
		klines[i] = models.KlineCandle{
			Symbol:   "BTCUSDT",
			Interval: "1h",
			Time:     int64(i * 3600),
			Open:     50000.0,
			High:     51000.0,
			Low:      49000.0,
			Close:    50500.0,
			Volume:   1000.0,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queries.InsertBatch(klines)
	}
}

func BenchmarkQuadrantGetAll(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	database, _ := New(Config{Path: dbPath})
	defer database.Close()
	database.RunMigrations()

	queries := NewQuadrantQueries(database)

	// Insert test data
	for i := 0; i < 100; i++ {
		point := &models.QuadrantPoint{
			ID:                 string(rune(i)),
			Symbol:             "BTCUSDT",
			Interval:           "1h",
			RSI:                25.5,
			Score:              85,
			Zone:               models.ZoneGoldenLong,
			Price:              50000.0,
			DivergenceStrength: 88,
			DetectedAt:         time.Now(),
		}
		queries.Upsert(point)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queries.GetAll()
	}
}
