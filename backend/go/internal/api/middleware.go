package api

import (
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// splitString is a helper function to split strings
func splitString(s, sep string) []string {
	return strings.Split(s, sep)
}

// SecurityHeaders adds security headers to responses
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000")
		c.Next()
	}
}

// RequestID adds a unique request ID to each request
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("requestId", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// Logger creates a logging middleware
func Logger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		if query != "" {
			path = path + "?" + query
		}

		log.Info("Request completed",
			zap.String("requestId", c.GetString("requestId")),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("clientIp", c.ClientIP()),
		)
	}
}

// Recovery recovers from panics and returns a 500 error
func Recovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("requestId", c.GetString("requestId")),
				)
				c.JSON(http.StatusInternalServerError, ErrorResponse(ErrInternal))
				c.Abort()
			}
		}()
		c.Next()
	}
}

// CORS handles CORS headers with configurable allowed origins
// Set ALLOWED_ORIGINS environment variable (comma-separated) or use default for development
func CORS() gin.HandlerFunc {
	// Parse allowed origins from environment
	allowedOriginsStr := os.Getenv("ALLOWED_ORIGINS")
	allowedOrigins := make(map[string]bool)

	if allowedOriginsStr != "" {
		for _, origin := range splitString(allowedOriginsStr, ",") {
			origin = strings.TrimSpace(origin)
			if origin != "" {
				allowedOrigins[origin] = true
			}
		}
	}

	// Default to localhost origins in development
	if len(allowedOrigins) == 0 {
		allowedOrigins = map[string]bool{
			"http://localhost:3000":      true,
			"http://localhost:3001":      true,
			"http://localhost:3002":      true,
			"http://localhost:3003":      true,
			"http://localhost:3004":      true,
			"http://localhost:5173":      true,
			"http://localhost:5174":      true,
			"http://127.0.0.1:3000":      true,
			"http://127.0.0.1:3001":      true,
			"http://127.0.0.1:3002":      true,
			"http://127.0.0.1:3003":      true,
			"http://127.0.0.1:3004":      true,
			"http://127.0.0.1:5173":      true,
			"http://127.0.0.1:5174":      true,
			"http://192.168.31.192:3000": true,
			"http://192.168.31.192:3001": true,
			"http://192.168.31.192:3002": true,
			"http://192.168.31.192:3003": true,
			"http://192.168.31.192:3004": true,
			"http://192.168.31.192:5173": true,
			"http://192.168.31.192:5174": true,
			"http://192.168.31.192:8889": true,
			"http://localhost:8889":      true,
			"http://127.0.0.1:8889":      true,
		}
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// No Origin header (e.g., same-origin requests, curl, etc.)
		if origin == "" {
			c.Next()
			return
		}

		// Check if origin is allowed
		if !allowedOrigins[origin] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    10008,
				"message": "Origin not allowed",
			})
			return
		}

		// Origin is allowed - set CORS headers
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "X-Request-ID")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// SlidingWindow implements a sliding window rate limiter
type SlidingWindow struct {
	requests []time.Time
	window   time.Duration
	max      int
	mu       sync.Mutex
}

// NewSlidingWindow creates a new sliding window rate limiter
func NewSlidingWindow(window time.Duration, max int) *SlidingWindow {
	return &SlidingWindow{
		requests: make([]time.Time, 0),
		window:   window,
		max:      max,
	}
}

// Allow checks if a request is allowed
func (sw *SlidingWindow) Allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.window)

	// Remove old requests
	validIdx := 0
	for i, t := range sw.requests {
		if t.After(cutoff) {
			validIdx = i
			break
		}
	}
	sw.requests = sw.requests[validIdx:]

	if len(sw.requests) >= sw.max {
		return false
	}

	sw.requests = append(sw.requests, now)
	return true
}

// RateLimiter manages rate limiters per IP
type RateLimiter struct {
	limiters map[string]*SlidingWindow
	window   time.Duration
	max      int
	mu       sync.RWMutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(window time.Duration, max int) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*SlidingWindow),
		window:   window,
		max:      max,
	}
}

// Middleware returns a rate limiting middleware
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		rl.mu.RLock()
		limiter, exists := rl.limiters[ip]
		rl.mu.RUnlock()

		if !exists {
			rl.mu.Lock()
			limiter = NewSlidingWindow(rl.window, rl.max)
			rl.limiters[ip] = limiter
			rl.mu.Unlock()
		}

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, ErrorResponse(ErrorCode{
				Code:       42901,
				Message:    "Too many requests",
				HTTPStatus: http.StatusTooManyRequests,
			}))
			c.Abort()
			return
		}

		c.Next()
	}
}

// Cleanup removes old limiters periodically
func (rl *RateLimiter) Cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		rl.mu.Lock()
		rl.limiters = make(map[string]*SlidingWindow)
		rl.mu.Unlock()
	}
}
