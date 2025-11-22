package security

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ProcessMonitor monitors running processes
type ProcessMonitor struct {
	platform string
}

// NewProcessMonitor creates a new process monitor
func NewProcessMonitor() *ProcessMonitor {
	return &ProcessMonitor{
		platform: runtime.GOOS,
	}
}

// GetAllProcesses retrieves all running processes
func (pm *ProcessMonitor) GetAllProcesses() ([]ProcessInfo, error) {
	switch pm.platform {
	case "linux":
		return pm.getLinuxProcesses()
	case "darwin":
		return pm.getDarwinProcesses()
	case "windows":
		return pm.getWindowsProcesses()
	default:
		return []ProcessInfo{}, fmt.Errorf("unsupported platform: %s", pm.platform)
	}
}

// getLinuxProcesses gets all processes on Linux
func (pm *ProcessMonitor) getLinuxProcesses() ([]ProcessInfo, error) {
	processes := []ProcessInfo{}

	procDir, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	for _, entry := range procDir {
		if !entry.IsDir() {
			continue
		}

		// Check if directory name is a PID
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		proc, err := pm.getLinuxProcessInfo(pid)
		if err != nil {
			continue // Skip processes we can't read
		}

		processes = append(processes, proc)
	}

	return processes, nil
}

// getLinuxProcessInfo gets detailed info for a Linux process
func (pm *ProcessMonitor) getLinuxProcessInfo(pid int) (ProcessInfo, error) {
	proc := ProcessInfo{
		PID:            pid,
		MemoryRegions:  []MemoryRegion{},
		LoadedModules:  []Module{},
		Threads:        []Thread{},
		NetworkConnections: []NetworkConnection{},
		FileHandles:    []FileHandle{},
	}

	// Get process name from /proc/[pid]/comm
	commPath := fmt.Sprintf("/proc/%d/comm", pid)
	commData, err := os.ReadFile(commPath)
	if err != nil {
		return proc, err
	}
	proc.Name = strings.TrimSpace(string(commData))

	// Get executable path from /proc/[pid]/exe
	exePath := fmt.Sprintf("/proc/%d/exe", pid)
	realPath, err := filepath.EvalSymlinks(exePath)
	if err == nil {
		proc.Path = realPath
	}

	// Get command line from /proc/[pid]/cmdline
	cmdlinePath := fmt.Sprintf("/proc/%d/cmdline", pid)
	cmdlineData, err := os.ReadFile(cmdlinePath)
	if err == nil {
		proc.CommandLine = strings.ReplaceAll(string(cmdlineData), "\x00", " ")
	}

	// Get parent PID from /proc/[pid]/stat
	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	statData, err := os.ReadFile(statPath)
	if err == nil {
		fields := strings.Fields(string(statData))
		if len(fields) > 3 {
			ppid, _ := strconv.Atoi(fields[3])
			proc.ParentPID = ppid
		}
	}

	// Get memory maps from /proc/[pid]/maps
	proc.MemoryRegions = pm.getLinuxMemoryRegions(pid)

	// Get loaded modules (shared libraries)
	proc.LoadedModules = pm.getLinuxModules(pid)

	// Get threads from /proc/[pid]/task
	proc.Threads = pm.getLinuxThreads(pid)

	// Get network connections
	proc.NetworkConnections = pm.getLinuxNetworkConnections(pid)

	// Get file handles from /proc/[pid]/fd
	proc.FileHandles = pm.getLinuxFileHandles(pid)

	// Calculate threat score based on various factors
	proc.ThreatScore = pm.calculateThreatScore(proc)
	proc.Suspicious = proc.ThreatScore > 0.5

	return proc, nil
}

// getLinuxMemoryRegions parses /proc/[pid]/maps
func (pm *ProcessMonitor) getLinuxMemoryRegions(pid int) []MemoryRegion {
	regions := []MemoryRegion{}

	mapsPath := fmt.Sprintf("/proc/%d/maps", pid)
	file, err := os.Open(mapsPath)
	if err != nil {
		return regions
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		region := pm.parseLinuxMapLine(line)
		if region != nil {
			regions = append(regions, *region)
		}
	}

	return regions
}

