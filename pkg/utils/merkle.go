// Package utils provides utility functions for ZK operations
package utils

import (
	"crypto/sha256"
	"fmt"
	"math/big"
)

// MerkleTree represents a simple Merkle tree for voter/identity commitments
type MerkleTree struct {
	Leaves []string
	Depth  int
	Root   string
}

// NewMerkleTree creates a Merkle tree from a list of leaf values
func NewMerkleTree(leaves []string, depth int) (*MerkleTree, error) {
	if len(leaves) == 0 {
		return nil, fmt.Errorf("at least one leaf required")
	}

	// Pad leaves to fill the tree depth
	paddedLeaves := make([]string, 1<<depth)
	copy(paddedLeaves, leaves)
	
	// Fill remaining slots with zero hash
	zeroHash := "0"
	for i := len(leaves); i < len(paddedLeaves); i++ {
		paddedLeaves[i] = zeroHash
	}

	// Build tree bottom-up
	currentLevel := paddedLeaves
	for level := 0; level < depth; level++ {
		nextLevel := make([]string, len(currentLevel)/2)
		for i := 0; i < len(nextLevel); i++ {
			left := currentLevel[2*i]
			right := currentLevel[2*i+1]
			nextLevel[i] = hashPair(left, right)
		}
		currentLevel = nextLevel
	}

	return &MerkleTree{
		Leaves: paddedLeaves,
		Depth:  depth,
		Root:   currentLevel[0],
	}, nil
}

// GetProof returns the Merkle proof for a leaf at the given index
func (mt *MerkleTree) GetProof(index int) (path []string, indices []uint64, error error) {
	if index < 0 || index >= len(mt.Leaves) {
		return nil, nil, fmt.Errorf("index out of bounds")
	}

	path = make([]string, mt.Depth)
	indices = make([]uint64, mt.Depth)

	// Rebuild tree to extract siblings
	currentLevel := mt.Leaves
	currentIndex := index

	for level := 0; level < mt.Depth; level++ {
		// Determine sibling index
		var siblingIndex int
		if currentIndex%2 == 0 {
			siblingIndex = currentIndex + 1
			indices[level] = 0 // Current is left
		} else {
			siblingIndex = currentIndex - 1
			indices[level] = 1 // Current is right
		}

		// Store sibling
		if siblingIndex < len(currentLevel) {
			path[level] = currentLevel[siblingIndex]
		} else {
			path[level] = "0"
		}

		// Move up to parent level
		nextLevel := make([]string, len(currentLevel)/2)
		for i := 0; i < len(nextLevel); i++ {
			left := currentLevel[2*i]
			right := currentLevel[2*i+1]
			nextLevel[i] = hashPair(left, right)
		}
		currentLevel = nextLevel
		currentIndex = currentIndex / 2
	}

	return path, indices, nil
}

// VerifyProof verifies a Merkle proof
func VerifyProof(leaf string, path []string, indices []uint64, root string) bool {
	currentHash := leaf
	
	for i := 0; i < len(path); i++ {
		var left, right string
		if indices[i] == 0 {
			// Current is left child
			left = currentHash
			right = path[i]
		} else {
			// Current is right child
			left = path[i]
			right = currentHash
		}
		currentHash = hashPair(left, right)
	}
	
	return currentHash == root
}

// hashPair computes Hash(left || right) using SHA256
// In production ZK circuits, use MiMC or Poseidon to match circuit constraints
func hashPair(left, right string) string {
	// Convert to big ints for consistent hashing
	leftBig := stringToBigInt(left)
	rightBig := stringToBigInt(right)
	
	// Concatenate and hash
	combined := leftBig.String() + rightBig.String()
	hash := sha256.Sum256([]byte(combined))
	
	// Return as decimal string (circuits use field elements)
	result := new(big.Int).SetBytes(hash[:])
	return result.String()
}

// HashLeaf creates a leaf hash from data
func HashLeaf(data string) string {
	hash := sha256.Sum256([]byte(data))
	result := new(big.Int).SetBytes(hash[:])
	return result.String()
}

// ComputeNullifier computes a nullifier from a voter secret
func ComputeNullifier(voterSecret string) string {
	return HashLeaf(voterSecret)
}

func stringToBigInt(s string) *big.Int {
	if s == "" {
		return big.NewInt(0)
	}
	val, ok := new(big.Int).SetString(s, 0)
	if !ok {
		// If parsing fails, try as decimal
		val, ok = new(big.Int).SetString(s, 10)
		if !ok {
			return big.NewInt(0)
		}
	}
	return val
}
