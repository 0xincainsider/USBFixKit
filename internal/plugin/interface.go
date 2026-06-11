// Package plugin defines the plugin system for ForensicUSB.
// Plugins extend the tool's capabilities by implementing the Plugin interface.
// Each plugin can register itself to handle specific commands or extend existing functionality.
package plugin

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// PluginType defines the category of plugin functionality.
type PluginType string

const (
	// TypeAnalyzer plugins provide additional analysis capabilities.
	TypeAnalyzer PluginType = "analyzer"
	// TypeRecovery plugins provide additional recovery methods.
	TypeRecovery PluginType = "recovery"
	// TypeOutput plugins provide custom output formats.
	TypeOutput PluginType = "output"
	// TypeTool plugins integrate external tools.
	TypeTool PluginType = "tool"
	// TypeHook plugins hook into existing command execution.
	TypeHook PluginType = "hook"
)

// Plugin is the interface that all plugins must implement.
type Plugin interface {
	// Name returns the unique name of the plugin.
	Name() string
	// Version returns the plugin version.
	Version() string
	// Type returns the plugin type.
	Type() PluginType
	// Description returns a brief description of the plugin.
	Description() string
	// Initialize sets up the plugin with the given context.
	Initialize(ctx *Context) error
	// Shutdown cleans up plugin resources.
	Shutdown() error
}

// Context provides plugins with access to ForensicUSB's core functionality.
type Context struct {
	// ConfigDir is the path to the configuration directory.
	ConfigDir string
	// PluginDir is the path to the plugin data directory.
	PluginDir string
	// DataDir is the path to the plugin data storage.
	DataDir string
	// Debug enables debug mode for plugins.
	Debug bool
}

// ScannerPlugin extends the scan command with additional detection capabilities.
type ScannerPlugin interface {
	Plugin
	// ScanDevices performs additional device scanning.
	ScanDevices() ([]models.Device, error)
}

// AnalyzerPlugin extends the diagnose command with additional analysis.
type AnalyzerPlugin interface {
	Plugin
	// Analyze performs additional analysis on a device.
	Analyze(device *models.Device) (*models.Diagnosis, error)
}

// RecoveryPlugin provides additional file recovery methods.
type RecoveryPlugin interface {
	Plugin
	// Recover performs file recovery on a device.
	Recover(device *models.Device, outputDir string) (*models.RecoveryMetrics, error)
}

// HookPlugin allows plugins to hook into command lifecycle events.
type HookPlugin interface {
	Plugin
	// BeforeCommand is called before a command executes.
	BeforeCommand(command string, args []string) error
	// AfterCommand is called after a command executes.
	AfterCommand(command string, args []string, result error) error
}
