package imager

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/incainsider/forensicUSB/internal/models"
)

// LinuxImager implements the Imager interface for Linux.
type LinuxImager struct{}

// CreateImage creates a raw forensic image of the device.
func (l *LinuxImager) CreateImage(device *models.Device, outputPath string, compress CompressionType, verify bool) (*models.ImageMetrics, error) {
	metrics := &models.ImageMetrics{
		SourceDevice: device.DevicePath,
		OutputFile:   outputPath,
		DeviceSize:   device.Size,
		Compression:  string(compress),
	}

	startTime := time.Now()

	// Check if ddrescue is available for better error handling
	if l.ddrescueAvailable() {
		logFile := outputPath + ".log"
		imgMetrics, err := l.CreateImageDDRescue(device, outputPath, logFile)
		if err == nil {
			imgMetrics.Duration = time.Since(startTime).String()
			imgMetrics.Compression = string(compress)

			// Apply compression if requested
			if compress != CompressionNone {
				compressedPath, err := l.compressImage(outputPath, compress)
				if err == nil {
					imgMetrics.OutputFile = compressedPath
					os.Remove(outputPath)
				}
			}

			// Calculate checksum
			if verify || compress != CompressionNone {
				checksum, err := l.CalculateChecksum(imgMetrics.OutputFile, "sha256")
				if err == nil {
					imgMetrics.Checksum = checksum
					imgMetrics.ChecksumAlgo = "sha256"
				}
			}

			// Update final image size
			if fi, err := os.Stat(imgMetrics.OutputFile); err == nil {
				imgMetrics.ImageSize = uint64(fi.Size())
			}

			return imgMetrics, nil
		}
	}

	// Fallback to dd
	ddPath := "/usr/bin/dd"
	if _, err := exec.LookPath("dd"); err == nil {
		ddPath = "dd"
	}

	args := []string{
		"if=" + device.DevicePath,
		"of=" + outputPath,
		"bs=1M",
		"conv=noerror,sync",
		"status=progress",
	}

	cmd := exec.Command(ddPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return metrics, fmt.Errorf("error creating image with dd: %w", err)
	}

	// Get image size
	if imageInfo, err := os.Stat(outputPath); err == nil {
		metrics.ImageSize = uint64(imageInfo.Size())
	}
	metrics.Duration = time.Since(startTime).String()

	// Apply compression
	if compress != CompressionNone {
		compressedPath, err := l.compressImage(outputPath, compress)
		if err == nil {
			metrics.OutputFile = compressedPath
			if fi, err := os.Stat(compressedPath); err == nil {
				metrics.ImageSize = uint64(fi.Size())
			}
			os.Remove(outputPath)
		}
	}

	// Calculate checksum
	if verify {
		checksum, err := l.CalculateChecksum(metrics.OutputFile, "sha256")
		if err == nil {
			metrics.Checksum = checksum
			metrics.ChecksumAlgo = "sha256"
		}
	}

	return metrics, nil
}

// CreateImageDDRescue creates an image using ddrescue.
func (l *LinuxImager) CreateImageDDRescue(device *models.Device, outputPath string, logFile string) (*models.ImageMetrics, error) {
	metrics := &models.ImageMetrics{
		SourceDevice: device.DevicePath,
		OutputFile:   outputPath,
		DeviceSize:   device.Size,
		Compression:  "none",
	}

	ddrescuePath := "/usr/bin/ddrescue"
	if _, err := exec.LookPath("ddrescue"); err != nil {
		ddrescuePath = "ddrescue"
	}

	startTime := time.Now()

	// First pass: no retries, fast copy
	cmd := exec.Command(ddrescuePath,
		"--no-scrape",
		device.DevicePath,
		outputPath,
		logFile,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		_ = err // First pass may have errors, that's expected
	}

	// Second pass: retry bad sectors
	cmd = exec.Command(ddrescuePath,
		"--direct",
		"--max-retries=3",
		device.DevicePath,
		outputPath,
		logFile,
	)
	if err := cmd.Run(); err != nil {
		_ = err // Partial results are still valuable
	}

	// Collect metrics
	if imageInfo, err := os.Stat(outputPath); err == nil {
		metrics.ImageSize = uint64(imageInfo.Size())
	}

	// Parse ddrescue log for read errors
	if logData, err := os.ReadFile(logFile); err == nil {
		logStr := string(logData)
		if strings.Contains(logStr, "errors") {
			for _, line := range strings.Split(logStr, "\n") {
				if strings.Contains(line, "error") {
					metrics.ReadErrors++
				}
			}
		}
	}

	metrics.Duration = time.Since(startTime).String()

	return metrics, nil
}

