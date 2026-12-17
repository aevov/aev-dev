package network

import "time"

// Node represents a network node
type Node struct {
	ID           string                 `json:"id"`
	Type         NodeType               `json:"type"`
	PublicKey    string                 `json:"public_key"`
	Endpoint     string                 `json:"endpoint"`
	Version      string                 `json:"version"`
	Capabilities []Capability           `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata"`
	Status       NodeStatus             `json:"status"`
	Reputation   *Reputation            `json:"reputation"`
	Statistics   *NodeStatistics        `json:"statistics"`
	Location     *GeoLocation           `json:"location,omitempty"`
	RegisteredAt time.Time              `json:"registered_at"`
	LastSeen     time.Time              `json:"last_seen"`
	Owner        string                 `json:"owner,omitempty"`
}

// NodeType represents the type of node
type NodeType string

const (
	NodeTypeValidator   NodeType = "validator"   // Validates patterns/chunks
	NodeTypeStorage     NodeType = "storage"     // Provides storage
	NodeTypeInference   NodeType = "inference"   // Runs inference
	NodeTypeCoordinator NodeType = "coordinator" // Coordinates network
	NodeTypeHybrid      NodeType = "hybrid"      // Multiple capabilities
	NodeTypeClient      NodeType = "client"      // Client-only node
)

// Capability represents a node capability
type Capability string

const (
	CapabilityValidation        Capability = "validation"
	CapabilityStorage           Capability = "storage"
	CapabilityInference         Capability = "inference"
	CapabilityPatternExtraction Capability = "pattern_extraction"
	CapabilityModelTraining     Capability = "model_training"
	CapabilityRelay             Capability = "relay"
)

// NodeStatus represents the status of a node
type NodeStatus string

const (
	NodeStatusOnline      NodeStatus = "online"
	NodeStatusOffline     NodeStatus = "offline"
	NodeStatusSuspended   NodeStatus = "suspended"
	NodeStatusMaintenance NodeStatus = "maintenance"
	NodeStatusQuarantined NodeStatus = "quarantined"
)

// Reputation represents a node's reputation
type Reputation struct {
	Score                 float64   `json:"score"` // 0-100
	Rank                  int       `json:"rank"`  // Global rank
	TotalValidations      int64     `json:"total_validations"`
	SuccessfulValidations int64     `json:"successful_validations"`
	FailedValidations     int64     `json:"failed_validations"`
	TotalRewards          float64   `json:"total_rewards"`
	Penalties             int       `json:"penalties"`
	LastUpdated           time.Time `json:"last_updated"`
	Trend                 string    `json:"trend"` // increasing, stable, decreasing
}

// NodeStatistics represents node statistics
type NodeStatistics struct {
	TotalRequests      int64     `json:"total_requests"`
	SuccessfulRequests int64     `json:"successful_requests"`
	FailedRequests     int64     `json:"failed_requests"`
	AverageLatency     int64     `json:"average_latency"` // milliseconds
	Uptime             float64   `json:"uptime"`          // percentage
	LastHeartbeat      time.Time `json:"last_heartbeat"`
	BandwidthUsed      int64     `json:"bandwidth_used"`   // bytes
	StorageProvided    int64     `json:"storage_provided"` // bytes
}

// GeoLocation represents geographical location
type GeoLocation struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// RegisterRequest represents a node registration request
type RegisterRequest struct {
	PublicKey    string                 `json:"public_key"`
	Endpoint     string                 `json:"endpoint"`
	Type         NodeType               `json:"type"`
	Capabilities []Capability           `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Version      string                 `json:"version"`
}

// HeartbeatRequest represents a heartbeat request
type HeartbeatRequest struct {
	NodeID     string                 `json:"node_id"`
	Status     NodeStatus             `json:"status"`
	Statistics *NodeStatistics        `json:"statistics,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// HeartbeatResponse represents a heartbeat response
type HeartbeatResponse struct {
	Acknowledged bool                   `json:"acknowledged"`
	Commands     []Command              `json:"commands,omitempty"`
	Config       map[string]interface{} `json:"config,omitempty"`
	Timestamp    time.Time              `json:"timestamp"`
}

// Command represents a command from coordinator to node
type Command struct {
	Type      CommandType            `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Priority  string                 `json:"priority"`
	Timestamp time.Time              `json:"timestamp"`
	Expires   time.Time              `json:"expires"`
}

// CommandType represents command types
type CommandType string

const (
	CommandValidate CommandType = "validate"
	CommandStore    CommandType = "store"
	CommandRetrieve CommandType = "retrieve"
	CommandSync     CommandType = "sync"
	CommandUpdate   CommandType = "update"
	CommandShutdown CommandType = "shutdown"
)

// Peer represents a peer node connection
type Peer struct {
	NodeID       string    `json:"node_id"`
	Endpoint     string    `json:"endpoint"`
	Connected    bool      `json:"connected"`
	Latency      int64     `json:"latency"` // milliseconds
	LastContact  time.Time `json:"last_contact"`
	MessagesSent int64     `json:"messages_sent"`
	MessagesRecv int64     `json:"messages_received"`
}

// NetworkHealth represents overall network health
type NetworkHealth struct {
	TotalNodes        int       `json:"total_nodes"`
	OnlineNodes       int       `json:"online_nodes"`
	OfflineNodes      int       `json:"offline_nodes"`
	SuspendedNodes    int       `json:"suspended_nodes"`
	AverageReputation float64   `json:"average_reputation"`
	NetworkUptime     float64   `json:"network_uptime"`
	LastUpdated       time.Time `json:"last_updated"`
}

// DHT represents Distributed Hash Table
type DHT struct {
	entries map[string]*DHTEntry
	size    int
}

// DHTEntry represents an entry in the DHT
type DHTEntry struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	NodeID    string    `json:"node_id"`
	Timestamp time.Time `json:"timestamp"`
	TTL       int       `json:"ttl"` // seconds
}

// DHTQuery represents a DHT query
type DHTQuery struct {
	Key   string `json:"key"`
	Type  string `json:"type"` // lookup, store, remove
	Value string `json:"value,omitempty"`
	TTL   int    `json:"ttl,omitempty"`
}

// DHTResponse represents a DHT response
type DHTResponse struct {
	Found     bool      `json:"found"`
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
	NodeID    string    `json:"node_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
