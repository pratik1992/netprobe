package network

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func GetNetworkStats(interfaceName string) (NetworkStats, error) {
	stats := NetworkStats{
		Interface: interfaceName,
	}

	basePath := filepath.Join(
		"/sys/class/net",
		interfaceName,
		"statistics",
	)

	counters := map[string]*uint64{
		"rx_bytes":   &stats.RXBytes,
		"tx_bytes":   &stats.TXBytes,
		"rx_packets": &stats.RXPackets,
		"tx_packets": &stats.TXPackets,
		"rx_errors":  &stats.RXErrors,
		"tx_errors":  &stats.TXErrors,
		"rx_dropped": &stats.RXDropped,
		"tx_dropped": &stats.TXDropped,
	}

	for name, value := range counters {
		data, err := os.ReadFile(filepath.Join(basePath, name))
		if err != nil {
			return NetworkStats{}, fmt.Errorf("read %s: %w", name, err)
		}

		counter, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
		if err != nil {
			return NetworkStats{}, fmt.Errorf(
				"parse %s: %w", name, err,
			)
		}

		*value = counter

	}

	return stats, nil
}
