package api

import (
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keepbuild/kbdeviation/internal/db"
	"github.com/keepbuild/kbdeviation/internal/service"
	"go.uber.org/zap"
)

// RouterConfig holds router configuration
type RouterConfig struct {
	Database     *db.Database
	Logger       *zap.Logger
	RateLimitQPS int
	Analyzer     *service.AnalyzerService
}

// SetupRouter creates and configures the gin router
func SetupRouter(cfg RouterConfig) *gin.Engine {
	// Set gin mode
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Create auth middleware
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		cfg.Logger.Fatal("JWT_SECRET environment variable is required")
	}
	authMiddleware := NewAuthMiddleware(jwtSecret, cfg.Logger)

	// Create handlers
	handlers := NewHandlers(cfg.Database, cfg.Analyzer, cfg.Logger)
	handlers.authMiddleware = authMiddleware

	// Global middleware
	router.Use(
		gin.Recovery(),
		RequestID(),
		Logger(cfg.Logger),
		SecurityHeaders(),
		CORS(),
	)

	// Rate limiter (1 minute window)
	rateLimiter := NewRateLimiter(time.Minute, cfg.RateLimitQPS)

	// Health endpoints (no rate limit)
	router.GET("/health", handlers.HealthCheck)
	router.GET("/ready", handlers.ReadinessCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	v1.Use(rateLimiter.Middleware())
	{
		// Quadrant endpoints (no auth required for local development)
		v1.GET("/quadrant/points", handlers.GetQuadrantPoints)

		// Kline endpoints
		v1.GET("/kline/:symbol", handlers.GetKline)

		// Signal endpoints
		v1.GET("/signals", handlers.GetSignals)
	}

	// Metrics endpoint (for Prometheus)
	// router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return router
}