// VerifyImage verifies an existing image against the source device.
func (l *LinuxImager) VerifyImage(device *models.Device, imagePath string) (bool, error) {
	// Compare checksums of first 1MB as a quick verification
	sourceHash := sha256.New()
	imageHash := sha256.New()

	sourceFile, err := os.Open(device.DevicePath)
	if err != nil {
		return false, fmt.Errorf("error opening source device: %w", err)
	}
	defer sourceFile.Close()

	imageFile, err := os.Open(imagePath)
	if err != nil {
		return false, fmt.Errorf("error opening image file: %w", err)
	}
	defer imageFile.Close()

	// Compare first 1MB
	_, err = io.CopyN(sourceHash, sourceFile, 1048576)
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("error reading source: %w", err)
	}

	sourceFile.Seek(0, 0)
	_, err = io.CopyN(imageHash, imageFile, 1048576)
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("error reading image: %w", err)
	}

	sourceSum := hex.EncodeToString(sourceHash.Sum(nil))
	imageSum := hex.EncodeToString(imageHash.Sum(nil))

	return sourceSum == imageSum, nil
}

// CalculateChecksum computes the checksum of an image file.
func (l *LinuxImager) CalculateChecksum(imagePath, algorithm string) (string, error) {
	f, err := os.Open(imagePath)
	if err != nil {
		return "", fmt.Errorf("error opening file: %w", err)
	}
	defer f.Close()

	var h hash.Hash
	switch algorithm {
	case "sha256":
		h = sha256.New()
	default:
		h = sha256.New()
	}

	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("error computing hash: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// GetDeviceSize returns the exact size of a device in bytes.
func (l *LinuxImager) GetDeviceSize(devicePath string) (uint64, error) {
	// Use blockdev for accurate size
	output, err := exec.Command("blockdev", "--getsize64", devicePath).Output()
	if err == nil {
		size := strings.TrimSpace(string(output))
		var bytes uint64
		if _, e := fmt.Sscanf(size, "%d", &bytes); e == nil {
			return bytes, nil
		}
	}

	// Fallback: use fdisk
	output, err = exec.Command("fdisk", "-l", devicePath).Output()
	if err != nil {
		return 0, fmt.Errorf("cannot get device size: %w", err)
	}

	outputStr := string(output)
	for _, line := range strings.Split(outputStr, "\n") {
		if strings.Contains(line, "bytes") && strings.Contains(line, "sectors") {
			parts := strings.Split(line, ",")
			if len(parts) >= 2 {
				bytesStr := strings.TrimSpace(parts[1])
				bytesStr = strings.TrimSuffix(bytesStr, "bytes")
				bytesStr = strings.TrimSpace(bytesStr)
				var bytes uint64
				if _, e := fmt.Sscanf(bytesStr, "%d", &bytes); e == nil {
					return bytes, nil
				}
			}
		}
	}

	return 0, fmt.Errorf("could not determine device size for %s", devicePath)
}

// IsDDRrescueAvailable checks if ddrescue is installed.
func (l *LinuxImager) IsDDRrescueAvailable() bool {
	return l.ddrescueAvailable()
}

// ddrescueAvailable checks if ddrescue is installed (internal).
func (l *LinuxImager) ddrescueAvailable() bool {
	_, err := exec.LookPath("ddrescue")
	return err == nil
}

// compressImage compresses an image file using the specified algorithm.
func (l *LinuxImager) compressImage(inputPath string, compress CompressionType) (string, error) {
	var outputPath string

	switch compress {
	case CompressionGzip:
		outputPath = inputPath + ".gz"
	case CompressionXZ:
		outputPath = inputPath + ".xz"
	default:
		return inputPath, nil
	}

	cmd := exec.Command("gzip", "-c", inputPath)

	output, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("error creating compressed file: %w", err)
	}
	defer output.Close()

	input, err := os.Open(inputPath)
	if err != nil {
		return "", fmt.Errorf("error opening input file: %w", err)
	}
	defer input.Close()

	cmd.Stdin = input
	cmd.Stdout = output
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Remove(outputPath)
		return "", fmt.Errorf("error compressing image: %w", err)
	}

	return outputPath, nil
}
