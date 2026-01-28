package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
	"github.com/spf13/cobra"
)

var (
	bridgeCircuit    string
	bridgeProof      string
	bridgePublic     string
	bridgeContract   string
	bridgeRPC        string
	bridgePrivateKey string
	bridgeGasLimit   uint64
)

// bridgeCmd bridges a proof to Rootstock
var bridgeCmd = &cobra.Command{
	Use:   "bridge",
	Short: "Bridge a ZK proof to Rootstock",
	Long: `Submit a Zero-Knowledge proof to a smart contract on the Rootstock blockchain.
This command connects to a Rootstock node and sends a transaction containing the proof.

Example:
  rsk-zk-cli zk bridge vote \
    --proof proof.json \
    --public vote-public.json \
    --contract 0x1234... \
    --rpc http://localhost:4444 \
    --private-key $PRIVATE_KEY`,
	RunE: runBridge,
}

var bridgeVoteCmd = &cobra.Command{
	Use:   "vote",
	Short: "Bridge a voting proof to the voting contract",
	RunE:  runBridgeVote,
}

func init() {
	// Common bridge flags
	for _, cmd := range []*cobra.Command{bridgeCmd, bridgeVoteCmd} {
		cmd.Flags().StringVar(&bridgeProof, "proof", "",
			"Path to proof JSON file (required)")
		cmd.Flags().StringVar(&bridgePublic, "public", "",
			"Path to public inputs JSON file (required)")
		cmd.Flags().StringVar(&bridgeContract, "contract", "",
			"Contract address on Rootstock (required)")
		cmd.Flags().StringVar(&bridgeRPC, "rpc", "http://localhost:4444",
			"Rootstock RPC endpoint")
		cmd.Flags().StringVar(&bridgePrivateKey, "private-key", "",
			"Private key for signing (or set RSK_PRIVATE_KEY env var)")
		cmd.Flags().Uint64Var(&bridgeGasLimit, "gas-limit", 500000,
			"Gas limit for the transaction")
		
		cmd.MarkFlagRequired("proof")
		cmd.MarkFlagRequired("public")
		cmd.MarkFlagRequired("contract")
	}
	
	bridgeCmd.AddCommand(bridgeVoteCmd)
}

func runBridge(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("please specify a subcommand: vote, transfer, etc.")
}

func runBridgeVote(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Get private key from flag or environment
	privateKeyHex := bridgePrivateKey
	if privateKeyHex == "" {
		privateKeyHex = os.Getenv("RSK_PRIVATE_KEY")
	}
	if privateKeyHex == "" {
		return fmt.Errorf("private key required (use --private-key or RSK_PRIVATE_KEY env var)")
	}

	// Load proof
	var proof sdk.Proof
	if err := loadJSON(bridgeProof, &proof); err != nil {
		return fmt.Errorf("failed to load proof: %w", err)
	}

	// Load public inputs
	var public sdk.VotePublic
	if err := loadJSON(bridgePublic, &public); err != nil {
		return fmt.Errorf("failed to load public inputs: %w", err)
	}

	// Verify proof locally first (recommended)
	fmt.Println("Verifying proof locally before submission...")
	config := sdk.DefaultConfig()
	config.KeysDir = keysDir
	zkService, err := sdk.NewZKServiceWithConfig(config)
	if err != nil {
		return fmt.Errorf("failed to initialize ZK service: %w", err)
	}

	if err := zkService.VerifyVoteProof(ctx, &proof, public); err != nil {
		return fmt.Errorf("proof verification failed: %w", err)
	}
	fmt.Println("✓ Proof verified locally")

	// NOTE:
	// To avoid pulling heavy Ethereum client dependencies (and KZG blobs),
	// this demo CLI does not actually submit the transaction on-chain.
	//
	// Instead, we print the data you would send to a Rootstock contract.

	fmt.Println()
	fmt.Println("Proof is ready to be bridged to Rootstock.")
	fmt.Println("Use your preferred Rootstock/Ethereum client or SDK to submit a transaction to:")
	fmt.Printf("  Contract: %s\n", bridgeContract)
	fmt.Printf("  RPC URL:  %s\n", bridgeRPC)
	fmt.Println()
	fmt.Println("You should pass (at minimum) the following data to your contract method:")
	fmt.Printf("  - Nullifier:   %s\n", public.Nullifier)
	fmt.Printf("  - Voters Root: %s\n", public.VotersRoot)
	fmt.Printf("  - Proof bytes: <contents of %s>\n", bridgeProof)

	fmt.Println("\n⚠ Note: On-chain integration is intentionally left flexible.")
	fmt.Println("  Wire this CLI into your own contract bindings (e.g. via go-ethereum) as needed.")

	return nil
}
