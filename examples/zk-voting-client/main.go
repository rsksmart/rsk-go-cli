package main

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/zk/sdk"
)

func main() {
	// Example: Generate a ZK proof for voting
	fmt.Println("ZK Voting Client Example")

	// Load circuit keys
	keys, err := sdk.LoadKeys("zk/keys/vote")
	if err != nil {
		log.Fatal("Failed to load keys:", err)
	}

	// Create proof inputs
	publicInputs := map[string]interface{}{
		"proposalId":     1,
		"nullifierHash": "0x123...",
	}

	witnessInputs := map[string]interface{}{
		"vote":           1,
		"identitySecret": "secret123",
	}

	// Generate proof
	proof, err := sdk.GenerateProof(keys, "vote", publicInputs, witnessInputs)
	if err != nil {
		log.Fatal("Failed to generate proof:", err)
	}

	fmt.Printf("Generated proof: %s\n", proof)

	// Verify proof
	valid, err := sdk.VerifyProof(keys, "vote", proof, publicInputs)
	if err != nil {
		log.Fatal("Failed to verify proof:", err)
	}

	if valid {
		fmt.Println("Proof is valid!")
	} else {
		fmt.Println("Proof is invalid!")
	}
}