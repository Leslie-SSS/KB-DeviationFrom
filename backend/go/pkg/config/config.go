package config

import (
	"os"
	"strconv"

	"github.com/keepbuild/kbdeviation/internal/models"
)

// Config is an alias to models.Config for convenience
type Config = models.Config

// Load loads configuration from environment variables
func Load() Config {
	return models.Config{
		Port:             getEnvInt("PORT", 8080),
		Env:              getEnv("GOENV", "development"),
		DBPath:           getEnv("DB_PATH", "./data/kbdeviation.db"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		BinanceAPIKey:    getEnv("BINANCE_API_KEY", ""),
		BinanceSecretKey: getEnv("BINANCE_SECRET_KEY", ""),
		BinanceDataURL:   getEnv("BINANCE_DATA_URL", "https://data-api.binance.vision"),
		BinanceWSURL:     getEnv("BINANCE_WS_URL", "wss://fstream.binance.com/ws"),
		BinanceProxyURL:  getEnv("BINANCE_PROXY_URL", ""),
		CacheTTL:         getEnvInt("CACHE_TTL", 300),
		RateLimitQPS:     getEnvInt("RATE_LIMIT_QPS", 60),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
