package engine

import (
	"encoding/json"
	"net"
	"strings"
	"time"

	"github.com/steven3002/HostaProbe/internal/parser"
	rhp2 "go.sia.tech/core/rhp/v2"
)

// HostStatus represents the three states
type HostStatus string

const (
	StatusUsable      HostStatus = "usable"
	StatusRisky       HostStatus = "risky"
	StatusUnreachable HostStatus = "unreachable"
)

// ScanResult is the final JSON schema for a single host
type ScanResult struct {
	PublicKey          string     `json:"public_key"`
	NetAddress         string     `json:"net_address"`
	Status             HostStatus `json:"status"`
	ReasonCode         string     `json:"reason_code,omitempty"`
	LatencyMS          int64      `json:"latency_ms,omitempty"`
	Version            string     `json:"version,omitempty"`
	AcceptingContracts bool       `json:"accepting_contracts"`
}

func ProbeHost(target parser.HostTarget, timeout time.Duration) ScanResult {
	result := ScanResult{
		PublicKey:  target.PublicKey.String(),
		NetAddress: target.NetAddress,
	}

	start := time.Now()

	// LAYER 1: Reachability Check (TCP Dial)
	conn, err := net.DialTimeout("tcp", target.NetAddress, timeout)
	if err != nil {
		result.Status = StatusUnreachable
		result.ReasonCode = "UNREACHABLE"
		return result
	}
	defer conn.Close()

	// Set a hard deadline so slow hosts don't freeze the CLI
	conn.SetDeadline(time.Now().Add(timeout))
	result.LatencyMS = time.Since(start).Milliseconds()

	// LAYER 2 & 3: Renter-Host Protocol Handshake
	transport, err := rhp2.NewRenterTransport(conn, target.PublicKey)
	if err != nil {
		errStr := err.Error()

		// Smart classification based on how the host failed
		if strings.Contains(errStr, "connection reset by peer") || strings.Contains(errStr, "EOF") {
			result.Status = StatusRisky
			result.ReasonCode = "CONNECTION_REJECTED"
		} else if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "i/o timeout") {
			result.Status = StatusUnreachable
			result.ReasonCode = "TIMEOUT"
		} else {
			result.Status = StatusRisky
			result.ReasonCode = "HANDSHAKE_FAILED"
		}
		return result
	}

	// LAYER 4: Execute the RPC Settings Call
	var settingsResp rhp2.RPCSettingsResponse
	err = transport.Call(rhp2.RPCSettingsID, nil, &settingsResp)
	if err != nil {
		result.Status = StatusRisky
		result.ReasonCode = "SETTINGS_FETCH_FAILED"
		return result
	}

	// Decode the host's JSON response
	var settings rhp2.HostSettings
	if err := json.Unmarshal(settingsResp.Settings, &settings); err != nil {
		result.Status = StatusRisky
		result.ReasonCode = "INVALID_SETTINGS_JSON"
		return result
	}

	// Populate the result with fetched data
	result.Version = settings.Version
	result.AcceptingContracts = settings.AcceptingContracts

	// CLASSIFICATION LOGIC
	if !settings.AcceptingContracts {
		result.Status = StatusRisky
		result.ReasonCode = "NOT_ACCEPTING_CONTRACTS"
	} else {
		result.Status = StatusUsable
	}

	return result
}
