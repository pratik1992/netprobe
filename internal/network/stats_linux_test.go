package network

import (
	"net"
	"testing"
)

func TestGetNetworkStats(t *testing.T) {
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces(): %v", err)
	}

	if len(interfaces) == 0 {
		t.Skip("no network interfaces available")
	}

	stats, err := GetNetworkStats(interfaces[0].Name)
	if err != nil {
		t.Fatalf("GetNetworkStats(): %v", err)
	}

	if stats.Interface != interfaces[0].Name {
		t.Errorf("expected interface %q, got %q",
			interfaces[0].Name, stats.Interface)

	}

}

func TestGetNetworkStatsInvalidInterface(t *testing.T) {
	_, err := GetNetworkStats("netprobe-invalid-interface")
	if err == nil {
		t.Fatal("expected error for nonexistent interface")
	}
}
