// Package reporter generates detailed forensic reports in JSON format.
// Reports include device status, risks, suggested actions, and operation metrics.
package reporter

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/incainsider/forensicUSB/internal/models"
)

// Generator creates forensic reports from diagnosis and operation data.
type Generator struct {
	ToolVersion string
	Hostname    string
	OSInfo      string
}

// NewGenerator creates a new report generator.
func NewGenerator(toolVersion, hostname, osInfo string) *Generator {
	return &Generator{
		ToolVersion: toolVersion,
		Hostname:    hostname,
		OSInfo:      osInfo,
	}
}

// GenerateReport creates a complete forensic report.
func (g *Generator) GenerateReport(reportType models.ReportType, devicePath string, data *ReportData) *models.Report {
	report := &models.Report{
		ReportType:    reportType,
		DevicePath:    devicePath,
		Timestamp:     time.Now(),
		ToolVersion:   g.ToolVersion,
		Hostname:      g.Hostname,
		OSInfo:        g.OSInfo,
		OverallStatus: "success",
	}

	if data != nil {
		report.Diagnosis = data.Diagnosis
		report.ScannedDevices = data.ScannedDevices
		report.Actions = data.Actions
		report.RecoveryMetrics = data.RecoveryMetrics
		report.ImageMetrics = data.ImageMetrics
		report.Risks = data.Risks
		report.OverallStatus = data.OverallStatus
		report.SuggestedActions = data.SuggestedActions
	}

	// Auto-generate suggested actions if not provided
	if len(report.SuggestedActions) == 0 && report.Diagnosis != nil {
		report.SuggestedActions = g.generateSuggestedActions(report)
	}

	return report
}

// ReportData holds all possible data that can be included in a report.
type ReportData struct {
	Diagnosis       *models.Diagnosis
	ScannedDevices  []models.DeviceSummary
	Actions         []models.ActionResult
	RecoveryMetrics *models.RecoveryMetrics
	ImageMetrics    *models.ImageMetrics
	Risks           []string
	OverallStatus   string
	SuggestedActions []models.SuggestedAction
}

// ExportJSON writes the report to a JSON file.
func (g *Generator) ExportJSON(report *models.Report, outputPath string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling report to JSON: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("error writing report file: %w", err)
	}

	return nil
}

// ExportJSONString returns the report as a formatted JSON string.
func (g *Generator) ExportJSONString(report *models.Report) (string, error) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("error marshaling report to JSON: %w", err)
	}
	return string(data), nil
}

// generateSuggestedActions creates recommended next steps based on the report.
func (g *Generator) generateSuggestedActions(report *models.Report) []models.SuggestedAction {
	var actions []models.SuggestedAction

	if report.Diagnosis == nil {
		return actions
	}

	// Check if diagnosis is needed first
	if report.ReportType != models.ReportDiagnose && report.ReportType != models.ReportScan {
		actions = append(actions, models.SuggestedAction{
			Priority:    1,
			Action:      "Run diagnosis",
			Command:     fmt.Sprintf("forensicUSB diagnose %s", report.DevicePath),
			Description: "Run a complete device diagnosis before proceeding with recovery",
			Risks:       "None",
		})
	}

	// Check if backup/image is needed before repair
	if report.Diagnosis.HasErrors() || report.Diagnosis.HasCriticalIssues() {
		actions = append(actions, models.SuggestedAction{
			Priority:    2,
			Action:      "Create forensic image",
			Command:     fmt.Sprintf("forensicUSB image %s --output device_image.img", report.DevicePath),
			Description: "Create a forensic image backup before attempting repairs",
			Risks:       "None - read-only operation",
		})

		actions = append(actions, models.SuggestedAction{
			Priority:    3,
			Action:      "Attempt data recovery",
			Command:     fmt.Sprintf("forensicUSB recover %s --output recovered_data/", report.DevicePath),
			Description: "Recover data from the device",
			Risks:       "Low - read-only recovery operations",
		})
	}

	// Suggest filesystem repair if needed
	if report.Diagnosis.FilesystemCheck != nil && report.Diagnosis.FilesystemCheck.Status == "corrupted" {
		actions = append(actions, models.SuggestedAction{
			Priority:    4,
			Action:      "Repair filesystem",
			Command:     fmt.Sprintf("forensicUSB repair %s --strategy filesystem", report.DevicePath),
			Description: "Attempt filesystem repair after data has been backed up",
			Risks:       "Medium - filesystem modifications may affect deleted file recovery",
		})
	}

	// Final action
	if len(actions) == 0 {
		actions = append(actions, models.SuggestedAction{
			Priority:    5,
			Action:      "Data recovery",
			Command:     fmt.Sprintf("forensicUSB recover %s --output recovered_data/", report.DevicePath),
			Description: "If you need to recover deleted files, use the recover command",
			Risks:       "None - uses read-only tools",
		})
	}

	return actions
}

// WriteReportFile writes a report directly to a file with a standard naming convention.
func (g *Generator) WriteReportFile(report *models.Report, outputDir string) (string, error) {
	deviceName := ""
	if report.DevicePath != "" {
		// Sanitize device path to be used in filename (e.g., /dev/sda -> sda)
		deviceName = report.DevicePath
		if idx := lastIndexAny(deviceName, "/\\"); idx >= 0 {
			deviceName = deviceName[idx+1:]
		}
		deviceName = "-" + deviceName
	}

	filename := fmt.Sprintf("forensicUSB-report%s-%s.json", deviceName, time.Now().Format("20060102-150405"))
	outputPath := fmt.Sprintf("%s/%s", outputDir, filename)

	if err := g.ExportJSON(report, outputPath); err != nil {
		return "", err
	}

	return outputPath, nil
}

func lastIndexAny(s, chars string) int {
	for i := len(s) - 1; i >= 0; i-- {
		for _, c := range chars {
			if rune(s[i]) == c {
				return i
			}
		}
	}
	return -1
}
