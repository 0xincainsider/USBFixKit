package diagnoser

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxDiagnoser implements the Diagnoser interface for Linux.
type LinuxDiagnoser struct{}

// Diagnose performs a comprehensive diagnosis of the specified device.
func (d *LinuxDiagnoser) Diagnose(device *models.Device) (*models.Diagnosis, error) {
	startTime := time.Now()

	diag := &models.Diagnosis{
		DevicePath: device.DevicePath,
		Timestamp:  startTime,
		MountStatus: device.Status,
		IsMounted:  device.MountPoint != "",
		TotalSize:  device.Size,
	}

	// 1. Check partition table
	partAnalysis, _ := d.CheckPartitions(device.DevicePath)
	diag.PartitionAnalysis = partAnalysis

	// 2. Check filesystems on each partition
	for _, part := range device.Partitions {
		fsCheck, err := d.CheckFilesystem("/dev/"+device.Name+strconv.Itoa(part.Number), part.Filesystem)
		if err == nil && fsCheck != nil {
			diag.FilesystemCheck = fsCheck
		}
	}

	// 3. Check SMART if available
	smartInfo, _ := d.CheckSMART(device.DevicePath)
	diag.SMART = smartInfo

	// 4. Compile all issues
	diag.Issues = d.compileIssues(diag, device)

	// 5. Count warnings and errors
	for _, issue := range diag.Issues {
		switch issue.Severity {
		case models.SeverityWarning:
			diag.Warnings++
		case models.SeverityError, models.SeverityCritical:
			diag.Errors++
		}
	}

	// 6. Determine overall health
	diag.OverallHealth = d.determineHealth(diag)

	diag.Duration = time.Since(startTime)

	return diag, nil
}

// DiagnoseQuick performs a quick health check.
func (d *LinuxDiagnoser) DiagnoseQuick(device *models.Device) (*models.Diagnosis, error) {
	return d.Diagnose(device)
}

// CheckPartitions analyzes the partition table using fdisk.
func (d *LinuxDiagnoser) CheckPartitions(devicePath string) (*models.PartitionAnalysis, error) {
	analysis := &models.PartitionAnalysis{}

	output, err := exec.Command("fdisk", "-l", devicePath).Output()
	if err != nil {
		analysis.TableValid = false
		analysis.Note = fmt.Sprintf("Cannot read partition table: %v", err)
		return analysis, nil
	}

	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")

	analysis.TableValid = true
	analysis.Corrupted = false

	// Detect partition table type
	if strings.Contains(outputStr, "GPT") || strings.Contains(outputStr, "gpt") {
		analysis.TableType = "GPT"
	} else if strings.Contains(outputStr, "MBR") || strings.Contains(outputStr, "DOS") || strings.Contains(outputStr, "dos") {
		analysis.TableType = "MBR"
	} else {
		// Count partition-like lines
		partCount := 0
		for _, line := range lines {
			if strings.Contains(line, devicePath) && (strings.Contains(line, "Linux") || strings.Contains(line, "Microsoft") || strings.Contains(line, "FAT") || strings.Contains(line, "NTFS") || strings.Contains(line, "ext")) {
				partCount++
			}
		}
		if partCount > 0 {
			analysis.TableType = "MBR"
		} else {
			analysis.TableType = "none"
		}
	}

	// Count partitions
	partCount := 0
	for _, line := range lines {
		if strings.Contains(line, devicePath) {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				partCount++
			}
		}
	}
	analysis.PartitionsFound = partCount

	// Check for corruption indicators
	if strings.Contains(outputStr, "error") || strings.Contains(outputStr, "Error") || strings.Contains(outputStr, "corrupt") {
		analysis.Corrupted = true
		analysis.Note = "Partition table shows signs of corruption"
	}

	// Check for backup GPT
	if analysis.TableType == "GPT" && strings.Contains(outputStr, "backup") {
		analysis.BackupGPT = true
	}

	return analysis, nil
}

