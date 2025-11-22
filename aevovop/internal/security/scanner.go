package security

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/pocketbase/pocketbase"
)

// Scanner is the main security scanning engine
type Scanner struct {
	app            *pocketbase.PocketBase
	policy         *SecurityPolicy
	yaraRules      []*YARARule
	detections     []Detection
	quarantine     []QuarantineItem
	mu             sync.RWMutex
	processMonitor *ProcessMonitor
	networkMonitor *NetworkMonitor
	fileMonitor    *FileIntegrityMonitor
}

// NewScanner creates a new security scanner
func NewScanner(app *pocketbase.PocketBase) *Scanner {
	return &Scanner{
		app:            app,
		policy:         DefaultPolicy(),
		yaraRules:      []*YARARule{},
		detections:     []Detection{},
		quarantine:     []QuarantineItem{},
		processMonitor: NewProcessMonitor(),
		networkMonitor: NewNetworkMonitor(),
		fileMonitor:    NewFileIntegrityMonitor(),
	}
}

// DefaultPolicy returns default security policy
func DefaultPolicy() *SecurityPolicy {
	return &SecurityPolicy{
		ID:                         "default",
		Name:                       "Default Security Policy",
		Enabled:                    true,
		AutoQuarantine:             true,
		QuarantineThreshold:        ThreatLevelHigh,
		BlockExecutables:           false,
		BlockedHashes:              []string{},
		AllowedHashes:              []string{},
		MonitorNetworkTraffic:      true,
		BlockSuspiciousConnections: false,
		FileIntegrityMonitoring:    true,
		WatchedPaths:               []string{"/etc", "/usr/bin", "/usr/sbin"},
		AlertOnDetection:           true,
		AlertChannels:              []string{"database", "analytics"},
	}
}

// Scan performs a comprehensive security scan
func (s *Scanner) Scan(ctx context.Context, req *ScanRequest) (*ScanResult, error) {
	startTime := time.Now()
	scanID := s.generateScanID()

	result := &ScanResult{
		ScanID:      scanID,
		Target:      req.Target,
		StartedAt:   startTime,
		Detections:  []Detection{},
		ThreatLevel: ThreatLevelClean,
		Summary:     ScanSummary{},
	}

	// Determine what to scan
	processes, err := s.getTargetProcesses(req.Target)
	if err != nil {
		return nil, fmt.Errorf("failed to get target processes: %w", err)
	}

	result.ProcessesScanned = len(processes)

	// Scan each process
	var wg sync.WaitGroup
	detectionsChan := make(chan []Detection, len(processes))

	for _, proc := range processes {
		wg.Add(1)
		go func(p ProcessInfo) {
			defer wg.Done()
			detections := s.scanProcess(ctx, p, req)
			detectionsChan <- detections
		}(proc)
	}

	// Wait for all scans to complete
	go func() {
		wg.Wait()
		close(detectionsChan)
	}()

	// Collect detections
	for detections := range detectionsChan {
		result.Detections = append(result.Detections, detections...)
	}

	// Calculate summary
	result.CompletedAt = time.Now()
	result.Duration = time.Since(startTime).Milliseconds()
	result.Summary = s.calculateSummary(result.Detections, result.ProcessesScanned)
	result.ThreatLevel = s.calculateOverallThreatLevel(result.Detections)

	// Auto-quarantine if needed
	if s.policy.AutoQuarantine {
		for _, detection := range result.Detections {
			if s.shouldQuarantine(detection) {
				s.quarantineDetection(ctx, detection)
			}
		}
	}

	// Store scan result
	s.storeScanResult(ctx, result)

	// Send alerts if configured
	if s.policy.AlertOnDetection && len(result.Detections) > 0 {
		s.sendAlerts(ctx, result)
	}

	return result, nil
}

