package repairer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/incainsider/forensicUSB/internal/core/diagnoser"
	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxRepairer implements the Repairer interface for Linux.
type LinuxRepairer struct {
	diag diagnoser.Diagnoser
}

// Repair attempts to repair the device using the specified strategy.
func (r *LinuxRepairer) Repair(device *models.Device, diagnosis *models.Diagnosis, strategy RepairStrategy, confirmFn ConfirmationFunc) ([]models.ActionResult, error) {
	var results []models.ActionResult

	// 1. Create backup first
	if diagnosis != nil && (diagnosis.HasErrors() || diagnosis.HasCriticalIssues()) {
		backupResult, err := r.CreateBackup(device)
		if err != nil {
			return results, fmt.Errorf("backup failed, aborting repair: %w", err)
		}
		results = append(results, *backupResult)
	}

	// 2. Apply repair strategy
	switch strategy {
	case StrategyAuto:
		// Auto-select based on diagnosis
		if diagnosis != nil {
			for _, issue := range diagnosis.Issues {
				if !issue.AutoFixable {
					continue
				}
				switch issue.Category {
				case "filesystem":
					if len(device.Partitions) > 0 {
						result, err := r.RepairFilesystem(device, device.Partitions[0], confirmFn)
						if err != nil {
							return results, err
						}
						results = append(results, *result)
					}
				case "partition":
					result, err := r.RepairPartitionTable(device, diagnosis, confirmFn)
					if err != nil {
						return results, err
					}
					results = append(results, *result)
				}
			}
		}
		// If no auto-fixable issues found, try filesystem repair
		if len(results) == 0 && len(device.Partitions) > 0 {
			result, err := r.RepairFilesystem(device, device.Partitions[0], confirmFn)
			if err != nil {
				return results, err
			}
			results = append(results, *result)
		}

	case StrategyFilesystem:
		for _, part := range device.Partitions {
			result, err := r.RepairFilesystem(device, part, confirmFn)
			if err != nil {
				return results, err
			}
			results = append(results, *result)
		}

	case StrategyPartition:
		result, err := r.RepairPartitionTable(device, diagnosis, confirmFn)
		if err != nil {
			return results, err
		}
		results = append(results, *result)

	case StrategyMetadata:
		for _, part := range device.Partitions {
			result, err := r.ReconstructMetadata(device, part, confirmFn)
			if err != nil {
				return results, err
			}
			results = append(results, *result)
		}
	}

	return results, nil
}

// RepairFilesystem runs fsck on the specified partition.
func (r *LinuxRepairer) RepairFilesystem(device *models.Device, partition models.Partition, confirmFn ConfirmationFunc) (*models.ActionResult, error) {
	result := &models.ActionResult{
		Action:      "fsck",
		Description: fmt.Sprintf("Filesystem check and repair on partition %d", partition.Number),
	}

	partPath := fmt.Sprintf("%s%d", device.DevicePath, partition.Number)

	// Unmount if mounted
	if partition.Mounted {
		confirmed, err := confirmFn("Unmount partition", fmt.Sprintf("Partition %s is mounted at %s. Unmount before repair?", partPath, partition.MountPoint))
		if err != nil {
			return nil, err
		}
		if confirmed {
			unmount := exec.Command("umount", partPath)
			if output, err := unmount.CombinedOutput(); err != nil {
				result.Status = "failed"
				result.Details = fmt.Sprintf("Cannot unmount: %s", string(output))
				return result, nil
			}
		} else {
			result.Status = "skipped"
			result.Description = "Repair skipped: partition is mounted"
			result.Details = "Cannot repair a mounted filesystem"
			return result, nil
		}
	}

	// Confirm repair
	confirmed, err := confirmFn("Run filesystem repair",
		fmt.Sprintf("Run fsck on %s (filesystem: %s)? This may modify the partition.", partPath, partition.Filesystem))
	if err != nil {
		return nil, err
	}

	if !confirmed {
		result.Status = "skipped"
		result.Description = "Filesystem repair skipped by user"
		return result, nil
	}

	startTime := time.Now()

	fsckPath := "fsck"
	if _, err := exec.LookPath("fsck"); err != nil {
		fsckPath = "/sbin/fsck"
	}

	// Run fsck in repair mode (no -n flag)
	args := []string{"-y", partPath}
	output, err := exec.Command(fsckPath, args...).CombinedOutput()
	result.Duration = time.Since(startTime).String()

	outputStr := string(output)
	if err != nil {
		// fsck returns non-zero for errors
		if strings.Contains(outputStr, "was modified") || strings.Contains(outputStr, "clean") {
			result.Status = "success"
			result.Details = "Filesystem repaired successfully"
		} else {
			result.Status = "failed"
			result.Details = fmt.Sprintf("fsck failed: %s", truncateOutput(outputStr, 500))
		}
	} else {
		result.Status = "success"
		if strings.Contains(outputStr, "clean") {
			result.Details = "Filesystem is clean"
		} else {
			result.Details = "Filesystem check completed"
		}
	}

	return result, nil
}

