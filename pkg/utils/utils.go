// Package utils provides shared utility functions used across ForensicUSB.
// These are pure helper functions with minimal dependencies.
package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// FileExists checks if a file exists at the given path.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsBlockDevice checks if the given path is a block device.
func IsBlockDevice(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeDevice != 0 && info.Mode()&os.ModeCharDevice == 0
}

// IsRoot checks if the current process is running as root.
func IsRoot() bool {
	return os.Geteuid() == 0
}

// Confirm prompts the user for a yes/no confirmation.
// Returns true if the user confirmed.
func Confirm(prompt string) bool {
	fmt.Printf("\033[33m⚠ %s [y/N]: \033[0m", prompt)
	var response string
	fmt.Scanln(&response)
	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes"
}

// BytesToHuman converts bytes to a human-readable string.
func BytesToHuman(bytes uint64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	if bytes == 0 {
		return "0 B"
	}
	size := float64(bytes)
	unitIdx := 0
	for size >= 1024 && unitIdx < len(units)-1 {
		size /= 1024
		unitIdx++
	}
	return fmt.Sprintf("%.2f %s", size, units[unitIdx])
}

// DurationToString formats a time.Duration to a human-readable string.
func DurationToString(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm%ds", minutes, seconds)
}

// CalculateSHA256 computes the SHA-256 checksum of a file.
func CalculateSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("error opening file: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("error computing hash: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// SafeDeviceName sanitizes a device name for use in file paths.
func SafeDeviceName(name string) string {
	name = strings.TrimPrefix(name, "/dev/")
	name = strings.ReplaceAll(name, "/", "_")
	return name
}

// ContainsString checks if a slice contains a specific string.
func ContainsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// FilterEmpty filters out empty strings from a slice.
func FilterEmpty(slice []string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if strings.TrimSpace(s) != "" {
			result = append(result, s)
		}
	}
	return result
}

// TruncateString truncates a string to the given length, adding "..." if truncated.
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// Indent prepends indentation to each line of a string.
func Indent(s, indent string) string {
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}
