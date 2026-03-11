package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/keepbuild/kbdeviation/internal/models"
	"go.uber.org/zap"
)

// WSClient is a Binance WebSocket client
type WSClient struct {
	baseURL      string
	conn         *websocket.Conn
	handlers     map[string]MessageHandler
	mu           sync.RWMutex
	reconnectCh  chan struct{}
	done         chan struct{}
	connected    bool
	log          *zap.Logger
	reconnectDelay time.Duration
	maxReconnectDelay time.Duration
}

// MessageHandler handles incoming WebSocket messages
type MessageHandler func(msg json.RawMessage)

// WSClientConfig holds WebSocket client configuration
type WSClientConfig struct {
	BaseURL string
}

// NewWSClient creates a new WebSocket client
func NewWSClient(cfg WSClientConfig, log *zap.Logger) *WSClient {
	return &WSClient{
		baseURL:           cfg.BaseURL,
		handlers:          make(map[string]MessageHandler),
		reconnectCh:       make(chan struct{}, 1),
		done:              make(chan struct{}),
		log:               log,
		reconnectDelay:    1 * time.Second,
		maxReconnectDelay: 30 * time.Second,
	}
}

// Connect establishes a WebSocket connection
func (c *WSClient) Connect(ctx context.Context, streams []string) error {
	url := fmt.Sprintf("%s/stream?streams=%s", c.baseURL, joinStreams(streams))

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, resp, err := dialer.DialContext(ctx, url, http.Header{})
	if err != nil {
		if resp != nil {
			return fmt.Errorf("WebSocket dial failed: %w (status=%d)", err, resp.StatusCode)
		}
		return fmt.Errorf("WebSocket dial failed: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.connected = true
	c.mu.Unlock()

	c.log.Info("WebSocket connected", zap.Strings("streams", streams))

	// Start read loop
	go c.readLoop()
	// Start reconnect loop
	go c.reconnectLoop(streams)

	return nil
}

// SubscribeKlines subscribes to kline updates for a symbol
func (c *WSClient) SubscribeKlines(symbol, interval string, handler func(models.KlineCandle)) {
	stream := fmt.Sprintf("%s@kline_%s", symbol, interval)
	c.handlers[stream] = func(msg json.RawMessage) {
		var klineMsg KlineWSMessage
		if err := json.Unmarshal(msg, &klineMsg); err != nil {
			c.log.Error("Failed to parse kline message", zap.Error(err))
			return
		}

		if klineMsg.Data != nil && klineMsg.Data.K != nil {
			k := klineMsg.Data.K
			if k.IsClosed {
				handler(models.KlineCandle{
					Symbol:    k.Symbol,
					Interval:  k.Interval,
					Time:      k.StartTime / 1000,
					Open:      k.Open,
					High:      k.High,
					Low:       k.Low,
					Close:     k.Close,
					Volume:    k.Volume,
					CloseTime: k.EndTime / 1000,
				})
			}
		}
	}
}

// Close closes the WebSocket connection
func (c *WSClient) Close() error {
	close(c.done)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// IsConnected returns true if connected
func (c *WSClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *WSClient) readLoop() {
	for {
		select {
		case <-c.done:
			return
		default:
			c.mu.RLock()
			conn := c.conn
			c.mu.RUnlock()

			if conn == nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			_, message, err := conn.ReadMessage()
			if err != nil {
				c.log.Error("WebSocket read error", zap.Error(err))
				c.mu.Lock()
				c.connected = false
				c.mu.Unlock()

				// Trigger reconnect
				select {
				case c.reconnectCh <- struct{}{}:
				default:
				}
				return
			}

			c.handleMessage(message)
		}
	}
}

func (c *WSClient) reconnectLoop(streams []string) {
	for {
		select {
		case <-c.done:
			return
		case <-c.reconnectCh:
			delay := c.reconnectDelay

			for {
				select {
				case <-c.done:
					return
				case <-time.After(delay):
					c.log.Info("Attempting WebSocket reconnect",
						zap.Duration("delay", delay))

					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					err := c.Connect(ctx, streams)
					cancel()

					if err != nil {
						c.log.Error("WebSocket reconnect failed", zap.Error(err))
						delay = time.Duration(float64(delay) * 1.5)
						if delay > c.maxReconnectDelay {
							delay = c.maxReconnectDelay
						}
						continue
					}

					c.log.Info("WebSocket reconnected successfully")
					c.reconnectDelay = 1 * time.Second
					return
				}
			}
		}
	}
}

func (c *WSClient) handleMessage(message []byte) {
	var wrapper struct {
		Stream string          `json:"stream"`
		Data   json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(message, &wrapper); err != nil {
		return
	}

	// Find handler for this stream
	c.mu.RLock()
	handler, ok := c.handlers[wrapper.Stream]
	c.mu.RUnlock()

	if ok {
		handler(wrapper.Data)
	}
}

func joinStreams(streams []string) string {
	result := ""
	for i, s := range streams {
		if i > 0 {
			result += "/"
		}
		result += s
	}
	return result
}

// KlineWSMessage represents a WebSocket kline message
type KlineWSMessage struct {
	Stream string      `json:"stream"`
	Data   *KlineData  `json:"data"`
}

// KlineData represents kline data from WebSocket
type KlineData struct {
	EventType string     `json:"e"`
	EventTime int64      `json:"E"`
	Symbol    string     `json:"s"`
	K         *KlineInfo `json:"k"`
}

// KlineInfo represents detailed kline information
type KlineInfo struct {
	StartTime  int64   `json:"t"`
	EndTime    int64   `json:"T"`
	Symbol     string  `json:"s"`
	Interval   string  `json:"i"`
	FirstTrade int64   `json:"f"`
	LastTrade  int64   `json:"L"`
	Open       float64 `json:"o,string"`
	Close      float64 `json:"c,string"`
	High       float64 `json:"h,string"`
	Low        float64 `json:"l,string"`
	Volume     float64 `json:"v,string"`
	TradeCount int64   `json:"n"`
	IsClosed   bool    `json:"x"`
}
