package network

import (
	"context"
	"fmt"
	"os/exec"
)

type RouteInfo struct {
	Destination string
	Gateway string
	Interface string
	Flags string
}


func ListRoutes(ctx context.Context) ([]RouteInfo, error) {

	cmd := exec.CommandContext(ctx, "netstat", "-rn", "-f", "inet")
	output, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("execute netstat: %w", err)
	}

	return parseRoutes(string(output)), nil
}