package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pratik1992/netprobe/internal/diagnostics"
)

func runDiagnostics() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: netprobe diagnose <hostname> <remoteAddr>")
		os.Exit(1)
	}

	hostname := os.Args[2]
	remoteAddr := os.Args[3]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	result, err := diagnostics.Run(ctx, hostname, remoteAddr)
	if err != nil {
		log.Fatal(err)
	}

	printDiagnostics(result)
}

func printDiagnostics(result *diagnostics.Result) {

	fmt.Println("\n========== NETPROBE DIAGNOSTICS ==========")

	fmt.Println("\n[NETWORK INTERFACES]")
	for _, iface := range result.Interfaces {
		status := "DOWN"
		if iface.IsUp {
			status = "UP"
		}

		fmt.Printf("Interface : %s\n", iface.Name)
		fmt.Printf("Status    : %s\n", status)
		fmt.Printf("MTU       : %d\n", iface.MTU)

		for _, addr := range iface.Addresses {
			fmt.Printf("Address   : %s\n", addr)
		}

		fmt.Println()
	}

	// DNS
	fmt.Println("[ DNS DIAGNOSTICS ]")
	fmt.Printf("Hostname  : %s\n", result.DNS.Host)
	fmt.Printf("Status    : %s\n", result.DNS.Status)
	fmt.Printf("Resolved  : %s\n", result.DNS.ResolvedIP)
	fmt.Printf("Latency   : %s\n", result.DNS.LookupLatency)

	if result.DNS.Error != "" {
		fmt.Printf("Error     : %s\n", result.DNS.Error)
	}

	// TCP
	fmt.Println("\n[ TCP CONNECTIVITY ]")
	fmt.Printf("Target    : %s\n", result.TCP.Target)
	fmt.Printf("Status    : %s\n", result.TCP.Status)
	fmt.Printf("Latency   : %s\n", result.TCP.ConnectionLatency)

	if result.TCP.Error != "" {
		fmt.Printf("Error     : %s\n", result.TCP.Error)
	}

	// Overall
	fmt.Println("\n[ OVERALL RESULT ]")
	fmt.Printf("Connectivity: %s\n", result.Overall.Connectivity)

	fmt.Println("==========================================")

}