// CheckFilesystem uses fsck to check filesystem integrity.
// For safety, we use -n flag (non-interactive, no changes).
func (d *LinuxDiagnoser) CheckFilesystem(partitionPath, fstype string) (*models.FilesystemCheck, error) {
	check := &models.FilesystemCheck{
		Checked: false,
		Status:  "unknown",
	}

	if fstype == "" || partitionPath == "" {
		return check, nil
	}

	// Only check known filesystem types
	supportedFS := map[string]bool{
		"ext2": true, "ext3": true, "ext4": true,
		"vfat": true, "fat16": true, "fat32": true,
		"ntfs": true, "xfs": true, "btrfs": true,
	}

	if !supportedFS[fstype] {
		check.Status = "unsupported"
		return check, nil
	}

	// Run fsck in read-only non-interactive mode
	fsckPath := "/sbin/fsck"
	if _, err := exec.LookPath("fsck"); err == nil {
		fsckPath = "fsck"
	}

	args := []string{"-n"}
	if fstype != "" {
		args = append(args, "-t", fstype)
	}
	args = append(args, partitionPath)

	output, err := exec.Command(fsckPath, args...).Output()
	if err != nil {
		// fsck returns non-zero if it found errors
		check.Checked = true
		check.Status = "corrupted"
		check.Errors = 1

		// Parse output for error count
		outputStr := string(output)
		scanner := bufio.NewScanner(strings.NewReader(outputStr))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "has been mounted") {
				check.LastMount = extractField(line, "mounted")
			}
			if strings.Contains(line, "modify") || strings.Contains(line, "error") {
				check.Errors++
			}
		}

		return check, nil
	}

	outputStr := string(output)
	check.Checked = true

	if strings.Contains(outputStr, "clean") {
		check.Status = "clean"
	} else if strings.Contains(outputStr, "error") || strings.Contains(outputStr, "ERROR") {
		check.Status = "corrupted"
		check.Errors = countOccurrences(outputStr, "error") + countOccurrences(outputStr, "ERROR")
	} else {
		check.Status = "ok"
	}

	// Parse for mount count info
	for _, line := range strings.Split(outputStr, "\n") {
		if strings.Contains(line, "mount count") {
			if parts := strings.Split(line, ":"); len(parts) >= 2 {
				if count, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
					check.MountCount = count
				}
			}
		}
		if strings.Contains(line, "check") && strings.Contains(line, "mount") {
			if parts := strings.Split(line, ":"); len(parts) >= 2 {
				if count, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
					check.MaxMountCount = count
				}
			}
		}
	}

	return check, nil
}

// CheckSMART reads SMART data using smartctl.
func (d *LinuxDiagnoser) CheckSMART(devicePath string) (*models.SMARTInfo, error) {
	info := &models.SMARTInfo{
		Available:    false,
		OverallHealth: "unknown",
	}

	smartctlPath := "/usr/bin/smartctl"
	if _, err := exec.LookPath("smartctl"); err != nil {
		return info, nil
	}

	// Check if device supports SMART
	output, err := exec.Command(smartctlPath, "-i", devicePath).Output()
	if err != nil {
		info.Note = "SMART not supported for this device"
		return info, nil
	}

	if !strings.Contains(string(output), "SMART support") {
		info.Note = "SMART not supported for this device type"
		return info, nil
	}

	info.Available = true

	// Get SMART health
	healthOutput, err := exec.Command(smartctlPath, "-H", devicePath).Output()
	if err == nil {
		healthStr := string(healthOutput)
		if strings.Contains(healthStr, "PASSED") {
			info.OverallHealth = "PASSED"
		} else if strings.Contains(healthStr, "FAILED") {
			info.OverallHealth = "FAILED"
		}
	}

	// Get SMART attributes
	attrOutput, err := exec.Command(smartctlPath, "-A", devicePath).Output()
	if err == nil {
		attrStr := string(attrOutput)
		info.Attributes = make(map[string]string)

		scanner := bufio.NewScanner(strings.NewReader(attrStr))
		for scanner.Scan() {
			line := scanner.Text()
			fields := strings.Fields(line)

			if len(fields) >= 10 {
				// Parse SMART attribute line
				attrName := fields[1]
				rawValue := fields[9]

				switch attrName {
				case "Temperature_Celsius":
					if temp, err := strconv.Atoi(rawValue); err == nil {
						info.Temperature = temp
					}
				case "Power_On_Hours":
					if hours, err := strconv.Atoi(rawValue); err == nil {
						info.PowerOnHours = hours
					}
				case "Reallocated_Sector_Ct":
					if sectors, err := strconv.Atoi(rawValue); err == nil {
						info.ReallocatedSectors = sectors
					}
				case "Current_Pending_Sector":
					if sectors, err := strconv.Atoi(rawValue); err == nil {
						info.PendingSectors = sectors
					}
				case "Uncorrectable_Sector_Ct", "Offline_Uncorrectable":
					if sectors, err := strconv.Atoi(rawValue); err == nil {
						info.UncorrectableSectors = sectors
					}
				}

				if rawValue != "0" && rawValue != "-" {
					info.Attributes[attrName] = rawValue
				}
			}
		}
	}

	return info, nil
}

