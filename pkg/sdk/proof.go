package sdk

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/backend/witness"
	"github.com/consensys/gnark/constraint"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/identity"
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/transfer"
	"github.com/rsksmart/rsk-zk-sdk/pkg/circuits/voting"
)

const (
	// SDKVersion identifies the current SDK version
	SDKVersion = "0.1.0"
)

// ZKService provides ZK proof generation and verification
type ZKService struct {
	config     *Config
	keyManager *KeyManager
	
	// Compiled circuits (cached for performance)
	compiledCircuits map[CircuitID]constraint.ConstraintSystem
}

// NewZKService creates a new ZK service instance
func NewZKService(keysDir string) (*ZKService, error) {
	config := DefaultConfig()
	config.KeysDir = keysDir
	
	return NewZKServiceWithConfig(config)
}

// NewZKServiceWithConfig creates a ZK service with custom configuration
func NewZKServiceWithConfig(config *Config) (*ZKService, error) {
	return &ZKService{
		config:           config,
		keyManager:       NewKeyManager(config),
		compiledCircuits: make(map[CircuitID]constraint.ConstraintSystem),
	}, nil
}

// GenerateTransferProof generates a proof for confidential transfer
func (zk *ZKService) GenerateTransferProof(
	ctx context.Context,
	input TransferInput,
	public TransferPublic,
) (*Proof, *TransferPublic, error) {
	if err := public.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	// Load keys
	keys, err := zk.keyManager.LoadKeys(CircuitTransfer)
	if err != nil {
		return nil, nil, err
	}

	// Get compiled circuit
	ccs, err := zk.getCompiledCircuit(CircuitTransfer)
	if err != nil {
		return nil, nil, err
	}

	// Create witness
	assignment := &transfer.Circuit{
		BalanceBefore:     input.BalanceBefore,
		Delta:             input.Delta,
		BlindingFactor:    stringToBigInt(input.BlindingFactor),
		BalanceCommitment: stringToBigInt(public.BalanceCommitment),
	}

	fullWitness, err := frontend.NewWitness(assignment, zk.config.Curve.ScalarField())
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create witness: %w", err)
	}

	// Generate proof
	grothProof, err := groth16.Prove(ccs, keys.ProvingKey, fullWitness)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate proof: %w", err)
	}

	// Serialize proof
	proofBytes, err := serializeProof(grothProof)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to serialize proof: %w", err)
	}

	proof := &Proof{
		Circuit:    CircuitTransfer,
		ProofData:  proofBytes,
		Curve:      zk.config.Curve.String(),
		Scheme:     "groth16",
		Timestamp:  time.Now(),
		Version:    SDKVersion,
	}

	return proof, &public, nil
}

// VerifyTransferProof verifies a confidential transfer proof
func (zk *ZKService) VerifyTransferProof(
	ctx context.Context,
	proof *Proof,
	public TransferPublic,
) error {
	if proof.Circuit != CircuitTransfer {
		return fmt.Errorf("%w: expected %s, got %s",
			ErrInvalidProof, CircuitTransfer, proof.Circuit)
	}

	return zk.verifyProof(ctx, proof, &public, CircuitTransfer)
}

