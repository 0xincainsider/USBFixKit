package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/incainsider/forensicUSB/internal/core/diagnoser"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/internal/models"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newDiagnoseCmd creates the `diagnose` subcommand.
func newDiagnoseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diagnose <device>",
		Short: "Run comprehensive diagnosis on a USB device",
		Long: `Performs a complete health diagnosis of the specified USB device including:
- Partition table analysis
- Filesystem corruption detection
- SMART health check (when available)
- Mount status
- Bad sector detection
- Filesystem inconsistencies

Generates a detailed report of findings with risk assessment.

Example: forensicUSB diagnose /dev/sdb`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB diagnose /dev/sdb
  forensicUSB diagnose /dev/sdb --json`,
		RunE: runDiagnose,
	}

	return cmd
}

// runDiagnose executes the diagnose command.
func runDiagnose(cmd *cobra.Command, args []string) error {
	devicePath := args[0]

	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	if !quiet {
		fmt.Printf("\n\033[36m=== Running Diagnosis: %s ===\033[0m\n", devicePath)
	}

	AppLogger.Infof("Starting diagnosis for %s", devicePath)

	// Get device information first
	scannerFactory := &scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device %s: %w", devicePath, err)
	}

	// Run diagnosis
	diagnoserFactory := &diagnoser.Factory{}
	devDiagnoser := diagnoserFactory.NewDiagnoser()

	diagnosis, err := devDiagnoser.Diagnose(device)
	if err != nil {
		return fmt.Errorf("diagnosis failed: %w", err)
	}

	// JSON output
	if jsonOutput {
		data, err := json.MarshalIndent(diagnosis, "", "  ")
		if err != nil {
			return fmt.Errorf("error formatting JSON output: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}

	// Text output
	printDiagnosisReport(device, diagnosis)

	return nil
}

// printDiagnosisReport formats and prints the diagnosis results.
func printDiagnosisReport(device *models.Device, diagnosis *models.Diagnosis) {
	printDeviceHeader(device)
	printHealthSummary(diagnosis)
	printIssues(diagnosis)
	printPartitionAnalysis(diagnosis)
	printFilesystemCheck(diagnosis)
	printSMARTInfo(diagnosis)
	printRecommendations(diagnosis)
	fmt.Println()
}

// printDeviceHeader prints the device information section.
func printDeviceHeader(device *models.Device) {
	fmt.Printf("\n\033[1mDevice: %s\033[0m\n", device.DevicePath)
	fmt.Printf("  Model: %s %s\n", device.Vendor, device.Model)
	fmt.Printf("  Size:  %s\n", utils.BytesToHuman(device.Size))
	fmt.Printf("  Status: %s\n", device.Status)
}

// printHealthSummary prints the overall health assessment.
func printHealthSummary(diagnosis *models.Diagnosis) {
	healthColor := "\033[32m" // green
	switch diagnosis.OverallHealth {
	case "warning":
		healthColor = "\033[33m" // yellow
	case "degraded":
		healthColor = "\033[31m" // red
	case "critical":
		healthColor = "\033[41m\033[37m" // white on red
	}

	fmt.Printf("\n  \033[1mHealth: %s%s\033[0m\n", healthColor, strings.ToUpper(diagnosis.OverallHealth))
	fmt.Printf("  Issues: %d warnings, %d errors\n", diagnosis.Warnings, diagnosis.Errors)
}

// printIssues prints all detected issues.
func printIssues(diagnosis *models.Diagnosis) {
	if len(diagnosis.Issues) == 0 {
		return
	}

	fmt.Printf("\n  \033[1mIssues Detected:\033[0m\n")
	for _, issue := range diagnosis.Issues {
		severityColor := "\033[32m" // info = green
		switch issue.Severity {
		case "warning":
			severityColor = "\033[33m" // yellow
		case "error":
			severityColor = "\033[31m" // red
		case "critical":
			severityColor = "\033[41m\033[37m" // white on red
		}

		fmt.Printf("  %s[%-8s]\033[0m %s\n", severityColor, issue.Severity, issue.Title)
		fmt.Printf("          %s\n", issue.Description)
	}
}

// printPartitionAnalysis prints partition table analysis.
func printPartitionAnalysis(diagnosis *models.Diagnosis) {
	if diagnosis.PartitionAnalysis == nil {
		return
	}

	pa := diagnosis.PartitionAnalysis
	fmt.Printf("\n  \033[1mPartition Analysis:\033[0m\n")
	fmt.Printf("    %-25s %s\n", "Table Type:", pa.TableType)
	fmt.Printf("    %-25s %v\n", "Table Valid:", pa.TableValid)
	fmt.Printf("    %-25s %d\n", "Partitions Found:", pa.PartitionsFound)
	if pa.BackupGPT {
		fmt.Printf("    %-25s Yes\n", "Backup GPT Available:")
	}
	if pa.Corrupted {
		fmt.Printf("    \033[31m%-25s Corrupted\033[0m\n", "Status:")
	}
	if pa.Note != "" {
		fmt.Printf("    %-25s %s\n", "Note:", pa.Note)
	}
}

// printFilesystemCheck prints filesystem check results.
func printFilesystemCheck(diagnosis *models.Diagnosis) {
	if diagnosis.FilesystemCheck == nil {
		return
	}

	fs := diagnosis.FilesystemCheck
	fmt.Printf("\n  \033[1mFilesystem Check:\033[0m\n")
	fmt.Printf("    %-25s %s\n", "Status:", fs.Status)
	fmt.Printf("    %-25s %d\n", "Errors:", fs.Errors)
	if fs.MountCount > 0 {
		fmt.Printf("    %-25s %d\n", "Mount Count:", fs.MountCount)
	}
	if fs.LastMount != "" {
		fmt.Printf("    %-25s %s\n", "Last Mount:", fs.LastMount)
	}
}

// printSMARTInfo prints SMART data if available.
func printSMARTInfo(diagnosis *models.Diagnosis) {
	if diagnosis.SMART == nil || !diagnosis.SMART.Available {
		return
	}

	smart := diagnosis.SMART
	fmt.Printf("\n  \033[1mSMART Information:\033[0m\n")
	fmt.Printf("    %-25s %s\n", "Health:", smart.OverallHealth)
	if smart.Temperature > 0 {
		fmt.Printf("    %-25s %d°C\n", "Temperature:", smart.Temperature)
	}
	if smart.PowerOnHours > 0 {
		fmt.Printf("    %-25s %dh\n", "Power-On Hours:", smart.PowerOnHours)
	}
	if smart.ReallocatedSectors > 0 {
		fmt.Printf("    \033[33m%-25s %d\033[0m\n", "Reallocated Sectors:", smart.ReallocatedSectors)
	}
	if smart.PendingSectors > 0 {
		fmt.Printf("    \033[33m%-25s %d\033[0m\n", "Pending Sectors:", smart.PendingSectors)
	}
}

// printRecommendations prints suggested next actions.
func printRecommendations(diagnosis *models.Diagnosis) {
	fmt.Printf("\n  \033[1mRecommendations:\033[0m\n")

	if diagnosis.OverallHealth == "healthy" {
		fmt.Printf("  ✓ Device appears to be in good health.\n")
		return
	}

	if diagnosis.HasCriticalIssues() {
		fmt.Printf("  \033[31m⚠ Critical issues detected. Immediate action recommended.\033[0m\n")
		fmt.Printf("  → Create a forensic image: forensicUSB image %s\n", diagnosis.DevicePath)
		fmt.Printf("  → Attempt data recovery: forensicUSB recover %s --output ./recovered\n", diagnosis.DevicePath)
	}

	if diagnosis.HasErrors() {
		fmt.Printf("  → Run filesystem repair: forensicUSB repair %s --strategy filesystem\n", diagnosis.DevicePath)
	}

	if diagnosis.HasWarnings() {
		fmt.Printf("  → Check device health: forensicUSB diagnose %s\n", diagnosis.DevicePath)
	}

	fmt.Printf("  → Generate full report: forensicUSB report %s\n", diagnosis.DevicePath)
}
