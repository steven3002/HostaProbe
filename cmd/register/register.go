package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"go.sia.tech/core/types"
	"go.sia.tech/siastorage"
)

const indexerURL = "http://127.0.0.1:9982"
const appIDHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func main() {
	var appID types.Hash256
	if err := appID.UnmarshalText([]byte(appIDHex)); err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Create a builder to manage the connection flow.
	builder := siastorage.NewBuilder(indexerURL, siastorage.AppMetadata{
		ID:          appID,
		Name:        "Preflight QA Tool",
		Description: "Repo-local QA for Sia SDK integrations",
		ServiceURL:  "http://localhost",
	})

	fmt.Println("Requesting connection to indexer...")

	// Request app connection and get the approval URL.
	responseURL, err := builder.RequestConnection(ctx)
	if err != nil {
		panic("Failed to request connection: " + err.Error())
	}

	fmt.Println("\n==================================================")
	fmt.Println("ACTION REQUIRED: Open this URL to approve the app:")
	fmt.Println(responseURL)
	fmt.Println("==================================================\n")
	fmt.Println("Waiting for you to click 'Approve' in the browser...")

	// Wait for the user to approve the request in the browser.
	approved, err := builder.WaitForApproval(ctx)
	if err != nil {
		panic(err)
	}
	if !approved {
		panic("App connection was rejected!")
	}

	//  Ask for the indexer's recovery phrase to derive the final key.
	fmt.Print("\nSuccess! Now, enter your indexd recovery phrase (e.g., 'abandon abandon...'):\n> ")
	recoveryPhrase, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		panic(err)
	}
	recoveryPhrase = strings.TrimSpace(recoveryPhrase)

	// Register the SDK instance.
	client, err := builder.Register(ctx, recoveryPhrase)
	if err != nil {
		panic("Failed to register: " + err.Error())
	}
	defer client.Close()

	// Output the authorized App Key.
	appKeyHex := hex.EncodeToString(client.AppKey()[:32])

	fmt.Println("\n✅ APP AUTHORIZED SUCCESSFULLY!")
	fmt.Println("Copy this Authorized App Key for your Preflight tool:")
	fmt.Println(appKeyHex)
}
