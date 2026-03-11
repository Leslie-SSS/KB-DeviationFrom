package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/keepbuild/kbdeviation/internal/api"
	"github.com/keepbuild/kbdeviation/internal/binance"
	"github.com/keepbuild/kbdeviation/internal/cache"
	"github.com/keepbuild/kbdeviation/internal/db"
	"github.com/keepbuild/kbdeviation/internal/metrics"
	"github.com/keepbuild/kbdeviation/internal/python"
	"github.com/keepbuild/kbdeviation/internal/service"
	"github.com/keepbuild/kbdeviation/internal/ws"
	"github.com/keepbuild/kbdeviation/pkg/config"
	"github.com/keepbuild/kbdeviation/pkg/logger"
	"go.uber.org/zap"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	// Parse flags
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	if *showVersion {
		fmt.Printf("kbdeviation version %s (built %s)\n", Version, BuildTime)
		os.Exit(0)
	}

	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.New(cfg.Env)
	defer logger.Sync(log)

	log.Info("Starting server",
		zap.String("version", Version),
		zap.String("env", cfg.Env),
		zap.Int("port", cfg.Port),
	)

	// Initialize database
	database, err := initDatabase(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer database.Close()

	// Initialize cache
	cacheInstance := cache.NewLRUCache(1000, time.Duration(cfg.CacheTTL)*time.Second)

	// Initialize Python bridge
	pythonBridge, err := initPython(cfg, log)
	if err != nil {
		log.Warn("Python bridge not available, using fallback", zap.Error(err))
	}

	// Initialize Binance client
	binanceClient := initBinance(cfg, log)

	// Check Binance connectivity
	if binanceClient != nil && binanceClient.IsConnected() {
		log.Info("Binance API connected")
	} else {
		log.Warn("Binance API not available, data fetching may be limited")
	}

	// Initialize WebSocket hub
	hub := ws.NewHub(log)
	go hub.Run()

	// Initialize scheduler
	scheduler := service.NewScheduler(log)

	// Initialize analyzer service
	var analyzerService *service.AnalyzerService
	if pythonBridge != nil {
		analyzerService = service.NewAnalyzerService(database, pythonBridge, log)
	}

	// Initialize data fetcher
	var dataFetcher *service.DataFetcher
	if binanceClient != nil {
		dataFetcher = service.NewDataFetcher(binanceClient, analyzerService, database, log)
	}

	// Add scheduled tasks
	if analyzerService != nil {
		scheduler.AddTask(&service.ScheduledTask{
			Name:     "refresh_quadrant_data",
			Interval: time.Minute,
			Handler: func(ctx context.Context) error {
				return refreshQuadrantData(ctx, analyzerService, cacheInstance, log)
			},
		})
	}

	// Add data fetcher task (every 5 minutes)
	if dataFetcher != nil {
		scheduler.AddTask(&service.ScheduledTask{
			Name:     "fetch_market_data",
			Interval: 5 * time.Minute,
			Handler: func(ctx context.Context) error {
				log.Debug("Fetching market data...")
				dataFetcher.FetchAll(ctx)
				return nil
			},
		})

		// Initial data fetch in background
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			log.Info("Starting initial data fetch...")
			dataFetcher.FetchAll(ctx)
			log.Info("Initial data fetch completed")
		}()
	}

	// Setup HTTP router
	router := api.SetupRouter(api.RouterConfig{
		Database:     database,
		Logger:       log,
		RateLimitQPS: cfg.RateLimitQPS,
		Analyzer:     analyzerService,
	})

	// Add WebSocket route
	router.GET("/ws", ws.ServeWS(hub, log))

	// Add metrics route
	router.GET("/metrics", metrics.Handler())

	// Start HTTP server
	srv := &http.Server{
		Addr:         "0.0.0.0:8888",
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("HTTP server listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// Start scheduler
	scheduler.Start()

	// Update metrics
	metrics.SetWSConnections(0)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Stop data fetcher
	if dataFetcher != nil {
		dataFetcher.Stop()
	}

	// Stop scheduler
	scheduler.Stop()

	// Close WebSocket hub
	hub.Close()

	// Close Python bridge
	if pythonBridge != nil {
		pythonBridge.Close()
	}

	// Shutdown HTTP server
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server shutdown error", zap.Error(err))
	}

	log.Info("Server shutdown complete")
}

func initDatabase(cfg config.Config, log *zap.Logger) (*db.Database, error) {
	database, err := db.New(db.Config{
		Path:         cfg.DBPath,
		MaxOpenConns: 10,
		MaxIdleConns: 5,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	// Run migrations
	if err := database.RunMigrations(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info("Database initialized", zap.String("path", cfg.DBPath))
	return database, nil
}

func initPython(cfg config.Config, log *zap.Logger) (*python.Bridge, error) {
	pythonPath := os.Getenv("PYTHON_PATH")
	if pythonPath == "" {
		pythonPath = "/usr/bin/python3"
	}

	scriptPath := os.Getenv("PYTHON_SCRIPT_PATH")
	if scriptPath == "" {
		// Try relative path from current directory
		relPath := "../python/analyzer.py"
		if _, err := os.Stat(relPath); err == nil {
			scriptPath = relPath
		} else {
			scriptPath = "/app/python/analyzer.py"
		}
	}

	// Check if Python exists
	if _, err := os.Stat(pythonPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("Python not found at %s", pythonPath)
	}

	// Check if analyzer script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("Analyzer script not found at %s", scriptPath)
	}

	log.Info("Initializing Python bridge",
		zap.String("pythonPath", pythonPath),
		zap.String("scriptPath", scriptPath))

	bridge, err := python.NewBridge(pythonPath, scriptPath, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create Python bridge: %w", err)
	}

	// Health check with longer timeout for initial startup
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := bridge.Health(ctx); err != nil {
		bridge.Close()
		return nil, fmt.Errorf("Python health check failed: %w", err)
	}

	log.Info("Python bridge initialized successfully")
	return bridge, nil
}

func initBinance(cfg config.Config, log *zap.Logger) *binance.RestClient {
	if cfg.BinanceDataURL == "" {
		log.Warn("Binance data URL not configured")
		return nil
	}

	client := binance.NewRestClient(binance.RestClientConfig{
		BaseURL:   cfg.BinanceDataURL,
		APIKey:    cfg.BinanceAPIKey,
		SecretKey: cfg.BinanceSecretKey,
		ProxyURL:  cfg.BinanceProxyURL,
		Timeout:   30 * time.Second,
	}, log)

	return client
}

func refreshQuadrantData(ctx context.Context, svc *service.AnalyzerService, cache *cache.LRUCache, log *zap.Logger) error {
	log.Debug("Refreshing quadrant data")

	points, err := svc.GetQuadrantPoints()
	if err != nil {
		return err
	}

	metrics.SetQuadrantPoints(len(points))

	log.Debug("Quadrant data refreshed", zap.Int("pointCount", len(points)))
	return nil
}
