package security

import "time"

// ThreatLevel represents the severity of a detected threat
type ThreatLevel string

const (
	ThreatLevelClean    ThreatLevel = "clean"
	ThreatLevelLow      ThreatLevel = "low"
	ThreatLevelMedium   ThreatLevel = "medium"
	ThreatLevelHigh     ThreatLevel = "high"
	ThreatLevelCritical ThreatLevel = "critical"
)

// DetectionType represents the type of security detection
type DetectionType string

const (
	DetectionTypeMemoryAnomaly   DetectionType = "memory_anomaly"
	DetectionTypeCodeInjection   DetectionType = "code_injection"
	DetectionTypeProcessHollowing DetectionType = "process_hollowing"
	DetectionTypeAPIHook         DetectionType = "api_hook"
	DetectionTypeThreadHijack    DetectionType = "thread_hijack"
	DetectionTypeAPCInjection    DetectionType = "apc_injection"
	DetectionTypeYARAMatch       DetectionType = "yara_match"
	DetectionTypeNetworkAnomaly  DetectionType = "network_anomaly"
	DetectionTypeFileIntegrity   DetectionType = "file_integrity"
	DetectionTypePrivilegeEscalation DetectionType = "privilege_escalation"
)

// Detection represents a security threat detection
type Detection struct {
	ID            string                 `json:"id"`
	Type          DetectionType          `json:"type"`
	Level         ThreatLevel            `json:"level"`
	ProcessID     int                    `json:"process_id,omitempty"`
	ProcessName   string                 `json:"process_name,omitempty"`
	Description   string                 `json:"description"`
	Evidence      map[string]interface{} `json:"evidence"`
	MITREMapping  []string               `json:"mitre_mapping"`
	Remediation   string                 `json:"remediation"`
	DetectedAt    time.Time              `json:"detected_at"`
	Resolved      bool                   `json:"resolved"`
	ResolvedAt    *time.Time             `json:"resolved_at,omitempty"`
	AutoQuarantined bool                 `json:"auto_quarantined"`
}

// ProcessInfo represents information about a running process
type ProcessInfo struct {
	PID             int                    `json:"pid"`
	Name            string                 `json:"name"`
	Path            string                 `json:"path"`
	CommandLine     string                 `json:"command_line"`
	ParentPID       int                    `json:"parent_pid"`
	User            string                 `json:"user"`
	StartTime       time.Time              `json:"start_time"`
	MemoryRegions   []MemoryRegion         `json:"memory_regions"`
	LoadedModules   []Module               `json:"loaded_modules"`
	Threads         []Thread               `json:"threads"`
	NetworkConnections []NetworkConnection `json:"network_connections"`
	FileHandles     []FileHandle           `json:"file_handles"`
	Suspicious      bool                   `json:"suspicious"`
	ThreatScore     float64                `json:"threat_score"`
}

// MemoryRegion represents a memory region in a process
type MemoryRegion struct {
	BaseAddress   uint64 `json:"base_address"`
	Size          uint64 `json:"size"`
	Protection    string `json:"protection"` // RWX, RW, RX, etc.
	Type          string `json:"type"`       // Private, Mapped, Image
	IsExecutable  bool   `json:"is_executable"`
	IsWritable    bool   `json:"is_writable"`
	IsSuspicious  bool   `json:"is_suspicious"`
	HasShellcode  bool   `json:"has_shellcode"`
}

// Module represents a loaded module/library
type Module struct {
	Name          string `json:"name"`
	Path          string `json:"path"`
	BaseAddress   uint64 `json:"base_address"`
	Size          uint64 `json:"size"`
	Signed        bool   `json:"signed"`
	SignerName    string `json:"signer_name,omitempty"`
	HashMD5       string `json:"hash_md5"`
	HashSHA256    string `json:"hash_sha256"`
	IsSuspicious  bool   `json:"is_suspicious"`
}

// Thread represents a thread in a process
type Thread struct {
	TID           int    `json:"tid"`
	StartAddress  uint64 `json:"start_address"`
	IsRemote      bool   `json:"is_remote"`
	IsSuspended   bool   `json:"is_suspended"`
	IsSuspicious  bool   `json:"is_suspicious"`
}

// NetworkConnection represents a network connection
type NetworkConnection struct {
	Protocol      string `json:"protocol"`
	LocalAddress  string `json:"local_address"`
	LocalPort     int    `json:"local_port"`
	RemoteAddress string `json:"remote_address"`
	RemotePort    int    `json:"remote_port"`
	State         string `json:"state"`
	IsSuspicious  bool   `json:"is_suspicious"`
}

