// Package aevip implements the AevIP (Aevov Internet Protocol) - a resilient,
// encrypted tunneling protocol written in Go for the Aevov neural web AI system.
//
// AevIP is inspired by Cubiclesoft's ResIP (Resilient Internet Protocol) and
// provides the following features:
//
// - Dual-layer encryption (ChaCha20-Poly1305 + AES-256-GCM)
// - UDP transport with automatic TCP fallback
// - Channel-based multiplexing (similar to QUIC streams)
// - Transparent compression (gzip)
// - Packet fragmentation for large payloads
// - Fixed 512-byte packet size
// - JavaScript bridge for web integration
//
// Basic Usage:
//
//	// Server
//	server, _ := aevip.NewServer(aevip.ServerConfig{
//		UDPAddr: ":8080",
//		TCPAddr: ":8081",
//		EnableEncryption: true,
//	})
//	server.Start()
//
//	// Client
//	client, _ := aevip.NewClient(aevip.ClientConfig{
//		ServerAddr: "localhost:8080",
//		PreferUDP: true,
//	})
//	client.Connect()
//	client.Send(1, []byte("Hello, AevIP!"))
//	data, _ := client.Receive(1, 5*time.Second)
//
// JavaScript Bridge:
//
//	bridge, _ := aevip.NewBridge(aevip.BridgeConfig{
//		HTTPAddr: ":9090",
//		AevIPUDPAddr: ":8080",
//		AevIPTCPAddr: ":8081",
//	})
//	bridge.Start()
package aevip

const (
	// Version is the protocol version
	Version = "1.0.0"
)