// scanProcess performs deep analysis on a single process
func (s *Scanner) scanProcess(ctx context.Context, proc ProcessInfo, req *ScanRequest) []Detection {
	detections := []Detection{}

	// Check for memory anomalies
	if req.DeepScan {
		memDetections := s.detectMemoryAnomalies(proc)
		detections = append(detections, memDetections...)
	}

	// Check for code injection
	injectionDetections := s.detectCodeInjection(proc)
	detections = append(detections, injectionDetections...)

	// Check for API hooks
	hookDetections := s.detectAPIHooks(proc)
	detections = append(detections, hookDetections...)

	// Check for thread hijacking
	threadDetections := s.detectThreadHijacking(proc)
	detections = append(detections, threadDetections...)

	// Check network connections
	if s.policy.MonitorNetworkTraffic {
		networkDetections := s.detectNetworkAnomalies(proc)
		detections = append(detections, networkDetections...)
	}

	// YARA scanning if enabled
	if req.UseYARA && len(s.yaraRules) > 0 {
		yaraDetections := s.scanWithYARA(proc)
		detections = append(detections, yaraDetections...)
	}

	return detections
}

// detectMemoryAnomalies detects suspicious memory regions
func (s *Scanner) detectMemoryAnomalies(proc ProcessInfo) []Detection {
	detections := []Detection{}

	for _, region := range proc.MemoryRegions {
		// Check for RWX (Read-Write-Execute) pages - highly suspicious
		if region.IsExecutable && region.IsWritable && region.Protection == "RWX" {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeMemoryAnomaly,
				Level:       ThreatLevelHigh,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: fmt.Sprintf("Suspicious RWX memory region detected at 0x%X", region.BaseAddress),
				Evidence: map[string]interface{}{
					"base_address": fmt.Sprintf("0x%X", region.BaseAddress),
					"size":         region.Size,
					"protection":   region.Protection,
					"type":         region.Type,
				},
				MITREMapping: []string{"T1055", "T1055.001"}, // Process Injection
				Remediation:  "Terminate process and investigate binary for malware",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}

		// Check for shellcode patterns
		if region.HasShellcode {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeCodeInjection,
				Level:       ThreatLevelCritical,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: "Shellcode pattern detected in memory",
				Evidence: map[string]interface{}{
					"base_address": fmt.Sprintf("0x%X", region.BaseAddress),
					"size":         region.Size,
				},
				MITREMapping: []string{"T1055", "T1059"}, // Process Injection, Command Execution
				Remediation:  "Immediately quarantine process and analyze shellcode",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

// detectCodeInjection detects process injection techniques
func (s *Scanner) detectCodeInjection(proc ProcessInfo) []Detection {
	detections := []Detection{}

	// Check for process hollowing - executable sections that don't match disk image
	for _, module := range proc.LoadedModules {
		if !module.Signed && module.IsSuspicious {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeProcessHollowing,
				Level:       ThreatLevelHigh,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: fmt.Sprintf("Unsigned or modified module detected: %s", module.Name),
				Evidence: map[string]interface{}{
					"module":      module.Name,
					"path":        module.Path,
					"signed":      module.Signed,
					"hash_sha256": module.HashSHA256,
				},
				MITREMapping: []string{"T1055.012"}, // Process Hollowing
				Remediation:  "Verify module integrity and check for tampering",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

// detectAPIHooks detects API hooking attempts
func (s *Scanner) detectAPIHooks(proc ProcessInfo) []Detection {
	detections := []Detection{}

	// In a full implementation, this would:
	// 1. Read Import Address Table (IAT)
	// 2. Check for inline hooks (JMP instructions at function starts)
	// 3. Verify function pointers against expected addresses
	// 4. Detect detours and trampolines

	// Simplified detection based on suspicious modules
	suspiciousHookingModules := []string{"inject", "hook", "detour", "bypass"}
	for _, module := range proc.LoadedModules {
		moduleLower := strings.ToLower(module.Name)
		for _, suspicious := range suspiciousHookingModules {
			if strings.Contains(moduleLower, suspicious) {
				detection := Detection{
					ID:          s.generateDetectionID(),
					Type:        DetectionTypeAPIHook,
					Level:       ThreatLevelMedium,
					ProcessID:   proc.PID,
					ProcessName: proc.Name,
					Description: fmt.Sprintf("Suspicious hooking module loaded: %s", module.Name),
					Evidence: map[string]interface{}{
						"module": module.Name,
						"path":   module.Path,
					},
					MITREMapping: []string{"T1574.001"}, // DLL Search Order Hijacking
					Remediation:  "Investigate module purpose and remove if malicious",
					DetectedAt:   time.Now(),
				}
				detections = append(detections, detection)
			}
		}
	}

	return detections
}

// detectThreadHijacking detects thread injection and hijacking
func (s *Scanner) detectThreadHijacking(proc ProcessInfo) []Detection {
	detections := []Detection{}

	for _, thread := range proc.Threads {
		// Remote threads starting at suspicious addresses
		if thread.IsRemote || thread.IsSuspicious {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeThreadHijack,
				Level:       ThreatLevelHigh,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: fmt.Sprintf("Suspicious thread detected (TID: %d)", thread.TID),
				Evidence: map[string]interface{}{
					"tid":           thread.TID,
					"start_address": fmt.Sprintf("0x%X", thread.StartAddress),
					"is_remote":     thread.IsRemote,
					"is_suspended":  thread.IsSuspended,
				},
				MITREMapping: []string{"T1055.003"}, // Thread Execution Hijacking
				Remediation:  "Suspend thread and analyze injection source",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

// detectNetworkAnomalies detects suspicious network activity
func (s *Scanner) detectNetworkAnomalies(proc ProcessInfo) []Detection {
	detections := []Detection{}

	for _, conn := range proc.NetworkConnections {
		if conn.IsSuspicious {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeNetworkAnomaly,
				Level:       ThreatLevelMedium,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: fmt.Sprintf("Suspicious network connection to %s:%d", conn.RemoteAddress, conn.RemotePort),
				Evidence: map[string]interface{}{
					"protocol":       conn.Protocol,
					"local_address":  conn.LocalAddress,
					"local_port":     conn.LocalPort,
					"remote_address": conn.RemoteAddress,
					"remote_port":    conn.RemotePort,
					"state":          conn.State,
				},
				MITREMapping: []string{"T1071"}, // Application Layer Protocol
				Remediation:  "Block connection and investigate destination",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

// scanWithYARA performs YARA rule matching
func (s *Scanner) scanWithYARA(proc ProcessInfo) []Detection {
	detections := []Detection{}

	// In a full implementation, this would:
	// 1. Load YARA rules from database
	// 2. Scan process memory against rules
	// 3. Report matches

	// Simplified version
	for _, rule := range s.yaraRules {
		if !rule.Enabled {
			continue
		}

		// Simulate YARA match (in reality, would use github.com/hillu/go-yara)
		if s.matchesYARARule(proc, rule) {
			detection := Detection{
				ID:          s.generateDetectionID(),
				Type:        DetectionTypeYARAMatch,
				Level:       rule.Severity,
				ProcessID:   proc.PID,
				ProcessName: proc.Name,
				Description: fmt.Sprintf("YARA rule matched: %s", rule.Name),
				Evidence: map[string]interface{}{
					"rule_name":        rule.Name,
					"rule_description": rule.Description,
					"rule_tags":        rule.Tags,
				},
				MITREMapping: rule.Tags, // Use tags as MITRE mappings
				Remediation:  "Quarantine process and perform malware analysis",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		}
	}

	return detections
}

// getTargetProcesses returns processes to scan based on target
func (s *Scanner) getTargetProcesses(target string) ([]ProcessInfo, error) {
	if target == "all" {
		return s.processMonitor.GetAllProcesses()
	}

	if strings.HasPrefix(target, "process:") {
		// Parse PID and get specific process
		// In reality, would parse PID and get single process
		return s.processMonitor.GetAllProcesses()
	}

	return []ProcessInfo{}, nil
}

// Helper methods

func (s *Scanner) generateScanID() string {
	return fmt.Sprintf("scan_%d", time.Now().UnixNano())
}

func (s *Scanner) generateDetectionID() string {
	return fmt.Sprintf("detection_%d", time.Now().UnixNano())
}

func (s *Scanner) matchesYARARule(proc ProcessInfo, rule *YARARule) bool {
	// Simplified matching - in reality would use YARA library
	return false
}

func (s *Scanner) calculateSummary(detections []Detection, processCount int) ScanSummary {
	summary := ScanSummary{
		TotalDetections: len(detections),
		CleanProcesses:  processCount,
	}

	for _, d := range detections {
		switch d.Level {
		case ThreatLevelCritical:
			summary.CriticalDetections++
		case ThreatLevelHigh:
			summary.HighDetections++
		case ThreatLevelMedium:
			summary.MediumDetections++
		case ThreatLevelLow:
			summary.LowDetections++
		}

		if d.AutoQuarantined {
			summary.QuarantinedItems++
		}
	}

	summary.SuspiciousProcesses = summary.CriticalDetections + summary.HighDetections
	summary.CleanProcesses -= summary.SuspiciousProcesses

	return summary
}

func (s *Scanner) calculateOverallThreatLevel(detections []Detection) ThreatLevel {
	if len(detections) == 0 {
		return ThreatLevelClean
	}

	for _, d := range detections {
		if d.Level == ThreatLevelCritical {
			return ThreatLevelCritical
		}
	}

	for _, d := range detections {
		if d.Level == ThreatLevelHigh {
			return ThreatLevelHigh
		}
	}

	for _, d := range detections {
		if d.Level == ThreatLevelMedium {
			return ThreatLevelMedium
		}
	}

	return ThreatLevelLow
}

func (s *Scanner) shouldQuarantine(detection Detection) bool {
	if !s.policy.AutoQuarantine {
		return false
	}

	severityOrder := map[ThreatLevel]int{
		ThreatLevelClean:    0,
		ThreatLevelLow:      1,
		ThreatLevelMedium:   2,
		ThreatLevelHigh:     3,
		ThreatLevelCritical: 4,
	}

	return severityOrder[detection.Level] >= severityOrder[s.policy.QuarantineThreshold]
}

func (s *Scanner) quarantineDetection(ctx context.Context, detection Detection) error {
	quarantineID := fmt.Sprintf("quarantine_%d", time.Now().UnixNano())

	item := QuarantineItem{
		ID:           quarantineID,
		DetectionID:  detection.ID,
		Type:         "process",
		OriginalPath: fmt.Sprintf("/proc/%d", detection.ProcessID),
		QuarantinedAt: time.Now(),
		Restored:     false,
	}

	s.mu.Lock()
	s.quarantine = append(s.quarantine, item)
	detection.AutoQuarantined = true
	s.mu.Unlock()

	// In a full implementation, would actually terminate/suspend process
	// and store information for potential restoration

	return nil
}

func (s *Scanner) storeScanResult(ctx context.Context, result *ScanResult) error {
	// Store in PocketBase database
	// In reality, would save to security_scans collection
	return nil
}

func (s *Scanner) sendAlerts(ctx context.Context, result *ScanResult) {
	// Send alerts via configured channels
	// Could integrate with analytics, email, webhooks, etc.
}

// CalculateFileHash calculates MD5 and SHA256 hashes of a file
func CalculateFileHash(path string) (string, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	md5Hash := md5.New()
	sha256Hash := sha256.New()

	if _, err := io.Copy(io.MultiWriter(md5Hash, sha256Hash), file); err != nil {
		return "", "", err
	}

	return hex.EncodeToString(md5Hash.Sum(nil)),
		hex.EncodeToString(sha256Hash.Sum(nil)),
		nil
}

// GetPlatform returns the current OS platform
func GetPlatform() string {
	return runtime.GOOS
}
