package models

import "time"

// Severity represents the severity level of a detected issue.
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityError    Severity = "error"
	SeverityCritical Severity = "critical"
)

// Issue represents a single issue detected during diagnosis.
type Issue struct {
	ID          string   `json:"id" yaml:"id"`
	Title       string   `json:"title" yaml:"title"`
	Description string   `json:"description" yaml:"description"`
	Severity    Severity `json:"severity" yaml:"severity"`
	Category    string   `json:"category" yaml:"category"` // partition, filesystem, smart, mount, sectors
	Recoverable bool     `json:"recoverable" yaml:"recoverable"`
	AutoFixable bool     `json:"auto_fixable" yaml:"auto_fixable"`
}

// FilesystemCheck holds the result of a filesystem integrity check.
type FilesystemCheck struct {
	Checked       bool   `json:"checked" yaml:"checked"`
	Status        string `json:"status" yaml:"status"`                  // clean, dirty, corrupted, unknown
	Errors        int    `json:"errors" yaml:"errors"`                  // Number of errors found
	LastMount     string `json:"last_mount" yaml:"last_mount"`          // Last mount time
	MountCount    int    `json:"mount_count" yaml:"mount_count"`        // Number of mounts
	MaxMountCount int    `json:"max_mount_count" yaml:"max_mount_count"` // Max mounts before check
}

// SMARTInfo holds SMART data for the device when available.
type SMARTInfo struct {
	Available      bool   `json:"available" yaml:"available"`
	OverallHealth  string `json:"overall_health" yaml:"overall_health"`   // PASSED, FAILED, UNKNOWN
	Temperature    int    `json:"temperature" yaml:"temperature"`          // in Celsius
	PowerOnHours   int    `json:"power_on_hours" yaml:"power_on_hours"`   // Total power-on hours
	ReallocatedSectors int `json:"reallocated_sectors" yaml:"reallocated_sectors"` // Reallocated sector count
	PendingSectors     int `json:"pending_sectors" yaml:"pending_sectors"`     // Pending sector count
	UncorrectableSectors int `json:"uncorrectable_sectors" yaml:"uncorrectable_sectors"` // Uncorrectable sector count
	Attributes       map[string]string `json:"attributes" yaml:"attributes"`
	Note             string            `json:"note,omitempty" yaml:"note,omitempty"`
}

// SectorCheck holds information about bad sectors on the device.
type SectorCheck struct {
	Checked          bool     `json:"checked" yaml:"checked"`
	BadSectors       []uint64 `json:"bad_sectors" yaml:"bad_sectors"`
	TotalBadSectors  int      `json:"total_bad_sectors" yaml:"total_bad_sectors"`
	CheckedSectors   uint64   `json:"checked_sectors" yaml:"checked_sectors"`
	CorruptedSectors uint64   `json:"corrupted_sectors" yaml:"corrupted_sectors"`
	ReadErrors       uint64   `json:"read_errors" yaml:"read_errors"`
}

// PartitionAnalysis holds the result of partition table analysis.
type PartitionAnalysis struct {
	TableType      string `json:"table_type" yaml:"table_type"`           // MBR, GPT, none
	TableValid     bool   `json:"table_valid" yaml:"table_valid"`         // Is the partition table valid?
	PartitionsFound int   `json:"partitions_found" yaml:"partitions_found"` // Number of partitions found
	BackupGPT      bool   `json:"backup_gpt" yaml:"backup_gpt"`           // Is backup GPT available?
	Corrupted      bool   `json:"corrupted" yaml:"corrupted"`             // Is the partition table corrupted?
	Note           string `json:"note" yaml:"note"`                       // Additional notes
}

// Diagnosis represents the complete diagnosis result for a device.
type Diagnosis struct {
	DevicePath      string            `json:"device_path" yaml:"device_path"`
	Timestamp       time.Time         `json:"timestamp" yaml:"timestamp"`
	Duration        time.Duration     `json:"duration" yaml:"duration"`
	OverallHealth   string            `json:"overall_health" yaml:"overall_health"` // healthy, warning, critical
	Issues          []Issue           `json:"issues" yaml:"issues"`
	PartitionAnalysis *PartitionAnalysis `json:"partition_analysis" yaml:"partition_analysis"`
	FilesystemCheck *FilesystemCheck  `json:"filesystem_check" yaml:"filesystem_check"`
	SMART           *SMARTInfo        `json:"smart" yaml:"smart"`
	Sectors         *SectorCheck      `json:"sectors" yaml:"sectors"`
	MountStatus     DeviceStatus      `json:"mount_status" yaml:"mount_status"`
	IsMounted       bool              `json:"is_mounted" yaml:"is_mounted"`
	TotalSize       uint64            `json:"total_size" yaml:"total_size"`
	Bootable        bool              `json:"bootable" yaml:"bootable"`
	Warnings        int               `json:"warnings" yaml:"warnings"`
	Errors          int               `json:"errors" yaml:"errors"`
}

// Summary returns a one-line health summary string.
func (d *Diagnosis) Summary() string {
	if d == nil {
		return "no diagnosis available"
	}
	return d.OverallHealth
}

// HasCriticalIssues returns true if any critical issues were found.
func (d *Diagnosis) HasCriticalIssues() bool {
	if d == nil {
		return false
	}
	for _, issue := range d.Issues {
		if issue.Severity == SeverityCritical {
			return true
		}
	}
	return false
}

// HasErrors returns true if any errors were detected.
func (d *Diagnosis) HasErrors() bool {
	return d != nil && d.Errors > 0
}

// HasWarnings returns true if any warnings were detected.
func (d *Diagnosis) HasWarnings() bool {
	return d != nil && d.Warnings > 0
}
