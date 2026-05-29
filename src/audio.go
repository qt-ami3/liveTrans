package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// sinkNameByDescription returns the PipeWire/PulseAudio sink name whose
// human-readable description matches want, or an error if none is found.
// Sink names (e.g. alsa_output.pci-...__Speaker__sink) are what paplay's
// --device expects, while descriptions are the friendly strings shown to users.
func sinkNameByDescription(want string) (string, error) {
	out, err := exec.Command("pactl", "list", "sinks").Output()
	if err != nil {
		return "", fmt.Errorf("pactl list sinks: %w", err)
	}

	var name string
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "Name:"):
			name = strings.TrimSpace(strings.TrimPrefix(trimmed, "Name:"))
		case strings.HasPrefix(trimmed, "Description:"):
			desc := strings.TrimSpace(strings.TrimPrefix(trimmed, "Description:"))
			if desc == want {
				return name, nil
			}
		}
	}
	return "", fmt.Errorf("no sink with description %q", want)
}