// FileHandle represents an open file handle
type FileHandle struct {
	Path          string `json:"path"`
	Type          string `json:"type"`
	Access        string `json:"access"`
	IsSuspicious  bool   `json:"is_suspicious"`
}

// ScanRequest represents a security scan request
type ScanRequest struct {
	Target        string   `json:"target"`         // "all", "process:<pid>", "file:<path>"
	ScanTypes     []DetectionType `json:"scan_types,omitempty"`
	DeepScan      bool     `json:"deep_scan"`
	UseYARA       bool     `json:"use_yara"`
	YARARules     []string `json:"yara_rules,omitempty"`
	Timeout       int      `json:"timeout,omitempty"` // seconds
}

// ScanResult represents the result of a security scan
type ScanResult struct {
	ScanID        string      `json:"scan_id"`
	Target        string      `json:"target"`
	StartedAt     time.Time   `json:"started_at"`
	CompletedAt   time.Time   `json:"completed_at"`
	Duration      int64       `json:"duration_ms"`
	ProcessesScanned int      `json:"processes_scanned"`
	Detections    []Detection `json:"detections"`
	ThreatLevel   ThreatLevel `json:"threat_level"`
	Summary       ScanSummary `json:"summary"`
}

// ScanSummary provides aggregate scan statistics
type ScanSummary struct {
	TotalDetections     int `json:"total_detections"`
	CriticalDetections  int `json:"critical_detections"`
	HighDetections      int `json:"high_detections"`
	MediumDetections    int `json:"medium_detections"`
	LowDetections       int `json:"low_detections"`
	CleanProcesses      int `json:"clean_processes"`
	SuspiciousProcesses int `json:"suspicious_processes"`
	QuarantinedItems    int `json:"quarantined_items"`
}

// YARARule represents a YARA detection rule
type YARARule struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Tags        []string `json:"tags"`
	Rule        string   `json:"rule"`
	Enabled     bool     `json:"enabled"`
	Severity    ThreatLevel `json:"severity"`
}

// SecurityPolicy represents security enforcement policies
type SecurityPolicy struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Enabled             bool                `json:"enabled"`
	AutoQuarantine      bool                `json:"auto_quarantine"`
	QuarantineThreshold ThreatLevel         `json:"quarantine_threshold"`
	BlockExecutables    bool                `json:"block_executables"`
	BlockedHashes       []string            `json:"blocked_hashes"`
	AllowedHashes       []string            `json:"allowed_hashes"`
	MonitorNetworkTraffic bool              `json:"monitor_network_traffic"`
	BlockSuspiciousConnections bool         `json:"block_suspicious_connections"`
	FileIntegrityMonitoring bool            `json:"file_integrity_monitoring"`
	WatchedPaths        []string            `json:"watched_paths"`
	AlertOnDetection    bool                `json:"alert_on_detection"`
	AlertChannels       []string            `json:"alert_channels"` // email, webhook, etc.
}

// QuarantineItem represents a quarantined threat
type QuarantineItem struct {
	ID              string      `json:"id"`
	DetectionID     string      `json:"detection_id"`
	Type            string      `json:"type"` // process, file, connection
	OriginalPath    string      `json:"original_path"`
	QuarantinedPath string      `json:"quarantined_path"`
	Hash            string      `json:"hash"`
	QuarantinedAt   time.Time   `json:"quarantined_at"`
	Restored        bool        `json:"restored"`
	RestoredAt      *time.Time  `json:"restored_at,omitempty"`
	DeletedAt       *time.Time  `json:"deleted_at,omitempty"`
}

// SecurityMetrics represents security monitoring metrics
type SecurityMetrics struct {
	TotalScans          int64       `json:"total_scans"`
	TotalDetections     int64       `json:"total_detections"`
	ActiveThreats       int64       `json:"active_threats"`
	QuarantinedItems    int64       `json:"quarantined_items"`
	LastScanTime        time.Time   `json:"last_scan_time"`
	AverageDetectionsPerScan float64 `json:"average_detections_per_scan"`
	DetectionsByType    map[DetectionType]int64 `json:"detections_by_type"`
	DetectionsByLevel   map[ThreatLevel]int64   `json:"detections_by_level"`
	MostTargetedProcesses []string  `json:"most_targeted_processes"`
}

// FileIntegrityCheck represents a file integrity monitoring result
type FileIntegrityCheck struct {
	Path            string    `json:"path"`
	ExpectedHash    string    `json:"expected_hash"`
	ActualHash      string    `json:"actual_hash"`
	Match           bool      `json:"match"`
	Modified        bool      `json:"modified"`
	LastChecked     time.Time `json:"last_checked"`
	LastModified    time.Time `json:"last_modified"`
}
