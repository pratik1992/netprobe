package dns

import (
	"context"
	"testing"
	"time"
)

func TestResolver(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	ips, err := Resolve(ctx, "google.com")

	if err != nil {
		t.Fatalf("DNS resolution failed: %v", err)
	}

	if len(ips) == 0 {
		t.Fatal("expected at least one IP address")
	}
}
