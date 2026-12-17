package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Jesse-wakandaisland/aev-dev/aevip"
)

func main() {
	fmt.Println("AevIP JavaScript Bridge Example")
	fmt.Println("================================")

	// Create bridge
	bridge, err := aevip.NewBridge(aevip.BridgeConfig{
		HTTPAddr:         ":9090",
		AevIPUDPAddr:     ":8080",
		AevIPTCPAddr:     ":8081",
		EnableEncryption: false,
	})
	if err != nil {
		log.Fatalf("Failed to create bridge: %v", err)
	}

	fmt.Println("\nAevIP Bridge starting...")
	fmt.Println("  HTTP API: http://localhost:9090")
	fmt.Println("  WebSocket: ws://localhost:9090/ws")
	fmt.Println("  AevIP UDP: :8080")
	fmt.Println("  AevIP TCP: :8081")
	fmt.Println("\nAvailable API endpoints:")
	fmt.Println("  GET  /              - Bridge info")
	fmt.Println("  GET  /api/status    - Bridge status")
	fmt.Println("  POST /api/connect   - Create client connection")
	fmt.Println("  POST /api/disconnect - Close client connection")
	fmt.Println("  POST /api/send      - Send data")
	fmt.Println("  GET  /api/sessions  - List active sessions")
	fmt.Println("  WS   /ws            - WebSocket connection")
	fmt.Println("\nPress Ctrl+C to stop")

	// Start bridge in goroutine
	go func() {
		if err := bridge.Start(); err != nil {
			log.Fatalf("Bridge error: %v", err)
		}
	}()

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down bridge...")
	if err := bridge.Stop(); err != nil {
		log.Printf("Error stopping bridge: %v", err)
	}

	fmt.Println("Bridge stopped")
}
