// +build windows

package collector

import (
	"context"
	"fmt"
	"time"
)

// TemperatureCollector collects hardware temperature metrics on Windows.
// It uses multiple methods to retrieve temperature data:
// 1. WMI queries (MSStorageDriver_ATASMARTDevice, etc.)
// 2. LibreHardwareMonitor (if available)
// 3. OpenHardwareMonitor compatible interfaces
type TemperatureCollector struct {
	BaseCollector
	method     TempMethod
	available  bool
	lastStats  TemperatureStats
}

type TempMethod int

const (
	TempMethodWMI TempMethod = iota
	TempMethodLibreHardware
	TempMethodNone
)

// NewTemperatureCollector creates a new temperature collector.
func NewTemperatureCollector() *TemperatureCollector {
	c := &TemperatureCollector{
		BaseCollector: *NewBaseCollector("temperature"),
		method:       TempMethodNone,
		available:    false,
	}

	// Try to detect available method
	c.detectMethod()

	return c
}

// detectMethod detects which temperature monitoring method is available.
func (t *TemperatureCollector) detectMethod() {
	// Try LibreHardwareMonitor first (most comprehensive)
	if t.checkLibreHardwareMonitor() {
		t.method = TempMethodLibreHardware
		t.available = true
		return
	}

	// Fall back to WMI
	if t.checkWMI() {
		t.method = TempMethodWMI
		t.available = true
		return
	}

	// No method available
	t.method = TempMethodNone
	t.available = false
}

// checkLibreHardwareMonitor checks if LibreHardwareMonitor is available.
func (t *TemperatureCollector) checkLibreHardwareMonitor() bool {
	// Check if LibreHardwareMonitorLib is available
	// This would typically be through a COM interface or a separate process
	// For MVP, we'll implement a basic version

	// TODO: Implement LibreHardwareMonitor integration
	// This could be done via:
	// 1. Running LibreHardwareMonitor as a subprocess
	// 2. Using shared memory/named pipes
	// 3. Implementing a Go wrapper for the library

	return false
}

// checkWMI checks if WMI temperature queries are supported.
func (t *TemperatureCollector) checkWMI() bool {
	// Check if WMI provides temperature data
	// This typically requires administrator privileges

	// WMI classes for temperature:
	// - MSStorageDriver_ATASMARTDevice (disk temperature)
	// - Win32_PerfFormattedData_Counters_ThermalZoneInformation (CPU temperature on some systems)
	// - root\WMI\MSAcpi_ThermalZoneTemperature (ACPI temperature)

	// TODO: Implement WMI check
	return false
}

// IsAvailable returns whether temperature monitoring is available.
func (t *TemperatureCollector) IsAvailable() bool {
	return t.available
}

// GetMethod returns the current temperature monitoring method.
func (t *TemperatureCollector) GetMethod() TempMethod {
	return t.method
}

// Collect collects temperature metrics.
func (t *TemperatureCollector) Collect(ctx context.Context) ([]Metric, error) {
	if !t.available {
		return nil, fmt.Errorf("temperature monitoring not available")
	}

	now := time.Now()

	// Try to get temperature based on method
	stats, err := t.getTemperatures()
	if err != nil {
		return nil, err
	}

	t.lastStats = stats

	metrics := []Metric{}

	if stats.CPU > 0 {
		metrics = append(metrics, Metric{
			Type:      MetricTemperature,
			Name:      "cpu_temp",
			Value:     stats.CPU,
			Unit:      "°C",
			Timestamp: now,
		})
	}

	if stats.GPU > 0 {
		metrics = append(metrics, Metric{
			Type:      MetricTemperature,
			Name:      "gpu_temp",
			Value:     stats.GPU,
			Unit:      "°C",
			Timestamp: now,
		})
	}

	if stats.Disk > 0 {
		metrics = append(metrics, Metric{
			Type:      MetricTemperature,
			Name:      "disk_temp",
			Value:     stats.Disk,
			Unit:      "°C",
			Timestamp: now,
		})
	}

	if stats.Motherboard > 0 {
		metrics = append(metrics, Metric{
			Type:      MetricTemperature,
			Name:      "motherboard_temp",
			Value:     stats.Motherboard,
			Unit:      "°C",
			Timestamp: now,
		})
	}

	return metrics, nil
}

// getTemperatures retrieves temperature data from the configured method.
func (t *TemperatureCollector) getTemperatures() (TemperatureStats, error) {
	switch t.method {
	case TempMethodLibreHardware:
		return t.getLibreHardwareTemps()
	case TempMethodWMI:
		return t.getWMITemps()
	default:
		return TemperatureStats{}, fmt.Errorf("no temperature monitoring method available")
	}
}

// getLibreHardwareTemps gets temperatures from LibreHardwareMonitor.
func (t *TemperatureCollector) getLibreHardwareTemps() (TemperatureStats, error) {
	// TODO: Implement LibreHardwareMonitor integration
	// This would communicate with LibreHardwareMonitor process
	// via shared memory, named pipes, or HTTP API

	return TemperatureStats{}, fmt.Errorf("not implemented")
}

// getWMITemps gets temperatures from WMI.
func (t *TemperatureCollector) getWMITemps() (TemperatureStats, error) {
	// TODO: Implement WMI queries for temperature
	// Use github.com/go-ole/go-ole to query WMI

	return TemperatureStats{}, fmt.Errorf("not implemented")
}

// GetLastStats returns the last collected temperature statistics.
func (t *TemperatureCollector) GetLastStats() TemperatureStats {
	return t.lastStats
}

// Note: For production, you would typically:
// 1. Bundle LibreHardwareMonitor with the application
// 2. Launch it as a subprocess with appropriate permissions
// 3. Communicate via named pipes or shared memory
// 4. Or use a simpler approach: periodically write to a temp file

// Alternative approach: Use OpenHardwareMonitor's WMI provider
// which exposes hardware data through standard WMI classes
