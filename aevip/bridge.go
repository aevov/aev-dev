package aevip

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/net/websocket"
)

// Bridge provides a JavaScript-friendly interface to AevIP
type Bridge struct {
	server   *Server
	clients  map[string]*Client
	mu       sync.RWMutex
	httpAddr string
}

// BridgeConfig configures the JavaScript bridge
type BridgeConfig struct {
	HTTPAddr         string
	AevIPUDPAddr     string
	AevIPTCPAddr     string
	MasterKey        []byte
	EnableEncryption bool
}

// NewBridge creates a new JavaScript bridge
func NewBridge(config BridgeConfig) (*Bridge, error) {
	// Create AevIP server
	serverConfig := ServerConfig{
		UDPAddr:          config.AevIPUDPAddr,
		TCPAddr:          config.AevIPTCPAddr,
		MasterKey:        config.MasterKey,
		EnableEncryption: config.EnableEncryption,
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	}

	server, err := NewServer(serverConfig)
	if err != nil {
		return nil, err
	}

	bridge := &Bridge{
		server:   server,
		clients:  make(map[string]*Client),
		httpAddr: config.HTTPAddr,
	}

	return bridge, nil
}

// Start starts the bridge HTTP/WebSocket server
func (b *Bridge) Start() error {
	// Start AevIP server
	if err := b.server.Start(); err != nil {
		return err
	}

	// Setup HTTP routes
	http.HandleFunc("/api/status", b.handleStatus)
	http.HandleFunc("/api/connect", b.handleConnect)
	http.HandleFunc("/api/disconnect", b.handleDisconnect)
	http.HandleFunc("/api/send", b.handleSend)
	http.HandleFunc("/api/sessions", b.handleSessions)
	http.Handle("/ws", websocket.Handler(b.handleWebSocket))

	// Serve static files if needed
	http.HandleFunc("/", b.handleRoot)

	fmt.Printf("AevIP Bridge listening on %s\n", b.httpAddr)

	return http.ListenAndServe(b.httpAddr, nil)
}

// Stop stops the bridge
func (b *Bridge) Stop() error {
	// Close all clients
	b.mu.Lock()
	for _, client := range b.clients {
		client.Close()
	}
	b.clients = make(map[string]*Client)
	b.mu.Unlock()

	// Stop server
	return b.server.Stop()
}

// handleRoot serves basic info
func (b *Bridge) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":    "AevIP Bridge",
		"version": "1.0.0",
		"status":  "running",
	})
}

// handleStatus returns bridge status
func (b *Bridge) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	b.mu.RLock()
	clientCount := len(b.clients)
	b.mu.RUnlock()

	sessionCount := b.server.SessionCount()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"clients":      clientCount,
		"sessions":     sessionCount,
		"uptime":       time.Since(time.Now()).Seconds(),
	})
}

// handleConnect creates a new client connection
func (b *Bridge) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ServerAddr string `json:"serverAddr"`
		ClientID   string `json:"clientId"`
		PreferUDP  bool   `json:"preferUdp"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Create client
	clientConfig := ClientConfig{
		ServerAddr:       req.ServerAddr,
		PreferUDP:        req.PreferUDP,
		UDPTimeout:       5 * time.Second,
		EnableEncryption: false, // Can be configured
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	}

	client, err := NewClient(clientConfig)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := client.Connect(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	b.mu.Lock()
	b.clients[req.ClientID] = client
	b.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "connected",
		"clientId":  req.ClientID,
		"sessionId": client.Session().ID(),
	})
}

// handleDisconnect closes a client connection
func (b *Bridge) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ClientID string `json:"clientId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.mu.Lock()
	client, ok := b.clients[req.ClientID]
	if ok {
		client.Close()
		delete(b.clients, req.ClientID)
	}
	b.mu.Unlock()

	if !ok {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "disconnected",
	})
}

// handleSend sends data to a channel
func (b *Bridge) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ClientID  string `json:"clientId"`
		ChannelID uint32 `json:"channelId"`
		Data      string `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.mu.RLock()
	client, ok := b.clients[req.ClientID]
	b.mu.RUnlock()

	if !ok {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}

	if err := client.Send(req.ChannelID, []byte(req.Data)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "sent",
	})
}

// handleSessions returns active sessions
func (b *Bridge) handleSessions(w http.ResponseWriter, r *http.Request) {
	sessions := b.server.GetAllSessions()

	type sessionInfo struct {
		ID            uint64        `json:"id"`
		State         string        `json:"state"`
		PacketsSent   uint64        `json:"packetsSent"`
		PacketsRecv   uint64        `json:"packetsReceived"`
		BytesSent     uint64        `json:"bytesSent"`
		BytesRecv     uint64        `json:"bytesReceived"`
		Uptime        float64       `json:"uptime"`
	}

	infos := make([]sessionInfo, len(sessions))
	for i, session := range sessions {
		stats := session.Stats()
		infos[i] = sessionInfo{
			ID:          session.ID(),
			State:       fmt.Sprintf("%v", session.State()),
			PacketsSent: stats.PacketsSent,
			PacketsRecv: stats.PacketsReceived,
			BytesSent:   stats.BytesSent,
			BytesRecv:   stats.BytesReceived,
			Uptime:      time.Since(stats.StartTime).Seconds(),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(infos)
}

// handleWebSocket handles WebSocket connections for real-time communication
func (b *Bridge) handleWebSocket(ws *websocket.Conn) {
	defer ws.Close()

	// Read initial message to get client ID
	var initMsg struct {
		Type     string `json:"type"`
		ClientID string `json:"clientId"`
	}

	if err := websocket.JSON.Receive(ws, &initMsg); err != nil {
		log.Printf("WebSocket init error: %v", err)
		return
	}

	if initMsg.Type != "init" {
		log.Printf("Invalid init message type: %s", initMsg.Type)
		return
	}

	b.mu.RLock()
	client, ok := b.clients[initMsg.ClientID]
	b.mu.RUnlock()

	if !ok {
		websocket.JSON.Send(ws, map[string]interface{}{
			"type":  "error",
			"error": "Client not found",
		})
		return
	}

	// Send ready message
	websocket.JSON.Send(ws, map[string]interface{}{
		"type":   "ready",
		"sessionId": client.Session().ID(),
	})

	// Handle messages
	for {
		var msg struct {
			Type      string `json:"type"`
			ChannelID uint32 `json:"channelId"`
			Data      string `json:"data"`
		}

		if err := websocket.JSON.Receive(ws, &msg); err != nil {
			break
		}

		switch msg.Type {
		case "send":
			if err := client.Send(msg.ChannelID, []byte(msg.Data)); err != nil {
				websocket.JSON.Send(ws, map[string]interface{}{
					"type":  "error",
					"error": err.Error(),
				})
			} else {
				websocket.JSON.Send(ws, map[string]interface{}{
					"type": "sent",
				})
			}

		case "receive":
			data, err := client.Receive(msg.ChannelID, 5*time.Second)
			if err != nil {
				websocket.JSON.Send(ws, map[string]interface{}{
					"type":  "error",
					"error": err.Error(),
				})
			} else {
				websocket.JSON.Send(ws, map[string]interface{}{
					"type":      "data",
					"channelId": msg.ChannelID,
					"data":      string(data),
				})
			}

		case "ping":
			websocket.JSON.Send(ws, map[string]interface{}{
				"type": "pong",
			})
		}
	}
}
