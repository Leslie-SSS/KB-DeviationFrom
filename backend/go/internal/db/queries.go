package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/keepbuild/kbdeviation/internal/models"
)

// KlineQueries handles kline database operations
type KlineQueries struct {
	db *Database
}

// NewKlineQueries creates a new KlineQueries instance
func NewKlineQueries(db *Database) *KlineQueries {
	return &KlineQueries{db: db}
}

// InsertBatch inserts multiple klines in a single transaction
func (q *KlineQueries) InsertBatch(klines []models.KlineCandle) error {
	if len(klines) == 0 {
		return nil
	}

	return q.db.Transaction(func(tx *sql.Tx) error {
		stmt, err := tx.Prepare(`
			INSERT OR REPLACE INTO klines 
			(symbol, interval, open_time, open, high, low, close, volume, close_time)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return fmt.Errorf("failed to prepare statement: %w", err)
		}
		defer stmt.Close()

		for _, k := range klines {
			_, err := stmt.Exec(
				k.Symbol, k.Interval, k.Time,
				k.Open, k.High, k.Low, k.Close, k.Volume, k.CloseTime,
			)
			if err != nil {
				return fmt.Errorf("failed to insert kline: %w", err)
			}
		}

		return nil
	})
}

// GetBySymbolInterval retrieves klines for a symbol and interval
func (q *KlineQueries) GetBySymbolInterval(symbol, interval string, limit int) ([]models.KlineCandle, error) {
	if limit == 0 {
		limit = 200
	}

	query := `
		SELECT symbol, interval, open_time, open, high, low, close, volume, close_time
		FROM klines
		WHERE symbol = ? AND interval = ?
		ORDER BY open_time DESC
		LIMIT ?
	`

	rows, err := q.db.Query(query, symbol, interval, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query klines: %w", err)
	}
	defer rows.Close()

	var klines []models.KlineCandle
	for rows.Next() {
		var k models.KlineCandle
		err := rows.Scan(
			&k.Symbol, &k.Interval, &k.Time,
			&k.Open, &k.High, &k.Low, &k.Close, &k.Volume, &k.CloseTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan kline: %w", err)
		}
		klines = append(klines, k)
	}

	// Reverse to get chronological order
	for i, j := 0, len(klines)-1; i < j; i, j = i+1, j-1 {
		klines[i], klines[j] = klines[j], klines[i]
	}

	return klines, nil
}

// DeleteOlderThan removes klines older than the specified time
func (q *KlineQueries) DeleteOlderThan(symbol, interval string, beforeTime int64) error {
	_, err := q.db.Exec(
		"DELETE FROM klines WHERE symbol = ? AND interval = ? AND open_time < ?",
		symbol, interval, beforeTime,
	)
	if err != nil {
		return fmt.Errorf("failed to delete old klines: %w", err)
	}
	return nil
}

// QuadrantQueries handles quadrant point database operations
type QuadrantQueries struct {
	db *Database
}

// NewQuadrantQueries creates a new QuadrantQueries instance
func NewQuadrantQueries(db *Database) *QuadrantQueries {
	return &QuadrantQueries{db: db}
}

// Upsert inserts or updates a quadrant point
func (q *QuadrantQueries) Upsert(point *models.QuadrantPoint) error {
	query := `
		INSERT OR REPLACE INTO quadrant_points
		(id, symbol, interval, rsi, score, zone, price, change24h, volume24h, divergence_strength, detected_at, last_update)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now().Unix()
	_, err := q.db.Exec(query,
		point.ID, point.Symbol, point.Interval, point.RSI, point.Score, point.Zone,
		point.Price, point.Change24h, point.Volume24h, point.DivergenceStrength,
		point.DetectedAt.Unix(), now,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert quadrant point: %w", err)
	}

	point.LastUpdate = time.Now()
	return nil
}

// GetAll retrieves all quadrant points
func (q *QuadrantQueries) GetAll() ([]models.QuadrantPoint, error) {
	query := `
		SELECT id, symbol, interval, rsi, score, zone, price, change24h, volume24h, 
		       divergence_strength, detected_at, last_update
		FROM quadrant_points
		ORDER BY ABS(score) DESC
	`

	rows, err := q.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query quadrant points: %w", err)
	}
	defer rows.Close()

	var points []models.QuadrantPoint
	for rows.Next() {
		var p models.QuadrantPoint
		var detectedAt, lastUpdate int64
		err := rows.Scan(
			&p.ID, &p.Symbol, &p.Interval, &p.RSI, &p.Score, &p.Zone,
			&p.Price, &p.Change24h, &p.Volume24h, &p.DivergenceStrength,
			&detectedAt, &lastUpdate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan quadrant point: %w", err)
		}
		p.DetectedAt = time.Unix(detectedAt, 0)
		p.LastUpdate = time.Unix(lastUpdate, 0)
		points = append(points, p)
	}

	return points, nil
}

// GetByZone retrieves quadrant points filtered by zone
func (q *QuadrantQueries) GetByZone(zones []models.SignalZone) ([]models.QuadrantPoint, error) {
	if len(zones) == 0 {
		return q.GetAll()
	}

	// Build query with correct number of placeholders
	placeholders := ""
	zoneStrs := make([]interface{}, len(zones))
	for i, z := range zones {
		if i > 0 {
			placeholders += ", "
		}
		placeholders += "?"
		zoneStrs[i] = string(z)
	}

	query := `
		SELECT id, symbol, interval, rsi, score, zone, price, change24h, volume24h,
		       divergence_strength, detected_at, last_update
		FROM quadrant_points
		WHERE zone IN (` + placeholders + `)
		ORDER BY ABS(score) DESC
	`

	rows, err := q.db.Query(query, zoneStrs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query quadrant points by zone: %w", err)
	}
	defer rows.Close()

	var points []models.QuadrantPoint
	for rows.Next() {
		var p models.QuadrantPoint
		var detectedAt, lastUpdate int64
		err := rows.Scan(
			&p.ID, &p.Symbol, &p.Interval, &p.RSI, &p.Score, &p.Zone,
			&p.Price, &p.Change24h, &p.Volume24h, &p.DivergenceStrength,
			&detectedAt, &lastUpdate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan quadrant point: %w", err)
		}
		p.DetectedAt = time.Unix(detectedAt, 0)
		p.LastUpdate = time.Unix(lastUpdate, 0)
		points = append(points, p)
	}

	return points, nil
}

// Delete removes a quadrant point by ID
func (q *QuadrantQueries) Delete(id string) error {
	_, err := q.db.Exec("DELETE FROM quadrant_points WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete quadrant point: %w", err)
	}
	return nil
}

// SignalQueries handles signal database operations
type SignalQueries struct {
	db *Database
}

// NewSignalQueries creates a new SignalQueries instance
func NewSignalQueries(db *Database) *SignalQueries {
	return &SignalQueries{db: db}
}

// Insert records a new signal
func (q *SignalQueries) Insert(signal *models.DivergencePoint, symbol, interval string, score int) error {
	query := `
		INSERT INTO signals (symbol, interval, signal_type, rsi, score, price, strength, wave, detected_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := q.db.Exec(query,
		symbol, interval, signal.Type, signal.RSILevel, score,
		signal.PriceLevel, signal.Strength, signal.Wave, signal.Time,
	)
	if err != nil {
		return fmt.Errorf("failed to insert signal: %w", err)
	}

	return nil
}

// GetRecent retrieves recent signals
func (q *SignalQueries) GetRecent(limit int) ([]models.DivergencePoint, error) {
	if limit == 0 {
		limit = 50
	}

	query := `
		SELECT signal_type, wave, price, rsi, strength, detected_at
		FROM signals
		ORDER BY detected_at DESC
		LIMIT ?
	`

	rows, err := q.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query signals: %w", err)
	}
	defer rows.Close()

	var signals []models.DivergencePoint
	for rows.Next() {
		var s models.DivergencePoint
		var signalType string
		err := rows.Scan(
			&signalType, &s.Wave, &s.PriceLevel, &s.RSILevel, &s.Strength, &s.Time,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan signal: %w", err)
		}
		s.Type = models.DivergenceType(signalType)
		signals = append(signals, s)
	}

	return signals, nil
}
