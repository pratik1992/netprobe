package network

import (
	"net"
)

type InterfaceInfo struct {
	Name         string
	MTU          int
	HardwareAddr string
	Flags        string
	IsUp         bool
	Addresses    []string
}

func ListInterfaces() ([]InterfaceInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var interfaceInfos []InterfaceInfo

	for _, iface := range interfaces {

		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}

		var addressStrings []string

		for _, addr := range addresses {
			addressStrings = append(addressStrings, addr.String())
		}

		interfaceInfo := InterfaceInfo{
			Name:         iface.Name,
			MTU:          iface.MTU,
			HardwareAddr: iface.HardwareAddr.String(),
			Flags:        iface.Flags.String(),
			IsUp:         iface.Flags&net.FlagUp != 0,
			Addresses:    addressStrings,
		}

		interfaceInfos = append(interfaceInfos, interfaceInfo)
	}

	return interfaceInfos, nil
}
