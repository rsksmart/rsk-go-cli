// Package voting implements a private voting circuit
package voting

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/hash/mimc"
)

const (
	// MerkleDepth is the maximum depth of the voter Merkle tree
	MerkleDepth = 10
)

// Circuit defines the private voting ZK circuit
// It proves:
// 1. Voter is eligible (in Merkle tree)
// 2. Choice is valid (in range [0, maxChoices))
// 3. Nullifier is correctly derived (prevents double voting)
type Circuit struct {
	// Private inputs (witness)
	VoterSecret   frontend.Variable              `gnark:",secret"`
	Choice        frontend.Variable              `gnark:",secret"`
	MerklePath    [MerkleDepth]frontend.Variable `gnark:",secret"`
	MerkleIndices [MerkleDepth]frontend.Variable `gnark:",secret"`

	// Public inputs/outputs
	VotersRoot frontend.Variable `gnark:",public"`
	Nullifier  frontend.Variable `gnark:",public"`
	MaxChoices frontend.Variable `gnark:",public"`
}

// Define declares the circuit constraints
func (circuit *Circuit) Define(api frontend.API) error {
	// 1. Validate choice is in valid range [0, maxChoices)
	// choice < maxChoices
	api.AssertIsLessOrEqual(circuit.Choice, api.Sub(circuit.MaxChoices, 1))

	// 2. Compute and verify nullifier
	// nullifier = Hash(voterSecret)
	// This prevents double voting while hiding voter identity
	hasher, err := mimc.NewMiMC(api)
	if err != nil {
		return err
	}

	hasher.Write(circuit.VoterSecret)
	computedNullifier := hasher.Sum()

	api.AssertIsEqual(computedNullifier, circuit.Nullifier)

	// 3. Prove voter eligibility via Merkle proof
	// Compute leaf = Hash(voterSecret) (the commitment to the voter)
	// We use the same nullifier as the leaf for simplicity
	leaf := computedNullifier

	// Verify Merkle path from leaf to root
	currentHash := leaf
	for i := 0; i < MerkleDepth; i++ {
		hasher.Reset()

		// Determine if current node is left or right child
		isRight := circuit.MerkleIndices[i]

		// Compute: Hash(left, right) where order depends on isRight
		left := api.Select(isRight, circuit.MerklePath[i], currentHash)
		right := api.Select(isRight, currentHash, circuit.MerklePath[i])

		hasher.Write(left)
		hasher.Write(right)
		currentHash = hasher.Sum()
	}

	// Assert computed root matches the public voters root
	api.AssertIsEqual(currentHash, circuit.VotersRoot)

	return nil
}

// NewCircuit creates a new voting circuit instance
func NewCircuit() *Circuit {
	return &Circuit{}
}

// Allocate creates a circuit with allocated variables (for compilation)
func Allocate() *Circuit {
	return &Circuit{
		VoterSecret:   0,
		Choice:        0,
		VotersRoot:    0,
		Nullifier:     0,
		MaxChoices:    0,
		MerklePath:    [MerkleDepth]frontend.Variable{},
		MerkleIndices: [MerkleDepth]frontend.Variable{},
	}
}
