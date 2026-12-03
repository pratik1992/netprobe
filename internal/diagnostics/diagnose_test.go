package diagnostics

import (
	"context"
	"net"
	"testing"
	"time"
)

func startTestServer(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start test server: %v", err)
	}

	t.Cleanup(func() {
		listener.Close()
	})

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	return listener
}

func TestRunSuccessfulDiagnostics(t *testing.T) {
	listener := startTestServer(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	result, err := Run(ctx, "localhost", listener.Addr().String())
	if err != nil {
		t.Fatalf("Run() returned unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected diagnostics result, got nil")
	}

	// Verify interface discovery.
	if len(result.Interfaces) == 0 {
		t.Error("expected at least one network interface")
	}

	// Verify DNS.
	if result.DNS.Status != "SUCCESS" {
		t.Errorf("expected DNS SUCCESS, got %s: %s",
			result.DNS.Status, result.DNS.Error)
	}

	// Verify TCP.
	if result.TCP.Status != "SUCCESS" {
		t.Errorf("expected TCP SUCCESS, got %s: %s",
			result.TCP.Status, result.TCP.Error)
	}

	// Verify overall connectivity.
	if result.Overall.Connectivity != "HEALTHY" {
		t.Errorf("expected HEALTHY, got %s",
			result.Overall.Connectivity)
	}
}

func TestTCPRunsWhenDNSFails(t *testing.T) {
	listener := startTestServer(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	result, err := Run(
		ctx,
		"this-domain-should-not-exist.invalid",
		listener.Addr().String(),
	)
	if err != nil {
		t.Fatalf("Run() returned unexpected error: %v", err)
	}

	if result.DNS.Status != "FAILED" {
		t.Errorf("expected DNS FAILED, got %s", result.DNS.Status)
	}

	// TCP must still run even though DNS failed.
	if result.TCP.Status != "SUCCESS" {
		t.Errorf("expected TCP SUCCESS despite DNS failure, got %s: %s",
			result.TCP.Status, result.TCP.Error)
	}

	if result.Overall.Connectivity != "DEGRADED" {
		t.Errorf("expected DEGRADED, got %s",
			result.Overall.Connectivity)
	}
}
