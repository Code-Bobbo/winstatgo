// +build windows

package collector

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// NetworkCollector collects network metrics on Windows.
type NetworkCollector struct {
	BaseCollector
	lastStats  map[int]netStats
	lastTime   time.Time
	mu         sync.RWMutex
}

type netStats struct {
	inBytes  uint64
	outBytes uint64
}

// NewNetworkCollector creates a new network collector.
func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{
		BaseCollector: *NewBaseCollector("network"),
		lastStats:     make(map[int]netStats),
	}
}

// Collect collects network metrics.
func (n *NetworkCollector) Collect(ctx context.Context) ([]Metric, error) {
	now := time.Now()
	n.mu.Lock()
	defer n.mu.Unlock()

	var metrics []Metric
	var totalUpSpeed, totalDownSpeed float64

	// Get network interfaces
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	for _, iface := range ifaces {
		// Get interface statistics using GetIfEntry
		row, err := getIfEntry(iface.Index)
		if err != nil {
			continue
		}

		// Skip loopback (type 24)
		if row.Type == 24 {
			continue
		}

		// Skip interfaces with no traffic
		if row.InOctets == 0 && row.OutOctets == 0 {
			continue
		}

		idx := iface.Index
		currentStats := netStats{
			inBytes:  uint64(row.InOctets),
			outBytes: uint64(row.OutOctets),
		}

		if lastStats, ok := n.lastStats[idx]; ok && !n.lastTime.IsZero() {
			elapsed := now.Sub(n.lastTime).Seconds()
			if elapsed > 0 {
				// Calculate difference, handling potential counter wrap
				inDiff := int64(currentStats.inBytes) - int64(lastStats.inBytes)
				outDiff := int64(currentStats.outBytes) - int64(lastStats.outBytes)

				// Count non-negative differences (negative means counter wrapped or reset)
				if inDiff >= 0 {
					downSpeed := float64(inDiff) / elapsed
					// Sanity check: ignore unrealistic speeds (> 10GB/s)
					if downSpeed < 10*1024*1024*1024 {
						totalDownSpeed += downSpeed
					}
				}
				if outDiff >= 0 {
					upSpeed := float64(outDiff) / elapsed
					// Sanity check: ignore unrealistic speeds (> 10GB/s)
					if upSpeed < 10*1024*1024*1024 {
						totalUpSpeed += upSpeed
					}
				}
			}
		}

		n.lastStats[idx] = currentStats
	}

	// Return total speeds from all interfaces
	metrics = append(metrics,
		Metric{
			Type:      MetricNetwork,
			Name:      "upload_speed",
			Value:     totalUpSpeed,
			Unit:      "B/s",
			Timestamp: now,
		},
		Metric{
			Type:      MetricNetwork,
			Name:      "download_speed",
			Value:     totalDownSpeed,
			Unit:      "B/s",
			Timestamp: now,
		},
	)

	n.lastTime = now
	return metrics, nil
}

// MIB_IFROW represents a row in the interface table
type MIB_IFROW struct {
	Name            [256]uint16
	Index           uint32
	Type            uint32
	Mtu             uint32
	Speed           uint32
	PhysAddrLen     uint32
	PhysAddr        [8]byte
	AdminStatus     uint32
	OperStatus      uint32
	LastChange      uint32
	InOctets        uint32
	InUcastPkts     uint32
	InNUcastPkts    uint32
	InDiscards      uint32
	InErrors        uint32
	InUnknownProtos uint32
	OutOctets       uint32
	OutUcastPkts    uint32
	OutNUcastPkts   uint32
	OutDiscards     uint32
	OutErrors       uint32
	OutQLen         uint32
	DescrLen        uint32
	Descr           [256]byte
}

var (
	iphlpapi       = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetIfEntry = iphlpapi.NewProc("GetIfEntry")
)

// getIfEntry retrieves interface statistics for a specific interface
func getIfEntry(index int) (*MIB_IFROW, error) {
	var row MIB_IFROW
	row.Index = uint32(index)

	ret, _, _ := procGetIfEntry.Call(uintptr(unsafe.Pointer(&row)))
	if ret != 0 {
		return nil, fmt.Errorf("GetIfEntry failed: %d", ret)
	}

	return &row, nil
}
