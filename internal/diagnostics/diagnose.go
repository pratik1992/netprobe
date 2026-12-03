package diagnostics

import (
	"context"
	"time"

	"github.com/pratik1992/netprobe/internal/dns"
	"github.com/pratik1992/netprobe/internal/network"
	"github.com/pratik1992/netprobe/internal/tcp"
)

type DNSInfo struct {
	Host          string
	Status        string
	ResolvedIP    string
	LookupLatency time.Duration
	Error         string
}

type TCPInfo struct {
	Target            string
	Status            string
	ConnectionLatency time.Duration
	Error             string
}

type OverallResult struct {
	Connectivity string
}

type Result struct {
	Interfaces      []network.InterfaceInfo
	DNS             DNSInfo
	TCP             TCPInfo
	Overall         OverallResult
	InterfacesError string
}

func Run(ctx context.Context, hostname string, address string) (*Result, error) {

	result := &Result{}

	// 1. Network interfaces
	interfaces, err := network.ListInterfaces()
	if err != nil {
		result.InterfacesError = err.Error()
	} else {
		result.Interfaces = interfaces
	}

	// 2. DNS Diagnostics
	start := time.Now()
	ips, err := dns.Resolve(ctx, hostname)
	result.DNS.Host = hostname
	result.DNS.LookupLatency = time.Since(start)

	if err != nil {
		result.DNS.Status = "FAILED"
		result.DNS.Error = err.Error()
	} else {
		result.DNS.Status = "SUCCESS"
		if len(ips) > 0 {
			result.DNS.ResolvedIP = ips[0].IP.String()
		}
	}

	// 3. TCP diganostic
	result.TCP.Target = address

	latency, remoteAddr, err := tcp.Probe(ctx, address)

	if err != nil {
		result.TCP.Status = "FAILED"
		result.TCP.Error = err.Error()
	} else {
		result.TCP.Status = "SUCCESS"
		result.TCP.ConnectionLatency = latency
		result.TCP.Target = remoteAddr
	}

	// 4 Overall status
	if result.DNS.Status == "SUCCESS" && result.TCP.Status == "SUCCESS" {
		result.Overall.Connectivity = "HEALTHY"
	} else {
		result.Overall.Connectivity = "DEGRADED"
	}

	return result, nil
}