// parseLinuxMapLine parses a line from /proc/[pid]/maps
func (pm *ProcessMonitor) parseLinuxMapLine(line string) *MemoryRegion {
	// Format: address perms offset dev inode pathname
	// Example: 00400000-00452000 r-xp 00000000 08:02 173521      /usr/bin/dbus-daemon

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return nil
	}

	// Parse address range
	addrRange := strings.Split(parts[0], "-")
	if len(addrRange) != 2 {
		return nil
	}

	baseAddr, err := strconv.ParseUint(addrRange[0], 16, 64)
	if err != nil {
		return nil
	}

	endAddr, err := strconv.ParseUint(addrRange[1], 16, 64)
	if err != nil {
		return nil
	}

	// Parse permissions
	perms := parts[1]
	region := &MemoryRegion{
		BaseAddress:  baseAddr,
		Size:         endAddr - baseAddr,
		Protection:   perms,
		Type:         "Private",
		IsExecutable: strings.Contains(perms, "x"),
		IsWritable:   strings.Contains(perms, "w"),
	}

	// Check for suspicious RWX pages
	if region.IsExecutable && region.IsWritable && strings.Contains(perms, "r") {
		region.IsSuspicious = true
		region.Protection = "RWX"
	}

	// Simple shellcode detection (looking for common patterns)
	// In reality, would read memory and scan for actual shellcode signatures
	if region.IsSuspicious {
		region.HasShellcode = pm.detectShellcode(int(baseAddr), region.Size)
	}

	return region
}

// detectShellcode performs basic shellcode detection
func (pm *ProcessMonitor) detectShellcode(addr int, size uint64) bool {
	// Simplified detection - in reality would read process memory
	// and check for:
	// - NOP sleds (0x90 repeated)
	// - Common shellcode instructions (call/pop, jmp patterns)
	// - Syscall sequences
	// - Known shellcode signatures
	return false
}

// getLinuxModules gets loaded modules/libraries
func (pm *ProcessMonitor) getLinuxModules(pid int) []Module {
	modules := []Module{}

	mapsPath := fmt.Sprintf("/proc/%d/maps", pid)
	file, err := os.Open(mapsPath)
	if err != nil {
		return modules
	}
	defer file.Close()

	seen := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 6 {
			continue
		}

		path := strings.Join(parts[5:], " ")
		if path == "" || seen[path] {
			continue
		}

		// Parse base address
		addrRange := strings.Split(parts[0], "-")
		baseAddr, _ := strconv.ParseUint(addrRange[0], 16, 64)
		endAddr, _ := strconv.ParseUint(addrRange[1], 16, 64)

		module := Module{
			Name:        filepath.Base(path),
			Path:        path,
			BaseAddress: baseAddr,
			Size:        endAddr - baseAddr,
			Signed:      false, // Linux doesn't have built-in signing like Windows
			IsSuspicious: pm.isModuleSuspicious(path),
		}

		// Calculate hashes if file exists
		if _, err := os.Stat(path); err == nil {
			md5Hash, sha256Hash, _ := CalculateFileHash(path)
			module.HashMD5 = md5Hash
			module.HashSHA256 = sha256Hash
		}

		modules = append(modules, module)
		seen[path] = true
	}

	return modules
}

// isModuleSuspicious checks if a module path is suspicious
func (pm *ProcessMonitor) isModuleSuspicious(path string) bool {
	suspiciousPaths := []string{
		"/tmp/",
		"/dev/shm/",
		"/var/tmp/",
		"deleted",
	}

	for _, suspicious := range suspiciousPaths {
		if strings.Contains(path, suspicious) {
			return true
		}
	}

	// Check for hidden files
	basename := filepath.Base(path)
	if strings.HasPrefix(basename, ".") && len(basename) > 1 {
		return true
	}

	return false
}

// getLinuxThreads gets thread information
func (pm *ProcessMonitor) getLinuxThreads(pid int) []Thread {
	threads := []Thread{}

	taskDir := fmt.Sprintf("/proc/%d/task", pid)
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return threads
	}

	for _, entry := range entries {
		tid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		thread := Thread{
			TID:          tid,
			IsRemote:     false, // Would need to check if thread was created remotely
			IsSuspended:  false,
			IsSuspicious: false,
		}

		threads = append(threads, thread)
	}

	return threads
}

// getLinuxNetworkConnections gets network connections for a process
func (pm *ProcessMonitor) getLinuxNetworkConnections(pid int) []NetworkConnection {
	connections := []NetworkConnection{}

	// Parse /proc/net/tcp and /proc/net/tcp6
	connections = append(connections, pm.parseNetFile("/proc/net/tcp", pid)...)
	connections = append(connections, pm.parseNetFile("/proc/net/tcp6", pid)...)

	return connections
}

