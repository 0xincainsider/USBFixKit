package scanner

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxScanner implements the Scanner interface for Linux systems.
// It uses lsblk, blkid, and /sys filesystem to enumerate USB devices.
type LinuxScanner struct{}

// lsblkDevice represents the JSON structure from lsblk -J output.
type lsblkDevice struct {
	Name       string         `json:"name"`
	Size       string         `json:"size"`
	Type       string         `json:"type"`
	MountPoint string         `json:"mountpoint"`
	FSType     string         `json:"fstype"`
	UUID       string         `json:"uuid"`
	Label      string         `json:"label"`
	Model      string         `json:"model"`
	Vendor     string         `json:"vendor"`
	Serial     string         `json:"serial"`
	Transport  string         `json:"tran"`
	RO         bool           `json:"ro"`
	RM         bool           `json:"rm"`
	Children   []lsblkDevice `json:"children,omitempty"`
}

// lsblkOutput represents the top-level JSON structure from lsblk -J.
type lsblkOutput struct {
	BlockDevices []lsblkDevice `json:"blockdevices"`
}

// Scan detects all connected USB storage devices on Linux.
func (s *LinuxScanner) Scan() ([]models.Device, error) {
	output, err := exec.Command("lsblk", "-J", "-o", "NAME,SIZE,TYPE,MOUNTPOINT,FSTYPE,UUID,LABEL,MODEL,VENDOR,SERIAL,TRAN,RO,RM").Output()
	if err != nil {
		return nil, fmt.Errorf("error running lsblk: %w", err)
	}

	return s.parseLSBLKJSON(output)
}

// ScanSpecific returns detailed information for a specific device.
func (s *LinuxScanner) ScanSpecific(devicePath string) (*models.Device, error) {
	deviceName := strings.TrimPrefix(devicePath, "/dev/")

	output, err := exec.Command("lsblk", "-J", "-o", "NAME,SIZE,TYPE,MOUNTPOINT,FSTYPE,UUID,LABEL,MODEL,VENDOR,SERIAL,TRAN,RO,RM", "/dev/"+deviceName).Output()
	if err != nil {
		return nil, fmt.Errorf("error running lsblk for %s: %w", devicePath, err)
	}

	devices, err := s.parseLSBLKJSON(output)
	if err != nil {
		return nil, err
	}

	for _, d := range devices {
		if d.Name == deviceName || d.DevicePath == devicePath {
			return &d, nil
		}
	}

	return nil, fmt.Errorf("device %s not found", devicePath)
}

// GetPartitions retrieves partition information for a device.
func (s *LinuxScanner) GetPartitions(devicePath string) ([]models.Partition, error) {
	deviceName := strings.TrimPrefix(devicePath, "/dev/")

	output, err := exec.Command("lsblk", "-J", "-o", "NAME,SIZE,TYPE,MOUNTPOINT,FSTYPE,UUID,LABEL", "/dev/"+deviceName).Output()
	if err != nil {
		return nil, fmt.Errorf("error getting partitions for %s: %w", devicePath, err)
	}

	devices, err := s.parseLSBLKJSON(output)
	if err != nil {
		return nil, err
	}

	for _, d := range devices {
		if d.Name == deviceName {
			return d.Partitions, nil
		}
	}

	return []models.Partition{}, nil
}

// parseLSBLKJSON parses lsblk JSON output using encoding/json.
func (s *LinuxScanner) parseLSBLKJSON(raw []byte) ([]models.Device, error) {
	var output lsblkOutput
	if err := json.Unmarshal(raw, &output); err != nil {
		return nil, fmt.Errorf("error parsing lsblk output: %w", err)
	}

	devices := make([]models.Device, 0, len(output.BlockDevices))
	for _, ld := range output.BlockDevices {
		if ld.Type != "disk" {
			continue
		}
		device := s.lsblkToDevice(ld)
		s.enrichDevice(&device)
		devices = append(devices, device)
	}

	return devices, nil
}

