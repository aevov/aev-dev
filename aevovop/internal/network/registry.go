package network

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Registry manages network nodes
type Registry struct {
	app *pocketbase.PocketBase
}

// NewRegistry creates a new node registry
func NewRegistry(app *pocketbase.PocketBase) *Registry {
	return &Registry{app: app}
}

// Register registers a new node
func (r *Registry) Register(ctx context.Context, req *RegisterRequest) (*Node, error) {
	// Generate node ID
	nodeID := r.generateNodeID(req.PublicKey)

	// Check if node already exists
	existing, _ := r.GetNode(ctx, nodeID)
	if existing != nil {
		return nil, fmt.Errorf("node already registered")
	}

	// Create node
	node := &Node{
		ID:           nodeID,
		Type:         req.Type,
		PublicKey:    req.PublicKey,
		Endpoint:     req.Endpoint,
		Version:      req.Version,
		Capabilities: req.Capabilities,
		Metadata:     req.Metadata,
		Status:       NodeStatusOnline,
		Reputation: &Reputation{
			Score:                 50.0, // Start at 50
			Rank:                  0,
			TotalValidations:      0,
			SuccessfulValidations: 0,
			FailedValidations:     0,
			TotalRewards:          0,
			Penalties:             0,
			LastUpdated:           time.Now(),
			Trend:                 "stable",
		},
		Statistics: &NodeStatistics{
			TotalRequests:      0,
			SuccessfulRequests: 0,
			FailedRequests:     0,
			AverageLatency:     0,
			Uptime:             100.0,
			LastHeartbeat:      time.Now(),
			BandwidthUsed:      0,
			StorageProvided:    0,
		},
		RegisteredAt: time.Now(),
		LastSeen:     time.Now(),
	}

	// Store in database
	if err := r.storeNode(ctx, node); err != nil {
		return nil, fmt.Errorf("failed to store node: %w", err)
	}

	return node, nil
}

// Heartbeat processes a node heartbeat
func (r *Registry) Heartbeat(ctx context.Context, req *HeartbeatRequest) (*HeartbeatResponse, error) {
	// Get node
	node, err := r.GetNode(ctx, req.NodeID)
	if err != nil {
		return nil, fmt.Errorf("node not found: %w", err)
	}

	// Update status
	node.Status = req.Status
	node.LastSeen = time.Now()

	// Update statistics if provided
	if req.Statistics != nil {
		node.Statistics = req.Statistics
		node.Statistics.LastHeartbeat = time.Now()
	}

	// Update metadata if provided
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			node.Metadata[k] = v
		}
	}

	// Store updated node
	if err := r.storeNode(ctx, node); err != nil {
		return nil, fmt.Errorf("failed to update node: %w", err)
	}

	// Prepare response
	response := &HeartbeatResponse{
		Acknowledged: true,
		Commands:     r.getPendingCommands(ctx, req.NodeID),
		Config:       make(map[string]interface{}),
		Timestamp:    time.Now(),
	}

	return response, nil
}

// GetNode retrieves a node by ID
func (r *Registry) GetNode(ctx context.Context, nodeID string) (*Node, error) {
	record, err := r.app.Dao().FindFirstRecordByFilter(
		"neurosymbolic_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, err
	}

	return r.recordToNode(record), nil
}

// ListNodes lists all nodes matching criteria
func (r *Registry) ListNodes(ctx context.Context, filter string, limit int) ([]*Node, error) {
	if limit == 0 {
		limit = 100
	}

	records, err := r.app.Dao().FindRecordsByFilter(
		"neurosymbolic_nodes",
		filter,
		"-reputation_score",
		limit,
		0,
	)

	if err != nil {
		return nil, err
	}

	nodes := make([]*Node, 0, len(records))
	for _, record := range records {
		nodes = append(nodes, r.recordToNode(record))
	}

	return nodes, nil
}

// UpdateReputation updates a node's reputation
func (r *Registry) UpdateReputation(ctx context.Context, nodeID string, delta float64) error {
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return err
	}

	// Update reputation score
	node.Reputation.Score += delta

	// Clamp between 0 and 100
	if node.Reputation.Score < 0 {
		node.Reputation.Score = 0
	} else if node.Reputation.Score > 100 {
		node.Reputation.Score = 100
	}

	node.Reputation.LastUpdated = time.Now()

	return r.storeNode(ctx, node)
}

// RecordValidation records a validation result
func (r *Registry) RecordValidation(ctx context.Context, nodeID string, success bool) error {
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return err
	}

	node.Reputation.TotalValidations++
	if success {
		node.Reputation.SuccessfulValidations++
		// Increase reputation for successful validation
		r.UpdateReputation(ctx, nodeID, 0.5)
	} else {
		node.Reputation.FailedValidations++
		// Decrease reputation for failed validation
		r.UpdateReputation(ctx, nodeID, -1.0)
	}

	return r.storeNode(ctx, node)
}

// SuspendNode suspends a node
func (r *Registry) SuspendNode(ctx context.Context, nodeID string, reason string) error {
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return err
	}

	node.Status = NodeStatusSuspended
	node.Metadata["suspension_reason"] = reason
	node.Metadata["suspended_at"] = time.Now().Format(time.RFC3339)

	return r.storeNode(ctx, node)
}

// GetHealthyNodes returns all healthy nodes
func (r *Registry) GetHealthyNodes(ctx context.Context) ([]*Node, error) {
	return r.ListNodes(ctx, "status = 'online'", 100)
}

