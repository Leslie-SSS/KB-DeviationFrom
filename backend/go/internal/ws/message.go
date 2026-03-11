package ws

// MessageType represents the type of WebSocket message
type MessageType string

const (
	// MessageTypeHeartbeat is a heartbeat message
	MessageTypeHeartbeat MessageType = "heartbeat"
	// MessageTypeQuadrantUpdate is a quadrant update message
	MessageTypeQuadrantUpdate MessageType = "quadrant_update"
	// MessageTypeNewSignal is a new signal message
	MessageTypeNewSignal MessageType = "new_signal"
	// MessageTypeError is an error message
	MessageTypeError MessageType = "error"
)

// Message represents a WebSocket message
type Message struct {
	Type      MessageType    `json:"type"`
	Data      interface{}    `json:"data,omitempty"`
	Timestamp int64          `json:"timestamp"`
	Error     *ErrorDetail   `json:"error,omitempty"`
}

// ErrorDetail contains error details
type ErrorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewHeartbeatMessage creates a new heartbeat message
func NewHeartbeatMessage() Message {
	return Message{
		Type: MessageTypeHeartbeat,
	}
}

// NewQuadrantUpdateMessage creates a new quadrant update message
func NewQuadrantUpdateMessage(data interface{}) Message {
	return Message{
		Type: MessageTypeQuadrantUpdate,
		Data: data,
	}
}

// NewSignalMessage creates a new signal message
func NewSignalMessage(data interface{}) Message {
	return Message{
		Type: MessageTypeNewSignal,
		Data: data,
	}
}

// NewErrorMessage creates a new error message
func NewErrorMessage(code int, message string) Message {
	return Message{
		Type: MessageTypeError,
		Error: &ErrorDetail{
			Code:    code,
			Message: message,
		},
	}
}
