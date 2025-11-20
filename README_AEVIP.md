# AevIP - Aevov Internet Protocol

**AevIP** is a resilient, encrypted tunneling protocol written in Go for the Aevov neural web AI system. It is inspired by Cubiclesoft's [ResIP (Resilient Internet Protocol)](https://github.com/cubiclesoft/resilient-ip-php) and reimagined with modern Go features and enhanced capabilities.

## Features

### Core Protocol

- **Dual-Layer Encryption**: ChaCha20-Poly1305 + AES-256-GCM for maximum security
- **Adaptive Transport**: UDP preferred with automatic TCP fallback
- **Channel Multiplexing**: Multiple logical streams over a single connection (Channel 0 reserved for commands)
- **Transparent Compression**: Automatic gzip compression when beneficial
- **Packet Fragmentation**: Handles large payloads by splitting into 512-byte packets
- **Fixed Packet Size**: All packets are exactly 512 bytes for consistent network behavior
- **Session Management**: Robust session tracking with statistics and health monitoring

### Integration

- **JavaScript Bridge**: HTTP/WebSocket API for seamless web integration
- **Aevov Ready**: Designed specifically for the Aevov neural web ecosystem
- **Cross-Platform**: Pure Go implementation, runs anywhere Go runs

## Architecture

```
┌─────────────────────────────────────────────────┐
│              JavaScript/Aevov Layer             │
│         (aevip_integration.js)                  │
└────────────────┬────────────────────────────────┘
                 │ HTTP/WebSocket
┌────────────────▼────────────────────────────────┐
│              Bridge Server (Go)                 │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐     │
│  │   HTTP   │  │    WS    │  │  Stats   │     │
│  │   API    │  │  Handler │  │  Monitor │     │
│  └──────────┘  └──────────┘  └──────────┘     │
└────────────────┬────────────────────────────────┘
                 │ AevIP Protocol
┌────────────────▼────────────────────────────────┐
│           Session Layer (Go)                    │
│  ┌──────────────────────────────────────────┐  │
│  │  Session Manager                         │  │
│  │  - Encryption (Dual-layer)               │  │
│  │  - Compression (gzip)                    │  │
│  │  - Fragmentation/Reassembly              │  │
│  │  - Channel Multiplexing                  │  │
│  └──────────────────────────────────────────┘  │
└────────────────┬────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────┐
│           Transport Layer (Go)                  │
│  ┌───────────┐         ┌───────────┐           │
│  │    UDP    │ ◄─────► │    TCP    │           │
│  │ Transport │  Auto   │ Transport │           │
│  │ (Primary) │ Fallback│ (Backup)  │           │
│  └───────────┘         └───────────┘           │
└─────────────────────────────────────────────────┘
```

## Installation

### Prerequisites

- Go 1.21 or higher
- Network access for UDP port 8080 and TCP port 8081 (configurable)

### Build

```bash
cd aev-dev
go mod download
go build -o bin/aevip-server examples/server_example.go
go build -o bin/aevip-client examples/client_example.go
go build -o bin/aevip-bridge examples/bridge_example.go
```

## Usage

### 1. Server Example

```go
package main

import (
    "github.com/Jesse-wakandaisland/aev-dev/aevip"
)

func main() {
    // Create server
    server, _ := aevip.NewServer(aevip.ServerConfig{
        UDPAddr:          ":8080",
        TCPAddr:          ":8081",
        EnableEncryption: true,
        CompressionLevel: 6,
    })

    // Start server
    server.Start()

    // Server will handle connections automatically
    select {} // Keep running
}
```

Run:
```bash
./bin/aevip-server
```

### 2. Client Example

```go
package main

import (
    "time"
    "github.com/Jesse-wakandaisland/aev-dev/aevip"
)

func main() {
    // Create client
    client, _ := aevip.NewClient(aevip.ClientConfig{
        ServerAddr: "localhost:8080",
        PreferUDP:  true,
        UDPTimeout: 5 * time.Second,
    })

    // Connect
    client.Connect()

    // Send data on channel 1
    client.Send(1, []byte("Hello, AevIP!"))

    // Receive response
    data, _ := client.Receive(1, 5*time.Second)
    println(string(data))

    client.Close()
}
```

