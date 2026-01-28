package cli

import (
	"context"
	"fmt"

	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
	"github.com/spf13/cobra"
)

var (
	verifyCircuit string
	verifyProof   string
	verifyPublic  string
)

// verifyCmd verifies a ZK proof
var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify a Zero-Knowledge proof",
	Long: `Verify the validity of a ZK-SNARK proof against public inputs/outputs.

Example:
  rsk-zk-cli zk verify --circuit vote \
    --proof proof.json \
    --public vote-public.json`,
	RunE: runVerify,
}

func init() {
	verifyCmd.Flags().StringVar(&verifyCircuit, "circuit", "",
		"Circuit type: transfer, identity, or vote (required)")
	verifyCmd.Flags().StringVar(&verifyProof, "proof", "",
		"Path to proof JSON file (required)")
	verifyCmd.Flags().StringVar(&verifyPublic, "public", "",
		"Path to public inputs JSON file (required)")
	
	verifyCmd.MarkFlagRequired("circuit")
	verifyCmd.MarkFlagRequired("proof")
	verifyCmd.MarkFlagRequired("public")
}

func runVerify(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Validate circuit type
	circuitID := sdk.CircuitID(verifyCircuit)
	if circuitID != sdk.CircuitTransfer &&
		circuitID != sdk.CircuitIdentity &&
		circuitID != sdk.CircuitVote {
		return fmt.Errorf("unsupported circuit: %s", verifyCircuit)
	}

	// Initialize ZK service
	config := sdk.DefaultConfig()
	config.KeysDir = keysDir
	config.LogLevel = logLevel
	
	zkService, err := sdk.NewZKServiceWithConfig(config)
	if err != nil {
		return fmt.Errorf("failed to initialize ZK service: %w", err)
	}

	// Load proof
	var proof sdk.Proof
	if err := loadJSON(verifyProof, &proof); err != nil {
		return fmt.Errorf("failed to load proof: %w", err)
	}

	// Verify circuit ID matches
	if proof.Circuit != circuitID {
		return fmt.Errorf("circuit mismatch: proof is for %s, but %s was specified",
			proof.Circuit, circuitID)
	}

	// Verify proof based on circuit type
	fmt.Printf("Verifying %s proof...\n", circuitID)
	
	switch circuitID {
	case sdk.CircuitTransfer:
		err = verifyTransferProof(ctx, zkService, &proof)
	case sdk.CircuitIdentity:
		err = verifyIdentityProof(ctx, zkService, &proof)
	case sdk.CircuitVote:
		err = verifyVoteProof(ctx, zkService, &proof)
	}
	
	if err != nil {
		fmt.Printf("✗ Proof verification FAILED: %v\n", err)
		return fmt.Errorf("verification failed")
	}

	fmt.Printf("✓ Proof verified successfully\n")
	fmt.Printf("  Circuit: %s\n", circuitID)
	fmt.Printf("  Scheme: %s\n", proof.Scheme)
	fmt.Printf("  Curve: %s\n", proof.Curve)
	fmt.Printf("  Generated: %s\n", proof.Timestamp.Format("2006-01-02 15:04:05"))

	return nil
}

func verifyTransferProof(ctx context.Context, zk *sdk.ZKService, proof *sdk.Proof) error {
	var public sdk.TransferPublic
	if err := loadJSON(verifyPublic, &public); err != nil {
		return fmt.Errorf("failed to load public inputs: %w", err)
	}

	return zk.VerifyTransferProof(ctx, proof, public)
}

func verifyIdentityProof(ctx context.Context, zk *sdk.ZKService, proof *sdk.Proof) error {
	var public sdk.IdentityPublic
	if err := loadJSON(verifyPublic, &public); err != nil {
		return fmt.Errorf("failed to load public inputs: %w", err)
	}

	return zk.VerifyIdentityProof(ctx, proof, public)
}

func verifyVoteProof(ctx context.Context, zk *sdk.ZKService, proof *sdk.Proof) error {
	var public sdk.VotePublic
	if err := loadJSON(verifyPublic, &public); err != nil {
		return fmt.Errorf("failed to load public inputs: %w", err)
	}

	return zk.VerifyVoteProof(ctx, proof, public)
}
