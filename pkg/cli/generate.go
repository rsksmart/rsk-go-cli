package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
	"github.com/spf13/cobra"
)

var (
	generateCircuit string
	generateWitness string
	generatePublic  string
	generateOutput  string
)

// generateCmd generates a ZK proof
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a Zero-Knowledge proof",
	Long: `Generate a ZK-SNARK proof for a given circuit with private inputs (witness)
and public inputs/outputs.

Supported circuits:
  - transfer: Confidential balance transfer
  - identity: Age verification with privacy
  - vote: Private voting with eligibility proof

Example:
  rsk-zk-cli zk generate --circuit vote \
    --witness vote-witness.json \
    --public vote-public.json \
    --out proof.json`,
	RunE: runGenerate,
}

func init() {
	generateCmd.Flags().StringVar(&generateCircuit, "circuit", "",
		"Circuit type: transfer, identity, or vote (required)")
	generateCmd.Flags().StringVar(&generateWitness, "witness", "",
		"Path to witness JSON file with private inputs (required)")
	generateCmd.Flags().StringVar(&generatePublic, "public", "",
		"Path to public inputs JSON file (required)")
	generateCmd.Flags().StringVar(&generateOutput, "out", "proof.json",
		"Output path for the generated proof")
	
	generateCmd.MarkFlagRequired("circuit")
	generateCmd.MarkFlagRequired("witness")
	generateCmd.MarkFlagRequired("public")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Validate circuit type
	circuitID := sdk.CircuitID(generateCircuit)
	if circuitID != sdk.CircuitTransfer &&
		circuitID != sdk.CircuitIdentity &&
		circuitID != sdk.CircuitVote {
		return fmt.Errorf("unsupported circuit: %s", generateCircuit)
	}

	// Initialize ZK service
	config := sdk.DefaultConfig()
	config.KeysDir = keysDir
	config.LogLevel = logLevel
	
	zkService, err := sdk.NewZKServiceWithConfig(config)
	if err != nil {
		return fmt.Errorf("failed to initialize ZK service: %w", err)
	}

	// Generate proof based on circuit type
	var proof *sdk.Proof
	var publicOut sdk.PublicOutput
	
	switch circuitID {
	case sdk.CircuitTransfer:
		proof, publicOut, err = generateTransferProof(ctx, zkService)
	case sdk.CircuitIdentity:
		proof, publicOut, err = generateIdentityProof(ctx, zkService)
	case sdk.CircuitVote:
		proof, publicOut, err = generateVoteProof(ctx, zkService)
	}
	
	if err != nil {
		return fmt.Errorf("proof generation failed: %w", err)
	}

	// Save proof to file
	if err := saveProof(proof, generateOutput); err != nil {
		return fmt.Errorf("failed to save proof: %w", err)
	}

	// Save updated public output (if modified during proof generation)
	publicOutPath := generateOutput + ".public.json"
	if err := savePublicOutput(publicOut, publicOutPath); err != nil {
		return fmt.Errorf("failed to save public output: %w", err)
	}

	fmt.Printf("✓ Proof generated successfully\n")
	fmt.Printf("  Circuit: %s\n", circuitID)
	fmt.Printf("  Proof: %s\n", generateOutput)
	fmt.Printf("  Public output: %s\n", publicOutPath)

	return nil
}

func generateTransferProof(ctx context.Context, zk *sdk.ZKService) (*sdk.Proof, sdk.PublicOutput, error) {
	// Load witness
	var input sdk.TransferInput
	if err := loadJSON(generateWitness, &input); err != nil {
		return nil, nil, fmt.Errorf("failed to load witness: %w", err)
	}

	// Load public inputs
	var public sdk.TransferPublic
	if err := loadJSON(generatePublic, &public); err != nil {
		return nil, nil, fmt.Errorf("failed to load public inputs: %w", err)
	}

	fmt.Println("Generating confidential transfer proof...")
	proof, publicOut, err := zk.GenerateTransferProof(ctx, input, public)
	if err != nil {
		return nil, nil, err
	}

	return proof, publicOut, nil
}

func generateIdentityProof(ctx context.Context, zk *sdk.ZKService) (*sdk.Proof, sdk.PublicOutput, error) {
	// Load witness
	var input sdk.IdentityInput
	if err := loadJSON(generateWitness, &input); err != nil {
		return nil, nil, fmt.Errorf("failed to load witness: %w", err)
	}

	// Load public inputs
	var public sdk.IdentityPublic
	if err := loadJSON(generatePublic, &public); err != nil {
		return nil, nil, fmt.Errorf("failed to load public inputs: %w", err)
	}

	fmt.Println("Generating identity verification proof...")
	proof, publicOut, err := zk.GenerateIdentityProof(ctx, input, public)
	if err != nil {
		return nil, nil, err
	}

	return proof, publicOut, nil
}

func generateVoteProof(ctx context.Context, zk *sdk.ZKService) (*sdk.Proof, sdk.PublicOutput, error) {
	// Load witness
	var input sdk.VoteInput
	if err := loadJSON(generateWitness, &input); err != nil {
		return nil, nil, fmt.Errorf("failed to load witness: %w", err)
	}

	// Load public inputs
	var public sdk.VotePublic
	if err := loadJSON(generatePublic, &public); err != nil {
		return nil, nil, fmt.Errorf("failed to load public inputs: %w", err)
	}

	fmt.Println("Generating private voting proof...")
	proof, publicOut, err := zk.GenerateVoteProof(ctx, input, public)
	if err != nil {
		return nil, nil, err
	}

	return proof, publicOut, nil
}

func loadJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func saveProof(proof *sdk.Proof, path string) error {
	data, err := json.MarshalIndent(proof, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func savePublicOutput(publicOut sdk.PublicOutput, path string) error {
	data, err := publicOut.ToJSON()
	if err != nil {
		return err
	}
	
	// Pretty print
	var prettyJSON map[string]interface{}
	if err := json.Unmarshal(data, &prettyJSON); err != nil {
		return err
	}
	
	formatted, err := json.MarshalIndent(prettyJSON, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, formatted, 0644)
}