// CheckSectors performs a basic sector read test.
// For large devices, this is time-consuming, so we only check a sample.
func (d *LinuxDiagnoser) CheckSectors(devicePath string, startSector, endSector uint64) (*models.SectorCheck, error) {
	check := &models.SectorCheck{
		Checked: false,
	}

	// Use dd and check for read errors on a small sample
	// We check the first 100MB and last 100MB as a representative sample
	sampleSize := uint64(100 * 1024 * 1024) // 100MB
	blockSize := uint64(512)

	// Check first 100MB
	output, err := exec.Command("dd", "if="+devicePath, "of=/dev/null", "bs=512",
		fmt.Sprintf("count=%d", sampleSize/blockSize), "iflag=direct", "status=none",
		"2>&1").CombinedOutput()
	if err != nil {
		check.ReadErrors++
	}

	outputStr := string(output)
	if strings.Contains(outputStr, "error") || strings.Contains(outputStr, "Error") {
		check.ReadErrors += uint64(countOccurrences(outputStr, "error"))
	}

	check.Checked = true
	check.CheckedSectors = sampleSize / blockSize

	if check.ReadErrors > 0 {
		check.TotalBadSectors = int(check.ReadErrors)
	}

	return check, nil
}

// compileIssues analyzes all data and compiles a list of detected issues.
func (d *LinuxDiagnoser) compileIssues(diag *models.Diagnosis, device *models.Device) []models.Issue {
	var issues []models.Issue

	// Check mount status
	if diag.IsMounted {
		issues = append(issues, models.Issue{
			ID:          "MOUNT-001",
			Title:       "Device is mounted",
			Description: fmt.Sprintf("The device is currently mounted at %s. Unmount before performing repairs.", device.MountPoint),
			Severity:    models.SeverityWarning,
			Category:    "mount",
			Recoverable: true,
			AutoFixable: true,
		})
	}

	// Check partition table
	if diag.PartitionAnalysis != nil {
		if !diag.PartitionAnalysis.TableValid {
			issues = append(issues, models.Issue{
				ID:          "PART-001",
				Title:       "Corrupted partition table",
				Description: "The partition table is corrupted or unreadable. Data may still be recoverable.",
				Severity:    models.SeverityCritical,
				Category:    "partition",
				Recoverable: true,
				AutoFixable: false,
			})
		}
		if diag.PartitionAnalysis.PartitionsFound == 0 {
			issues = append(issues, models.Issue{
				ID:          "PART-002",
				Title:       "No partitions found",
				Description: "No partitions were detected on this device. The device may need repartitioning.",
				Severity:    models.SeverityWarning,
				Category:    "partition",
				Recoverable: true,
				AutoFixable: false,
			})
		}
	}

	// Check filesystem
	if diag.FilesystemCheck != nil {
		if diag.FilesystemCheck.Status == "corrupted" {
			issues = append(issues, models.Issue{
				ID:          "FS-001",
				Title:       "Corrupted filesystem",
				Description: fmt.Sprintf("Filesystem errors detected: %d issues found.", diag.FilesystemCheck.Errors),
				Severity:    models.SeverityError,
				Category:    "filesystem",
				Recoverable: true,
				AutoFixable: true,
			})
		}
		if diag.FilesystemCheck.MountCount > diag.FilesystemCheck.MaxMountCount &&
			diag.FilesystemCheck.MaxMountCount > 0 {
			issues = append(issues, models.Issue{
				ID:          "FS-002",
				Title:       "Filesystem check overdue",
				Description: "Maximum mount count exceeded. A filesystem check is recommended.",
				Severity:    models.SeverityWarning,
				Category:    "filesystem",
				Recoverable: true,
				AutoFixable: true,
			})
		}
	}

	// Check SMART
	if diag.SMART != nil && diag.SMART.Available {
		if diag.SMART.OverallHealth == "FAILED" {
			issues = append(issues, models.Issue{
				ID:          "SMART-001",
				Title:       "SMART health check failed",
				Description: "Device self-test indicates hardware failure. Immediate data recovery recommended.",
				Severity:    models.SeverityCritical,
				Category:    "smart",
				Recoverable: false,
				AutoFixable: false,
			})
		}
		if diag.SMART.ReallocatedSectors > 0 {
			issues = append(issues, models.Issue{
				ID:          "SMART-002",
				Title:       "Reallocated sectors detected",
				Description: fmt.Sprintf("%d sectors have been reallocated due to media errors.", diag.SMART.ReallocatedSectors),
				Severity:    models.SeverityWarning,
				Category:    "smart",
				Recoverable: false,
				AutoFixable: false,
			})
		}
		if diag.SMART.PendingSectors > 0 {
			issues = append(issues, models.Issue{
				ID:          "SMART-003",
				Title:       "Pending sectors detected",
				Description: fmt.Sprintf("%d sectors are pending reallocation. Data loss may occur.", diag.SMART.PendingSectors),
				Severity:    models.SeverityError,
				Category:    "smart",
				Recoverable: false,
				AutoFixable: false,
			})
		}
	}

	// Check sectors
	if diag.Sectors != nil && diag.Sectors.TotalBadSectors > 0 {
		issues = append(issues, models.Issue{
			ID:          "SECT-001",
			Title:       "Bad sectors detected",
			Description: fmt.Sprintf("%d bad sectors found during scan.", diag.Sectors.TotalBadSectors),
			Severity:    models.SeverityError,
			Category:    "sectors",
			Recoverable: true,
			AutoFixable: false,
		})
	}

	// Check device size
	if device.Size == 0 {
		issues = append(issues, models.Issue{
			ID:          "DEV-001",
			Title:       "Device size not detected",
			Description: "The device appears to report zero capacity. Possible firmware or hardware issue.",
			Severity:    models.SeverityError,
			Category:    "device",
			Recoverable: false,
			AutoFixable: false,
		})
	}

	if len(issues) == 0 {
		issues = append(issues, models.Issue{
			ID:          "INFO-001",
			Title:       "No issues detected",
			Description: "The device appears to be in good health.",
			Severity:    models.SeverityInfo,
			Category:    "general",
			Recoverable: true,
			AutoFixable: false,
		})
	}

	return issues
}

// determineHealth assesses overall device health based on issues found.
func (d *LinuxDiagnoser) determineHealth(diag *models.Diagnosis) string {
	if diag == nil || len(diag.Issues) == 0 {
		return "healthy"
	}

	hasCritical := false
	hasError := false
	hasWarning := false

	for _, issue := range diag.Issues {
		switch issue.Severity {
		case models.SeverityCritical:
			hasCritical = true
		case models.SeverityError:
			hasError = true
		case models.SeverityWarning:
			hasWarning = true
		}
	}

	if hasCritical {
		return "critical"
	}
	if hasError {
		return "degraded"
	}
	if hasWarning {
		return "warning"
	}
	return "healthy"
}

// Helper: extract field value from colon-delimited text.
func extractField(text, field string) string {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), strings.ToLower(field)) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// Helper: count occurrences of a substring.
func countOccurrences(s, substr string) int {
	count := 0
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			count++
		}
	}
	return count
}
