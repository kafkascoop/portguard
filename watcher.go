package main
import (
	"fmt"
	"time"
)

func WatchPorts() {
	prev := GetPorts() // 👈 initialize first snapshot

	fmt.Println("Watching ports...")

	for {
		time.Sleep(5 * time.Second)

		current := GetPorts()

		// NEW opened ports
		for port := range current {
			if !prev[port] {
				fmt.Println("[+] New port opened:", port)
			}
		}

		// CLOSED ports
		for port := range prev {
			if !current[port] {
				fmt.Println("[-] Port closed:", port)
			}
		}

		prev = current
	}
}