// parseNetFile parses /proc/net/tcp or /proc/net/tcp6
func (pm *ProcessMonitor) parseNetFile(path string, targetPID int) []NetworkConnection {
	connections := []NetworkConnection{}

	file, err := os.Open(path)
	if err != nil {
		return connections
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan() // Skip header

	for scanner.Scan() {
		line := scanner.Text()
		// Parse connection and check if it belongs to target PID
		// In reality, would need to match socket inode with /proc/[pid]/fd entries
		// Simplified version
		conn := pm.parseNetLine(line)
		if conn != nil {
			connections = append(connections, *conn)
		}
	}

	return connections
}

// parseNetLine parses a line from /proc/net/tcp
func (pm *ProcessMonitor) parseNetLine(line string) *NetworkConnection {
	// Simplified parsing - real implementation would be more robust
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return nil
	}

	conn := &NetworkConnection{
		Protocol:     "TCP",
		State:        "ESTABLISHED",
		IsSuspicious: false,
	}

	return conn
}

// getLinuxFileHandles gets open file handles
func (pm *ProcessMonitor) getLinuxFileHandles(pid int) []FileHandle {
	handles := []FileHandle{}

	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return handles
	}

	for _, entry := range entries {
		fdPath := filepath.Join(fdDir, entry.Name())
		realPath, err := filepath.EvalSymlinks(fdPath)
		if err != nil {
			continue
		}

		handle := FileHandle{
			Path:         realPath,
			Type:         pm.getFileType(realPath),
			Access:       "read", // Simplified
			IsSuspicious: pm.isFileHandleSuspicious(realPath),
		}

		handles = append(handles, handle)
	}

	return handles
}

// getFileType determines the type of a file
func (pm *ProcessMonitor) getFileType(path string) string {
	if strings.HasPrefix(path, "socket:") {
		return "socket"
	}
	if strings.HasPrefix(path, "pipe:") {
		return "pipe"
	}
	return "file"
}

// isFileHandleSuspicious checks if a file handle is suspicious
func (pm *ProcessMonitor) isFileHandleSuspicious(path string) bool {
	suspiciousPaths := []string{
		"/etc/shadow",
		"/etc/passwd",
		"/.ssh/",
		"/root/",
	}

	for _, suspicious := range suspiciousPaths {
		if strings.Contains(path, suspicious) {
			return true
		}
	}

	return false
}

// calculateThreatScore calculates an overall threat score for a process
func (pm *ProcessMonitor) calculateThreatScore(proc ProcessInfo) float64 {
	score := 0.0

	// Check for suspicious memory regions
	for _, region := range proc.MemoryRegions {
		if region.IsSuspicious {
			score += 0.3
		}
		if region.HasShellcode {
			score += 0.5
		}
	}

	// Check for suspicious modules
	for _, module := range proc.LoadedModules {
		if module.IsSuspicious {
			score += 0.2
		}
		if !module.Signed {
			score += 0.1
		}
	}

	// Check for suspicious network connections
	for _, conn := range proc.NetworkConnections {
		if conn.IsSuspicious {
			score += 0.15
		}
	}

	// Check for suspicious file handles
	for _, handle := range proc.FileHandles {
		if handle.IsSuspicious {
			score += 0.1
		}
	}

	// Cap at 1.0
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// getDarwinProcesses gets processes on macOS (placeholder)
func (pm *ProcessMonitor) getDarwinProcesses() ([]ProcessInfo, error) {
	// Use 'ps' command as fallback
	return pm.getProcessesViaPS()
}

// getWindowsProcesses gets processes on Windows (placeholder)
func (pm *ProcessMonitor) getWindowsProcesses() ([]ProcessInfo, error) {
	// Would use Windows API or PowerShell
	return pm.getProcessesViaPS()
}

// getProcessesViaPS gets basic process info via 'ps' command
func (pm *ProcessMonitor) getProcessesViaPS() ([]ProcessInfo, error) {
	cmd := exec.Command("ps", "aux")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	processes := []ProcessInfo{}
	scanner := bufio.NewScanner(&out)
	scanner.Scan() // Skip header

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 11 {
			continue
		}

		pid, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}

		proc := ProcessInfo{
			PID:         pid,
			User:        parts[0],
			Name:        parts[10],
			CommandLine: strings.Join(parts[10:], " "),
			StartTime:   time.Now(), // Approximate
		}

		processes = append(processes, proc)
	}

	return processes, nil
}
