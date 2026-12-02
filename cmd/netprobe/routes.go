package main

import (
	"context"
	"fmt"
	"time"

	"github.com/pratik1992/netprobe/internal/network"
)

func runRoutes() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	routes, err := network.ListRoutes(ctx)

	if err != nil {
		fmt.Printf("Failed to retrieve routes: %v\n", err)
		return
	}

	for _, route := range routes {
		fmt.Printf(
			"Destination: %-18s Gateway: %-18s Flags: %-8s Interface: %s\n ",
			route.Destination,
			route.Gateway,
			route.Flags,
			route.Interface,
		)
	}
}
