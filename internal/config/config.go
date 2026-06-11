// Package config provides configuration management for ForensicUSB.
// It loads settings from YAML files with sensible defaults for all options.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

// Config represents the complete configuration for ForensicUSB.
type Config struct {
	// General settings
	General GeneralConfig `yaml:"general"`

	// Logging settings
	Logging LoggingConfig `yaml:"logging"`

	// Plugin settings
	Plugins PluginConfig `yaml:"plugins"`

	// Recovery settings
	Recovery RecoveryConfig `yaml:"recovery"`

	// Imaging settings
	Imaging ImagingConfig `yaml:"imaging"`

	// External tools paths
	Tools ToolsConfig `yaml:"tools"`

	// Safety settings
	Safety SafetyConfig `yaml:"safety"`
}

// GeneralConfig holds general application settings.
type GeneralConfig struct {
	// Default output format: text, json
	OutputFormat string `yaml:"output_format"`
	// Color output
	Color bool `yaml:"color"`
	// Temp directory for operations
	TempDir string `yaml:"temp_dir"`
	// Max retry count for operations
	MaxRetries int `yaml:"max_retries"`
	// Timeout in seconds for operations
	TimeoutSeconds int `yaml:"timeout_seconds"`
}

// LoggingConfig holds logging configuration.
type LoggingConfig struct {
	// Log level: debug, info, warn, error
	Level string `yaml:"level"`
	// Log file path (empty for stderr)
	File string `yaml:"file"`
	// Max log file size in MB before rotation
	MaxSizeMB int `yaml:"max_size_mb"`
	// Max log file age in days
	MaxAgeDays int `yaml:"max_age_days"`
}

// PluginConfig holds plugin system configuration.
type PluginConfig struct {
	// Enable plugin system
	Enabled bool `yaml:"enabled"`
	// Plugin directories to scan
	Directories []string `yaml:"directories"`
	// Allowed plugins (empty = all allowed)
	Allowed []string `yaml:"allowed"`
	// Denied plugins
	Denied []string `yaml:"denied"`
}

// RecoveryConfig holds recovery operation settings.
type RecoveryConfig struct {
	// Default output directory for recovered files
	OutputDir string `yaml:"output_dir"`
	// Preserve directory structure
	PreserveStructure bool `yaml:"preserve_structure"`
	// Max file size to recover (0 = no limit)
	MaxFileSize uint64 `yaml:"max_file_size"`
	// File type filters (empty = all types)
	FileTypeFilters []string `yaml:"file_type_filters"`
}

// ImagingConfig holds imaging operation settings.
type ImagingConfig struct {
	// Default compression: none, gzip, xz
	Compression string `yaml:"compression"`
	// Block size for reading in bytes
	BlockSize int `yaml:"block_size"`
	// Verify image after creation
	Verify bool `yaml:"verify"`
	// Create checksum file
	Checksum bool `yaml:"checksum"`
	// Checksum algorithm: sha256, md5
	ChecksumAlgo string `yaml:"checksum_algo"`
	// Split image into chunks (bytes, 0 = no split)
	SplitSize uint64 `yaml:"split_size"`
	// Number of retries for read errors
	ReadRetries int `yaml:"read_retries"`
}

// ToolsConfig holds paths to external tools.
type ToolsConfig struct {
	// Testdisk binary path
	Testdisk string `yaml:"testdisk"`
	// Photorec binary path
	Photorec string `yaml:"photorec"`
	// Ddrescue binary path
	Ddrescue string `yaml:"ddrescue"`
	// Fsck binary path
	Fsck string `yaml:"fsck"`
	// Fdisk binary path
	Fdisk string `yaml:"fdisk"`
	// Smartctl binary path
	Smartctl string `yaml:"smartctl"`
	// Lsblk binary path
	Lsblk string `yaml:"lsblk"`
	// Blkid binary path
	Blkid string `yaml:"blkid"`
}

// SafetyConfig holds safety-related settings.
type SafetyConfig struct {
	// Require confirmation before any destructive operation
	RequireConfirmation bool `yaml:"require_confirmation"`
	// Create backup before repair operations
	BackupBeforeRepair bool `yaml:"backup_before_repair"`
	// Max image size in bytes before warning
	MaxImageSizeWarning uint64 `yaml:"max_image_size_warning"`
	// Enable safe mode (read-only by default)
	SafeMode bool `yaml:"safe_mode"`
}

