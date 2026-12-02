package network

import (
	"context"
	"fmt"

	"github.com/vishvananda/netlink"
)

func ListRoutes(ctx context.Context) ([]RouteInfo, error) {
	routes, err := netlink.RouteList(nil, netlink.FAMILY_ALL)
	if err != nil {
		return nil, fmt.Errorf("retrieve routes: %w", err)
	}

	routeInfos := make([]RouteInfo, 0, len(routes))

	for _, route := range routes {
		routeInfo := RouteInfo{
			Gateway: "",
			Flags:   fmt.Sprintf("%d", route.Flags),
		}

		if route.Dst != nil {
			routeInfo.Destination = route.Dst.String()
		} else {
			routeInfo.Destination = "default"
		}

		if route.Gw != nil {
			routeInfo.Gateway = route.Gw.String()
		}

		if route.LinkIndex > 0 {
			link, err := netlink.LinkByIndex(route.LinkIndex)
			if err != nil {
				return nil, fmt.Errorf(
					"resolve interface index %d: %w",
					route.LinkIndex,
					err,
				)
			}

			routeInfo.Interface = link.Attrs().Name
		}

		routeInfos = append(routeInfos, routeInfo)

	}

	return routeInfos, nil

}
