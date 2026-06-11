// Package scanner provides USB device detection capabilities.
// The interface abstracts platform-specific implementations,
// allowing for future Windows and macOS support.
package scanner

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// Scanner defines the interface for detecting USB storage devices.
// Platform-specific implementations (linux.go, windows.go, darwin.go)
// should implement this interface.
type Scanner interface {
	// Scan detects all connected USB storage devices.
	// Returns a list of devices with their current status.
	Scan() ([]models.Device, error)

	// ScanSpecific returns detailed information for a specific device.
	// devicePath should be the full device path (e.g., /dev/sdb).
	ScanSpecific(devicePath string) (*models.Device, error)

	// GetPartitions retrieves partition information for a device.
	GetPartitions(devicePath string) ([]models.Partition, error)
}

// Factory creates platform-appropriate Scanner instances.
type Factory struct{}

// NewScanner creates the appropriate Scanner for the current platform.
func (f *Factory) NewScanner() Scanner {
	return &LinuxScanner{}
}
