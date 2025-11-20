package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Jesse-wakandaisland/aev-dev/aevip"
)

func main() {
	// Connect to server
	fmt.Println("AevIP Client Example")
	fmt.Println("====================")
	fmt.Print("Enter server address (default: localhost:8080): ")

	reader := bufio.NewReader(os.Stdin)
	serverAddr, _ := reader.ReadString('\n')
	serverAddr = strings.TrimSpace(serverAddr)
	if serverAddr == "" {
		serverAddr = "localhost:8080"
	}

	// Create client
	client, err := aevip.NewClient(aevip.ClientConfig{
		ServerAddr:       serverAddr,
		PreferUDP:        true,
		UDPTimeout:       5 * time.Second,
		EnableEncryption: false, // Set to true and provide masterKey for encryption
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Connect
	fmt.Printf("Connecting to %s...\n", serverAddr)
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	fmt.Printf("Connected! Session ID: %d\n", client.Session().ID())
	fmt.Println("\nType messages to send (or 'quit' to exit):")

	// Start receive loop
	go func() {
		for {
			data, err := client.Receive(1, 1*time.Second)
			if err != nil {
				continue
			}
			fmt.Printf("\n<< Received: %s\n> ", string(data))
		}
	}()

	// Start stats display
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stats := client.Stats()
			fmt.Printf("\n=== Client Stats ===\n")
			fmt.Printf("Packets sent: %d, received: %d\n", stats.PacketsSent, stats.PacketsReceived)
			fmt.Printf("Bytes sent: %d, received: %d\n", stats.BytesSent, stats.BytesReceived)
			fmt.Printf("Errors: %d\n", stats.ErrorCount)
			fmt.Printf("===================\n> ")
		}
	}()

	// Send loop
	for {
		fmt.Print("> ")
		message, _ := reader.ReadString('\n')
		message = strings.TrimSpace(message)

		if message == "quit" || message == "exit" {
			break
		}

		if message == "" {
			continue
		}

		if message == "stats" {
			stats := client.Stats()
			fmt.Printf("\nSession Stats:\n")
			fmt.Printf("  Packets sent: %d, received: %d\n", stats.PacketsSent, stats.PacketsReceived)
			fmt.Printf("  Bytes sent: %d, received: %d\n", stats.BytesSent, stats.BytesReceived)
			fmt.Printf("  Errors: %d\n", stats.ErrorCount)
			fmt.Printf("  Uptime: %.2fs\n", time.Since(stats.StartTime).Seconds())
			continue
		}

		// Send message
		if err := client.Send(1, []byte(message)); err != nil {
			log.Printf("Failed to send: %v", err)
		} else {
			fmt.Println(">> Sent")
		}
	}

	fmt.Println("\nDisconnecting...")
	if err := client.Close(); err != nil {
		log.Printf("Error closing client: %v", err)
	}

	fmt.Println("Disconnected")
}
