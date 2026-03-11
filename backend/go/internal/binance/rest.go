package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/keepbuild/kbdeviation/internal/models"
	"go.uber.org/zap"
)

// RestClient is a Binance REST API client
type RestClient struct {
	baseURL    string
	apiKey     string
	secretKey  string
	httpClient *http.Client
	limiter    *RateLimiter
	log        *zap.Logger
}

// RestClientConfig holds REST client configuration
type RestClientConfig struct {
	BaseURL   string
	APIKey    string
	SecretKey string
	ProxyURL  string
	Timeout   time.Duration
}

// NewRestClient creates a new Binance REST client
func NewRestClient(cfg RestClientConfig, log *zap.Logger) *RestClient {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	transport := &http.Transport{}
	if cfg.ProxyURL != "" {
		proxyURL, err := url.Parse(cfg.ProxyURL)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &RestClient{
		baseURL:   cfg.BaseURL,
		apiKey:    cfg.APIKey,
		secretKey: cfg.SecretKey,
		httpClient: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
		limiter: NewRateLimiter(2400, time.Minute), // Binance limit: 2400/min
		log:     log,
	}
}

// GetKlines fetches kline/candlestick data
func (c *RestClient) GetKlines(ctx context.Context, symbol, interval string, limit int) ([]models.KlineCandle, error) {
	// Wait for rate limiter
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter error: %w", err)
	}

	// Build URL - use /api/v3/klines for spot (works with data-api.binance.vision)
	endpoint := fmt.Sprintf("%s/api/v3/klines", c.baseURL)
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("interval", interval)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("X-MBX-APIKEY", c.apiKey)
	}

	// Execute request with retry
	var resp *http.Response
	err = RetryWithBackoff(ctx, 3, func() error {
		var reqErr error
		resp, reqErr = c.httpClient.Do(req)
		return reqErr
	})
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var rawKlines [][]interface{}
	if err := json.Unmarshal(body, &rawKlines); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to KlineCandle
	klines := make([]models.KlineCandle, 0, len(rawKlines))
	for _, raw := range rawKlines {
		kline, err := parseKline(raw, symbol, interval)
		if err != nil {
			c.log.Warn("Failed to parse kline", zap.Error(err))
			continue
		}
		klines = append(klines, kline)
	}

	return klines, nil
}

// GetExchangeInfo fetches exchange information
func (c *RestClient) GetExchangeInfo(ctx context.Context) (map[string]interface{}, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter error: %w", err)
	}

	// Use /api/v3/exchangeInfo for spot API
	endpoint := fmt.Sprintf("%s/api/v3/exchangeInfo", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("X-MBX-APIKEY", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// Get24hTicker fetches 24h ticker data
func (c *RestClient) Get24hTicker(ctx context.Context, symbol string) (*Ticker24h, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter error: %w", err)
	}

	// Use /api/v3/ticker/24hr for spot API
	endpoint := fmt.Sprintf("%s/api/v3/ticker/24hr", c.baseURL)
	params := url.Values{}
	params.Set("symbol", symbol)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s?%s", endpoint, params.Encode()), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("X-MBX-APIKEY", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var ticker Ticker24h
	if err := json.Unmarshal(body, &ticker); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &ticker, nil
}

// parseKline parses a raw kline array into KlineCandle
func parseKline(raw []interface{}, symbol, interval string) (models.KlineCandle, error) {
	if len(raw) < 11 {
		return models.KlineCandle{}, fmt.Errorf("invalid kline data length: %d", len(raw))
	}

	openTime, _ := raw[0].(float64)
	open, _ := strconv.ParseFloat(fmt.Sprintf("%v", raw[1]), 64)
	high, _ := strconv.ParseFloat(fmt.Sprintf("%v", raw[2]), 64)
	low, _ := strconv.ParseFloat(fmt.Sprintf("%v", raw[3]), 64)
	close, _ := strconv.ParseFloat(fmt.Sprintf("%v", raw[4]), 64)
	volume, _ := strconv.ParseFloat(fmt.Sprintf("%v", raw[5]), 64)
	closeTime, _ := raw[6].(float64)

	return models.KlineCandle{
		Symbol:    symbol,
		Interval:  interval,
		Time:      int64(openTime) / 1000,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Volume:    volume,
		CloseTime: int64(closeTime) / 1000,
	}, nil
}

// Ticker24h represents 24h ticker data
type Ticker24h struct {
	Symbol             string  `json:"symbol"`
	PriceChange        string  `json:"priceChange"`
	PriceChangePercent string  `json:"priceChangePercent"`
	LastPrice          string  `json:"lastPrice"`
	Volume             string  `json:"volume"`
	QuoteVolume        string  `json:"quoteVolume"`
	OpenPrice          string  `json:"openPrice"`
	HighPrice          string  `json:"highPrice"`
	LowPrice           string  `json:"lowPrice"`
}

// IsConnected checks if the client can connect to Binance
func (c *RestClient) IsConnected() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.GetExchangeInfo(ctx)
	return err == nil
}

// GetKlineStrings is a helper that returns klines with string formatting
func (c *RestClient) GetKlineStrings(ctx context.Context, symbol, interval string, limit int) (string, error) {
	klines, err := c.GetKlines(ctx, symbol, interval, limit)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, k := range klines {
		sb.WriteString(fmt.Sprintf("%s,%s,%d,%.2f,%.2f,%.2f,%.2f,%.2f\n",
			k.Symbol, k.Interval, k.Time, k.Open, k.High, k.Low, k.Close, k.Volume))
	}
	return sb.String(), nil
}
