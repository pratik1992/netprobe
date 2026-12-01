package main

import (
	"fmt"
	"log"
	"github.com/pratik1992/netprobe/internal/network"
) 

func main() {
	fmt.Println("NetProbe - Linux Network Diagnostics")
	fmt.Println("Version: 0.1.0")

	fmt.Println()


	interfaces,err := network.ListInterfaces()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Network Interfaces:")

	for _,iface := range interfaces {
		fmt.Printf("\nInterface: %s\n", iface.Name)
		fmt.Printf(" MTU: %d\n", iface.MTU)
		fmt.Printf(" MAC: %s\n", iface.HardwareAddr)
		fmt.Printf(" Flags: %s\n", iface.Flags)
		fmt.Printf(" UP: %t\n", iface.IsUp)

		for _, addr := range iface.Addresses {
			fmt.Printf(" IP: %s\n",addr)
		}
	}
}