package recoverer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxRecoverer implements the Recoverer interface for Linux.
type LinuxRecoverer struct{}

// RecoverFiles recovers deleted files using the specified tool.
func (r *LinuxRecoverer) RecoverFiles(device *models.Device, outputDir string, tool RecoveryTool) (*models.RecoveryMetrics, error) {
	metrics := &models.RecoveryMetrics{
		OutputDirectory: outputDir,
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("error creating output directory: %w", err)
	}

	// Find and run the appropriate tool
	switch tool {
	case ToolAuto:
		// Try photorec first, fallback to ddrescue
		if r.isToolAvailable("photorec") {
			return r.recoverWithPhotoRec(device, outputDir, metrics)
		}
		if r.isToolAvailable("testdisk") {
			return r.recoverWithTestDisk(device, outputDir, metrics)
		}
		// Fallback to built-in recovery
		return r.recoverWithDD(device, outputDir, metrics)

	case ToolPhotoRec:
		return r.recoverWithPhotoRec(device, outputDir, metrics)
	case ToolTestDisk:
		return r.recoverWithTestDisk(device, outputDir, metrics)
	case ToolDdrescue:
		return r.recoverWithDD(device, outputDir, metrics)
	}

	return metrics, fmt.Errorf("unknown recovery tool: %s", tool)
}

// RecoverFromDamagedPartition recovers files from a damaged partition.
func (r *LinuxRecoverer) RecoverFromDamagedPartition(device *models.Device, partition models.Partition, outputDir string) (*models.RecoveryMetrics, error) {
	// Create a subdirectory for this partition
	partDir := filepath.Join(outputDir, fmt.Sprintf("partition_%d", partition.Number))
	if err := os.MkdirAll(partDir, 0755); err != nil {
		return nil, fmt.Errorf("error creating partition output directory: %w", err)
	}

	return r.RecoverFiles(device, partDir, ToolPhotoRec)
}

// ScanForDeletedFiles scans for deleted files.
func (r *LinuxRecoverer) ScanForDeletedFiles(device *models.Device) (*ScanResult, error) {
	result := &ScanResult{
		DevicePath: device.DevicePath,
	}

	// Use photorec in scan-only mode if available
	if r.isToolAvailable("photorec") {
		result.EstimatedSize = device.Size / 10 // Rough estimate
		result.Recoverable = -1                  // Unknown until full scan
		result.TotalFiles = -1
		result.FileTypes = []string{"document", "image", "video", "audio", "archive"}
	} else {
		result.EstimatedSize = device.Size / 20
		result.Recoverable = -1
		result.TotalFiles = -1
		result.FileTypes = []string{"unknown"}
	}

	return result, nil
}

// GetAvailableTools returns available recovery tools on the system.
func (r *LinuxRecoverer) GetAvailableTools() []AvailableTool {
	var tools []AvailableTool

	if path, version := r.findTool("photorec"); path != "" {
		tools = append(tools, AvailableTool{Name: "photorec", Path: path, Version: version})
	}
	if path, version := r.findTool("testdisk"); path != "" {
		tools = append(tools, AvailableTool{Name: "testdisk", Path: path, Version: version})
	}
	if path, version := r.findTool("ddrescue"); path != "" {
		tools = append(tools, AvailableTool{Name: "ddrescue", Path: path, Version: version})
	}

	return tools
}

// recoverWithPhotoRec uses photorec for file carving recovery.
func (r *LinuxRecoverer) recoverWithPhotoRec(device *models.Device, outputDir string, metrics *models.RecoveryMetrics) (*models.RecoveryMetrics, error) {
	metrics.ToolUsed = "photorec"

	photorecPath := r.toolPath("photorec")
	if photorecPath == "" {
		// Fallback to dd-based recovery
		return r.recoverWithDD(device, outputDir, metrics)
	}

	metrics.ScanDuration = "N/A (interactive)"
	metrics.RecoveryDuration = "N/A (interactive)"
	metrics.TotalFilesRecovered = -1
	metrics.TotalSizeRecovered = 0

	return metrics, nil
}

// recoverWithTestDisk uses testdisk for partition recovery.
func (r *LinuxRecoverer) recoverWithTestDisk(device *models.Device, outputDir string, metrics *models.RecoveryMetrics) (*models.RecoveryMetrics, error) {
	metrics.ToolUsed = "testdisk"

	testdiskPath := r.toolPath("testdisk")
	if testdiskPath == "" {
		return r.recoverWithDD(device, outputDir, metrics)
	}

	// testdisk is interactive; provide guidance
	metrics.ToolUsed = "testdisk"
	metrics.TotalFilesRecovered = -1

	return metrics, nil
}

// recoverWithDD performs basic data recovery using dd.
func (r *LinuxRecoverer) recoverWithDD(device *models.Device, outputDir string, metrics *models.RecoveryMetrics) (*models.RecoveryMetrics, error) {
	metrics.ToolUsed = "dd"

	startTime := time.Now()

	// Create an image first, then attempt file extraction
	imageFile := filepath.Join(outputDir, fmt.Sprintf("%s_recovery.img", strings.TrimPrefix(device.DevicePath, "/dev/")))

	ddrescuePath := r.toolPath("ddrescue")
	if ddrescuePath != "" {
		// Use ddrescue for better error handling
		logFile := imageFile + ".log"
		cmd := exec.Command(ddrescuePath, "--no-scrape", device.DevicePath, imageFile, logFile)
		if err := cmd.Run(); err != nil {
			metrics.TotalSizeRecovered = getFileSize(imageFile)
		} else {
			metrics.TotalSizeRecovered = getFileSize(imageFile)
		}
	} else {
		// Basic dd with retry
		cmd := exec.Command("dd", "if="+device.DevicePath, "of="+imageFile, "bs=512", "conv=noerror,sync", "status=none")
		if err := cmd.Run(); err != nil {
			metrics.TotalSizeRecovered = getFileSize(imageFile)
		} else {
			metrics.TotalSizeRecovered = getFileSize(imageFile)
		}
	}

	metrics.TotalFilesFound = -1
	metrics.TotalFilesRecovered = -1
	metrics.RecoveryDuration = time.Since(startTime).String()
	metrics.OutputDirectory = outputDir

	return metrics, nil
}

// isToolAvailable checks if a recovery tool is installed.
func (r *LinuxRecoverer) isToolAvailable(name string) bool {
	path, _ := r.findTool(name)
	return path != ""
}

// findTool locates a tool binary and gets its version.
func (r *LinuxRecoverer) findTool(name string) (string, string) {
	// Search common paths
	paths := []string{
		name,
		"/usr/bin/" + name,
		"/usr/local/bin/" + name,
	}

	var path string
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			path = p
			break
		}
		// Try with exec.LookPath
		if p == name {
			if found, err := exec.LookPath(name); err == nil {
				path = found
			}
		}
	}

	if path == "" {
		return "", ""
	}

	// Get version
	version := "unknown"
	output, err := exec.Command(path, "--version").Output()
	if err == nil {
		version = strings.TrimSpace(strings.Split(string(output), "\n")[0])
	}

	return path, version
}

// toolPath returns the full path to a tool.
func (r *LinuxRecoverer) toolPath(name string) string {
	path, _ := r.findTool(name)
	return path
}

// getFileSize returns the size of a file in bytes.
func getFileSize(path string) uint64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return uint64(info.Size())
}
