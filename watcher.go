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

		// NEW ports
for key, info := range current {
	if _, exists := prev[key]; !exists {
		fmt.Printf("[+] %s %s\n", strings.ToUpper(info.Protocol), info.Port)
	}
}

// CLOSED ports
for key, info := range prev {
	if _, exists := current[key]; !exists {
		fmt.Printf("[-] %s %s\n", strings.ToUpper(info.Protocol), info.Port)
	}
}

		prev = current
	}
}
