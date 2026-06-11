// Package imager provides forensic disk imaging capabilities.
// It creates bit-for-bit copies of USB devices with support for
// compression, verification, and error handling via ddrescue.
package imager

import (
	"github.com/incainsider/forensicUSB/internal/models"
)

// CompressionType defines the compression algorithm to use.
type CompressionType string

const (
	// CompressionNone creates an uncompressed raw image.
	CompressionNone CompressionType = "none"
	// CompressionGzip compresses the image using gzip.
	CompressionGzip CompressionType = "gzip"
	// CompressionXZ compresses the image using xz.
	CompressionXZ CompressionType = "xz"
)

// Imager defines the interface for creating forensic disk images.
type Imager interface {
	// CreateImage creates a raw forensic image of the device.
	CreateImage(device *models.Device, outputPath string, compress CompressionType, verify bool) (*models.ImageMetrics, error)

	// CreateImageDDRescue creates an image using ddrescue for better error handling.
	CreateImageDDRescue(device *models.Device, outputPath string, logFile string) (*models.ImageMetrics, error)

	// VerifyImage verifies an existing image against the source device.
	VerifyImage(device *models.Device, imagePath string) (bool, error)

	// CalculateChecksum computes the checksum of an image file.
	CalculateChecksum(imagePath, algorithm string) (string, error)

	// GetDeviceSize returns the exact size of a device in bytes.
	GetDeviceSize(devicePath string) (uint64, error)

	// IsDDRrescueAvailable checks if ddrescue is installed.
	IsDDRrescueAvailable() bool
}

// Factory creates platform-appropriate Imager instances.
type Factory struct{}

// NewImager creates the appropriate Imager for the current platform.
func (f *Factory) NewImager() Imager {
	return &LinuxImager{}
}