// GenerateIdentityProof generates a proof for identity verification
func (zk *ZKService) GenerateIdentityProof(
	ctx context.Context,
	input IdentityInput,
	public IdentityPublic,
) (*Proof, *IdentityPublic, error) {
	if err := public.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	keys, err := zk.keyManager.LoadKeys(CircuitIdentity)
	if err != nil {
		return nil, nil, err
	}

	ccs, err := zk.getCompiledCircuit(CircuitIdentity)
	if err != nil {
		return nil, nil, err
	}

	// Prepare Merkle path and indices
	var merklePath [identity.MerkleDepth]frontend.Variable
	var merkleIndices [identity.MerkleDepth]frontend.Variable
	
	for i := 0; i < identity.MerkleDepth && i < len(input.MerklePath); i++ {
		merklePath[i] = stringToBigInt(input.MerklePath[i])
		if i < len(input.MerkleIndices) {
			merkleIndices[i] = input.MerkleIndices[i]
		}
	}

	assignment := &identity.Circuit{
		Age:           input.Age,
		Secret:        stringToBigInt(input.Secret),
		MerklePath:    merklePath,
		MerkleIndices: merkleIndices,
		AgeThreshold:  public.AgeThreshold,
		MerkleRoot:    stringToBigInt(public.MerkleRoot),
	}

	fullWitness, err := frontend.NewWitness(assignment, zk.config.Curve.ScalarField())
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create witness: %w", err)
	}

	grothProof, err := groth16.Prove(ccs, keys.ProvingKey, fullWitness)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate proof: %w", err)
	}

	proofBytes, err := serializeProof(grothProof)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to serialize proof: %w", err)
	}

	proof := &Proof{
		Circuit:    CircuitIdentity,
		ProofData:  proofBytes,
		Curve:      zk.config.Curve.String(),
		Scheme:     "groth16",
		Timestamp:  time.Now(),
		Version:    SDKVersion,
	}

	// Mark as valid since proof generation succeeded
	public.IsValid = true

	return proof, &public, nil
}

// VerifyIdentityProof verifies an identity verification proof
func (zk *ZKService) VerifyIdentityProof(
	ctx context.Context,
	proof *Proof,
	public IdentityPublic,
) error {
	if proof.Circuit != CircuitIdentity {
		return fmt.Errorf("%w: expected %s, got %s",
			ErrInvalidProof, CircuitIdentity, proof.Circuit)
	}

	return zk.verifyProof(ctx, proof, &public, CircuitIdentity)
}

// GenerateVoteProof generates a proof for private voting
func (zk *ZKService) GenerateVoteProof(
	ctx context.Context,
	input VoteInput,
	public VotePublic,
) (*Proof, *VotePublic, error) {
	if err := public.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	keys, err := zk.keyManager.LoadKeys(CircuitVote)
	if err != nil {
		return nil, nil, err
	}

	ccs, err := zk.getCompiledCircuit(CircuitVote)
	if err != nil {
		return nil, nil, err
	}

	// Prepare Merkle path and indices
	var merklePath [voting.MerkleDepth]frontend.Variable
	var merkleIndices [voting.MerkleDepth]frontend.Variable
	
	for i := 0; i < voting.MerkleDepth && i < len(input.MerklePath); i++ {
		merklePath[i] = stringToBigInt(input.MerklePath[i])
		if i < len(input.MerkleIndices) {
			merkleIndices[i] = input.MerkleIndices[i]
		}
	}

	assignment := &voting.Circuit{
		VoterSecret:   stringToBigInt(input.VoterSecret),
		Choice:        input.Choice,
		MerklePath:    merklePath,
		MerkleIndices: merkleIndices,
		VotersRoot:    stringToBigInt(public.VotersRoot),
		Nullifier:     stringToBigInt(public.Nullifier),
		MaxChoices:    public.MaxChoices,
	}

	fullWitness, err := frontend.NewWitness(assignment, zk.config.Curve.ScalarField())
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create witness: %w", err)
	}

	grothProof, err := groth16.Prove(ccs, keys.ProvingKey, fullWitness)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate proof: %w", err)
	}

	proofBytes, err := serializeProof(grothProof)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to serialize proof: %w", err)
	}

	proof := &Proof{
		Circuit:    CircuitVote,
		ProofData:  proofBytes,
		Curve:      zk.config.Curve.String(),
		Scheme:     "groth16",
		Timestamp:  time.Now(),
		Version:    SDKVersion,
	}

	return proof, &public, nil
}

// VerifyVoteProof verifies a private voting proof
func (zk *ZKService) VerifyVoteProof(
	ctx context.Context,
	proof *Proof,
	public VotePublic,
) error {
	if proof.Circuit != CircuitVote {
		return fmt.Errorf("%w: expected %s, got %s",
			ErrInvalidProof, CircuitVote, proof.Circuit)
	}

	return zk.verifyProof(ctx, proof, &public, CircuitVote)
}

