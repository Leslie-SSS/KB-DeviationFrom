package python

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Bridge manages communication with Python subprocess
type Bridge struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	mu     sync.Mutex
	log    *zap.Logger
}

// Request represents a request to Python
type Request struct {
	Command string      `json:"command"`
	Data    interface{} `json:"data,omitempty"`
}

// Response represents a response from Python
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewBridge creates a new Python bridge
func NewBridge(pythonPath, scriptPath string, log *zap.Logger) (*Bridge, error) {
	// Start Python with --loop flag for continuous stdin/stdout communication
	cmd := exec.Command(pythonPath, scriptPath, "--loop")
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start Python process: %w", err)
	}

	return &Bridge{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewScanner(stdout),
		log:    log,
	}, nil
}

// Call sends a request to Python and returns the response
func (b *Bridge) Call(ctx context.Context, req Request) (*Response, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Marshal request
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request with newline
	if _, err := fmt.Fprintf(b.stdin, "%s\n", data); err != nil {
		return nil, fmt.Errorf("failed to write request: %w", err)
	}

	// Read response with timeout
	done := make(chan struct{})
	var resp Response
	var scanErr error

	go func() {
		defer close(done)
		if b.stdout.Scan() {
			scanErr = json.Unmarshal(b.stdout.Bytes(), &resp)
		} else {
			scanErr = io.EOF
		}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
		if scanErr != nil {
			return nil, fmt.Errorf("failed to read response: %w", scanErr)
		}
		return &resp, nil
	}
}

// Analyze performs analysis on kline data
func (b *Bridge) Analyze(ctx context.Context, klines []map[string]interface{}) (map[string]interface{}, error) {
	resp, err := b.Call(ctx, Request{
		Command: "analyze",
		Data:    klines,
	})
	if err != nil {
		return nil, err
	}

	if resp.Code != 0 {
		return nil, fmt.Errorf("analysis failed: %s", resp.Message)
	}

	// Safe type assertion with error handling
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response type from Python: got %T, expected map[string]interface{}", resp.Data)
	}
	return data, nil
}

// Health checks if Python is available
func (b *Bridge) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := b.Call(ctx, Request{Command: "health"})
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	if resp.Code != 0 {
		return fmt.Errorf("health check failed: %s", resp.Message)
	}

	return nil
}

// Close closes the bridge and terminates the Python process
func (b *Bridge) Close() error {
	if b.stdin != nil {
		b.stdin.Close()
	}
	if b.cmd != nil && b.cmd.Process != nil {
		b.cmd.Process.Kill()
		return b.cmd.Wait()
	}
	return nil
}

// IsAvailable checks if Python bridge is available
func (b *Bridge) IsAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return b.Health(ctx) == nil
}
