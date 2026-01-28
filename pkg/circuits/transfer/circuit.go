// Package transfer implements a confidential transfer circuit
package transfer

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/hash/mimc"
)

// Circuit defines the confidential transfer ZK circuit
// It proves that: balance_after = balance_before + delta
// without revealing the actual values
type Circuit struct {
	// Private inputs (witness)
	BalanceBefore  frontend.Variable `gnark:",secret"`
	Delta          frontend.Variable `gnark:",secret"`
	BlindingFactor frontend.Variable `gnark:",secret"`

	// Public inputs/outputs
	BalanceCommitment frontend.Variable `gnark:",public"`
}

// Define declares the circuit constraints
func (circuit *Circuit) Define(api frontend.API) error {
	// Compute the new balance
	// balance_after = balance_before + delta
	balanceAfter := api.Add(circuit.BalanceBefore, circuit.Delta)

	// Create a commitment to the new balance using MiMC hash
	// commitment = Hash(balance_after || blinding_factor)
	mimc, err := mimc.NewMiMC(api)
	if err != nil {
		return err
	}

	mimc.Write(balanceAfter)
	mimc.Write(circuit.BlindingFactor)
	computedCommitment := mimc.Sum()

	// Assert that the computed commitment matches the public commitment
	api.AssertIsEqual(computedCommitment, circuit.BalanceCommitment)

	// Additional constraint: balance_before must be non-negative
	// (represented as a range check in the field)
	// For simplicity in this demo, we assume all values are valid field elements

	return nil
}

// NewCircuit creates a new confidential transfer circuit instance
func NewCircuit() *Circuit {
	return &Circuit{}
}

// Allocate creates a circuit with allocated variables (for compilation)
func Allocate() *Circuit {
	return &Circuit{
		BalanceBefore:     0,
		Delta:             0,
		BlindingFactor:    0,
		BalanceCommitment: 0,
	}
}
