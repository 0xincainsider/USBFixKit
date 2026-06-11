// Package recoverer provides data recovery capabilities for USB storage devices.
// It encapsulates external tools (testdisk, photorec, ddrescue) behind interfaces
// and provides a unified recovery workflow that prioritizes data preservation.
package recoverer

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// RecoveryTool defines which external tool to use for recovery.
type RecoveryTool string

const (
	// ToolTestDisk uses testdisk for partition recovery.
	ToolTestDisk RecoveryTool = "testdisk"
	// ToolPhotoRec uses photorec for file carving.
	ToolPhotoRec RecoveryTool = "photorec"
	// ToolDdrescue uses ddrescue for device imaging with error handling.
	ToolDdrescue RecoveryTool = "ddrescue"
	// ToolAuto automatically selects the best tool based on the situation.
	ToolAuto RecoveryTool = "auto"
)

// Recoverer defines the interface for data recovery operations.
type Recoverer interface {
	// RecoverFiles recovers deleted files from the device.
	RecoverFiles(device *models.Device, outputDir string, tool RecoveryTool) (*models.RecoveryMetrics, error)

	// RecoverFromDamagedPartition recovers files from a damaged partition.
	RecoverFromDamagedPartition(device *models.Device, partition models.Partition, outputDir string) (*models.RecoveryMetrics, error)

	// ScanForDeletedFiles scans the device for deleted files without recovering them.
	ScanForDeletedFiles(device *models.Device) (*ScanResult, error)

	// GetAvailableTools returns the list of available recovery tools.
	GetAvailableTools() []AvailableTool
}

// ScanResult holds the result of a deleted file scan.
type ScanResult struct {
	DevicePath    string   `json:"device_path" yaml:"device_path"`
	TotalFiles    int      `json:"total_files" yaml:"total_files"`
	Recoverable   int      `json:"recoverable" yaml:"recoverable"`
	EstimatedSize uint64   `json:"estimated_size" yaml:"estimated_size"` // Estimated recoverable size in bytes
	FileTypes     []string `json:"file_types" yaml:"file_types"`
}

// AvailableTool represents a recovery tool that is available on the system.
type AvailableTool struct {
	Name    string `json:"name" yaml:"name"`
	Path    string `json:"path" yaml:"path"`
	Version string `json:"version" yaml:"version"`
}

// Factory creates platform-appropriate Recoverer instances.
type Factory struct{}

// NewRecoverer creates the appropriate Recoverer for the current platform.
func (f *Factory) NewRecoverer() Recoverer {
	return &LinuxRecoverer{}
}