// RepairPartitionTable attempts to fix the partition table.
func (r *LinuxRepairer) RepairPartitionTable(device *models.Device, diagnosis *models.Diagnosis, confirmFn ConfirmationFunc) (*models.ActionResult, error) {
	result := &models.ActionResult{
		Action:      "partition-repair",
		Description: "Partition table repair attempt",
	}

	// This operation requires testdisk for best results
	confirmed, err := confirmFn("Repair partition table",
		fmt.Sprintf("Attempt to repair the partition table on %s? This operation requires caution.", device.DevicePath))
	if err != nil {
		return nil, err
	}

	if !confirmed {
		result.Status = "skipped"
		result.Description = "Partition repair skipped by user"
		return result, nil
	}

	startTime := time.Now()

	// Try testdisk first
	testdiskPath := ""
	if p, err := exec.LookPath("testdisk"); err == nil {
		testdiskPath = p
	} else if _, err := os.Stat("/usr/bin/testdisk"); err == nil {
		testdiskPath = "/usr/bin/testdisk"
	}

	if testdiskPath != "" {
		// Create a command file for testdisk (non-interactive mode)
		// Note: testdisk is typically interactive; we document this
		result.Duration = time.Since(startTime).String()
		result.Status = "info"
		result.Details = fmt.Sprintf("testdisk found at %s. Run manually: sudo testdisk %s\nFor automated repair, consider using fdisk or gdisk.", testdiskPath, device.DevicePath)
	} else {
		// Try using fdisk to repair
		// Create a new MBR with a single partition covering the whole disk
		result.Duration = time.Since(startTime).String()
		result.Status = "warning"
		result.Details = fmt.Sprintf("testdisk not found. Manual intervention needed for %s.\nSuggested: Install testdisk and run: sudo testdisk %s", device.DevicePath, device.DevicePath)
	}

	return result, nil
}

// ReconstructMetadata attempts to rebuild filesystem metadata.
func (r *LinuxRepairer) ReconstructMetadata(device *models.Device, partition models.Partition, confirmFn ConfirmationFunc) (*models.ActionResult, error) {
	result := &models.ActionResult{
		Action:      "metadata-rebuild",
		Description: fmt.Sprintf("Filesystem metadata reconstruction on partition %d", partition.Number),
	}

	confirmed, err := confirmFn("Reconstruct metadata",
		fmt.Sprintf("Attempt metadata reconstruction on %s%d? This is an advanced operation.", device.DevicePath, partition.Number))
	if err != nil {
		return nil, err
	}

	if !confirmed {
		result.Status = "skipped"
		return result, nil
	}

	startTime := time.Now()
	partPath := fmt.Sprintf("%s%d", device.DevicePath, partition.Number)

	// Try filesystem-specific tools
	var output []byte
	switch {
	case strings.HasPrefix(partition.Filesystem, "ext"):
		output, err = exec.Command("e2fsck", "-b", "32768", "-y", partPath).CombinedOutput()
	case partition.Filesystem == "xfs":
		output, err = exec.Command("xfs_repair", "-n", partPath).CombinedOutput()
	default:
		result.Status = "warning"
		result.Description = "Metadata rebuild not supported for " + partition.Filesystem
		result.Duration = time.Since(startTime).String()
		return result, nil
	}

	result.Duration = time.Since(startTime).String()
	if err != nil {
		result.Status = "failed"
		result.Details = truncateOutput(string(output), 500)
	} else {
		result.Status = "success"
		result.Details = "Metadata reconstruction completed"
	}

	return result, nil
}

// CreateBackup creates a backup of critical device metadata before repair.
func (r *LinuxRepairer) CreateBackup(device *models.Device) (*models.ActionResult, error) {
	result := &models.ActionResult{
		Action:      "backup",
		Description: fmt.Sprintf("Backup metadata for %s", device.DevicePath),
	}

	startTime := time.Now()
	backupDir := fmt.Sprintf("/tmp/forensicUSB/backup/%s_%d", strings.TrimPrefix(device.DevicePath, "/dev/"), time.Now().Unix())

	if err := os.MkdirAll(backupDir, 0755); err != nil {
		result.Status = "failed"
		result.Details = fmt.Sprintf("Cannot create backup directory: %v", err)
		result.Duration = time.Since(startTime).String()
		return result, nil
	}

	// Backup MBR/GPT (first 1MB)
	backupFile := filepath.Join(backupDir, "partition_table.img")
	ddCmd := exec.Command("dd", "if="+device.DevicePath, "of="+backupFile, "bs=512", "count=2048", "status=none")
	if output, err := ddCmd.CombinedOutput(); err != nil {
		result.Status = "warning"
		result.Details = fmt.Sprintf("Partial backup: %s", string(output))
	} else {
		result.Status = "success"
		result.Details = fmt.Sprintf("Backup saved to %s", backupFile)
	}

	// Backup partition table text
	fdiskCmd := exec.Command("fdisk", "-l", device.DevicePath)
	if fdiskOutput, err := fdiskCmd.Output(); err == nil {
		fdiskFile := filepath.Join(backupDir, "partition_table.txt")
		if err := os.WriteFile(fdiskFile, fdiskOutput, 0644); err != nil {
			result.Details += "; text backup failed"
		}
	}

	result.Duration = time.Since(startTime).String()
	return result, nil
}

// truncateOutput limits string length for display.
func truncateOutput(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
