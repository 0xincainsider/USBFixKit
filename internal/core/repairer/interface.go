// Package repairer provides safe, non-destructive USB device repair operations.
// All potentially destructive actions require explicit user confirmation.
// The repair process follows a conservative approach: backup first, repair later.
package repairer

import (
	"github.com/incainsider/forensicUSB/internal/core/diagnoser"
	"github.com/incainsider/forensicUSB/internal/models"
)

// ConfirmationFunc is a callback to request user confirmation before destructive operations.
type ConfirmationFunc func(action, description string) (bool, error)

// RepairStrategy defines the type of repair to apply.
type RepairStrategy string

const (
	// StrategyFilesystem runs fsck and filesystem-level repairs.
	StrategyFilesystem RepairStrategy = "filesystem"
	// StrategyPartition attempts partition table repair.
	StrategyPartition RepairStrategy = "partition"
	// StrategyMetadata attempts filesystem metadata reconstruction.
	StrategyMetadata RepairStrategy = "metadata"
	// StrategyAuto selects the best strategy based on diagnosis.
	StrategyAuto RepairStrategy = "auto"
)

// Repairer defines the interface for repairing USB devices.
type Repairer interface {
	// Repair attempts to repair the device using the specified strategy.
	Repair(device *models.Device, diagnosis *models.Diagnosis, strategy RepairStrategy, confirmFn ConfirmationFunc) ([]models.ActionResult, error)

	// RepairFilesystem runs fsck on the device's partitions.
	RepairFilesystem(device *models.Device, partition models.Partition, confirmFn ConfirmationFunc) (*models.ActionResult, error)

	// RepairPartitionTable attempts to fix the partition table.
	RepairPartitionTable(device *models.Device, diagnosis *models.Diagnosis, confirmFn ConfirmationFunc) (*models.ActionResult, error)

	// ReconstructMetadata attempts to rebuild filesystem metadata.
	ReconstructMetadata(device *models.Device, partition models.Partition, confirmFn ConfirmationFunc) (*models.ActionResult, error)

	// CreateBackup creates a backup of critical device metadata before repair.
	CreateBackup(device *models.Device) (*models.ActionResult, error)
}

// Factory creates platform-appropriate Repairer instances.
type Factory struct {
	DiagnoserFactory *diagnoser.Factory
}

// NewRepairer creates the appropriate Repairer for the current platform.
func (f *Factory) NewRepairer() Repairer {
	if f.DiagnoserFactory == nil {
		f.DiagnoserFactory = &diagnoser.Factory{}
	}
	return &LinuxRepairer{
		diag: f.DiagnoserFactory.NewDiagnoser(),
	}
}
