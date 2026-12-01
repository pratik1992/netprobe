package network

import "strings"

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
			Gateway: fields[1],
			Flags: fields[2],
			Interface: fields[3],
		}

		routes = append(routes, route)
	}
	return routes
}