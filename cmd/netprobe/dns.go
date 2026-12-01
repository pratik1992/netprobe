package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pratik1992/netprobe/internal/dns"
)

func runDNS() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: netprobe dns <hostname>")
		os.Exit(1)
	}

	hostname := os.Args[2]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	start := time.Now()

	ips, err := dns.Resolve(ctx, hostname)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nDNS Diagnostics")
	fmt.Println("-------------")
	fmt.Println("Hostname:", hostname)

	for _, ip := range ips {
		fmt.Println("IP:", ip.String())
	}

	fmt.Println("Lookup Duration:", time.Since(start))

}
