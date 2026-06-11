// Package diagnoser performs comprehensive health diagnosis of USB storage devices.
// It checks partition tables, filesystems, SMART data (when available),
// mount status, and sector integrity.
package diagnoser

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// Diagnoser defines the interface for diagnosing USB devices.
// Platform-specific implementations handle the actual system calls.
type Diagnoser interface {
	// Diagnose performs a complete diagnosis of the specified device.
	// Returns a Diagnosis struct with all findings, issues, and health assessment.
	Diagnose(device *models.Device) (*models.Diagnosis, error)

	// DiagnoseQuick performs a quick health check without detailed analysis.
	DiagnoseQuick(device *models.Device) (*models.Diagnosis, error)

	// CheckPartitions analyzes the partition table integrity.
	CheckPartitions(devicePath string) (*models.PartitionAnalysis, error)

	// CheckFilesystem checks filesystem integrity using fsck.
	CheckFilesystem(partitionPath, fstype string) (*models.FilesystemCheck, error)

	// CheckSMART reads SMART data when the device supports it.
	CheckSMART(devicePath string) (*models.SMARTInfo, error)

	// CheckSectors performs a sector read test to detect bad sectors.
	CheckSectors(devicePath string, startSector, endSector uint64) (*models.SectorCheck, error)
}

// Factory creates platform-appropriate Diagnoser instances.
type Factory struct{}

// NewDiagnoser creates the appropriate Diagnoser for the current platform.
func (f *Factory) NewDiagnoser() Diagnoser {
	return &LinuxDiagnoser{}
}