// DefaultConfig returns a configuration with sensible defaults for forensic operations.
func DefaultConfig() *Config {
	return &Config{
		General: GeneralConfig{
			OutputFormat:   "text",
			Color:          true,
			TempDir:        "/tmp/forensicUSB",
			MaxRetries:     3,
			TimeoutSeconds: 300,
		},
		Logging: LoggingConfig{
			Level:      "info",
			File:       "",
			MaxSizeMB:  10,
			MaxAgeDays: 30,
		},
		Plugins: PluginConfig{
			Enabled:     true,
			Directories: []string{"/etc/forensicUSB/plugins", "./plugins"},
			Allowed:     []string{},
			Denied:      []string{},
		},
		Recovery: RecoveryConfig{
			OutputDir:         "./recovered_data",
			PreserveStructure: true,
			MaxFileSize:       0,
			FileTypeFilters:   []string{},
		},
		Imaging: ImagingConfig{
			Compression:   "none",
			BlockSize:     1048576, // 1MB
			Verify:        false,
			Checksum:      true,
			ChecksumAlgo:  "sha256",
			SplitSize:     0,
			ReadRetries:   3,
		},
		Tools: ToolsConfig{
			Testdisk: findBinary("testdisk"),
			Photorec: findBinary("photorec"),
			Ddrescue: findBinary("ddrescue"),
			Fsck:     findBinary("fsck"),
			Fdisk:    findBinary("fdisk"),
			Smartctl: findBinary("smartctl"),
			Lsblk:    findBinary("lsblk"),
			Blkid:    findBinary("blkid"),
		},
		Safety: SafetyConfig{
			RequireConfirmation: true,
			BackupBeforeRepair:  true,
			MaxImageSizeWarning: 32 * 1024 * 1024 * 1024, // 32GB
			SafeMode:            true,
		},
	}
}

// LoadConfig loads configuration from a YAML file, merging with defaults.
// If the file does not exist, returns the default configuration.
func LoadConfig(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("error reading config file %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("error parsing config file %s: %w", path, err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks the configuration for invalid values.
func (c *Config) Validate() error {
	if c.General.MaxRetries < 0 {
		return fmt.Errorf("max_retries must be >= 0")
	}
	if c.General.TimeoutSeconds < 1 {
		return fmt.Errorf("timeout_seconds must be >= 1")
	}
	if c.Imaging.BlockSize < 512 || c.Imaging.BlockSize > 67108864 {
		return fmt.Errorf("block_size must be between 512 and 64MB")
	}
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}
	validCompression := map[string]bool{"none": true, "gzip": true, "xz": true}
	if !validCompression[c.Imaging.Compression] {
		return fmt.Errorf("invalid compression: %s", c.Imaging.Compression)
	}
	return nil
}

// Save writes the configuration to a YAML file.
func (c *Config) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error creating config directory %s: %w", dir, err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("error marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("error writing config file %s: %w", path, err)
	}

	return nil
}

// findBinary searches for a binary in the system PATH.
func findBinary(name string) string {
	// On Linux, check common paths
	paths := []string{
		name,
		"/usr/bin/" + name,
		"/usr/sbin/" + name,
		"/sbin/" + name,
		"/bin/" + name,
	}

	// Add PATH entries
	pathEnv := os.Getenv("PATH")
	if pathEnv != "" {
		pathDirs := filepath.SplitList(pathEnv)
		for _, dir := range pathDirs {
			paths = append(paths, filepath.Join(dir, name))
		}
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return name // Fallback: let the OS resolve it
}

// ConfigPath returns the default config file search paths.
func ConfigPath() []string {
	return []string{
		"./forensicUSB.yaml",
		"./configs/forensicUSB.yaml",
		"/etc/forensicUSB/forensicUSB.yaml",
	}
}

// LoadConfigFromDefaultPaths attempts to load config from standard locations.
func LoadConfigFromDefaultPaths() (*Config, string, error) {
	for _, path := range ConfigPath() {
		cfg, err := LoadConfig(path)
		if err == nil {
			return cfg, path, nil
		}
	}
	return DefaultConfig(), "", nil
}

// DetectOS returns information about the current operating system.
func DetectOS() string {
	return runtime.GOOS
}

// IsLinux returns true if running on Linux.
func IsLinux() bool {
	return runtime.GOOS == "linux"
}
