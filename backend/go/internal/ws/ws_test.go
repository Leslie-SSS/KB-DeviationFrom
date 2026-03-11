package ws

import (
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNewHub(t *testing.T) {
	log := zap.NewNop()
	hub := NewHub(log)

	if hub == nil {
		t.Fatal("expected hub to be created")
	}
	if hub.clients == nil {
		t.Error("expected clients map to be initialized")
	}
	if hub.broadcast == nil {
		t.Error("expected broadcast channel to be initialized")
	}
}

func TestHubRegisterUnregister(t *testing.T) {
	log := zap.NewNop()
	hub := NewHub(log)

	// Start the hub
	go hub.Run()
	defer hub.Close()

	client := &Client{
		id:   "test-client",
		hub:  hub,
		send: make(chan []byte, 256),
		log:  log,
	}

	// Register
	hub.Register(client)

	// Give time for registration
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 1 {
		t.Errorf("expected 1 client, got %d", hub.ClientCount())
	}

	// Unregister
	hub.Unregister(client)

	// Give time for unregistration
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 0 {
		t.Errorf("expected 0 clients, got %d", hub.ClientCount())
	}
}

func TestHubBroadcast(t *testing.T) {
	log := zap.NewNop()
	hub := NewHub(log)

	go hub.Run()
	defer hub.Close()

	// Create client with buffered channel
	client := &Client{
		id:   "test-client",
		hub:  hub,
		send: make(chan []byte, 256),
		log:  log,
	}

	hub.Register(client)

	// Wait for registration
	time.Sleep(50 * time.Millisecond)

	// Broadcast message
	hub.Broadcast(NewHeartbeatMessage())

	// Check client received message
	select {
	case msg := <-client.send:
		if len(msg) == 0 {
			t.Error("expected non-empty message")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("expected client to receive message")
	}
}

func TestHubClose(t *testing.T) {
	log := zap.NewNop()
	hub := NewHub(log)

	go hub.Run()

	// Add a client
	client := &Client{
		id:   "test-client",
		hub:  hub,
		send: make(chan []byte, 256),
		log:  log,
	}
	hub.Register(client)

	// Wait for registration
	time.Sleep(50 * time.Millisecond)

	// Verify client is registered
	if hub.ClientCount() != 1 {
		t.Errorf("expected 1 client before close, got %d", hub.ClientCount())
	}

	// Close hub (this will signal Run() to stop via done channel)
	hub.Close()

	// Give time for goroutine to exit
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 0 {
		t.Errorf("expected 0 clients after close, got %d", hub.ClientCount())
	}
}

func TestMessageTypes(t *testing.T) {
	tests := []struct {
		name    string
		message Message
	}{
		{"heartbeat", NewHeartbeatMessage()},
		{"quadrant_update", NewQuadrantUpdateMessage(map[string]string{"test": "data"})},
		{"signal", NewSignalMessage(map[string]string{"test": "data"})},
		{"error", NewErrorMessage(10001, "test error")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.message.Type == "" {
				t.Error("expected message type to be set")
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	msg := NewErrorMessage(10001, "Invalid symbol")

	if msg.Type != MessageTypeError {
		t.Errorf("expected error type, got %s", msg.Type)
	}
	if msg.Error == nil {
		t.Fatal("expected error detail to be set")
	}
	if msg.Error.Code != 10001 {
		t.Errorf("expected code 10001, got %d", msg.Error.Code)
	}
	if msg.Error.Message != "Invalid symbol" {
		t.Errorf("expected message 'Invalid symbol', got %s", msg.Error.Message)
	}
}

func TestHeartbeatMessage(t *testing.T) {
	msg := NewHeartbeatMessage()

	if msg.Type != MessageTypeHeartbeat {
		t.Errorf("expected heartbeat type, got %s", msg.Type)
	}
}

func TestQuadrantUpdateMessage(t *testing.T) {
	data := map[string]interface{}{"symbol": "BTCUSDT", "score": 85}
	msg := NewQuadrantUpdateMessage(data)

	if msg.Type != MessageTypeQuadrantUpdate {
		t.Errorf("expected quadrant_update type, got %s", msg.Type)
	}
	if msg.Data == nil {
		t.Error("expected data to be set")
	}
}

func TestSignalMessage(t *testing.T) {
	data := map[string]interface{}{"symbol": "BTCUSDT", "type": "BULLISH"}
	msg := NewSignalMessage(data)

	if msg.Type != MessageTypeNewSignal {
		t.Errorf("expected new_signal type, got %s", msg.Type)
	}
	if msg.Data == nil {
		t.Error("expected data to be set")
	}
}

// Benchmark tests
func BenchmarkHubBroadcast(b *testing.B) {
	log := zap.NewNop()
	hub := NewHub(log)
	go hub.Run()
	defer hub.Close()

	// Add clients
	for i := 0; i < 10; i++ {
		client := &Client{
			id:   string(rune(i)),
			hub:  hub,
			send: make(chan []byte, 256),
			log:  log,
		}
		hub.Register(client)
	}

	// Wait for registration
	time.Sleep(50 * time.Millisecond)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hub.Broadcast(NewHeartbeatMessage())
	}
}
