package network

import "testing"

const sampleRouteOutput = `
Routing tables

Internet:

Destination			Gateway			Flags 		Netif Expire
default				192.168.29.1	UGScg		en0
127                	127.0.0.1       UCS         lo0
192.168.29          link#14         UCS         en0
`

func TestParseRoute(t *testing.T) {
	routes := parseRoutes(sampleRouteOutput)

	if len(routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(routes))
	}

	defaultRoute := routes[0]

	if defaultRoute.Destination != "default" {
        t.Errorf("expected destination default, got %s", defaultRoute.Destination)
    }

    if defaultRoute.Gateway != "192.168.29.1" {
        t.Errorf("expected gateway 192.168.29.1, got %s", defaultRoute.Gateway)
    }

    if defaultRoute.Flags != "UGScg" {
        t.Errorf("expected flags UGScg, got %s", defaultRoute.Flags)
    }

	if defaultRoute.Interface != "en0" {
        t.Errorf("expected interface en0, got %s", defaultRoute.Interface)
    }
}