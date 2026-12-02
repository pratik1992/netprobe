package main

import (
	"fmt"
	"os"

	"github.com/pratik1992/netprobe/internal/network"
)

func runStats() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: netprobe stats <interface>")
		return
	}

	interfaceName := os.Args[2]

	stats, err := network.GetNetworkStats(interfaceName)
	if err != nil {
		fmt.Printf("Failed to retrieve statistics: %v\n", err)
		return
	}

	fmt.Printf("\nInterface: %s\n", stats.Interface)
	fmt.Println("-------------------------------")
	fmt.Printf("RX Bytes:   %d\n", stats.RXBytes)
	fmt.Printf("TX Bytes:   %d\n", stats.TXBytes)
	fmt.Printf("RX Packets: %d\n", stats.RXPackets)
	fmt.Printf("TX Packets: %d\n", stats.TXPackets)
	fmt.Printf("RX Errors:  %d\n", stats.RXErrors)
	fmt.Printf("TX Errors:  %d\n", stats.TXErrors)
	fmt.Printf("RX Dropped: %d\n", stats.RXDropped)
	fmt.Printf("TX Dropped: %d\n", stats.TXDropped)
}
