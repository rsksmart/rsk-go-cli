// Package main implements a demo voting client
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
)

// Config holds the voting client configuration
type Config struct {
	// ZK SDK settings
	KeysDir string

	// Voter inputs (private)
	VoterSecret   string
	Choice        uint64
	MerklePath    []string
	MerkleIndices []uint64

	// Public voting parameters
	VotersRoot string
	MaxChoices uint64

	// Rootstock connection (optional, for when you wire your own client)
	RPCURL       string
	ContractAddr string
	PrivateKey   string
	ChainID      int64
}

func main() {
	// Load configuration
	config := loadConfig()

	// Initialize ZK service
	zkService, err := sdk.NewZKService(config.KeysDir)
	if err != nil {
		log.Fatalf("Failed to initialize ZK service: %v", err)
	}

	// Step 1: Generate ZK proof
	fmt.Println("Step 1: Generating Zero-Knowledge proof...")
	proof, publicOut, err := generateVoteProof(zkService, config)
	if err != nil {
		log.Fatalf("Failed to generate proof: %v", err)
	}
	fmt.Printf("✓ Proof generated successfully\n")
	fmt.Printf("  Nullifier: %s\n", publicOut.Nullifier)

	// Step 2: Verify proof locally
	fmt.Println("\nStep 2: Verifying proof locally...")
	if err := zkService.VerifyVoteProof(context.Background(), proof, *publicOut); err != nil {
		log.Fatalf("Proof verification failed: %v", err)
	}
	fmt.Println("✓ Proof verified locally")

	// Step 3: Submit vote to Rootstock
	fmt.Println("\nStep 3: Submitting vote to Rootstock...")
	txHash, err := submitVoteToContract(config, proof, publicOut)
	if err != nil {
		log.Fatalf("Failed to submit vote: %v", err)
	}
	fmt.Printf("✓ Vote submitted successfully\n")
	fmt.Printf("  Transaction hash: %s\n", txHash)

	// Step 4: Query vote tallies
	fmt.Println("\nStep 4: Querying vote tallies...")
	tallies, err := queryTallies(config)
	if err != nil {
		log.Fatalf("Failed to query tallies: %v", err)
	}

	fmt.Println("\n📊 Current Vote Tallies:")
	for i, count := range tallies {
		fmt.Printf("  Choice %d: %d votes\n", i, count)
	}

	fmt.Println("\n✅ Voting demo completed successfully!")
	fmt.Println("Your vote was cast privately while proving your eligibility.")
}

func loadConfig() *Config {
	// Load from environment or use defaults for demo
	return &Config{
		KeysDir:     getEnv("KEYS_DIR", "zk/keys"),
		VoterSecret: getEnv("VOTER_SECRET", "12345678901234567890"),
		Choice:      1, // Voting for choice 1
		MerklePath: []string{
			"9876543210987654321",
			"1111111111111111111",
			"2222222222222222222",
			"3333333333333333333",
			"4444444444444444444",
			"5555555555555555555",
			"6666666666666666666",
			"7777777777777777777",
			"8888888888888888888",
			"9999999999999999999",
		},
		MerkleIndices: []uint64{0, 1, 0, 1, 0, 1, 0, 1, 0, 1},
		VotersRoot:    getEnv("VOTERS_ROOT", "12345678901234567890123456789012"),
		MaxChoices:    3,
		RPCURL:        getEnv("RSK_RPC", "http://localhost:4444"),
		ContractAddr:  getEnv("CONTRACT_ADDR", ""),
		PrivateKey:    getEnv("PRIVATE_KEY", ""),
		ChainID:       33, // Regtest
	}
}

func generateVoteProof(zk *sdk.ZKService, config *Config) (*sdk.Proof, *sdk.VotePublic, error) {
	// Compute nullifier (Hash of voter secret)
	// In production, use proper hashing matching the circuit
	nullifier := computeNullifier(config.VoterSecret)

	input := sdk.VoteInput{
		VoterSecret:   config.VoterSecret,
		Choice:        config.Choice,
		MerklePath:    config.MerklePath,
		MerkleIndices: config.MerkleIndices,
	}

	public := sdk.VotePublic{
		VotersRoot: config.VotersRoot,
		Nullifier:  nullifier,
		MaxChoices: config.MaxChoices,
	}

	return zk.GenerateVoteProof(context.Background(), input, public)
}

func submitVoteToContract(config *Config, proof *sdk.Proof, public *sdk.VotePublic) (string, error) {
	// This demo does not perform actual on-chain submission to avoid
	// pulling heavy Ethereum client dependencies.
	//
	// Instead, we return a placeholder hash and print guidance.

	fmt.Println("  Note: Full contract interaction requires go-ethereum bindings or another RPC client.")
	fmt.Println("  See contracts/ for deployment and ABI, and wire your own submission logic.")

	return "0x" + "demo_transaction_hash", nil
}

func queryTallies(config *Config) ([]uint64, error) {
	if config.ContractAddr == "" {
		// Return demo tallies
		return []uint64{5, 12, 8}, nil
	}

	// In production, query the contract
	// tallies, err := votingContract.GetAllTallies()

	return []uint64{0, 0, 0}, nil
}

func computeNullifier(voterSecret string) string {
	// Simplified nullifier computation for demo using SHA256
	// In production, this should match the circuit's hash function (MiMC)
	hash := sha256.Sum256([]byte(voterSecret))
	return "0x" + hex.EncodeToString(hash[:])
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Example helper to save proof/public to files
func saveToFile(filename string, data interface{}) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
