package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func ScanPorts() {
	cmd := exec.Command("ss", "-tuln")

	output, err := cmd.Output()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		if strings.Contains(line, "LISTEN") {
			fmt.Println(line)
		}
	}
}
