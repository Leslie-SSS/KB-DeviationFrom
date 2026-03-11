package metrics

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTPRequestsTotal counts total HTTP requests
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kbdeviation_http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration tracks HTTP request latency
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "kbdeviation_http_request_duration_seconds",
			Help:    "HTTP request latency",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1},
		},
		[]string{"method", "path"},
	)

	// WSConnectionsActive tracks active WebSocket connections
	WSConnectionsActive = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "kbdeviation_ws_connections_active",
			Help: "Active WebSocket connections",
		},
	)

	// DataRefreshLatency tracks data refresh latency
	DataRefreshLatency = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "kbdeviation_data_refresh_latency_seconds",
			Help: "Data refresh latency per symbol",
		},
		[]string{"symbol", "interval"},
	)

	// AlgorithmLatency tracks algorithm computation latency
	AlgorithmLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "kbdeviation_algorithm_latency_seconds",
			Help:    "Algorithm computation latency",
			Buckets: []float64{.001, .005, .01, .025, .05, .1},
		},
		[]string{"algorithm"},
	)

	// BinanceWSConnected tracks Binance WebSocket connection status
	BinanceWSConnected = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "kbdeviation_binance_ws_connected",
			Help: "Binance WebSocket connection status (1=connected, 0=disconnected)",
		},
	)

	// QuadrantPointsTotal tracks total quadrant points
	QuadrantPointsTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "kbdeviation_quadrant_points_total",
			Help: "Total number of quadrant points",
		},
	)

	// SignalsGeneratedTotal counts total signals generated
	SignalsGeneratedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kbdeviation_signals_generated_total",
			Help: "Total signals generated",
		},
		[]string{"type", "zone"},
	)
)

// RecordHTTPRequest records an HTTP request metric
func RecordHTTPRequest(method, path string, status int, duration float64) {
	HTTPRequestsTotal.WithLabelValues(method, path, string(rune(status))).Inc()
	HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
}

// SetWSConnections sets the active WebSocket connections count
func SetWSConnections(count int) {
	WSConnectionsActive.Set(float64(count))
}

// SetBinanceConnected sets the Binance connection status
func SetBinanceConnected(connected bool) {
	if connected {
		BinanceWSConnected.Set(1)
	} else {
		BinanceWSConnected.Set(0)
	}
}

// RecordDataRefresh records data refresh latency
func RecordDataRefresh(symbol, interval string, latency float64) {
	DataRefreshLatency.WithLabelValues(symbol, interval).Set(latency)
}

// RecordAlgorithmLatency records algorithm computation latency
func RecordAlgorithmLatency(algorithm string, latency float64) {
	AlgorithmLatency.WithLabelValues(algorithm).Observe(latency)
}

// SetQuadrantPoints sets the total quadrant points count
func SetQuadrantPoints(count int) {
	QuadrantPointsTotal.Set(float64(count))
}

// RecordSignalGenerated records a generated signal
func RecordSignalGenerated(signalType, zone string) {
	SignalsGeneratedTotal.WithLabelValues(signalType, zone).Inc()
}

// Handler returns a Gin handler for Prometheus metrics
func Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		promhttp.Handler().ServeHTTP(c.Writer, c.Request)
	}
}
