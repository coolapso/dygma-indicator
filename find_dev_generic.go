//go:build !darwin

package main

import "go.bug.st/serial/enumerator"

func findKeyboardDev() (string, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return "", err
	}

	if len(ports) == 0 {
		return "", errNoBoardFound
	}

	for _, port := range ports {
		switch port.VID {
		case "1209", "35EF":
			return port.Name, nil
		}
	}

	return "", errNoBoardFound
}
