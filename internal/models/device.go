// Package models defines the domain entities used throughout ForensicUSB.
// These are pure Go structs with no external dependencies, forming the
// innermost layer of the Clean Architecture.
package models

import "time"

// DeviceStatus represents the operational state of a USB device.
type DeviceStatus string

const (
	StatusUnknown   DeviceStatus = "unknown"
	StatusMounted   DeviceStatus = "mounted"
	StatusUnmounted DeviceStatus = "unmounted"
	StatusReadOnly  DeviceStatus = "read-only"
	StatusCorrupted DeviceStatus = "corrupted"
	StatusDamaged   DeviceStatus = "damaged"
	StatusInUse     DeviceStatus = "in-use"
	StatusRemoved   DeviceStatus = "removed"
)

// Partition represents a single partition on a storage device.
type Partition struct {
	Number     int    `json:"number" yaml:"number"`
	StartSector uint64 `json:"start_sector" yaml:"start_sector"`
	EndSector   uint64 `json:"end_sector" yaml:"end_sector"`
	Size       uint64 `json:"size" yaml:"size"` // in bytes
	Type       string `json:"type" yaml:"type"`
	Filesystem string `json:"filesystem" yaml:"filesystem"`
	UUID       string `json:"uuid" yaml:"uuid"`
	Label      string `json:"label" yaml:"label"`
	MountPoint string `json:"mount_point" yaml:"mount_point"`
	Mounted    bool   `json:"mounted" yaml:"mounted"`
	Bootable   bool   `json:"bootable" yaml:"bootable"`
}

// Device represents a physical USB storage device detected by the system.
type Device struct {
	DevicePath   string      `json:"device_path" yaml:"device_path"`       // e.g., /dev/sdb
	Name         string      `json:"name" yaml:"name"`                     // e.g., sdb
	Vendor       string      `json:"vendor" yaml:"vendor"`                 // Manufacturer
	Model        string      `json:"model" yaml:"model"`                   // Device model
	Serial       string      `json:"serial" yaml:"serial"`                 // Serial number
	Size         uint64      `json:"size" yaml:"size"`                     // in bytes
	BlockSize    uint64      `json:"block_size" yaml:"block_size"`         // Logical block size
	Filesystem   string      `json:"filesystem" yaml:"filesystem"`         // Overall FS type
	UUID         string      `json:"uuid" yaml:"uuid"`                     // Device UUID
	Label        string      `json:"label" yaml:"label"`                   // Volume label
	MountPoint   string      `json:"mount_point" yaml:"mount_point"`       // Current mount point
	Status       DeviceStatus `json:"status" yaml:"status"`                 // Current status
	Partitions   []Partition `json:"partitions" yaml:"partitions"`         // Partition table
	Removable    bool        `json:"removable" yaml:"removable"`            // Is removable media
	ReadOnly     bool        `json:"read_only" yaml:"read_only"`            // Is read-only
	DetectedAt   time.Time   `json:"detected_at" yaml:"detected_at"`        // When it was detected
	Transport    string      `json:"transport" yaml:"transport"`            // usb, sata, etc.
	Revision     string      `json:"revision" yaml:"revision"`              // Firmware revision
}

// DeviceSummary is a lightweight representation used for listing devices.
type DeviceSummary struct {
	DevicePath string        `json:"device_path" yaml:"device_path"`
	Name       string        `json:"name" yaml:"name"`
	Vendor     string        `json:"vendor" yaml:"vendor"`
	Model      string        `json:"model" yaml:"model"`
	Size       uint64        `json:"size" yaml:"size"` // human-readable in output
	Filesystem string        `json:"filesystem" yaml:"filesystem"`
	UUID       string        `json:"uuid" yaml:"uuid"`
	Status     DeviceStatus  `json:"status" yaml:"status"`
	Partitions int           `json:"partitions" yaml:"partitions"`
}

// ToSummary converts a full Device to a lightweight summary.
func (d *Device) ToSummary() DeviceSummary {
	return DeviceSummary{
		DevicePath: d.DevicePath,
		Name:       d.Name,
		Vendor:     d.Vendor,
		Model:      d.Model,
		Size:       d.Size,
		Filesystem: d.Filesystem,
		UUID:       d.UUID,
		Status:     d.Status,
		Partitions: len(d.Partitions),
	}
}

// HumanSize returns the device size in a human-readable format.
func (d *Device) HumanSize() string {
	if d.Size == 0 {
		return "unknown"
	}
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	size := float64(d.Size)
	unitIdx := 0
	for size >= 1024 && unitIdx < len(units)-1 {
		size /= 1024
		unitIdx++
	}
	if unitIdx == 0 {
		return formatSize(size, 0) + units[unitIdx]
	}
	return formatSize(size, 2) + units[unitIdx]
}

func formatSize(value float64, decimals int) string {
	if decimals == 0 {
		return intToString(int(value))
	}
	factor := 1
	for i := 0; i < decimals; i++ {
		factor *= 10
	}
	ival := int(value * float64(factor))
	intPart := ival / factor
	fracPart := ival % factor
	result := intToString(intPart) + "."
	fracStr := intToString(fracPart)
	for len(fracStr) < decimals {
		fracStr = "0" + fracStr
	}
	return result + fracStr
}

func intToString(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
