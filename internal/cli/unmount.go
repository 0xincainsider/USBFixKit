package cli

import (
	"fmt"
	"os"

	"github.com/incainsider/forensicUSB/internal/core/mounter"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newUnmountCmd creates the `unmount` subcommand.
func newUnmountCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unmount <device>",
		Short: "Safely unmount a USB device",
		Long: `Safely unmounts all mounted partitions of a USB device.

Ensures all data is flushed before disconnecting the device.`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB unmount /dev/sdb
  forensicUSB unmount /dev/sdb1`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUnmount(args[0])
		},
	}

	return cmd
}

// runUnmount executes the unmount command.
func runUnmount(devicePath string) error {
	// Root check
	if os.Geteuid() != 0 {
		return fmt.Errorf("unmount requires root privileges. Run with: sudo forensicUSB unmount %s", devicePath)
	}

	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	fmt.Printf("\n\033[36m=== Unmounting: %s ===\033[0m\n", devicePath)

	// Get device info
	scannerFactory := scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device: %w", err)
	}

	// Create mounter
	mounterFactory := mounter.Factory{}
	devMounter := mounterFactory.NewMounter()

	// Check if anything is mounted
	hasMounted := false
	for _, p := range device.Partitions {
		if p.Mounted {
			hasMounted = true
			break
		}
	}

	if !hasMounted {
		fmt.Println("  \033[33mNo mounted partitions found.\033[0m")
		return nil
	}

	// Unmount everything
	if err := devMounter.UnmountAll(device); err != nil {
		return fmt.Errorf("unmount failed: %w", err)
	}

	fmt.Println("  \033[32m✓ Device unmounted successfully\033[0m")
	fmt.Println("  It is now safe to disconnect the device.")

	return nil
}
