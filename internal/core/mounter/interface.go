// Package mounter provides safe mounting and unmounting of USB devices.
// By default, all mounts are read-only to prevent accidental data modification.
package mounter

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// Mounter defines the interface for mounting and unmounting USB devices.
// All mount operations default to read-only for data safety.
type Mounter interface {
	// Mount mounts a device partition in read-only mode.
	// Returns the mount point path.
	Mount(device *models.Device, partition models.Partition, options *MountOptions) (string, error)

	// Unmount unmounts a device or partition.
	Unmount(device *models.Device, partition models.Partition) error

	// UnmountAll unmounts all mounted partitions of a device.
	UnmountAll(device *models.Device) error

	// IsMounted checks if a device or partition is currently mounted.
	IsMounted(devicePath string) (bool, string)

	// GetMountPoint returns the mount point for a device or partition.
	GetMountPoint(devicePath string) (string, error)

	// CreateMountPoint creates a temporary mount point directory.
	CreateMountPoint(device *models.Device, partition models.Partition) (string, error)

	// RemoveMountPoint removes a created mount point directory.
	RemoveMountPoint(mountPoint string) error
}

// MountOptions configures mount behavior.
type MountOptions struct {
	// ReadOnly forces read-only mount (default: true).
	ReadOnly bool
	// Filesystem type override (empty = auto-detect).
	Filesystem string
	// Additional mount options.
	ExtraOptions []string
}

// DefaultMountOptions returns safe default mount options.
func DefaultMountOptions() *MountOptions {
	return &MountOptions{
		ReadOnly:     true,
		Filesystem:   "",
		ExtraOptions: nil,
	}
}

// Factory creates platform-appropriate Mounter instances.
type Factory struct{}

// NewMounter creates the appropriate Mounter for the current platform.
func (f *Factory) NewMounter() Mounter {
	return &LinuxMounter{}
}