// GetNetworkHealth returns overall network health
func (r *Registry) GetNetworkHealth(ctx context.Context) (*NetworkHealth, error) {
	// Get all nodes
	allNodes, err := r.ListNodes(ctx, "", 1000)
	if err != nil {
		return nil, err
	}

	// Calculate statistics
	totalNodes := len(allNodes)
	onlineNodes := 0
	offlineNodes := 0
	suspendedNodes := 0
	totalReputation := 0.0

	for _, node := range allNodes {
		switch node.Status {
		case NodeStatusOnline:
			onlineNodes++
		case NodeStatusOffline:
			offlineNodes++
		case NodeStatusSuspended:
			suspendedNodes++
		}
		totalReputation += node.Reputation.Score
	}

	averageReputation := 0.0
	if totalNodes > 0 {
		averageReputation = totalReputation / float64(totalNodes)
	}

	networkUptime := 0.0
	if totalNodes > 0 {
		networkUptime = float64(onlineNodes) / float64(totalNodes) * 100
	}

	return &NetworkHealth{
		TotalNodes:        totalNodes,
		OnlineNodes:       onlineNodes,
		OfflineNodes:      offlineNodes,
		SuspendedNodes:    suspendedNodes,
		AverageReputation: averageReputation,
		NetworkUptime:     networkUptime,
		LastUpdated:       time.Now(),
	}, nil
}

// generateNodeID generates a unique node ID
func (r *Registry) generateNodeID(publicKey string) string {
	hash := sha256.Sum256([]byte(publicKey + time.Now().String()))
	return hex.EncodeToString(hash[:])[:32]
}

// storeNode stores a node in the database
func (r *Registry) storeNode(ctx context.Context, node *Node) error {
	collection, err := r.app.Dao().FindCollectionByNameOrId("neurosymbolic_nodes")
	if err != nil {
		return err
	}

	// Check if node exists
	existing, _ := r.app.Dao().FindFirstRecordByFilter(
		"neurosymbolic_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": node.ID},
	)

	var record *models.Record
	if existing != nil {
		record = existing
	} else {
		record = models.NewRecord(collection)
	}

	// Marshal metadata and capabilities
	metadataJSON, _ := json.Marshal(node.Metadata)
	capabilitiesJSON, _ := json.Marshal(node.Capabilities)

	record.Set("node_id", node.ID)
	record.Set("node_type", string(node.Type))
	record.Set("public_key", node.PublicKey)
	record.Set("endpoint", node.Endpoint)
	record.Set("capabilities", string(capabilitiesJSON))
	record.Set("metadata", string(metadataJSON))
	record.Set("reputation_score", node.Reputation.Score)
	record.Set("total_validations", node.Reputation.TotalValidations)
	record.Set("successful_validations", node.Reputation.SuccessfulValidations)
	record.Set("rewards_earned", node.Reputation.TotalRewards)
	record.Set("status", string(node.Status))
	record.Set("last_heartbeat", node.LastSeen)

	return r.app.Dao().SaveRecord(record)
}

// recordToNode converts a database record to a Node
func (r *Registry) recordToNode(record *models.Record) *Node {
	// Parse metadata and capabilities
	var metadata map[string]interface{}
	var capabilities []Capability

	metadataStr := record.GetString("metadata")
	if metadataStr != "" {
		json.Unmarshal([]byte(metadataStr), &metadata)
	}

	capabilitiesStr := record.GetString("capabilities")
	if capabilitiesStr != "" {
		json.Unmarshal([]byte(capabilitiesStr), &capabilities)
	}

	node := &Node{
		ID:           record.GetString("node_id"),
		Type:         NodeType(record.GetString("node_type")),
		PublicKey:    record.GetString("public_key"),
		Endpoint:     record.GetString("endpoint"),
		Capabilities: capabilities,
		Metadata:     metadata,
		Status:       NodeStatus(record.GetString("status")),
		Reputation: &Reputation{
			Score:                 record.GetFloat("reputation_score"),
			TotalValidations:      int64(record.GetInt("total_validations")),
			SuccessfulValidations: int64(record.GetInt("successful_validations")),
			TotalRewards:          record.GetFloat("rewards_earned"),
			LastUpdated:           time.Now(),
		},
		Statistics: &NodeStatistics{
			LastHeartbeat: record.GetDateTime("last_heartbeat").Time(),
		},
		RegisteredAt: record.Created.Time(),
		LastSeen:     record.GetDateTime("last_heartbeat").Time(),
	}

	return node
}

// getPendingCommands retrieves pending commands for a node
func (r *Registry) getPendingCommands(ctx context.Context, nodeID string) []Command {
	// In a full implementation, this would query a commands table
	// For now, return common management commands based on node status

	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return []Command{}
	}

	commands := []Command{}

	// Check if node needs updates based on reputation
	if node.Reputation != nil && node.Reputation.Score < 0.5 {
		commands = append(commands, Command{
			Type:      "reputation_warning",
			Payload:   map[string]interface{}{"message": "Low reputation score. Improve validation accuracy."},
			Priority:  "medium",
			Timestamp: time.Now(),
		})
	}

	// Add sync command for nodes that haven't checked in recently
	if time.Since(node.LastSeen) > 10*time.Minute {
		commands = append(commands, Command{
			Type:      "sync_required",
			Payload:   map[string]interface{}{"reason": "Long time since last heartbeat"},
			Priority:  "high",
			Timestamp: time.Now(),
		})
	}

	// Check for system-wide commands (could be stored in a commands table)
	// This is where you'd query for pending consensus rounds, updates, etc.

	return commands
}
