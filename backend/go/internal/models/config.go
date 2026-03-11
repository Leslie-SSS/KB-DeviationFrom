package models

// Config holds all application configuration
type Config struct {
	// Server configuration
	Port int    `mapstructure:"PORT"`
	Env  string `mapstructure:"GOENV"`

	// Database configuration
	DBPath string `mapstructure:"DB_PATH"`

	// Logging configuration
	LogLevel string `mapstructure:"LOG_LEVEL"`

	// Binance API configuration
	BinanceAPIKey    string `mapstructure:"BINANCE_API_KEY"`
	BinanceSecretKey string `mapstructure:"BINANCE_SECRET_KEY"`
	BinanceDataURL   string `mapstructure:"BINANCE_DATA_URL"`
	BinanceWSURL     string `mapstructure:"BINANCE_WS_URL"`
	BinanceProxyURL  string `mapstructure:"BINANCE_PROXY_URL"`

	// Cache configuration
	CacheTTL int `mapstructure:"CACHE_TTL"` // seconds, default 300 (5 min)

	// Rate limiting
	RateLimitQPS int `mapstructure:"RATE_LIMIT_QPS"`
}

// DefaultConfig returns the default configuration values
func DefaultConfig() Config {
	return Config{
		Port:           8080,
		Env:            "development",
		DBPath:         "./data/kbdeviation.db",
		LogLevel:       "info",
		BinanceDataURL: "https://data-api.binance.vision",
		BinanceWSURL:   "wss://fstream.binance.com/ws",
		CacheTTL:       300,
		RateLimitQPS:   60,
	}
}
