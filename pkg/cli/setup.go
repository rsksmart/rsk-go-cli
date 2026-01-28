package cli

import (
	"fmt"
	"time"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/identity"
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/transfer"
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/voting"
	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
	"github.com/spf13/cobra"
)

var (
	setupCircuit string
	setupOutput  string
)

// setupCmd generates proving and verifying keys for a circuit
var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Generate proving and verifying keys for a circuit",
	Long: `Perform a trusted setup to generate proving and verifying keys for a ZK circuit.

⚠️  WARNING: This is a basic trusted setup suitable for testing only.
For production use, conduct a multi-party computation (MPC) ceremony.

Supported circuits: transfer, identity, vote

Example:
  rsk-zk-cli zk setup --circuit vote --out zk/keys/vote`,
	RunE: runSetup,
}

func init() {
	setupCmd.Flags().StringVar(&setupCircuit, "circuit", "",
		"Circuit type: transfer, identity, or vote (required)")
	setupCmd.Flags().StringVar(&setupOutput, "out", "",
		"Output directory for keys (default: zk/keys/<circuit>)")

	setupCmd.MarkFlagRequired("circuit")
}

func runSetup(cmd *cobra.Command, args []string) error {
	// Validate circuit type
	circuitID := sdk.CircuitID(setupCircuit)
	if circuitID != sdk.CircuitTransfer &&
		circuitID != sdk.CircuitIdentity &&
		circuitID != sdk.CircuitVote {
		return fmt.Errorf("unsupported circuit: %s", setupCircuit)
	}

	// Default output directory
	outputDir := setupOutput
	if outputDir == "" {
		outputDir = fmt.Sprintf("%s/%s", keysDir, setupCircuit)
	}

	fmt.Printf("Performing trusted setup for circuit: %s\n", circuitID)
	fmt.Println("⚠️  This may take several minutes depending on circuit complexity...")

	// Get circuit definition
	var circuit frontend.Circuit
	switch circuitID {
	case sdk.CircuitTransfer:
		circuit = transfer.Allocate()
	case sdk.CircuitIdentity:
		circuit = identity.Allocate()
	case sdk.CircuitVote:
		circuit = voting.Allocate()
	}

	// Compile circuit
	fmt.Println("Step 1/3: Compiling circuit...")
	startTime := time.Now()

	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, circuit)
	if err != nil {
		return fmt.Errorf("failed to compile circuit: %w", err)
	}

	compileTime := time.Since(startTime)
	fmt.Printf("  ✓ Compiled in %v (%d constraints)\n", compileTime, ccs.GetNbConstraints())

	// Generate keys (trusted setup)
	fmt.Println("Step 2/3: Generating proving and verifying keys...")
	startTime = time.Now()

	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		return fmt.Errorf("failed to generate keys: %w", err)
	}

	setupTime := time.Since(startTime)
	fmt.Printf("  ✓ Keys generated in %v\n", setupTime)

	// Save keys
	fmt.Printf("Step 3/3: Saving keys to %s...\n", outputDir)

	// Create a config pointing to the parent directory of our output
	// so that SaveKeys will save to outputDir/<circuitID>/
	config := sdk.DefaultConfig()
	config.KeysDir = outputDir + "/.."
	keyManager := sdk.NewKeyManager(config)

	keypair := &sdk.KeyPair{
		ProvingKey:   pk,
		VerifyingKey: vk,
		Meta: sdk.KeyMetadata{
			Circuit:            circuitID,
			GnarkVersion:       "v0.11.0",
			GnarkCryptoVersion: "v0.14.0",
			Curve:              ecc.BN254.String(),
			Scheme:             "groth16",
			GeneratedAt:        time.Now(),
			ConstraintCount:    ccs.GetNbConstraints(),
		},
	}

	if err := keyManager.SaveKeys(circuitID, keypair); err != nil {
		return fmt.Errorf("failed to save keys: %w", err)
	}

	fmt.Printf("\n✓ Trusted setup complete!\n")
	fmt.Printf("  Circuit: %s\n", circuitID)
	fmt.Printf("  Constraints: %d\n", ccs.GetNbConstraints())
	fmt.Printf("  Keys directory: %s\n", outputDir)
	fmt.Printf("  Total time: %v\n", compileTime+setupTime)
	fmt.Println("\n⚠️  Remember: These keys are for testing only.")
	fmt.Println("   For production, use a multi-party computation ceremony.")

	return nil
}