// verifyProof is a generic proof verification method
func (zk *ZKService) verifyProof(
	ctx context.Context,
	proof *Proof,
	publicOutput PublicOutput,
	circuit CircuitID,
) error {
	// Load keys
	keys, err := zk.keyManager.LoadKeys(circuit)
	if err != nil {
		return err
	}

	// Deserialize proof
	grothProof, err := deserializeProof(proof.ProofData, zk.config.Curve)
	if err != nil {
		return fmt.Errorf("failed to deserialize proof: %w", err)
	}

	// Create public witness
	publicWitness, err := zk.createPublicWitness(publicOutput, circuit)
	if err != nil {
		return fmt.Errorf("failed to create public witness: %w", err)
	}

	// Verify proof
	err = groth16.Verify(grothProof, keys.VerifyingKey, publicWitness)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidProof, err)
	}

	return nil
}

// getCompiledCircuit returns a compiled circuit, caching for performance
func (zk *ZKService) getCompiledCircuit(circuit CircuitID) (constraint.ConstraintSystem, error) {
	// Check cache
	if ccs, ok := zk.compiledCircuits[circuit]; ok {
		return ccs, nil
	}

	// Compile circuit
	var circuitDef frontend.Circuit
	switch circuit {
	case CircuitTransfer:
		circuitDef = transfer.Allocate()
	case CircuitIdentity:
		circuitDef = identity.Allocate()
	case CircuitVote:
		circuitDef = voting.Allocate()
	default:
		return nil, fmt.Errorf("%w: %s", ErrCircuitNotSupported, circuit)
	}

	ccs, err := frontend.Compile(zk.config.Curve.ScalarField(), r1cs.NewBuilder, circuitDef)
	if err != nil {
		return nil, fmt.Errorf("failed to compile circuit: %w", err)
	}

	// Cache compiled circuit
	zk.compiledCircuits[circuit] = ccs

	return ccs, nil
}

// createPublicWitness creates a public witness from public outputs
func (zk *ZKService) createPublicWitness(publicOutput PublicOutput, circuit CircuitID) (witness.Witness, error) {
	var assignment frontend.Circuit

	switch circuit {
	case CircuitTransfer:
		pub := publicOutput.(*TransferPublic)
		assignment = &transfer.Circuit{
			BalanceCommitment: stringToBigInt(pub.BalanceCommitment),
		}
	case CircuitIdentity:
		pub := publicOutput.(*IdentityPublic)
		assignment = &identity.Circuit{
			AgeThreshold: pub.AgeThreshold,
			MerkleRoot:   stringToBigInt(pub.MerkleRoot),
		}
	case CircuitVote:
		pub := publicOutput.(*VotePublic)
		assignment = &voting.Circuit{
			VotersRoot: stringToBigInt(pub.VotersRoot),
			Nullifier:  stringToBigInt(pub.Nullifier),
			MaxChoices: pub.MaxChoices,
		}
	default:
		return nil, fmt.Errorf("%w: %s", ErrCircuitNotSupported, circuit)
	}

	return frontend.NewWitness(assignment, zk.config.Curve.ScalarField(), frontend.PublicOnly())
}

// Helper functions

func serializeProof(proof groth16.Proof) ([]byte, error) {
	var buf bytes.Buffer
	_, err := proof.WriteTo(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func deserializeProof(data []byte, curve ecc.ID) (groth16.Proof, error) {
	proof := groth16.NewProof(curve)
	buf := bytes.NewReader(data)
	_, err := proof.ReadFrom(buf)
	if err != nil {
		return nil, err
	}
	return proof, nil
}

func stringToBigInt(s string) *big.Int {
	if s == "" {
		return big.NewInt(0)
	}
	val, ok := new(big.Int).SetString(s, 0) // 0 means auto-detect base
	if !ok {
		return big.NewInt(0)
	}
	return val
}
