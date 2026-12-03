package network

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func ListRoutes(ctx context.Context) ([]RouteInfo, error) {

	cmd := exec.CommandContext(ctx, "netstat", "-rn", "-f", "inet")
	output, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("execute netstat: %w", err)
	}

	return parseRoutes(string(output)), nil
}

func parseRoutes(output string) []RouteInfo {
	lines := strings.Split(output, "\n")

	routes := make([]RouteInfo, 0, len(lines))

	for _, line := range lines {
		fields := strings.Fields(line)

		// Skip headers and incomplete lines.
		if len(fields) < 4 || fields[0] == "Destination" {
			continue
		}

		route := RouteInfo{
			Destination: fields[0],
			Gateway:     fields[1],
			Flags:       fields[2],
			Interface:   fields[3],
		}

		routes = append(routes, route)
	}
	return routes
}
