package network

import "testing"


func TestParseDarwinStats(t *testing.T) {
	output := `Name Mtu Network Address Ipkts Ierrs Ibytes Opkts Oerrs OBytes Coll
en0 1500 <Link> aa:bb:cc:dd:ee:ff 1000 2 500000 800 1 300000 0`

	stats, err := parseDarwinStats(output, "en0")
	if err != nil {
		t.Fatalf("parseDarwinStats(): %v", err)
	}

	if stats.RXPackets != 1000 {
		t.Errorf("expected 1000 RX packets, got %d", stats.RXPackets)
	}

	if stats.RXBytes != 500000 {
		t.Errorf("expected 500000 RX bytes got %d", stats.RXBytes)
	}

}


func TestParseDarwinStatsMissingInterface(t *testing.T) {

	output := `Name Mtu Network Address Ipkts Ierrs Ibytes Opkts Oerrs OBytes Coll`

	_ , err := parseDarwinStats(output, "en0")
	if err == nil {
		t.Fatal("expected error for missing interface")
	}
}
