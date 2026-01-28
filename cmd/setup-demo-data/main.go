// Package main generates consistent demo data for ZK circuits
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/rsksmart/rsk-zk-sdk/pkg/utils"
)

func main() {
	fmt.Println("Generating demo data for ZK circuits...")
	fmt.Println()

	// Create demo voters
	voters := []string{
		"voter_alice_secret",
		"voter_bob_secret",
		"voter_charlie_secret",
		"voter_diana_secret",
	}

	// Build Merkle tree of eligible voters using circuit-compatible MiMC hashing
	fmt.Println("Building Merkle tree of eligible voters (using MiMC)...")
	
	// First convert voter secrets to field elements
	voterSecrets := make([]*big.Int, len(voters))
	voterLeaves := make([]*big.Int, len(voters))
	
	for i, voter := range voters {
		// Convert voter string to field element
		voterSecrets[i] = utils.StringToFieldElement(voter)
		// Leaf = MiMC hash of voter secret field element (matches circuit)
		voterLeaves[i] = utils.ComputeNullifierCircuit(voterSecrets[i])
		fmt.Printf("  Voter %d: %s\n", i, voter)
		fmt.Printf("    → secret FE: %s\n", voterSecrets[i].String())
		fmt.Printf("    → nullifier: %s\n", voterLeaves[i].String())
	}

	tree, err := utils.NewMerkleTreeCircuit(voterLeaves, 10) // Depth 10 matches circuit
	if err != nil {
		panic(err)
	}

	fmt.Printf("\nMerkle Root: %s\n", tree.Root.String())

	// Generate proof for voter 1 (Bob)
	voterIndex := 1
	voterSecretFE := voterSecrets[voterIndex]
	choice := uint64(1) // Voting for choice 1

	path, indices, err := tree.GetProofCircuit(voterIndex)
	if err != nil {
		panic(err)
	}

	// Compute nullifier (MiMC hash of the secret field element)
	nullifier := utils.ComputeNullifierCircuit(voterSecretFE)

	fmt.Printf("\nGenerating data for voter: %s (index %d)\n", voters[voterIndex], voterIndex)
	fmt.Printf("  Nullifier: %s\n", nullifier)
	fmt.Printf("  Choice: %d\n", choice)

	// Convert path to string array for JSON
	pathStrings := make([]string, len(path))
	for i, p := range path {
		pathStrings[i] = p.String()
	}

	// Create witness file
	witness := map[string]interface{}{
		"voter_secret":   voterSecretFE.String(), // Use field element value
		"choice":         choice,
		"merkle_path":    pathStrings,
		"merkle_indices": indices,
	}

	witnessJSON, _ := json.MarshalIndent(witness, "", "  ")
	if err := os.WriteFile("examples/inputs/vote-witness.json", witnessJSON, 0644); err != nil {
		panic(err)
	}
	fmt.Println("\n✓ Saved: examples/inputs/vote-witness.json")

	// Create public inputs file
	public := map[string]interface{}{
		"voters_root": tree.Root.String(),
		"nullifier":   nullifier.String(),
		"max_choices": 3,
	}

	publicJSON, _ := json.MarshalIndent(public, "", "  ")
	if err := os.WriteFile("examples/inputs/vote-public.json", publicJSON, 0644); err != nil {
		panic(err)
	}
	fmt.Println("✓ Saved: examples/inputs/vote-public.json")

	// Verify the Merkle proof
	fmt.Println("\nVerifying Merkle proof...")
	valid := utils.VerifyProofCircuit(voterLeaves[voterIndex], path, indices, tree.Root)
	if !valid {
		panic("Merkle proof verification failed!")
	}
	fmt.Println("✓ Merkle proof is valid")

	// Generate transfer demo data
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("Generating transfer circuit demo data...")

	balanceBefore := uint64(1000)
	delta := int64(250)
	balanceAfter := uint64(int64(balanceBefore) + delta)
	
	// Convert blinding factor to field element
	blindingFactorFE := utils.StringToFieldElement("secret_blinding_123")
	
	// Compute commitment using MiMC (matches circuit)
	// commitment = MiMC(balanceAfter, blindingFactor)
	balanceAfterBig := big.NewInt(int64(balanceAfter))
	balanceCommitment := utils.MiMCHash(balanceAfterBig, blindingFactorFE)

	fmt.Printf("  Balance Before: %d\n", balanceBefore)
	fmt.Printf("  Delta: %d\n", delta)
	fmt.Printf("  Balance After: %d\n", balanceAfter)
	fmt.Printf("  Blinding Factor: %s\n", blindingFactorFE.String())
	fmt.Printf("  Commitment: %s\n", balanceCommitment.String())

	transferWitness := map[string]interface{}{
		"balance_before":  balanceBefore,
		"delta":           delta,
		"blinding_factor": blindingFactorFE.String(),
	}

	transferWitnessJSON, _ := json.MarshalIndent(transferWitness, "", "  ")
	if err := os.WriteFile("examples/inputs/transfer-witness.json", transferWitnessJSON, 0644); err != nil {
		panic(err)
	}
	fmt.Println("\n✓ Saved: examples/inputs/transfer-witness.json")

	transferPublic := map[string]interface{}{
		"balance_commitment": balanceCommitment.String(),
	}

	transferPublicJSON, _ := json.MarshalIndent(transferPublic, "", "  ")
	if err := os.WriteFile("examples/inputs/transfer-public.json", transferPublicJSON, 0644); err != nil {
		panic(err)
	}
	fmt.Println("✓ Saved: examples/inputs/transfer-public.json")

	fmt.Println("\n✅ All demo data generated successfully!")
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Generate keys: .\\rsk-zk-cli.exe zk setup --circuit vote")
	fmt.Println("  2. Generate proof: .\\rsk-zk-cli.exe zk generate --circuit vote ...")
	fmt.Println("  3. Verify proof: .\\rsk-zk-cli.exe zk verify --circuit vote ...")
}
