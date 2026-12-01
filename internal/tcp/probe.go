package tcp

import (
	"context"
	"net"
	"time"
)

func Probe(ctx context.Context, address string) (time.Duration, string, error) {

	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	start := time.Now()

	conn, err := dialer.DialContext(ctx, "tcp", address)

	if err != nil {
		return 0, "", err
	}

	defer conn.Close()

	latency := time.Since(start)

	remoteAddr := conn.RemoteAddr().String()

	return latency, remoteAddr, nil

}
