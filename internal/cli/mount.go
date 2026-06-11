package cli

import (
	"fmt"
	"os"

	"github.com/incainsider/forensicUSB/internal/core/mounter"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newMountCmd creates the `mount` subcommand.
func newMountCmd() *cobra.Command {
	var partition int

	cmd := &cobra.Command{
		Use:   "mount <device>",
		Short: "Mount a USB device (read-only by default)",
		Long: `Mounts a USB device in safe read-only mode to prevent accidental
data modification during forensic analysis.

Mounts are created under /mnt/forensicUSB/ for isolation.`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB mount /dev/sdb
  forensicUSB mount /dev/sdb1
  forensicUSB mount /dev/sdb --partition 1`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMount(args[0], partition)
		},
	}

	cmd.Flags().IntVarP(&partition, "partition", "p", 0, "partition number to mount (default: auto-detect)")

	return cmd
}

// runMount executes the mount command.
func runMount(devicePath string, partitionNum int) error {
	// Root check
	if os.Geteuid() != 0 {
		return fmt.Errorf("mount requires root privileges. Run with: sudo forensicUSB mount %s", devicePath)
	}

	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	fmt.Printf("\n\033[36m=== Mounting: %s ===\033[0m\n", devicePath)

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

	// If specific partition requested
	if partitionNum > 0 {
		for _, p := range device.Partitions {
			if p.Number == partitionNum {
				if p.Mounted {
					fmt.Printf("  Partition %d is already mounted at %s\n", p.Number, p.MountPoint)
					return nil
				}

				mountPoint, err := devMounter.Mount(device, p, mounter.DefaultMountOptions())
				if err != nil {
					return fmt.Errorf("mount failed: %w", err)
				}
				fmt.Printf("  \033[32m✓ Mounted at: %s\033[0m\n", mountPoint)
				fmt.Println("  \033[33m⚠ Mounted READ-ONLY for data safety\033[0m")
				return nil
			}
		}
		return fmt.Errorf("partition %d not found on device %s", partitionNum, devicePath)
	}

	// Auto-mount: mount all unmounted partitions
	mounted := false
	for _, p := range device.Partitions {
		if !p.Mounted && p.Filesystem != "" {
			mountPoint, err := devMounter.Mount(device, p, mounter.DefaultMountOptions())
			if err != nil {
				fmt.Printf("  \033[33m⚠ Failed to mount partition %d: %v\033[0m\n", p.Number, err)
				continue
			}
			fmt.Printf("  \033[32m✓ Partition %d mounted at: %s\033[0m\n", p.Number, mountPoint)
			mounted = true
		} else if p.Mounted {
			fmt.Printf("  Partition %d already mounted at %s\n", p.Number, p.MountPoint)
			mounted = true
		}
	}

	if !mounted {
		fmt.Println("  \033[33mNo mountable partitions found.\033[0m")
		fmt.Println("  Try specifying a partition: forensicUSB mount <device> --partition 1")
	}

	fmt.Println("  \033[33m⚠ All mounts are READ-ONLY for data safety\033[0m")

	return nil
}
