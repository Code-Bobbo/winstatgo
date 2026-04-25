// Package collector provides system metrics collection for WinStatGo.
// It includes collectors for network, CPU, memory, and temperature metrics.
package collector

import (
	"context"
	"time"
)

// MetricType represents the type of metric being collected.
type MetricType string

const (
	MetricNetwork     MetricType = "network"
	MetricCPU         MetricType = "cpu"
	MetricMemory      MetricType = "memory"
	MetricTemperature MetricType = "temperature"
	MetricGPU         MetricType = "gpu"
)

// Metric represents a single collected metric.
type Metric struct {
	Type      MetricType
	Name      string
	Value     float64
	Unit      string
	Timestamp time.Time
}

// NetworkStats holds network statistics.
type NetworkStats struct {
	InterfaceName string
	UploadSpeed   uint64 // bytes per second
	DownloadSpeed uint64 // bytes per second
	UploadTotal   uint64 // total bytes uploaded
	DownloadTotal uint64 // total bytes downloaded
}

// CPUStats holds CPU statistics.
type CPUStats struct {
	Usage      float64 // percentage 0-100
	CoreCount  int
	CoreUsages []float64 // per-core usage
	Frequency  float64   // MHz
}

// MemoryStats holds memory statistics.
type MemoryStats struct {
	Total       uint64  // total bytes
	Used        uint64  // used bytes
	Available   uint64  // available bytes
	Usage       float64 // percentage 0-100
	PageFile    uint64  // page file usage
	VirtualTotal uint64 // virtual memory total
	VirtualUsed  uint64 // virtual memory used
}

// TemperatureStats holds temperature statistics.
type TemperatureStats struct {
	CPU    float64 // Celsius
	GPU    float64 // Celsius
	Disk   float64 // Celsius
	Motherboard float64 // Celsius
}

// GPUStats holds GPU statistics.
type GPUStats struct {
	Name        string
	Usage       float64 // percentage 0-100
	MemoryUsed  uint64  // bytes
	MemoryTotal uint64  // bytes
	Temperature float64 // Celsius
}

// Collector is the interface for all metric collectors.
type Collector interface {
	// Name returns the collector name.
	Name() string

	// Collect collects and returns metrics.
	Collect(ctx context.Context) ([]Metric, error)

	// Start starts the collector (for continuous collection).
	Start(ctx context.Context) error

	// Stop stops the collector.
	Stop() error

	// IsRunning returns whether the collector is running.
	IsRunning() bool
}

// CollectorOption is a function that configures a collector.
type CollectorOption func(interface{})

// BaseCollector provides common functionality for all collectors.
type BaseCollector struct {
	name    string
	running bool
	stopCh  chan struct{}
}

// Name returns the collector name.
func (b *BaseCollector) Name() string {
	return b.name
}

// IsRunning returns whether the collector is running.
func (b *BaseCollector) IsRunning() bool {
	return b.running
}

// Start starts the collector.
func (b *BaseCollector) Start() error {
	b.running = true
	b.stopCh = make(chan struct{})
	return nil
}

// Stop stops the collector.
func (b *BaseCollector) Stop() error {
	b.running = false
	if b.stopCh != nil {
		close(b.stopCh)
	}
	return nil
}

// StopChan returns the stop channel.
func (b *BaseCollector) StopChan() <-chan struct{} {
	return b.stopCh
}

// NewBaseCollector creates a new base collector.
func NewBaseCollector(name string) *BaseCollector {
	return &BaseCollector{
		name:   name,
		stopCh: make(chan struct{}),
	}
}
