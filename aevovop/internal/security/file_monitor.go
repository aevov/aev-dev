package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileIntegrityMonitor monitors files for unauthorized changes
type FileIntegrityMonitor struct {
	mu              sync.RWMutex
	watchedFiles    map[string]*FileIntegrityCheck
	baselineHashes  map[string]string
}

// NewFileIntegrityMonitor creates a new file integrity monitor
func NewFileIntegrityMonitor() *FileIntegrityMonitor {
	return &FileIntegrityMonitor{
		watchedFiles:   make(map[string]*FileIntegrityCheck),
		baselineHashes: make(map[string]string),
	}
}

// AddWatchPath adds a path to monitor for integrity
func (fim *FileIntegrityMonitor) AddWatchPath(path string) error {
	fim.mu.Lock()
	defer fim.mu.Unlock()

	// Calculate initial hash
	hash, err := fim.calculateFileHash(path)
	if err != nil {
		return err
	}

	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	check := &FileIntegrityCheck{
		Path:           path,
		ExpectedHash:   hash,
		ActualHash:     hash,
		Match:          true,
		Modified:       false,
		LastChecked:    time.Now(),
		LastModified:   info.ModTime(),
	}

	fim.watchedFiles[path] = check
	fim.baselineHashes[path] = hash

	return nil
}

// RemoveWatchPath removes a path from monitoring
func (fim *FileIntegrityMonitor) RemoveWatchPath(path string) {
	fim.mu.Lock()
	defer fim.mu.Unlock()

	delete(fim.watchedFiles, path)
	delete(fim.baselineHashes, path)
}

// CheckIntegrity checks all watched files for changes
func (fim *FileIntegrityMonitor) CheckIntegrity() ([]Detection, error) {
	fim.mu.RLock()
	defer fim.mu.RUnlock()

	detections := []Detection{}

	for path, check := range fim.watchedFiles {
		// Calculate current hash
		currentHash, err := fim.calculateFileHash(path)
		if err != nil {
			// File might have been deleted
			detection := Detection{
				ID:          fmt.Sprintf("file_%d", time.Now().UnixNano()),
				Type:        DetectionTypeFileIntegrity,
				Level:       ThreatLevelHigh,
				Description: fmt.Sprintf("Monitored file missing or inaccessible: %s", path),
				Evidence: map[string]interface{}{
					"path":  path,
					"error": err.Error(),
				},
				MITREMapping: []string{"T1485"}, // Data Destruction
				Remediation:  "Investigate file deletion and restore from backup",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
			continue
		}

		check.ActualHash = currentHash
		check.LastChecked = time.Now()

		// Get file modification time
		info, err := os.Stat(path)
		if err == nil {
			check.LastModified = info.ModTime()
		}

		// Compare with expected hash
		if currentHash != check.ExpectedHash {
			check.Match = false
			check.Modified = true

			detection := Detection{
				ID:          fmt.Sprintf("file_%d", time.Now().UnixNano()),
				Type:        DetectionTypeFileIntegrity,
				Level:       ThreatLevelCritical,
				Description: fmt.Sprintf("File integrity violation detected: %s", path),
				Evidence: map[string]interface{}{
					"path":          path,
					"expected_hash": check.ExpectedHash,
					"actual_hash":   currentHash,
					"last_modified": check.LastModified,
				},
				MITREMapping: []string{"T1565.001"}, // Stored Data Manipulation
				Remediation:  "Restore file from known-good backup and investigate source of modification",
				DetectedAt:   time.Now(),
			}
			detections = append(detections, detection)
		} else {
			check.Match = true
			check.Modified = false
		}
	}

	return detections, nil
}

// CheckPath checks a specific path for integrity
func (fim *FileIntegrityMonitor) CheckPath(path string) (*FileIntegrityCheck, error) {
	fim.mu.RLock()
	check, exists := fim.watchedFiles[path]
	fim.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("path not being monitored: %s", path)
	}

	// Calculate current hash
	currentHash, err := fim.calculateFileHash(path)
	if err != nil {
		return nil, err
	}

	check.ActualHash = currentHash
	check.LastChecked = time.Now()
	check.Match = (currentHash == check.ExpectedHash)
	check.Modified = !check.Match

	return check, nil
}

// UpdateBaseline updates the baseline hash for a file
func (fim *FileIntegrityMonitor) UpdateBaseline(path string) error {
	fim.mu.Lock()
	defer fim.mu.Unlock()

	hash, err := fim.calculateFileHash(path)
	if err != nil {
		return err
	}

	if check, exists := fim.watchedFiles[path]; exists {
		check.ExpectedHash = hash
		check.ActualHash = hash
		check.Match = true
		check.Modified = false
		check.LastChecked = time.Now()
	}

	fim.baselineHashes[path] = hash
	return nil
}

// ScanDirectory recursively scans a directory and adds all files to monitoring
func (fim *FileIntegrityMonitor) ScanDirectory(dirPath string, recursive bool) error {
	if recursive {
		return filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			if !info.IsDir() {
				if err := fim.AddWatchPath(path); err != nil {
					// Log error but continue
					return nil
				}
			}

			return nil
		})
	}

	// Non-recursive scan
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			path := filepath.Join(dirPath, entry.Name())
			if err := fim.AddWatchPath(path); err != nil {
				// Log error but continue
			}
		}
	}

	return nil
}

// GetWatchedFiles returns all currently monitored files
func (fim *FileIntegrityMonitor) GetWatchedFiles() map[string]*FileIntegrityCheck {
	fim.mu.RLock()
	defer fim.mu.RUnlock()

	// Return a copy to prevent concurrent modification
	result := make(map[string]*FileIntegrityCheck)
	for k, v := range fim.watchedFiles {
		checkCopy := *v
		result[k] = &checkCopy
	}

	return result
}

// calculateFileHash calculates SHA-256 hash of a file
func (fim *FileIntegrityMonitor) calculateFileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}
