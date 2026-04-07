package main

import (
	"os/exec"
	"strings"
)

func GetPorts() map[string]bool {
	cmd := exec.Command("ss", "-tuln")
	output, _ := cmd.Output()

	lines := strings.Split(string(output), "\n")
	ports := make(map[string]bool)

	for _, line := range lines {
		if strings.Contains(line, "LISTEN") {
			parts := strings.Fields(line)

			if len(parts) > 4 {
				ports[parts[4]] = true
			}
		}
	}

	return ports
}
