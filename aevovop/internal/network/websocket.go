package network

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketConnection represents a WebSocket connection to a peer
type WebSocketConnection struct {
	conn       *websocket.Conn
	nodeID     string
	endpoint   string
	mu         sync.Mutex
	sendChan   chan []byte
	receiveChan chan []byte
	closeChan  chan struct{}
	closed     bool
}

// NewWebSocketConnection creates a new WebSocket connection
func NewWebSocketConnection(nodeID, endpoint string) (*WebSocketConnection, error) {
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.Dial(endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", endpoint, err)
	}

	wsc := &WebSocketConnection{
		conn:       conn,
		nodeID:     nodeID,
		endpoint:   endpoint,
		sendChan:   make(chan []byte, 100),
		receiveChan: make(chan []byte, 100),
		closeChan:  make(chan struct{}),
		closed:     false,
	}

	// Start read and write pumps
	go wsc.readPump()
	go wsc.writePump()

	return wsc, nil
}

// Send sends a message to the peer
func (wsc *WebSocketConnection) Send(message interface{}) error {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	if wsc.closed {
		return fmt.Errorf("connection closed")
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	select {
	case wsc.sendChan <- data:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("send timeout")
	}
}

// Receive receives a message from the peer
func (wsc *WebSocketConnection) Receive(ctx context.Context) ([]byte, error) {
	select {
	case data := <-wsc.receiveChan:
		return data, nil
	case <-wsc.closeChan:
		return nil, fmt.Errorf("connection closed")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close closes the connection
func (wsc *WebSocketConnection) Close() error {
	wsc.mu.Lock()
	defer wsc.mu.Unlock()

	if wsc.closed {
		return nil
	}

	wsc.closed = true
	close(wsc.closeChan)

	return wsc.conn.Close()
}

// readPump pumps messages from the WebSocket connection
func (wsc *WebSocketConnection) readPump() {
	defer func() {
		wsc.Close()
	}()

	wsc.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	wsc.conn.SetPongHandler(func(string) error {
		wsc.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := wsc.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("WebSocket error: %v\n", err)
			}
			break
		}

		select {
		case wsc.receiveChan <- message:
		case <-wsc.closeChan:
			return
		}
	}
}

// writePump pumps messages to the WebSocket connection
func (wsc *WebSocketConnection) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		wsc.Close()
	}()

	for {
		select {
		case message, ok := <-wsc.sendChan:
			wsc.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				wsc.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := wsc.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			wsc.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := wsc.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-wsc.closeChan:
			return
		}
	}
}

// MeasureLatency measures the latency to the peer
func (wsc *WebSocketConnection) MeasureLatency(ctx context.Context) (time.Duration, error) {
	startTime := time.Now()

	// Send ping message
	pingMsg := map[string]interface{}{
		"type":      "ping",
		"timestamp": startTime.UnixNano(),
	}

	if err := wsc.Send(pingMsg); err != nil {
		return 0, err
	}

	// Wait for pong response
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	for {
		data, err := wsc.Receive(timeoutCtx)
		if err != nil {
			return 0, err
		}

		var response map[string]interface{}
		if err := json.Unmarshal(data, &response); err != nil {
			continue
		}

		if msgType, ok := response["type"].(string); ok && msgType == "pong" {
			return time.Since(startTime), nil
		}
	}
}
