package cli

import (
	"fmt"
	"os"
	"runtime"

	"github.com/incainsider/forensicUSB/internal/core/diagnoser"
	"github.com/incainsider/forensicUSB/internal/core/reporter"
	"github.com/incainsider/forensicUSB/internal/core/scanner"
	"github.com/incainsider/forensicUSB/internal/models"
	"github.com/incainsider/forensicUSB/pkg/utils"
	"github.com/spf13/cobra"
)

// newReportCmd creates the `report` subcommand.
func newReportCmd() *cobra.Command {
	var outputDir string

	cmd := &cobra.Command{
		Use:   "report <device>",
		Short: "Generate a detailed forensic report in JSON format",
		Long: `Generates a comprehensive forensic report for a USB device in JSON format.
The report includes:
- Device status and health assessment
- Detected issues and risks
- Suggested recovery actions
- Operation metrics

The report is saved to a JSON file with a timestamp in the filename.`,
		Args: cobra.ExactArgs(1),
		Example: `  forensicUSB report /dev/sdb
  forensicUSB report /dev/sdb --output ./reports
  forensicUSB report /dev/sdb --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runReport(args[0], outputDir)
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "./reports", "output directory for the report file")

	return cmd
}

// runReport executes the report command.
func runReport(devicePath, outputDir string) error {
	if !utils.IsBlockDevice(devicePath) {
		return fmt.Errorf("%s is not a valid block device", devicePath)
	}

	fmt.Printf("\n\033[36m=== Generating Forensic Report: %s ===\033[0m\n", devicePath)

	// Get device info
	scannerFactory := scanner.Factory{}
	devScanner := scannerFactory.NewScanner()

	device, err := devScanner.ScanSpecific(devicePath)
	if err != nil {
		return fmt.Errorf("error reading device: %w", err)
	}

	// Run diagnosis
	diagnoserFactory := diagnoser.Factory{}
	devDiagnoser := diagnoserFactory.NewDiagnoser()

	diagnosis, err := devDiagnoser.Diagnose(device)
	if err != nil {
		return fmt.Errorf("diagnosis failed: %w", err)
	}

	// Get hostname
	hostname, _ := os.Hostname()

	// Create report generator
	reportGen := reporter.NewGenerator(
		GetToolVersion(),
		hostname,
		runtime.GOOS+" "+runtime.GOARCH,
	)

	// Extract risks from diagnosis
	risks := extractRisks(diagnosis)

	// Build report data
	reportData := &reporter.ReportData{
		Diagnosis:     diagnosis,
		Risks:         risks,
		OverallStatus: diagnosis.OverallHealth,
	}

	// Generate report
	report := reportGen.GenerateReport("diagnose", devicePath, reportData)

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("error creating output directory: %w", err)
	}

	// Write report file
	reportPath, err := reportGen.WriteReportFile(report, outputDir)
	if err != nil {
		return fmt.Errorf("error writing report: %w", err)
	}

	fmt.Printf("  \033[32m✓ Report generated: %s\033[0m\n", reportPath)
	fmt.Printf("  Status: %s\n", report.OverallStatus)

	if len(report.SuggestedActions) > 0 {
		fmt.Printf("\n  \033[1mSuggested Actions:\033[0m\n")
		for _, action := range report.SuggestedActions {
			fmt.Printf("  [P%d] %s\n", action.Priority, action.Action)
			fmt.Printf("       %s\n", action.Description)
			if action.Command != "" {
				fmt.Printf("       Command: %s\n", action.Command)
			}
		}
	}

	fmt.Println()

	return nil
}

// extractRisks compiles a list of risk descriptions from diagnosis issues.
func extractRisks(diagnosis *models.Diagnosis) []string {
	var risks []string
	if diagnosis == nil {
		return risks
	}

	for _, issue := range diagnosis.Issues {
		if issue.Severity == models.SeverityCritical || issue.Severity == models.SeverityError {
			risks = append(risks, fmt.Sprintf("[%s] %s: %s", issue.Severity, issue.Title, issue.Description))
		}
	}

	if len(risks) == 0 && diagnosis.OverallHealth != "healthy" {
		risks = append(risks, fmt.Sprintf("Device health: %s with %d warnings and %d errors",
			diagnosis.OverallHealth, diagnosis.Warnings, diagnosis.Errors))
	}

	return risks
}
