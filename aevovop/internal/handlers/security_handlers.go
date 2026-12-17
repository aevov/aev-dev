package handlers

import (
	"fmt"
	"net/http"

	"github.com/aevov/aevovop/internal/security"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/models"
)

// SecurityHandlers contains all security-related HTTP handlers
type SecurityHandlers struct {
	scanner *security.Scanner
	app     *pocketbase.PocketBase
}

// NewSecurityHandlers creates new security handlers
func NewSecurityHandlers(app *pocketbase.PocketBase) *SecurityHandlers {
	return &SecurityHandlers{
		scanner: security.NewScanner(app),
		app:     app,
	}
}

// ScanSystem handles security scan requests
func (h *SecurityHandlers) ScanSystem(c echo.Context) error {
	var req security.ScanRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Set defaults
	if req.Target == "" {
		req.Target = "all"
	}
	if req.Timeout == 0 {
		req.Timeout = 300 // 5 minutes default
	}

	// Perform scan
	result, err := h.scanner.Scan(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Scan failed", err)
	}

	return c.JSON(http.StatusOK, result)
}

// GetScanResult retrieves a scan result by ID
func (h *SecurityHandlers) GetScanResult(c echo.Context) error {
	scanID := c.PathParam("id")

	// Retrieve from database
	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_scans",
		"scan_id = {:scanID}",
		map[string]interface{}{"scanID": scanID},
	)

	if err != nil {
		return apis.NewNotFoundError("Scan not found", err)
	}

	return c.JSON(http.StatusOK, record)
}

// ListDetections lists all security detections
func (h *SecurityHandlers) ListDetections(c echo.Context) error {
	// Query parameters
	level := c.QueryParam("level")
	resolved := c.QueryParam("resolved")
	limit := c.QueryParam("limit")

	filter := ""
	if level != "" {
		filter = fmt.Sprintf("level = '%s'", level)
	}
	if resolved != "" {
		if filter != "" {
			filter += " && "
		}
		filter += fmt.Sprintf("resolved = %s", resolved)
	}

	limitInt := 100
	if limit != "" {
		fmt.Sscanf(limit, "%d", &limitInt)
	}

	records, err := h.app.Dao().FindRecordsByFilter(
		"security_detections",
		filter,
		"-detected_at",
		limitInt,
		0,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to retrieve detections", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"detections": records,
		"total":      len(records),
	})
}

// GetDetection retrieves a specific detection
func (h *SecurityHandlers) GetDetection(c echo.Context) error {
	detectionID := c.PathParam("id")

	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_detections",
		"id = {:detectionID}",
		map[string]interface{}{"detectionID": detectionID},
	)

	if err != nil {
		return apis.NewNotFoundError("Detection not found", err)
	}

	return c.JSON(http.StatusOK, record)
}

// ResolveDetection marks a detection as resolved
func (h *SecurityHandlers) ResolveDetection(c echo.Context) error {
	detectionID := c.PathParam("id")

	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_detections",
		"id = {:detectionID}",
		map[string]interface{}{"detectionID": detectionID},
	)

	if err != nil {
		return apis.NewNotFoundError("Detection not found", err)
	}

	record.Set("resolved", true)
	record.Set("resolved_at", c.Request().Header.Get("X-Resolved-At"))

	if err := h.app.Dao().SaveRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to resolve detection", err)
	}

	return c.JSON(http.StatusOK, record)
}

// GetSecurityMetrics returns overall security metrics
func (h *SecurityHandlers) GetSecurityMetrics(c echo.Context) error {
	// Calculate metrics from database
	metrics := security.SecurityMetrics{
		TotalScans:          h.countRecords("security_scans"),
		TotalDetections:     h.countRecords("security_detections"),
		ActiveThreats:       h.countRecords("security_detections", "resolved = false"),
		QuarantinedItems:    h.countRecords("security_quarantine"),
		DetectionsByType:    make(map[security.DetectionType]int64),
		DetectionsByLevel:   make(map[security.ThreatLevel]int64),
		MostTargetedProcesses: []string{},
	}

	return c.JSON(http.StatusOK, metrics)
}

