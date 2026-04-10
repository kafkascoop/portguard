package main

import (
	"os/exec"
	"strings"
)

type PortInfo struct {
	Protocol string
	Port     string
}

func GetPorts() map[string]PortInfo {
	cmd := exec.Command("ss", "-tuln")
	output, _ := cmd.Output()

	lines := strings.Split(string(output), "\n")
	ports := make(map[string]PortInfo)

	for _, line := range lines {
		if strings.Contains(line, "LISTEN") {
			parts := strings.Fields(line)

			if len(parts) > 4 {
				protocol := parts[0] // tcp / udp
				address := parts[4]  // 0.0.0.0:8000

				// extract port
				split := strings.Split(address, ":")
				port := split[len(split)-1]

				key := protocol + ":" + port

				ports[key] = PortInfo{
					Protocol: protocol,
					Port:     port,
				}
			}
		}
	}

	return ports
}
