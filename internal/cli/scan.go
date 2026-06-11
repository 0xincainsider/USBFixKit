package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newScanCmd creates the `scan` subcommand.
func newScanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Detect connected USB storage devices",
		Long: `Scans the system for connected USB storage devices and displays:
- Manufacturer and model
- Device capacity
- Filesystem type
- Mount status
- UUID
- Partition information

If --json is used, outputs structured JSON data.`,
		Example: `  forensicUSB scan
  forensicUSB scan --json
  forensicUSB scan --quiet`,
		RunE: runScan,
	}

	return cmd
}

// runScan executes the scan command.
func runScan(cmd *cobra.Command, args []string) error {
	AppLogger.Info("Scanning for USB storage devices...")

	scannerFactory := &scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	devices, err := devScanner.Scan()
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	// Filter to only USB removable devices
	var usbDevices []deviceInfo
	for _, d := range devices {
		if d.Removable || d.Transport == "usb" {
			summary := d.ToSummary()
			summary.Size = d.Size // Keep raw bytes for formatting
			usbDevices = append(usbDevices, deviceInfo{
				DevicePath: summary.DevicePath,
				Name:       summary.Name,
				Vendor:     summary.Vendor,
				Model:      summary.Model,
				Size:       utils.BytesToHuman(summary.Size),
				Filesystem: summary.Filesystem,
				UUID:       summary.UUID,
				Status:     string(summary.Status),
				Partitions: summary.Partitions,
			})
		}
	}

	// JSON output
	if jsonOutput {
		data, err := json.MarshalIndent(usbDevices, "", "  ")
		if err != nil {
			return fmt.Errorf("error formatting JSON output: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	if len(usbDevices) == 0 {
		fmt.Println("\033[33mNo USB storage devices detected.\033[0m")
		fmt.Println("Make sure a USB device is connected.")
		return nil
	}

	fmt.Printf("\n\033[36m=== USB Storage Devices Detected: %d ===\033[0m\n\n", len(usbDevices))

	for i, dev := range usbDevices {
		printDeviceInfo(i+1, dev)
	}

	return nil
}

// deviceInfo is a display-friendly representation of a USB device.
type deviceInfo struct {
	DevicePath string `json:"device_path"`
	Name       string `json:"name"`
	Vendor     string `json:"vendor"`
	Model      string `json:"model"`
	Size       string `json:"size"`
	Filesystem string `json:"filesystem"`
	UUID       string `json:"uuid"`
	Status     string `json:"status"`
	Partitions int    `json:"partitions"`
}

// printDeviceInfo prints a formatted device information block.
func printDeviceInfo(index int, dev deviceInfo) {
	vendor := dev.Vendor
	if vendor == "" {
		vendor = "Unknown"
	}
	model := dev.Model
	if model == "" {
		model = "Unknown"
	}
	fs := dev.Filesystem
	if fs == "" {
		fs = "N/A"
	}
	uuid := dev.UUID
	if uuid == "" {
		uuid = "N/A"
	}

	fmt.Printf("\033[1mDevice #%d: %s\033[0m\n", index, dev.DevicePath)
	fmt.Printf("  %-15s %s\n", "Name:", dev.Name)
	fmt.Printf("  %-15s %s\n", "Manufacturer:", vendor)
	fmt.Printf("  %-15s %s\n", "Model:", model)
	fmt.Printf("  %-15s %s\n", "Capacity:", dev.Size)
	fmt.Printf("  %-15s %s\n", "Filesystem:", fs)
	fmt.Printf("  %-15s %s\n", "UUID:", uuid)
	fmt.Printf("  %-15s %s\n", "Status:", dev.Status)
	fmt.Printf("  %-15s %d\n", "Partitions:", dev.Partitions)
	fmt.Println()
}

// ensure unused imports are used
var _ = os.DevNull
