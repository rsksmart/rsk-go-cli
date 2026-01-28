// Package bridge provides contract interaction utilities
package bridge

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
)

// VotingContract handles interaction with the VotingWithZK contract
type VotingContract struct {
	client          *Client
	contractAddress string
}

// NewVotingContract creates a new voting contract instance
func NewVotingContract(rpcURL, contractAddress string) *VotingContract {
	return &VotingContract{
		client:          NewClient(rpcURL),
		contractAddress: contractAddress,
	}
}

// SubmitVoteProofData contains all data needed to submit a vote proof
type SubmitVoteProofData struct {
	Proof        *sdk.Proof
	PublicOutput *sdk.VotePublic
	PrivateKey   string
}

// EncodeSubmitVoteCallData encodes the calldata for submitVote(bytes proof, uint256[3] publicInputs)
func (vc *VotingContract) EncodeSubmitVoteCallData(data *SubmitVoteProofData) (string, error) {
	// Function selector for submitVote(bytes,uint256[3])
	// keccak256("submitVote(bytes,uint256[3])") = 0x... (first 4 bytes)
	// For demo purposes, we'll use a simplified encoding
	
	// In production, use go-ethereum's abi.Pack or similar
	selector := "0x12345678" // Placeholder - compute actual selector
	
	// Encode proof bytes
	proofHex := hex.EncodeToString(data.Proof.ProofData)
	
	// Encode public inputs [votersRoot, nullifier, maxChoices]
	publicInputs := fmt.Sprintf("%064x%064x%064x",
		stringToBigInt(data.PublicOutput.VotersRoot),
		stringToBigInt(data.PublicOutput.Nullifier),
		data.PublicOutput.MaxChoices,
	)
	
	// Combine (simplified - real ABI encoding is more complex)
	callData := selector + proofHex + publicInputs
	
	return callData, nil
}

// BuildSubmitVoteTx builds a transaction to submit a vote proof
func (vc *VotingContract) BuildSubmitVoteTx(data *SubmitVoteProofData) (map[string]interface{}, error) {
	callData, err := vc.EncodeSubmitVoteCallData(data)
	if err != nil {
		return nil, err
	}
	
	tx := map[string]interface{}{
		"to":   vc.contractAddress,
		"data": callData,
		"gas":  "0x186A0", // 100,000 gas
	}
	
	return tx, nil
}

// GetGuidance returns instructions for manually submitting a proof
func (vc *VotingContract) GetGuidance(data *SubmitVoteProofData) string {
	callData, _ := vc.EncodeSubmitVoteCallData(data)
	
	var sb strings.Builder
	
	sb.WriteString("\n")
	sb.WriteString("╔══════════════════════════════════════════════════════════════╗\n")
	sb.WriteString("║         ZK Proof Submission Guidance                         ║\n")
	sb.WriteString("╚══════════════════════════════════════════════════════════════╝\n")
	sb.WriteString("\n")
	sb.WriteString("✓ Proof verified locally\n")
	sb.WriteString("\n")
	sb.WriteString("To submit on-chain:\n")
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("  Contract: %s\n", vc.contractAddress))
	sb.WriteString(fmt.Sprintf("  RPC URL:  %s\n", vc.client.rpcURL))
	sb.WriteString("\n")
	sb.WriteString("  Call Data:\n")
	sb.WriteString(fmt.Sprintf("  %s\n", callData))
	sb.WriteString("\n")
	sb.WriteString("Option 1: Use Hardhat/Cast\n")
	sb.WriteString("  cast send " + vc.contractAddress + " \\\n")
	sb.WriteString("    \"submitVote(bytes,uint256[3])\" \\\n")
	sb.WriteString("    \"<proof_bytes>\" \"[votersRoot,nullifier,maxChoices]\" \\\n")
	sb.WriteString("    --rpc-url " + vc.client.rpcURL + " \\\n")
	sb.WriteString("    --private-key $PRIVATE_KEY\n")
	sb.WriteString("\n")
	sb.WriteString("Option 2: Use web3.js/ethers.js from frontend\n")
	sb.WriteString("  const tx = await contract.submitVote(proofBytes, publicInputs);\n")
	sb.WriteString("  await tx.wait();\n")
	sb.WriteString("\n")
	sb.WriteString("Note: This CLI currently performs offline verification only.\n")
	sb.WriteString("      On-chain submission requires signing with your private key.\n")
	sb.WriteString("\n")
	
	return sb.String()
}

func stringToBigInt(s string) uint64 {
	// Simplified conversion for demo
	var val uint64
	fmt.Sscanf(s, "%d", &val)
	return val
}
