package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"go.sia.tech/core/types"
)

// HostTarget represents a single host  to scan
type HostTarget struct {
	NetAddress string
	PublicKey  types.PublicKey
}

// ParseHostList reads the hosts.txt file and returns a slice of HostTargets
func ParseHostList(filePath string) ([]HostTarget, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open host list: %w", err)
	}
	defer file.Close()

	var targets []HostTarget
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split by space. We expect exactly two parts: Address and PubKey
		parts := strings.Fields(line)
		if len(parts) != 2 {
			fmt.Printf("Warning: Skipping line %d (invalid format)\n", lineNumber)
			continue
		}

		netAddress := parts[0]
		pubKeyStr := parts[1]

		var pubKey types.PublicKey
		if err := pubKey.UnmarshalText([]byte(pubKeyStr)); err != nil {
			fmt.Printf("Warning: Skipping line %d (invalid public key: %v)\n", lineNumber, err)
			continue
		}

		targets = append(targets, HostTarget{
			NetAddress: netAddress,
			PublicKey:  pubKey,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	if len(targets) == 0 {
		return nil, fmt.Errorf("no valid hosts found in %s", filePath)
	}

	return targets, nil
}
