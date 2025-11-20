package network

import (
	"sync"
	"time"
)

// NewDHT creates a new Distributed Hash Table
func NewDHT() *DHT {
	dht := &DHT{
		entries: make(map[string]*DHTEntry),
		size:    0,
	}

	// Start cleanup goroutine
	go dht.cleanup()

	return dht
}

// Query performs a DHT query
func (d *DHT) Query(query *DHTQuery, nodeID string) (*DHTResponse, error) {
	switch query.Type {
	case "lookup":
		return d.Lookup(query.Key), nil
	case "store":
		return d.Store(query.Key, query.Value, query.TTL, nodeID), nil
	case "remove":
		return d.Remove(query.Key), nil
	default:
		return &DHTResponse{
			Found:     false,
			Timestamp: time.Now(),
		}, nil
	}
}

// Store stores a key-value pair
func (d *DHT) Store(key, value string, ttl int, nodeID string) *DHTResponse {
	if ttl == 0 {
		ttl = 3600 // Default 1 hour
	}

	entry := &DHTEntry{
		Key:       key,
		Value:     value,
		NodeID:    nodeID,
		Timestamp: time.Now(),
		TTL:       ttl,
	}

	d.entries[key] = entry
	d.size++

	return &DHTResponse{
		Found:     true,
		Key:       key,
		Value:     value,
		NodeID:    nodeID,
		Timestamp: time.Now(),
	}
}

// Lookup looks up a value by key
func (d *DHT) Lookup(key string) *DHTResponse {
	entry, exists := d.entries[key]
	if !exists {
		return &DHTResponse{
			Found:     false,
			Timestamp: time.Now(),
		}
	}

	// Check if expired
	expiresAt := entry.Timestamp.Add(time.Duration(entry.TTL) * time.Second)
	if time.Now().After(expiresAt) {
		delete(d.entries, key)
		d.size--
		return &DHTResponse{
			Found:     false,
			Timestamp: time.Now(),
		}
	}

	return &DHTResponse{
		Found:     true,
		Key:       entry.Key,
		Value:     entry.Value,
		NodeID:    entry.NodeID,
		Timestamp: entry.Timestamp,
	}
}

// Remove removes a key
func (d *DHT) Remove(key string) *DHTResponse {
	_, exists := d.entries[key]
	if exists {
		delete(d.entries, key)
		d.size--
		return &DHTResponse{
			Found:     true,
			Timestamp: time.Now(),
		}
	}

	return &DHTResponse{
		Found:     false,
		Timestamp: time.Now(),
	}
}

// Size returns the number of entries
func (d *DHT) Size() int {
	return d.size
}

// cleanup periodically removes expired entries
func (d *DHT) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		for key, entry := range d.entries {
			expiresAt := entry.Timestamp.Add(time.Duration(entry.TTL) * time.Second)
			if now.After(expiresAt) {
				delete(d.entries, key)
				d.size--
			}
		}
	}
}
