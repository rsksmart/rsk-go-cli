// Package utils provides circuit-compatible hashing
package utils

import (
	"math/big"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr/mimc"
)

// MiMCHash computes a MiMC hash compatible with gnark circuits
func MiMCHash(data ...*big.Int) *big.Int {
	hasher := mimc.NewMiMC()
	
	for _, d := range data {
		// Convert to field element
		var fe fr.Element
		fe.SetBigInt(d)
		b := fe.Bytes()
		hasher.Write(b[:])
	}
	
	sum := hasher.Sum(nil)
	result := new(big.Int).SetBytes(sum)
	
	// Reduce modulo field
	field := ecc.BN254.ScalarField()
	result.Mod(result, field)
	
	return result
}

// StringToFieldElement converts a string to a BN254 field element
func StringToFieldElement(s string) *big.Int {
	// Hash the string to get a field element
	hasher := mimc.NewMiMC()
	hasher.Write([]byte(s))
	sum := hasher.Sum(nil)
	
	result := new(big.Int).SetBytes(sum)
	field := ecc.BN254.ScalarField()
	result.Mod(result, field)
	
	return result
}

// ComputeNullifierCircuit computes a nullifier using MiMC (matches circuit)
// The voterSecret should already be a field element (big.Int)
func ComputeNullifierCircuit(voterSecretFE *big.Int) *big.Int {
	return MiMCHash(voterSecretFE)
}

// HashPairCircuit hashes two field elements using MiMC
func HashPairCircuit(left, right *big.Int) *big.Int {
	return MiMCHash(left, right)
}
