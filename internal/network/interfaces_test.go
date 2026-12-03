package network

import "testing"

func TestListInterfaces(t *testing.T) {
	interfaces, err := ListInterfaces()

	if err != nil {
		t.Fatalf("ListInterfaces() returned error: %v", err)
	}

	if len(interfaces) == 0 {
		t.Fatal("expected at least one network interface ")
	}

	for _, iface := range interfaces {
		if iface.Name == "" {
			t.Error("interface name should not be empty ")
		}

		if iface.MTU <= 0 {
			t.Errorf("invalid MTU for interface %s", iface.Name)
		}

		if iface.Flags == "" {
			t.Errorf("flags should not be empty for interface %s", iface.Name)
		}
	}
}
