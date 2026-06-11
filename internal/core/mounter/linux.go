package mounter

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxMounter implements the Mounter interface for Linux.
type LinuxMounter struct{}

const defaultMountBase = "/mnt/forensicUSB"

// Mount mounts a device partition in read-only mode.
func (m *LinuxMounter) Mount(device *models.Device, partition models.Partition, options *MountOptions) (string, error) {
	if options == nil {
		options = DefaultMountOptions()
	}

	// Build partition path
	var source string
	if partition.Number > 0 {
		source = fmt.Sprintf("%s%d", device.DevicePath, partition.Number)
	} else {
		source = device.DevicePath
	}

	// Check if already mounted
	if mounted, mountPoint := m.IsMounted(source); mounted {
		return mountPoint, nil
	}

	// Create mount point
	mountPoint, err := m.CreateMountPoint(device, partition)
	if err != nil {
		return "", fmt.Errorf("error creating mount point: %w", err)
	}

	// Build mount command
	args := []string{}

	if options.ReadOnly {
		args = append(args, "-o", "ro")
	}

	if options.Filesystem != "" {
		args = append(args, "-t", options.Filesystem)
	}

	args = append(args, source, mountPoint)

	// Execute mount
	cmd := exec.Command("mount", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		// Clean up mount point on failure
		m.RemoveMountPoint(mountPoint)
		return "", fmt.Errorf("error mounting %s: %s: %w", source, strings.TrimSpace(string(output)), err)
	}

	return mountPoint, nil
}

// Unmount unmounts a device or partition.
func (m *LinuxMounter) Unmount(device *models.Device, partition models.Partition) error {
	var source string
	if partition.Number > 0 {
		source = fmt.Sprintf("%s%d", device.DevicePath, partition.Number)
	} else {
		source = device.DevicePath
	}

	// Find mount point first
	mountPoint, err := m.GetMountPoint(source)
	if err != nil {
		return fmt.Errorf("device %s is not mounted: %w", source, err)
	}

	cmd := exec.Command("umount", source)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("error unmounting %s: %s: %w", source, strings.TrimSpace(string(output)), err)
	}

	// Clean up mount point
	m.RemoveMountPoint(mountPoint)

	return nil
}

// UnmountAll unmounts all mounted partitions of a device.
func (m *LinuxMounter) UnmountAll(device *models.Device) error {
	var lastErr error

	for _, part := range device.Partitions {
		if part.Mounted {
			if err := m.Unmount(device, part); err != nil {
				lastErr = err
			}
		}
	}

	// Also try to unmount the device itself
	if mounted, _ := m.IsMounted(device.DevicePath); mounted {
		cmd := exec.Command("umount", device.DevicePath)
		if output, err := cmd.CombinedOutput(); err != nil {
			lastErr = fmt.Errorf("error unmounting device: %s: %w", strings.TrimSpace(string(output)), err)
		}
	}

	return lastErr
}

// IsMounted checks if a device or partition is currently mounted.
func (m *LinuxMounter) IsMounted(devicePath string) (bool, string) {
	output, err := exec.Command("findmnt", "-n", "-o", "TARGET", "--source", devicePath).Output()
	if err != nil {
		return false, ""
	}
	mountPoint := strings.TrimSpace(string(output))
	if mountPoint == "" {
		return false, ""
	}
	return true, mountPoint
}

// GetMountPoint returns the mount point for a device or partition.
func (m *LinuxMounter) GetMountPoint(devicePath string) (string, error) {
	mounted, mountPoint := m.IsMounted(devicePath)
	if !mounted {
		return "", fmt.Errorf("device %s is not mounted", devicePath)
	}
	return mountPoint, nil
}

// CreateMountPoint creates a temporary mount point directory.
func (m *LinuxMounter) CreateMountPoint(device *models.Device, partition models.Partition) (string, error) {
	deviceName := strings.TrimPrefix(device.DevicePath, "/dev/")
	var mountPoint string
	if partition.Number > 0 {
		mountPoint = fmt.Sprintf("%s/%s%d", defaultMountBase, deviceName, partition.Number)
	} else {
		mountPoint = fmt.Sprintf("%s/%s", defaultMountBase, deviceName)
	}

	if err := os.MkdirAll(mountPoint, 0755); err != nil {
		return "", fmt.Errorf("error creating mount point %s: %w", mountPoint, err)
	}

	return mountPoint, nil
}

// RemoveMountPoint removes a created mount point directory.
func (m *LinuxMounter) RemoveMountPoint(mountPoint string) error {
	// Only remove directories under our base mount path
	if !strings.HasPrefix(mountPoint, defaultMountBase) {
		return nil // Safety: don't remove arbitrary paths
	}
	return os.RemoveAll(mountPoint)
}
