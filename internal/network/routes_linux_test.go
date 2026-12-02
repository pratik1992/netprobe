package network

import (
	"context"
	"testing"
)

func TestListRoutes(t *testing.T) {
	ctx := context.Background()

	routes, err := ListRoutes(ctx)

	if err != nil {
		t.Fatalf("ListRoutes() returned error: %v", err)
	}

	if routes == nil {
		t.Fatal("expected routes slice, got nil")
	}

	for _, route := range routes {
		if route.Destination == "" {
			t.Error("route has empty destination")
		}
	}

}
