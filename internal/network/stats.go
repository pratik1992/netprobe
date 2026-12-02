package network

type NetworkStats struct {
	Interface string

	RXBytes   uint64
	TXBytes   uint64
	RXPackets uint64
	TXPackets uint64

	RXErrors  uint64
	TXErrors  uint64
	RXDropped uint64
	TXDropped uint64
}