// lsblkToDevice converts a lsblkDevice JSON struct to a models.Device.
func (s *LinuxScanner) lsblkToDevice(ld lsblkDevice) models.Device {
	device := models.Device{
		DevicePath: "/dev/" + ld.Name,
		Name:       ld.Name,
		Vendor:     ld.Vendor,
		Model:      ld.Model,
		Serial:     ld.Serial,
		Transport:  ld.Transport,
		DetectedAt: time.Now(),
	}

	// Parse size
	if ld.Size != "" {
		if size, err := parseLSBLKSize(ld.Size); err == nil {
			device.Size = size
		}
	}

	// Parse filesystem (from partition if disk doesn't have one)
	if ld.FSType != "" {
		device.Filesystem = ld.FSType
	}
	device.UUID = ld.UUID
	device.Label = ld.Label
	device.MountPoint = ld.MountPoint

	// Parse boolean fields
	device.ReadOnly = ld.RO
	device.Removable = ld.RM

	// Determine status
	if device.MountPoint != "" {
		device.Status = models.StatusMounted
		if device.ReadOnly {
			device.Status = models.StatusReadOnly
		}
	} else {
		device.Status = models.StatusUnmounted
	}

	// Parse children as partitions
	if len(ld.Children) > 0 {
		device.Partitions = make([]models.Partition, 0, len(ld.Children))
		for _, child := range ld.Children {
			if child.Type != "part" && child.Type != "partition" {
				continue
			}
			partNum := 0
			if idx := strings.LastIndexAny(child.Name, "0123456789"); idx >= 0 {
				if num, err := strconv.Atoi(child.Name[idx:]); err == nil {
					partNum = num
				}
			}

			part := models.Partition{
				Number:     partNum,
				Filesystem: child.FSType,
				UUID:       child.UUID,
				Label:      child.Label,
				MountPoint: child.MountPoint,
				Mounted:    child.MountPoint != "",
			}

			if child.Size != "" {
				if size, err := parseLSBLKSize(child.Size); err == nil {
					part.Size = size
				}
			}

			device.Partitions = append(device.Partitions, part)
		}
	}

	return device
}

// enrichDevice adds additional information from blkid.
func (s *LinuxScanner) enrichDevice(device *models.Device) {
	output, err := exec.Command("blkid", device.DevicePath).Output()
	if err != nil {
		return
	}

	line := strings.TrimSpace(string(output))
	if line == "" {
		return
	}

	parts := strings.Split(line, ":")
	if len(parts) < 2 {
		return
	}

	infoStr := parts[1]
	re := regexp.MustCompile(`(\w+)="([^"]*)"`)
	matches := re.FindAllStringSubmatch(infoStr, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			switch match[1] {
			case "UUID":
				if device.UUID == "" {
					device.UUID = match[2]
				}
			case "TYPE":
				if device.Filesystem == "" {
					device.Filesystem = match[2]
				}
			case "LABEL":
				if device.Label == "" {
					device.Label = match[2]
				}
			}
		}
	}
}

// parseLSBLKSize parses lsblk size strings (e.g., "238.5G", "512B") to bytes.
func parseLSBLKSize(sizeStr string) (uint64, error) {
	sizeStr = strings.TrimSpace(sizeStr)
	if sizeStr == "" {
		return 0, fmt.Errorf("empty size")
	}

	re := regexp.MustCompile(`^([0-9.]+)\s*([KMGTP]?B?)?$`)
	matches := re.FindStringSubmatch(sizeStr)

	if len(matches) < 3 {
		return 0, fmt.Errorf("cannot parse size: %s", sizeStr)
	}

	value, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, err
	}

	var multiplier float64
	switch matches[2] {
	case "B", "":
		multiplier = 1
	case "KB", "K":
		multiplier = 1024
	case "MB", "M":
		multiplier = 1024 * 1024
	case "GB", "G":
		multiplier = 1024 * 1024 * 1024
	case "TB", "T":
		multiplier = 1024 * 1024 * 1024 * 1024
	case "PB", "P":
		multiplier = 1024 * 1024 * 1024 * 1024 * 1024
	default:
		multiplier = 1
	}

	return uint64(value * multiplier), nil
}
