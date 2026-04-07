package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: portguard [scan|watch]")
		return
	}

	command := os.Args[1]

	if command == "scan" {
		fmt.Println("Scanning ports...")
		ScanPorts()
	} else if command == "watch" {
		fmt.Println("Watching ports...")
		WatchPorts()
	} else {
		fmt.Println("Unknown command")
	}
}


