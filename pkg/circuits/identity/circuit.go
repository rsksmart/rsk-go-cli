// Package identity implements an age verification circuit
package identity

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/hash/mimc"
)

const (
	// MerkleDepth is the maximum depth of the Merkle tree
	MerkleDepth = 10
)

// Circuit defines the identity verification ZK circuit
// It proves: age >= ageThreshold AND membership in a Merkle tree
// without revealing the actual age or identity
type Circuit struct {
	// Private inputs (witness)
	Age           frontend.Variable              `gnark:",secret"`
	Secret        frontend.Variable              `gnark:",secret"`
	MerklePath    [MerkleDepth]frontend.Variable `gnark:",secret"`
	MerkleIndices [MerkleDepth]frontend.Variable `gnark:",secret"`

	// Public inputs
	AgeThreshold frontend.Variable `gnark:",public"`
	MerkleRoot   frontend.Variable `gnark:",public"`
}

// Define declares the circuit constraints
func (circuit *Circuit) Define(api frontend.API) error {
	// 1. Prove age >= ageThreshold
	// We use a comparison gadget and assert directly that age >= threshold
	api.AssertIsLessOrEqual(circuit.AgeThreshold, circuit.Age)

	// 2. Prove Merkle tree membership
	// Compute leaf = Hash(age || secret)
	hasher, err := mimc.NewMiMC(api)
	if err != nil {
		return err
	}

	hasher.Write(circuit.Age)
	hasher.Write(circuit.Secret)
	leaf := hasher.Sum()

	// Verify Merkle path
	currentHash := leaf
	for i := 0; i < MerkleDepth; i++ {
		// For each level, hash with the sibling
		// If index bit is 0: Hash(current, sibling)
		// If index bit is 1: Hash(sibling, current)

		hasher.Reset()

		// Use the index to determine order
		// index[i] should be 0 or 1
		isRight := circuit.MerkleIndices[i]

		// left = isRight ? sibling : current
		// right = isRight ? current : sibling
		left := api.Select(isRight, circuit.MerklePath[i], currentHash)
		right := api.Select(isRight, currentHash, circuit.MerklePath[i])

		hasher.Write(left)
		hasher.Write(right)
		currentHash = hasher.Sum()
	}

	// Assert that the computed root matches the public root
	api.AssertIsEqual(currentHash, circuit.MerkleRoot)

	return nil
}

// NewCircuit creates a new identity verification circuit instance
func NewCircuit() *Circuit {
	return &Circuit{}
}

// Allocate creates a circuit with allocated variables (for compilation)
func Allocate() *Circuit {
	return &Circuit{
		Age:           0,
		Secret:        0,
		AgeThreshold:  0,
		MerkleRoot:    0,
		MerklePath:    [MerkleDepth]frontend.Variable{},
		MerkleIndices: [MerkleDepth]frontend.Variable{},
	}
}
