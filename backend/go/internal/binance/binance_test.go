package binance

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestNewRestClient(t *testing.T) {
	cfg := RestClientConfig{
		BaseURL:   "https://test.binance.com",
		APIKey:    "test-key",
		SecretKey: "test-secret",
		Timeout:   10 * time.Second,
	}

	client := NewRestClient(cfg, nil)
	if client == nil {
		t.Fatal("expected client to be created")
	}
	if client.baseURL != cfg.BaseURL {
		t.Errorf("expected baseURL %s, got %s", cfg.BaseURL, client.baseURL)
	}
}

func TestNewRestClientDefaultTimeout(t *testing.T) {
	cfg := RestClientConfig{
		BaseURL: "https://test.binance.com",
	}

	client := NewRestClient(cfg, nil)
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %v", client.httpClient.Timeout)
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(5, time.Minute)

	// Should allow 5 requests
	for i := 0; i < 5; i++ {
		ctx := context.Background()
		if err := limiter.Wait(ctx); err != nil {
			t.Errorf("expected request %d to be allowed", i+1)
		}
	}

	// 6th request should have limited tokens
	if limiter.Available() > 0 {
		t.Errorf("expected no tokens available, got %d", limiter.Available())
	}
}

func TestRateLimiterWaitN(t *testing.T) {
	limiter := NewRateLimiter(10, time.Minute)

	ctx := context.Background()
	if err := limiter.WaitN(ctx, 5); err != nil {
		t.Errorf("expected 5 tokens to be allowed: %v", err)
	}

	if limiter.Available() != 5 {
		t.Errorf("expected 5 tokens remaining, got %d", limiter.Available())
	}
}

func TestRateLimiterContextCancellation(t *testing.T) {
	limiter := NewRateLimiter(1, time.Minute)

	// Use the only token
	ctx := context.Background()
	limiter.Wait(ctx)

	// Try to wait with cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := limiter.Wait(ctx)
	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestParseKline(t *testing.T) {
	raw := []interface{}{
		float64(1609459200000), // open time
		"50000.00",             // open
		"51000.00",             // high
		"49000.00",             // low
		"50500.00",             // close
		"1000.0",               // volume
		float64(1609545600000), // close time
		"50000000",             // quote asset volume
		float64(100),           // number of trades
		"500",                  // taker buy base asset volume
		"25000000",             // taker buy quote asset volume
	}

	kline, err := parseKline(raw, "BTCUSDT", "1h")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if kline.Symbol != "BTCUSDT" {
		t.Errorf("expected symbol BTCUSDT, got %s", kline.Symbol)
	}
	if kline.Interval != "1h" {
		t.Errorf("expected interval 1h, got %s", kline.Interval)
	}
	if kline.Time != 1609459200 {
		t.Errorf("expected time 1609459200, got %d", kline.Time)
	}
	if kline.Open != 50000.00 {
		t.Errorf("expected open 50000, got %f", kline.Open)
	}
	if kline.High != 51000.00 {
		t.Errorf("expected high 51000, got %f", kline.High)
	}
	if kline.Low != 49000.00 {
		t.Errorf("expected low 49000, got %f", kline.Low)
	}
	if kline.Close != 50500.00 {
		t.Errorf("expected close 50500, got %f", kline.Close)
	}
	if kline.Volume != 1000.0 {
		t.Errorf("expected volume 1000, got %f", kline.Volume)
	}
}

func TestParseKlineInvalidData(t *testing.T) {
	// Too short
	raw := []interface{}{float64(1609459200000)}
	_, err := parseKline(raw, "BTCUSDT", "1h")
	if err == nil {
		t.Error("expected error for short data")
	}
}

func TestRetryWithBackoff(t *testing.T) {
	callCount := 0
	testErr := fmt.Errorf("test error")

	err := RetryWithBackoff(context.Background(), 3, func() error {
		callCount++
		if callCount < 3 {
			return &RetryableError{Err: testErr}
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected no error after retries, got %v", err)
	}
	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}

func TestRetryWithBackoffMaxRetries(t *testing.T) {
	callCount := 0
	testErr := fmt.Errorf("test error")

	err := RetryWithBackoff(context.Background(), 2, func() error {
		callCount++
		return &RetryableError{Err: testErr}
	})

	if err == nil {
		t.Error("expected error after max retries")
	}
	if callCount != 2 {
		t.Errorf("expected 2 calls, got %d", callCount)
	}
}

func TestRetryWithBackoffNonRetryable(t *testing.T) {
	callCount := 0

	err := RetryWithBackoff(context.Background(), 3, func() error {
		callCount++
		return context.Canceled
	})

	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call (non-retryable), got %d", callCount)
	}
}

func TestIsRetryable(t *testing.T) {
	if !IsRetryable(&RetryableError{Err: context.DeadlineExceeded}) {
		t.Error("expected RetryableError to be retryable")
	}
	if IsRetryable(context.Canceled) {
		t.Error("expected context.Canceled to not be retryable")
	}
}

func TestWrapRetryable(t *testing.T) {
	err := WrapRetryable(context.DeadlineExceeded)
	if !IsRetryable(err) {
		t.Error("expected wrapped error to be retryable")
	}
}

func TestNewWSClient(t *testing.T) {
	cfg := WSClientConfig{
		BaseURL: "wss://test.binance.com",
	}

	client := NewWSClient(cfg, nil)
	if client == nil {
		t.Fatal("expected client to be created")
	}
	if client.baseURL != cfg.BaseURL {
		t.Errorf("expected baseURL %s, got %s", cfg.BaseURL, client.baseURL)
	}
}

func TestWSClientIsConnected(t *testing.T) {
	client := NewWSClient(WSClientConfig{BaseURL: "wss://test"}, nil)

	if client.IsConnected() {
		t.Error("expected client to not be connected initially")
	}

	client.mu.Lock()
	client.connected = true
	client.mu.Unlock()

	if !client.IsConnected() {
		t.Error("expected client to be connected after setting flag")
	}
}

func TestJoinStreams(t *testing.T) {
	streams := []string{"btcusdt@kline_1h", "ethusdt@kline_1h"}
	result := joinStreams(streams)

	expected := "btcusdt@kline_1h/ethusdt@kline_1h"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

// Benchmark tests
func BenchmarkRateLimiterWait(b *testing.B) {
	limiter := NewRateLimiter(10000, time.Minute)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Wait(ctx)
	}
}

func BenchmarkParseKline(b *testing.B) {
	raw := []interface{}{
		float64(1609459200000), "50000.00", "51000.00",
		"49000.00", "50500.00", "1000.0",
		float64(1609545600000), 100, "50000000",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseKline(raw, "BTCUSDT", "1h")
	}
}
