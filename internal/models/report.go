package models

import "time"

// ReportType defines the type of forensic report.
type ReportType string

const (
	ReportScan     ReportType = "scan"
	ReportDiagnose ReportType = "diagnose"
	ReportRepair   ReportType = "repair"
	ReportRecover  ReportType = "recover"
	ReportImage    ReportType = "image"
	ReportMount    ReportType = "mount"
)

// ActionResult represents the result of a single action performed.
type ActionResult struct {
	Action      string `json:"action" yaml:"action"`
	Status      string `json:"status" yaml:"status"`           // success, failed, skipped, warning
	Description string `json:"description" yaml:"description"` // Human-readable description
	Details     string `json:"details,omitempty" yaml:"details,omitempty"`
	Duration    string `json:"duration" yaml:"duration"`
}

// SuggestedAction represents a recommended next step.
type SuggestedAction struct {
	Priority    int    `json:"priority" yaml:"priority"` // 1 (highest) to 5 (lowest)
	Action      string `json:"action" yaml:"action"`
	Command     string `json:"command,omitempty" yaml:"command,omitempty"` // CLI command to run
	Description string `json:"description" yaml:"description"`
	Risks       string `json:"risks,omitempty" yaml:"risks,omitempty"` // Potential risks
}

// Report is the complete forensic report for a device operation.
type Report struct {
	ReportType     ReportType         `json:"report_type" yaml:"report_type"`
	DevicePath     string             `json:"device_path" yaml:"device_path"`
	Timestamp      time.Time          `json:"timestamp" yaml:"timestamp"`
	ToolVersion    string             `json:"tool_version" yaml:"tool_version"`
	Hostname       string             `json:"hostname" yaml:"hostname"`
	OSInfo         string             `json:"os_info" yaml:"os_info"`

	// Diagnosis data (populated by diagnose command)
	Diagnosis      *Diagnosis         `json:"diagnosis,omitempty" yaml:"diagnosis,omitempty"`

	// Scan data (populated by scan command)
	ScannedDevices []DeviceSummary    `json:"scanned_devices,omitempty" yaml:"scanned_devices,omitempty"`

	// Action results (populated by repair, recover, image, mount commands)
	Actions        []ActionResult     `json:"actions,omitempty" yaml:"actions,omitempty"`

	// Recovery metrics (populated by recover command)
	RecoveryMetrics *RecoveryMetrics  `json:"recovery_metrics,omitempty" yaml:"recovery_metrics,omitempty"`

	// Image metrics (populated by image command)
	ImageMetrics   *ImageMetrics      `json:"image_metrics,omitempty" yaml:"image_metrics,omitempty"`

	// Overall status
	OverallStatus  string             `json:"overall_status" yaml:"overall_status"` // success, partial, failed
	Risks          []string           `json:"risks,omitempty" yaml:"risks,omitempty"`

	// Suggested next actions
	SuggestedActions []SuggestedAction `json:"suggested_actions,omitempty" yaml:"suggested_actions,omitempty"`
}

// RecoveryMetrics stores statistics about a recovery operation.
type RecoveryMetrics struct {
	TotalFilesFound   int    `json:"total_files_found" yaml:"total_files_found"`
	TotalFilesRecovered int  `json:"total_files_recovered" yaml:"total_files_recovered"`
	TotalSizeRecovered uint64 `json:"total_size_recovered" yaml:"total_size_recovered"`
	ScanDuration      string  `json:"scan_duration" yaml:"scan_duration"`
	RecoveryDuration  string  `json:"recovery_duration" yaml:"recovery_duration"`
	OutputDirectory   string  `json:"output_directory" yaml:"output_directory"`
	ToolUsed          string  `json:"tool_used" yaml:"tool_used"` // testdisk, photorec, ddrescue, internal
}

// ImageMetrics stores statistics about an imaging operation.
type ImageMetrics struct {
	SourceDevice   string `json:"source_device" yaml:"source_device"`
	OutputFile     string `json:"output_file" yaml:"output_file"`
	ImageSize      uint64 `json:"image_size" yaml:"image_size"`
	DeviceSize     uint64 `json:"device_size" yaml:"device_size"`
	Compression    string `json:"compression" yaml:"compression"` // none, gzip, xz
	ReadErrors     uint64 `json:"read_errors" yaml:"read_errors"`
	Duration       string `json:"duration" yaml:"duration"`
	Checksum       string `json:"checksum,omitempty" yaml:"checksum,omitempty"`
	ChecksumAlgo   string `json:"checksum_algo,omitempty" yaml:"checksum_algo,omitempty"` // sha256, md5
}
