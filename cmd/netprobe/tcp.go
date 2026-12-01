package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/pratik1992/netprobe/internal/tcp"
)

func runTCP() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: netprobe tcp <host:port>")
		os.Exit(1)
	}

	address := os.Args[2]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	latency, remoteAddr, err := tcp.Probe(ctx,address)

	if err != nil {
		fmt.Println("Connection failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n TCP Connectivity")
	fmt.Println("-------------------")
	fmt.Println("Target:", address)
	fmt.Println("Status: Connected")
	fmt.Println("Remote Address:", remoteAddr)
    fmt.Println("Connection Latency:", latency)
}