package tcp

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestProbe(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		t.Fatalf("Failed to start listener: %v", err)
	}

	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err == nil {
			defer conn.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	latency, remoteAddr, err := Probe(ctx, listener.Addr().String())

	if err != nil {
		t.Fatalf("Probe() failed: %v", err)
	}

	if latency < 0 {
		t.Errorf("expected non-negative latency, got %v", latency)
	}

	if remoteAddr == "" {
		t.Error("expected a remote address")
	}
}