Run:
```bash
./bin/aevip-client
```

### 3. JavaScript Bridge

Start the bridge server:

```bash
./bin/aevip-bridge
```

This starts:
- HTTP API on port 9090
- AevIP server on UDP 8080 / TCP 8081
- WebSocket endpoint at `/ws`

### 4. JavaScript Integration

```javascript
// Include the integration module
const aevip = new AevIPClient('http://localhost:9090');

// Connect to AevIP server
await aevip.connect('localhost:8080', 'my-client-1');

// Send data
await aevip.send(1, 'Hello from JavaScript!');

// Use WebSocket for real-time communication
await aevip.connectWebSocket();

aevip.on('data', (event) => {
    console.log(`Received on channel ${event.channelId}:`, event.data);
});

aevip.sendWS(1, 'Real-time message');

// Check status
const status = await aevip.getStatus();
console.log('Bridge status:', status);

// Disconnect
await aevip.disconnect();
```

### 5. Aevov Integration

Add to your Aevov initialization:

```javascript
// aevip_integration.js is automatically loaded
const aevipClient = new AevIPClient('http://localhost:9090');

// Integrate with Aevov distributed storage
await aevipClient.connect('peer.aevov.network:8080', 'aevov-node-1');

// Use with Aevov NLU for distributed processing
aevovNLU.registerTransport('aevip', {
    send: (channelId, data) => aevipClient.send(channelId, data),
    receive: (channelId) => aevipClient.connectWebSocket()
});
```

## API Reference

### Go API

#### Server

```go
type ServerConfig struct {
    UDPAddr          string  // UDP listen address
    TCPAddr          string  // TCP listen address
    MasterKey        []byte  // Encryption master key
    EnableEncryption bool    // Enable encryption
    CompressionLevel int     // Compression level (0-9)
    MaxFragmentSize  int     // Max fragment size in bytes
}

func NewServer(config ServerConfig) (*Server, error)
func (s *Server) Start() error
func (s *Server) Stop() error
func (s *Server) GetSession(id uint64) (*Session, bool)
func (s *Server) GetAllSessions() []*Session
```

#### Client

```go
type ClientConfig struct {
    ServerAddr       string        // Server address
    PreferUDP        bool          // Prefer UDP transport
    UDPTimeout       time.Duration // UDP timeout
    MasterKey        []byte        // Encryption key
    EnableEncryption bool          // Enable encryption
    CompressionLevel int           // Compression level
    MaxFragmentSize  int           // Max fragment size
}

func NewClient(config ClientConfig) (*Client, error)
func (c *Client) Connect() error
func (c *Client) Close() error
func (c *Client) Send(channelID uint32, data []byte) error
func (c *Client) Receive(channelID uint32, timeout time.Duration) ([]byte, error)
func (c *Client) CreateChannel() (*Channel, error)
func (c *Client) Stats() SessionStats
```

#### Bridge

```go
type BridgeConfig struct {
    HTTPAddr         string // HTTP server address
    AevIPUDPAddr     string // AevIP UDP address
    AevIPTCPAddr     string // AevIP TCP address
    MasterKey        []byte // Encryption key
    EnableEncryption bool   // Enable encryption
}

func NewBridge(config BridgeConfig) (*Bridge, error)
func (b *Bridge) Start() error
func (b *Bridge) Stop() error
```

### JavaScript API

```javascript
class AevIPClient {
    constructor(bridgeURL)

    // Connection
    async connect(serverAddr, clientId, preferUdp = true)
    async disconnect()

    // HTTP API
    async send(channelId, data)
    async getStatus()
    async getSessions()

    // WebSocket API
    async connectWebSocket()
    sendWS(channelId, data)
    receiveWS(channelId)

    // Events
    on(event, handler)
    off(event, handler)
}
```

### HTTP API Endpoints

