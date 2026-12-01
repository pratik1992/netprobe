package dns

import (
	"context"
	"net"
)

func Resolve(ctx context.Context, hostname string) ([]net.IPAddr, error) {

	resolver := &net.Resolver{}

	ips, err := resolver.LookupIPAddr(ctx, hostname)

	if err != nil {
		return nil, err
	}

	return ips, nil

}
