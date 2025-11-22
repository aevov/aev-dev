package security

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// NetworkMonitor monitors network activity for threats
type NetworkMonitor struct {
	mu                sync.RWMutex
	blockedIPs        map[string]time.Time
	suspiciousPatterns []string
	knownMaliciousIPs map[string]bool
}

// NewNetworkMonitor creates a new network monitor
func NewNetworkMonitor() *NetworkMonitor {
	return &NetworkMonitor{
		blockedIPs:        make(map[string]time.Time),
		suspiciousPatterns: []string{
			// Command & Control patterns
			"POST /beacon",
			"/gate.php",
			"/admin.php?cmd",
			// Common malware C2
			".onion",
			"pastebin.com/raw",
		},
		knownMaliciousIPs: make(map[string]bool),
	}
}

// CheckConnection analyzes a network connection for threats
func (nm *NetworkMonitor) CheckConnection(conn NetworkConnection) bool {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	// Check if IP is blocked
	if _, blocked := nm.blockedIPs[conn.RemoteAddress]; blocked {
		return true // Suspicious
	}

	// Check if IP is known malicious
	if nm.knownMaliciousIPs[conn.RemoteAddress] {
		return true
	}

	// Check for suspicious ports
	if nm.isSuspiciousPort(conn.RemotePort) {
		return true
	}

	// Check for connections to unusual countries/regions
	// In reality, would use GeoIP database
	if nm.isUnusualLocation(conn.RemoteAddress) {
		return true
	}

	return false
}

// isSuspiciousPort checks if a port is commonly used for malicious activity
func (nm *NetworkMonitor) isSuspiciousPort(port int) bool {
	// Common C2 and backdoor ports
	suspiciousPorts := []int{
		4444,  // Metasploit default
		5555,  // Android Debug Bridge (when external)
		6666,  // Various trojans
		31337, // Elite/leet backdoor
		12345, // NetBus
		54321, // Back Orifice
		9999,  // Various backdoors
	}

	for _, p := range suspiciousPorts {
		if port == p {
			return true
		}
	}

	return false
}

// isUnusualLocation checks if an IP is from an unusual location
func (nm *NetworkMonitor) isUnusualLocation(ip string) bool {
	// Simplified check - in reality would use GeoIP database
	// Check for private IPs connecting outbound
	parsedIP := net.ParseIP(ip)
	if parsedIP != nil && parsedIP.IsPrivate() {
		return false // Private IPs are normal for LAN
	}

	// Check for localhost
	if ip == "127.0.0.1" || ip == "::1" {
		return false
	}

	return false
}

// BlockIP adds an IP to the block list
func (nm *NetworkMonitor) BlockIP(ip string, duration time.Duration) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	nm.blockedIPs[ip] = time.Now().Add(duration)
}

// UnblockIP removes an IP from the block list
func (nm *NetworkMonitor) UnblockIP(ip string) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	delete(nm.blockedIPs, ip)
}

// AddMaliciousIP adds an IP to the known malicious list
func (nm *NetworkMonitor) AddMaliciousIP(ip string) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	nm.knownMaliciousIPs[ip] = true
}

// CleanExpiredBlocks removes expired IP blocks
func (nm *NetworkMonitor) CleanExpiredBlocks() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	now := time.Now()
	for ip, expiry := range nm.blockedIPs {
		if now.After(expiry) {
			delete(nm.blockedIPs, ip)
		}
	}
}

// AnalyzeTraffic performs deep packet inspection (placeholder)
func (nm *NetworkMonitor) AnalyzeTraffic(data []byte) []Detection {
	detections := []Detection{}

	// Convert to string for pattern matching
	content := string(data)

	for _, pattern := range nm.suspiciousPatterns {
		if strings.Contains(content, pattern) {
			detection := Detection{
				ID:          fmt.Sprintf("net_%d", time.Now().UnixNano()),
				Type:        DetectionTypeNetworkAnomaly,
				Level:       ThreatLevelHigh,
				Description: fmt.Sprintf("Suspicious pattern detected in network traffic: %s", pattern),
				Evidence: map[string]interface{}{
					"pattern": pattern,
					"data_sample": content[:min(len(content), 100)],
				},
				MITREMapping: []string{"T1071"}, // Application Layer Protocol
				Remediation:  "Block connection and investigate traffic source",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
