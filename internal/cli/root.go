// Package cli implements the command-line interface for ForensicUSB using Cobra.
// It translates CLI commands into use case calls with appropriate output formatting.
package cli

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/incainsider/forensicUSB/internal/config"
	"github.com/incainsider/forensicUSB/pkg/logger"
	"github.com/spf13/cobra"
)

const (
	// AppName is the application name.
	AppName = "ForensicUSB"
	// Version is the current version of the tool.
	Version = "1.0.0-MVP"
)

var (
	// Global flags
	cfgFile    string
	logLevel   string
	jsonOutput bool
	quiet      bool
	noColor    bool

	// App-wide dependencies
	AppConfig *config.Config
	AppLogger *logger.Logger
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "forensicUSB",
	Short: "ForensicUSB - Forensic analysis and data recovery tool for USB devices",
	Long: `ForensicUSB is a professional-grade CLI tool for diagnosing, repairing,
and recovering data from USB storage devices that have failed due to
power loss, unsafe ejection, filesystem corruption, or other logical failures.

Designed for system administrators and forensic specialists.

Documentation: https://github.com/incainsider/forensicUSB
`,
	Version:       Version,
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initializeApp()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// Format error message
		errMsg := err.Error()
		if AppLogger != nil {
			AppLogger.Error(errMsg)
		}
		fmt.Fprintf(os.Stderr, "\033[31mError:\033[0m %s\n", errMsg)
		os.Exit(1)
	}
}

// init initializes the CLI flags and commands.
func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ./forensicUSB.yaml or /etc/forensicUSB/forensicUSB.yaml)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level: debug, info, warn, error, silent")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "output in JSON format")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable color output")

	// Add subcommands
	rootCmd.AddCommand(newScanCmd())
	rootCmd.AddCommand(newDiagnoseCmd())
	rootCmd.AddCommand(newRepairCmd())
	rootCmd.AddCommand(newRecoverCmd())
	rootCmd.AddCommand(newImageCmd())
	rootCmd.AddCommand(newMountCmd())
	rootCmd.AddCommand(newUnmountCmd())
	rootCmd.AddCommand(newReportCmd())
}

// initializeApp sets up configuration and logging for the application.
func initializeApp() error {
	// Load configuration
	var err error
	var configPath string
	if cfgFile != "" {
		AppConfig, err = config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("error loading config from %s: %w", cfgFile, err)
		}
		configPath = cfgFile
	} else {
		AppConfig, configPath, err = config.LoadConfigFromDefaultPaths()
		if err != nil {
			return fmt.Errorf("error loading config: %w", err)
		}
	}

	// Override config with CLI flags
	if logLevel != "info" {
		AppConfig.Logging.Level = logLevel
	}
	if jsonOutput {
		AppConfig.General.OutputFormat = "json"
	}
	if noColor {
		AppConfig.General.Color = false
	}

	// Set up logger
	level, err := logger.ParseLevel(AppConfig.Logging.Level)
	if err != nil {
		level = logger.InfoLevel
	}

	logOpts := []logger.Option{
		logger.WithLevel(level),
		logger.WithModule("forensicUSB"),
		logger.WithJSON(AppConfig.General.OutputFormat == "json"),
	}

	if AppConfig.Logging.File != "" {
		logOpts = append(logOpts, logger.WithFileOutput(AppConfig.Logging.File))
	}

	AppLogger = logger.New(logOpts...)

	if configPath != "" {
		AppLogger.Debugf("Loaded configuration from %s", configPath)
	}

	return nil
}

// GetToolVersion returns the application version string.
func GetToolVersion() string {
	return fmt.Sprintf("%s v%s (%s/%s)", AppName, Version, runtime.GOOS, runtime.GOARCH)
}

// OutputFlagSet returns true if JSON output is requested.
func OutputFlagSet() bool {
	return jsonOutput
}

// IsQuiet returns true if quiet mode is enabled.
func IsQuiet() bool {
	return quiet
}

// formatOutput formats output based on JSON flag.
// If json flag is set, marshals the data to JSON.
// Otherwise, returns the text as-is.
func formatOutput(data any, text string) string {
	if jsonOutput {
		// Use reporter for JSON serialization
		return ""
	}
	return text
}

// requireRoot checks if the application is running as root.
// Some operations (mount, repair) require root privileges.
func requireRoot(cmd string) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("command '%s' requires root privileges. Run with: sudo forensicUSB %s", cmd, cmd)
	}
	return nil
}

// formatTable formats a list of records as a aligned table for terminal output.
func formatTable(header []string, rows [][]string) string {
	if len(rows) == 0 {
		return "No data available."
	}

	// Calculate column widths
	colWidths := make([]int, len(header))
	for i, h := range header {
		colWidths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(colWidths) && len(cell) > colWidths[i] {
				// Limit column width to prevent overflow
				if len(cell) > 60 {
					colWidths[i] = 60
				} else {
					colWidths[i] = len(cell)
				}
			}
		}
	}

	// Build separator
	sep := "+"
	for _, w := range colWidths {
		sep += strings.Repeat("-", w+2) + "+"
	}

	// Build table
	var sb strings.Builder

	// Header separator
	sb.WriteString(sep + "\n")

	// Header row
	sb.WriteString("|")
	for i, h := range header {
		sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], h))
	}
	sb.WriteString("\n")

	// Header-data separator
	sb.WriteString(sep + "\n")

	// Data rows
	for _, row := range rows {
		sb.WriteString("|")
		for i, cell := range row {
			if i < len(colWidths) {
				if len(cell) > colWidths[i] {
					cell = cell[:colWidths[i]-3] + "..."
				}
				sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], cell))
			}
		}
		sb.WriteString("\n")
	}

	// Footer separator
	sb.WriteString(sep)

	return sb.String()
}
