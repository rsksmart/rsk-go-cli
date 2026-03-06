package utils

import (
	"crypto/sha256"
	"fmt"
)

// CircuitHash computes a hash of the circuit for verification
func CircuitHash(circuitData []byte) string {
	hash := sha256.Sum256(circuitData)
	return fmt.Sprintf("%x", hash)
}

// ValidateCircuitHash checks if the circuit hash matches expected value
func ValidateCircuitHash(circuitData []byte, expectedHash string) bool {
	computed := CircuitHash(circuitData)
	return computed == expectedHash
}