// GetQuarantineItems lists quarantined items
func (h *SecurityHandlers) GetQuarantineItems(c echo.Context) error {
	records, err := h.app.Dao().FindRecordsByFilter(
		"security_quarantine",
		"",
		"-quarantined_at",
		100,
		0,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to retrieve quarantine items", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"items": records,
		"total": len(records),
	})
}

// RestoreQuarantineItem restores a quarantined item
func (h *SecurityHandlers) RestoreQuarantineItem(c echo.Context) error {
	itemID := c.PathParam("id")

	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_quarantine",
		"id = {:itemID}",
		map[string]interface{}{"itemID": itemID},
	)

	if err != nil {
		return apis.NewNotFoundError("Quarantine item not found", err)
	}

	// Mark as restored
	record.Set("restored", true)
	record.Set("restored_at", c.Request().Header.Get("X-Restored-At"))

	if err := h.app.Dao().SaveRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to restore item", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Item restored successfully",
		"item":    record,
	})
}

// DeleteQuarantineItem permanently deletes a quarantined item
func (h *SecurityHandlers) DeleteQuarantineItem(c echo.Context) error {
	itemID := c.PathParam("id")

	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_quarantine",
		"id = {:itemID}",
		map[string]interface{}{"itemID": itemID},
	)

	if err != nil {
		return apis.NewNotFoundError("Quarantine item not found", err)
	}

	if err := h.app.Dao().DeleteRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to delete item", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Item deleted successfully",
	})
}

// UpdateSecurityPolicy updates the security policy
func (h *SecurityHandlers) UpdateSecurityPolicy(c echo.Context) error {
	var policy security.SecurityPolicy
	if err := c.Bind(&policy); err != nil {
		return apis.NewBadRequestError("Invalid policy", err)
	}

	// Save to database
	collection, err := h.app.Dao().FindCollectionByNameOrId("security_policies")
	if err != nil {
		return apis.NewBadRequestError("Collection not found", err)
	}

	// Find existing policy or create new
	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_policies",
		"id = {:policyID}",
		map[string]interface{}{"policyID": policy.ID},
	)

	if err != nil {
		// Create new
		record = models.NewRecord(collection)
	}

	// Update fields
	record.Set("policy_id", policy.ID)
	record.Set("name", policy.Name)
	record.Set("enabled", policy.Enabled)
	record.Set("auto_quarantine", policy.AutoQuarantine)
	record.Set("quarantine_threshold", string(policy.QuarantineThreshold))
	record.Set("block_executables", policy.BlockExecutables)
	record.Set("monitor_network_traffic", policy.MonitorNetworkTraffic)
	record.Set("file_integrity_monitoring", policy.FileIntegrityMonitoring)

	if err := h.app.Dao().SaveRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to save policy", err)
	}

	return c.JSON(http.StatusOK, record)
}

// GetSecurityPolicy retrieves the current security policy
func (h *SecurityHandlers) GetSecurityPolicy(c echo.Context) error {
	policyID := c.PathParam("id")
	if policyID == "" {
		policyID = "default"
	}

	record, err := h.app.Dao().FindFirstRecordByFilter(
		"security_policies",
		"policy_id = {:policyID}",
		map[string]interface{}{"policyID": policyID},
	)

	if err != nil {
		// Return default policy
		defaultPolicy := security.DefaultPolicy()
		return c.JSON(http.StatusOK, defaultPolicy)
	}

	return c.JSON(http.StatusOK, record)
}

// ScanProcess scans a specific process by PID
func (h *SecurityHandlers) ScanProcess(c echo.Context) error {
	pid := c.PathParam("pid")

	req := security.ScanRequest{
		Target:    fmt.Sprintf("process:%s", pid),
		DeepScan:  true,
		UseYARA:   true,
		Timeout:   60,
	}

	result, err := h.scanner.Scan(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Scan failed", err)
	}

	return c.JSON(http.StatusOK, result)
}

// Helper method to count records
func (h *SecurityHandlers) countRecords(collection string, filters ...string) int64 {
	filter := ""
	if len(filters) > 0 {
		filter = filters[0]
	}

	records, err := h.app.Dao().FindRecordsByFilter(
		collection,
		filter,
		"",
		1000,
		0,
	)

	if err != nil {
		return 0
	}

	return int64(len(records))
}
