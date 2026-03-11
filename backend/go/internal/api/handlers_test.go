package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetQuadrantPoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		endpoint   string
		wantStatus int
	}{
		{
			name:       "default parameters",
			endpoint:   "/api/v1/quadrant/points",
			wantStatus: http.StatusOK,
		},
		{
			name:       "with interval filter",
			endpoint:   "/api/v1/quadrant/points?interval=1h",
			wantStatus: http.StatusOK,
		},
		{
			name:       "with invalid interval",
			endpoint:   "/api/v1/quadrant/points?interval=invalid",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "with min score filter",
			endpoint:   "/api/v1/quadrant/points?minScore=50",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires a database connection
			// In production, use a mock database
			t.Skip("requires database connection")
		})
	}
}

func TestValidateSymbol(t *testing.T) {
	tests := []struct {
		symbol string
		valid  bool
	}{
		{"BTCUSDT", true},
		{"ETHUSDT", true},
		{"BTC-USDT", false},
		{"btcusdt", false},
		{"BTC", false},
		{"", false},
		{"BTCPERP", false},
	}

	for _, tt := range tests {
		t.Run(tt.symbol, func(t *testing.T) {
			result := validSymbol.MatchString(tt.symbol)
			if result != tt.valid {
				t.Errorf("symbol %q: expected valid=%v, got %v", tt.symbol, tt.valid, result)
			}
		})
	}
}

func TestValidateInterval(t *testing.T) {
	tests := []struct {
		interval string
		valid    bool
	}{
		{"1h", false},
		{"4h", false},
		{"1d", true},
		{"ALL", true},
		{"15m", false},
		{"1w", false},
		{"", false},
		{"invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.interval, func(t *testing.T) {
			result := validInterval[tt.interval]
			if result != tt.valid {
				t.Errorf("interval %q: expected valid=%v, got %v", tt.interval, tt.valid, result)
			}
		})
	}
}

func TestParseIntDefault(t *testing.T) {
	tests := []struct {
		input    string
		default_ int
		want     int
	}{
		{"10", 0, 10},
		{"", 5, 5},
		{"invalid", 5, 5},
		{"-1", 0, -1},
		{"0", 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseIntDefault(tt.input, tt.default_)
			if got != tt.want {
				t.Errorf("parseIntDefault(%q, %d) = %d, want %d", tt.input, tt.default_, got, tt.want)
			}
		})
	}
}

func TestParseBoolDefault(t *testing.T) {
	tests := []struct {
		input    string
		default_ bool
		want     bool
	}{
		{"true", false, true},
		{"false", true, false},
		{"1", false, true},
		{"0", true, false},
		{"", true, true},
		{"", false, false},
		{"invalid", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseBoolDefault(tt.input, tt.default_)
			if got != tt.want {
				t.Errorf("parseBoolDefault(%q, %v) = %v, want %v", tt.input, tt.default_, got, tt.want)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-1, 1},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := abs(tt.input)
			if got != tt.want {
				t.Errorf("abs(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestErrorResponse(t *testing.T) {
	resp := ErrorResponse(ErrSymbolInvalid)
	if resp.Code != ErrSymbolInvalid.Code {
		t.Errorf("expected code %d, got %d", ErrSymbolInvalid.Code, resp.Code)
	}
	if resp.Error == nil {
		t.Error("expected error detail to be set")
	}
}

func TestSuccessResponse(t *testing.T) {
	data := map[string]string{"test": "value"}
	resp := SuccessResponse(data)
	if resp.Code != 0 {
		t.Errorf("expected code 0, got %d", resp.Code)
	}
	if resp.Data == nil {
		t.Error("expected data to be set")
	}
}

// Benchmark tests
func BenchmarkValidateSymbol(b *testing.B) {
	for i := 0; i < b.N; i++ {
		validSymbol.MatchString("BTCUSDT")
	}
}

func BenchmarkValidateInterval(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = validInterval["1h"]
	}
}

// HTTP handler test helper
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func performRequest(r http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
