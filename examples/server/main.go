package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Jesse-wakandaisland/aev-dev/aevip"
)

func main() {
	// Generate or load master key
	masterKey, err := aevip.GenerateMasterKey()
	if err != nil {
		log.Fatalf("Failed to generate master key: %v", err)
	}

	fmt.Printf("Master Key (save this): %x\n", masterKey)

	// Create server
	server, err := aevip.NewServer(aevip.ServerConfig{
		UDPAddr:          ":8080",
		TCPAddr:          ":8081",
		MasterKey:        masterKey,
		EnableEncryption: true,
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	})
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	fmt.Println("AevIP server started successfully")
	fmt.Println("Press Ctrl+C to stop")

	// Handle incoming connections
	go func() {
		for {
			sessions := server.GetAllSessions()
			for _, session := range sessions {
				// Try to receive data on channel 1
				if data, err := session.Receive(1, 100*time.Millisecond); err == nil {
					fmt.Printf("Session %d received on channel 1: %s\n", session.ID(), string(data))

					// Echo back
					response := fmt.Sprintf("Echo: %s", string(data))
					if err := session.Send(1, []byte(response)); err != nil {
						log.Printf("Failed to send response: %v", err)
					}
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Print stats periodically
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			sessions := server.GetAllSessions()
			fmt.Printf("\n=== Server Stats ===\n")
			fmt.Printf("Active sessions: %d\n", len(sessions))

			for _, session := range sessions {
				stats := session.Stats()
				fmt.Printf("  Session %d:\n", session.ID())
				fmt.Printf("    Packets sent: %d, received: %d\n", stats.PacketsSent, stats.PacketsReceived)
				fmt.Printf("    Bytes sent: %d, received: %d\n", stats.BytesSent, stats.BytesReceived)
				fmt.Printf("    Errors: %d\n", stats.ErrorCount)
				fmt.Printf("    Uptime: %.2fs\n", time.Since(stats.StartTime).Seconds())
			}
			fmt.Printf("==================\n\n")
		}
	}()

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down server...")
	if err := server.Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}

	fmt.Println("Server stopped")
}
