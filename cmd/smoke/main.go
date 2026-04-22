package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"go.sia.tech/core/types"
	"go.sia.tech/siastorage"
)

// PreflightReport dictates the CI output schema required by the grant
type PreflightReport struct {
	Timestamp   string `json:"timestamp"`
	Indexer     string `json:"indexer_url"`
	Status      string `json:"status"`
	FailedStep  string `json:"failed_step,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Diagnostics string `json:"diagnostics_recommended,omitempty"`
}

// Preflight App ID (32 bytes).
const defaultAppIDHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func main() {
	indexerURL := flag.String("indexer", "https://sia.storage", "URL of the indexd gateway")
	appKeyHex := flag.String("key", "", "Hex-encoded App Key (64 chars) from the Developer Portal")
	flag.Parse()

	report := PreflightReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Indexer:   *indexerURL,
	}

	fmt.Println("========================================")
	fmt.Println("  Sia Integration Preflight (MVP)       ")
	fmt.Println("========================================")

	if *appKeyHex == "" || len(*appKeyHex) != 64 {
		failReport(&report, "configuration", "Invalid or missing App Key. Must be 64 hex characters.")
		return
	}

	// SETUP & AUTHENTICATION
	appKeySeed, err := hex.DecodeString(*appKeyHex)
	if err != nil {
		failReport(&report, "auth_parse", "Failed to decode App Key hex")
		return
	}

	var appID types.Hash256
	appID.UnmarshalText([]byte(defaultAppIDHex))

	builder := siastorage.NewBuilder(*indexerURL, siastorage.AppMetadata{
		ID:          appID,
		Name:        "Preflight QA Tool",
		Description: "Repo-local QA for Sia SDK integrations",
	})

	client, err := builder.SDK(types.NewPrivateKeyFromSeed(appKeySeed))
	if err != nil {
		failReport(&report, "auth_connect", "Failed to initialize SDK with App Key: "+err.Error())
		return
	}
	defer client.Close()
	fmt.Println("-> [PASS] SDK Connected to Indexer.")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// THE UPLOAD FLOW (Storage Path)
	fixtureString := fmt.Sprintf("Sia Preflight Integration Fixture: %s", time.Now().String())
	fixtureData := []byte(fixtureString)

	fmt.Println("-> Initiating erasure-coded upload to storage hosts...")
	obj := siastorage.NewEmptyObject()

	err = client.Upload(ctx, &obj, strings.NewReader(fixtureString))
	if err != nil {
		failReport(&report, "upload_object", "SDK failed to upload to hosts: "+err.Error())
		return
	}
	fmt.Printf("-> [PASS] Bytes streamed to hosts. (Size: %d bytes)\n", obj.Size())

	// THE PIN FLOW (Metadata Path)
	fmt.Println("-> Pinning object metadata to Indexer...")
	err = client.PinObject(ctx, obj)
	if err != nil {
		failReport(&report, "pin_object", "Indexer refused to pin object: "+err.Error())
		return
	}
	fmt.Printf("-> [PASS] Object pinned successfully. (ID: %s)\n", obj.ID())

	//  THE DOWNLOAD FLOW (Retrieval Path)
	fmt.Println("-> Retrieving and decrypting shards from network...")
	var downloadedBuf bytes.Buffer
	err = client.Download(ctx, &downloadedBuf, obj)
	if err != nil {
		failReport(&report, "download_object", "SDK failed to download object: "+err.Error())
		return
	}

	//  VERIFY BYTE EQUALITY
	if !bytes.Equal(fixtureData, downloadedBuf.Bytes()) {
		failReport(&report, "byte_verification", "Data corruption: Downloaded bytes do not match fixture")
		return
	}
	fmt.Println("-> [PASS] Download successful. Byte equality verified.")

	// Success Artifact
	report.Status = "PASS"
	writeArtifact(report, "success_report.json")
	fmt.Println("\nPreflight Check Complete: ALL SYSTEMS NOMINAL")
}

func failReport(report *PreflightReport, step, reason string) {
	fmt.Printf("\n-> [FAIL] Step: %s | Reason: %s\n", step, reason)
	report.Status = "FAIL"
	report.FailedStep = step
	report.Reason = reason
	report.Diagnostics = "true"
	writeArtifact(*report, "failure_report.json")
	os.Exit(1)
}

func writeArtifact(report PreflightReport, filename string) {
	fileData, _ := json.MarshalIndent(report, "", "  ")
	os.MkdirAll("sample", 0755)
	os.WriteFile("sample/"+filename, fileData, 0644)
	fmt.Printf("-> Artifact written: sample/%s\n", filename)
}
