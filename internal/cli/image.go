package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/incainsider/forensicUSB/internal/core/imager"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newImageCmd creates the `image` subcommand.
func newImageCmd() *cobra.Command {
	var outputFile string
	var compression string
	var verify bool

	cmd := &cobra.Command{
		Use:   "image <device>",
		Short: "Create a forensic disk image (RAW format)",
		Long: `Creates a bit-for-bit forensic image of a USB device.

The image is created in RAW format (.img) with optional compression (gzip/xz).
Uses ddrescue when available for better error handling on damaged devices.

Features:
- RAW format image creation
- Optional gzip or xz compression
- SHA-256 checksum verification
- ddrescue integration for error recovery`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB image /dev/sdb
  forensicUSB image /dev/sdb --output ./evidence/usb_image.img
  forensicUSB image /dev/sdb --compress gzip
  forensicUSB image /dev/sdb --verify`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runImage(args[0], outputFile, imager.CompressionType(compression), verify)
		},
	}

	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "output image file path")
	cmd.Flags().StringVar(&compression, "compress", "none", "compression: none, gzip, xz")
	cmd.Flags().BoolVar(&verify, "verify", false, "verify image after creation")

	return cmd
}

// runImage executes the image command.
func runImage(devicePath, outputFile string, compression imager.CompressionType, verify bool) error {
	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	// Check root access for raw device reading
	if os.Geteuid() != 0 {
		fmt.Println("\033[33m⚠ Warning: Running without root privileges. Image creation may fail.\033[0m")
	}

	fmt.Printf("\n\033[36m=== Forensic Imaging: %s ===\033[0m\n", devicePath)

	// Get device info
	scannerFactory := scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device info: %w", err)
	}

	fmt.Printf("  Device:    %s\n", devicePath)
	fmt.Printf("  Size:      %s\n", utils.BytesToHuman(device.Size))
	fmt.Printf("  Model:     %s %s\n", device.Vendor, device.Model)
	fmt.Printf("  Compress:  %s\n", string(compression))
	if verify {
		fmt.Printf("  Verify:    Yes\n")
	}
	fmt.Println()

	// Warn about large images
	if device.Size > 32*1024*1024*1024 {
		fmt.Println("\033[33m⚠ Device is larger than 32GB. This operation may take a long time.\033[0m")
		if !quiet && !utils.Confirm("Continue with image creation?") {
			fmt.Println("Image creation cancelled.")
			return nil
		}
	}

	// Generate default output path if not provided
	if outputFile == "" {
		deviceName := filepath.Base(devicePath)
		timestamp := time.Now().Format("20060102-150405")
		outputFile = fmt.Sprintf("%s_%s.img", deviceName, timestamp)
	}

	// Create imager
	imagerFactory := imager.Factory{}
	devImager := imagerFactory.NewImager()

	// Check for ddrescue
	if devImager.IsDDRrescueAvailable() {
		fmt.Println("  \033[32m✓ ddrescue detected — will use for error recovery\033[0m")
	} else {
		fmt.Println("  \033[33m⚠ ddrescue not found — consider installing for better error handling\033[0m")
	}

	fmt.Println()
	fmt.Println("Starting image creation... This may take a while.")

	// Create the image
	metrics, err := devImager.CreateImage(device, outputFile, compression, verify)
	if err != nil {
		return fmt.Errorf("image creation failed: %w", err)
	}

	// Print results
	fmt.Printf("\n\033[36m=== Image Creation Complete ===\033[0m\n")
	fmt.Printf("  Output:     %s\n", metrics.OutputFile)
	fmt.Printf("  Image size: %s\n", utils.BytesToHuman(metrics.ImageSize))
	fmt.Printf("  Device:     %s\n", metrics.SourceDevice)
	fmt.Printf("  Duration:   %s\n", metrics.Duration)

	if metrics.ReadErrors > 0 {
		fmt.Printf("  \033[33mRead errors: %d\033[0m\n", metrics.ReadErrors)
	}

	if metrics.Checksum != "" {
		fmt.Printf("  Checksum:   %s (%s)\n", metrics.ChecksumAlgo, metrics.Checksum)
	}

	fmt.Println()

	return nil
}
