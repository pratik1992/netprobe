package network

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func GetNetworkStats(interfaceName string) (NetworkStats, error) {
	cmd := exec.Command("netstat", "-ibn")

	output, err := cmd.Output()
	if err != nil {
		return NetworkStats{}, fmt.Errorf("execute netstat: %w", err)
	}

	return parseDarwinStats(string(output), interfaceName)

}

func parseDarwinStats(output, interfaceName string) (NetworkStats, error) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)

		// Expected cols
		// Name MTU Network Address Ipkts, Ierrs, Ibytes
		// Opkts Oerrs Obytes Coll

		if len(fields) < 10 || fields[0] != interfaceName {
			continue
		}

		values := make([]uint64, 6)

		indices := []int{4, 5, 6, 7, 8, 9}

		for i, index := range indices {
			value, err := strconv.ParseUint(fields[index], 10, 64)
			if err != nil {
				return NetworkStats{}, fmt.Errorf("parse %s counter: %w", interfaceName, err)
			}

			values[i] = value

		}

		return NetworkStats{
			Interface: interfaceName,
			RXPackets: values[0],
			RXErrors:  values[1],
			RXBytes:   values[2],
			TXPackets: values[3],
			TXErrors:  values[4],
			TXBytes:   values[5],
		}, nil
	}

	return NetworkStats{}, fmt.Errorf(
		"interface %q not found in netstat output", interfaceName,
	)

}
