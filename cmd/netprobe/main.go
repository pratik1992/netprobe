package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("NetProbe - Linux Network Diagnostics")
	fmt.Println("Version: 0.1.0")

	fmt.Println()

	if len(os.Args) < 2 {
		fmt.Println("\nUsage:")
		fmt.Println(" netprobe interfaces")
		fmt.Println(" netprobe dns <hostname>")
		fmt.Println(" netprobe tcp <host:port>")
		fmt.Println(" netprobe routes")
		fmt.Println(" netprobe stats <interface>")
		fmt.Println(" netprobe diagnose <hostname> <host:port>")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "interfaces":
		runInterfaces()

	case "dns":
		runDNS()
	case "tcp":
		runTCP()
	case "routes":
		runRoutes()
	case "stats":
		runStats()
	case "diagnose":
		runDiagnostics()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}

}
