// +build windows

package collector

import (
	"context"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// MemoryCollector collects memory metrics on Windows.
type MemoryCollector struct {
	BaseCollector
}

// NewMemoryCollector creates a new memory collector.
func NewMemoryCollector() *MemoryCollector {
	return &MemoryCollector{
		BaseCollector: *NewBaseCollector("memory"),
	}
}

// Collect collects memory metrics.
func (m *MemoryCollector) Collect(ctx context.Context) ([]Metric, error) {
	stats, err := getMemoryStatus()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	metrics := []Metric{
		{
			Type:      MetricMemory,
			Name:      "usage_percent",
			Value:     float64(stats.MemoryLoad),
			Unit:      "%",
			Timestamp: now,
		},
		{
			Type:      MetricMemory,
			Name:      "total",
			Value:     float64(stats.TotalPhys),
			Unit:      "B",
			Timestamp: now,
		},
		{
			Type:      MetricMemory,
			Name:      "available",
			Value:     float64(stats.AvailPhys),
			Unit:      "B",
			Timestamp: now,
		},
		{
			Type:      MetricMemory,
			Name:      "used",
			Value:     float64(stats.TotalPhys - stats.AvailPhys),
			Unit:      "B",
			Timestamp: now,
		},
		{
			Type:      MetricMemory,
			Name:      "page_file_total",
			Value:     float64(stats.TotalPageFile),
			Unit:      "B",
			Timestamp: now,
		},
		{
			Type:      MetricMemory,
			Name:      "page_file_used",
			Value:     float64(stats.TotalPageFile - stats.AvailPageFile),
			Unit:      "B",
			Timestamp: now,
		},
	}

	return metrics, nil
}

// GetStats returns detailed memory statistics.
func (m *MemoryCollector) GetStats() (*MemoryStats, error) {
	status, err := getMemoryStatus()
	if err != nil {
		return nil, err
	}

	return &MemoryStats{
		Total:        status.TotalPhys,
		Used:         status.TotalPhys - status.AvailPhys,
		Available:    status.AvailPhys,
		Usage:        float64(status.MemoryLoad),
		PageFile:     status.TotalPageFile - status.AvailPageFile,
		VirtualTotal: status.TotalVirtual,
		VirtualUsed:  status.TotalVirtual - status.AvailVirtual,
	}, nil
}

// MEMORYSTATUSEX is the Windows structure for memory status.
type MEMORYSTATUSEX struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var (
	kernel32            = windows.NewLazySystemDLL("kernel32.dll")
	globalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

func getMemoryStatus() (*MEMORYSTATUSEX, error) {
	var status MEMORYSTATUSEX
	status.Length = uint32(unsafe.Sizeof(status))

	ret, _, err := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status)))
	if ret == 0 {
		return nil, fmt.Errorf("GlobalMemoryStatusEx failed: %v", err)
	}

	return &status, nil
}

// FormatBytes formats bytes into human-readable string.
func FormatBytes(bytes uint64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/TB)
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// FormatSpeed formats bytes per second into MB/s string.
func FormatSpeed(bytesPerSec uint64) string {
	const MB = 1024 * 1024
	return fmt.Sprintf("%.1fM", float64(bytesPerSec)/MB)
}
