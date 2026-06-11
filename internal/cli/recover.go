package cli

import (
	"fmt"
	"os"

	"github.com/incainsider/forensicUSB/internal/core/recoverer"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newRecoverCmd creates the `recover` subcommand.
func newRecoverCmd() *cobra.Command {
	var outputDir string
	var tool string

	cmd := &cobra.Command{
		Use:   "recover <device>",
		Short: "Recover data from a USB device",
		Long: `Recovers data from USB storage devices, including deleted files and
data from damaged partitions.

Recovery tools:
  auto       Automatically select best tool (default)
  testdisk   Use testdisk for partition recovery
  photorec   Use photorec for file carving
  ddrescue   Use ddrescue for raw device recovery

The tool automatically detects which recovery tools are installed on your system.`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB recover /dev/sdb
  forensicUSB recover /dev/sdb --output ./my_recovered_data
  forensicUSB recover /dev/sdb --tool photorec`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecover(args[0], outputDir, recoverer.RecoveryTool(tool))
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "./recovered_data", "output directory for recovered files")
	cmd.Flags().StringVar(&tool, "tool", "auto", "recovery tool: auto, testdisk, photorec, ddrescue")

	return cmd
}

// runRecover executes the recover command.
func runRecover(devicePath, outputDir string, tool recoverer.RecoveryTool) error {
	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	// Check root for raw device access
	if os.Geteuid() != 0 {
		fmt.Println("\033[33m⚠ Warning: Running without root privileges. Some operations may fail.\033[0m")
	}

	fmt.Printf("\n\033[36m=== Data Recovery: %s ===\033[0m\n", devicePath)

	// Get device info
	scannerFactory := scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device: %w", err)
	}

	// Create recovery output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("error creating output directory: %w", err)
	}

	// List available tools
	recovererFactory := recoverer.Factory{}
	devRecoverer := recovererFactory.NewRecoverer()

	availableTools := devRecoverer.GetAvailableTools()
	if len(availableTools) > 0 && !IsQuiet() {
		fmt.Println("\nAvailable recovery tools:")
		for _, t := range availableTools {
			fmt.Printf("  • %s (%s)\n", t.Name, t.Path)
		}
	}

	if len(availableTools) == 0 {
		fmt.Println("\n\033[33m⚠ No external recovery tools detected.\033[0m")
		fmt.Println("  Install testdisk/photorec for better recovery options:")
		fmt.Println("    sudo apt-get install testdisk        (Debian/Ubuntu)")
		fmt.Println("    sudo dnf install testdisk            (Fedora)")
		fmt.Println("  Falling back to dd-based recovery...")
	}

	// Confirm recovery
	if !quiet {
		if !utils.Confirm(fmt.Sprintf("Start recovery from %s to %s?", devicePath, outputDir)) {
			fmt.Println("Recovery cancelled.")
			return nil
		}
	}

	fmt.Printf("\nRecovering data from %s...\n", devicePath)
	fmt.Printf("Output directory: %s\n\n", outputDir)

	// Run recovery
	metrics, err := devRecoverer.RecoverFiles(device, outputDir, tool)
	if err != nil {
		return fmt.Errorf("recovery failed: %w", err)
	}

	// Print results
	fmt.Printf("\n\033[36m=== Recovery Summary ===\033[0m\n")
	fmt.Printf("  Output:     %s\n", metrics.OutputDirectory)
	fmt.Printf("  Tool used:  %s\n", metrics.ToolUsed)
	if metrics.TotalFilesRecovered >= 0 {
		fmt.Printf("  Files:      %d\n", metrics.TotalFilesRecovered)
	}
	if metrics.TotalSizeRecovered > 0 {
		fmt.Printf("  Size:       %s\n", utils.BytesToHuman(metrics.TotalSizeRecovered))
	}
	fmt.Println()

	return nil
}
