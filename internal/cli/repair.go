package cli

import (
	"fmt"

	"github.com/incainsider/forensicUSB/internal/core/diagnoser"
	"github.com/incainsider/forensicUSB/internal/core/repairer"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/internal/models"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newRepairCmd creates the `repair` subcommand.
func newRepairCmd() *cobra.Command {
	var strategy string

	cmd := &cobra.Command{
		Use:   "repair <device>",
		Short: "Attempt safe, non-destructive repair of a USB device",
		Long: `Safe repair mode for USB devices. All potentially destructive actions
require explicit confirmation.

Repair strategies:
  auto       Automatically select best strategy based on diagnosis (default)
  filesystem Run fsck on each partition
  partition  Attempt partition table repair
  metadata   Attempt filesystem metadata reconstruction

Always creates a backup of critical device metadata before any repair action.`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB repair /dev/sdb
  forensicUSB repair /dev/sdb --strategy filesystem
  forensicUSB repair /dev/sdb --strategy partition`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRepair(args[0], repairer.RepairStrategy(strategy))
		},
	}

	cmd.Flags().StringVar(&strategy, "strategy", "auto", "repair strategy: auto, filesystem, partition, metadata")

	return cmd
}

// runRepair executes the repair command.
func runRepair(devicePath string, strategy repairer.RepairStrategy) error {
	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	fmt.Printf("\n\033[36m=== Safe Repair Mode: %s ===\033[0m\n", devicePath)
	fmt.Println("\033[33m⚠ All destructive operations will require explicit confirmation.\033[0m")
	fmt.Println()

	// Get device info
	scannerFactory := scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device: %w", err)
	}

	// Create repairer
	repairerFactory := repairer.Factory{}
	devRepairer := repairerFactory.NewRepairer()

	// Run diagnosis if strategy is auto or if we want better results
	var diagnosis *models.Diagnosis
	if strategy == repairer.StrategyAuto {
		diagnoserFactory := diagnoser.Factory{}
		devDiagnoser := diagnoserFactory.NewDiagnoser()
		diagnosis, _ = devDiagnoser.Diagnose(device)
	}

	// Create backup confirmation function
	confirmFn := func(action, description string) (bool, error) {
		return utils.Confirm(fmt.Sprintf("%s — %s", action, description)), nil
	}

	// Run repair
	results, err := devRepairer.Repair(device, diagnosis, strategy, confirmFn)
	if err != nil {
		return fmt.Errorf("repair failed: %w", err)
	}

	// Print results
	fmt.Printf("\n\033[36m=== Repair Results ===\033[0m\n")
	for _, result := range results {
		statusColor := "\033[32m" // green
		if result.Status == "failed" {
			statusColor = "\033[31m" // red
		} else if result.Status == "skipped" {
			statusColor = "\033[33m" // yellow
		} else if result.Status == "warning" {
			statusColor = "\033[33m" // yellow
		}

		fmt.Printf("  %s[%-8s]\033[0m %s\n", statusColor, result.Status, result.Action)
		fmt.Printf("          %s\n", result.Description)
		if result.Details != "" {
			fmt.Printf("          %s\n", result.Details)
		}
		if result.Duration != "" {
			fmt.Printf("          Duration: %s\n", result.Duration)
		}
		fmt.Println()
	}

	return nil
}