- `GET /` - Bridge information
- `GET /api/status` - Bridge status
- `POST /api/connect` - Create client connection
  ```json
  {
    "serverAddr": "localhost:8080",
    "clientId": "my-client",
    "preferUdp": true
  }
  ```
- `POST /api/disconnect` - Close connection
  ```json
  {
    "clientId": "my-client"
  }
  ```
- `POST /api/send` - Send data
  ```json
  {
    "clientId": "my-client",
    "channelId": 1,
    "data": "Hello"
  }
  ```
- `GET /api/sessions` - List active sessions
- `WS /ws` - WebSocket connection

## Packet Structure

All AevIP packets are exactly **512 bytes**:

```
┌──────────────────────────────────────────────┐
│              Header (32 bytes)                │
├──────────────────────────────────────────────┤
│ Version (1) │ Type (1) │ Flags (2)           │
│ ChannelID (4) │ SequenceID (4)               │
│ SessionID (8) │ Timestamp (8)                │
│ Length (2) │ Checksum (2)                    │
├──────────────────────────────────────────────┤
│              Payload (480 bytes)              │
│         (encrypted, compressed, or            │
│          fragmented as needed)                │
└──────────────────────────────────────────────┘
```

### Packet Types

- `0x01` - Data packet
- `0x02` - Command packet
- `0x03` - Acknowledgment
- `0x04` - Ping
- `0x05` - Pong
- `0x06` - Connect
- `0x07` - Close

### Flags

- `0x01` - Encrypted
- `0x02` - Compressed
- `0x04` - Fragmented
- `0x08` - Last fragment
- `0x10` - High priority

## Security

### Dual Encryption

AevIP uses a dual-layer encryption approach:

1. **First Layer**: ChaCha20-Poly1305 (XChaCha20)
   - Fast, modern stream cipher
   - 256-bit key
   - 192-bit nonce for extended security

2. **Second Layer**: AES-256-GCM
   - Industry-standard, hardware-accelerated
   - 256-bit key
   - Authenticated encryption

Both keys are derived from a master key using SHA-256.

### Key Generation

```go
masterKey, _ := aevip.GenerateMasterKey()
fmt.Printf("Master Key: %x\n", masterKey)
```

Store this key securely and distribute to clients that need encryption.

## Performance

- **Packet Size**: Fixed 512 bytes for consistent performance
- **Compression**: Only applied when beneficial (>10% size reduction)
- **Fragmentation**: Automatic for payloads > 480 bytes
- **Channels**: Lightweight multiplexing with minimal overhead
- **UDP Preferred**: Fast, connectionless transport with TCP fallback
- **Concurrent**: Fully concurrent design using Go goroutines

## Comparison with ResIP

| Feature | ResIP (PHP) | AevIP (Go) |
|---------|-------------|------------|
| Language | PHP | Go |
| Encryption | Dual (custom) | ChaCha20+AES-256 |
| Transport | UDP/TCP | UDP/TCP (adaptive) |
| Channels | Yes | Yes (enhanced) |
| Compression | Yes | Yes (gzip) |
| Fragmentation | Yes | Yes (improved) |
| Async | Limited | Full (goroutines) |
| Performance | Moderate | High |
| Type Safety | Weak | Strong |
| Concurrency | Single-threaded | Multi-threaded |
| JS Bridge | No | Yes (built-in) |

## Contributing

AevIP is part of the Aevov project. To contribute:

1. Fork the repository
2. Create a feature branch
3. Implement your changes
4. Add tests
5. Submit a pull request

## License

MIT License - See LICENSE file for details

## Credits

- Inspired by [Cubiclesoft's ResIP](https://github.com/cubiclesoft/resilient-ip-php)
- Built for the Aevov Neural Web AI System
- Developed with ❤️ for resilient, secure communication

## Support

For questions or issues:
- GitHub Issues: [aev-dev/issues](https://github.com/Jesse-wakandaisland/aev-dev/issues)
- Aevov Documentation: See main README.md

---

**AevIP** - Resilient Internet Protocol for the Neural Web
